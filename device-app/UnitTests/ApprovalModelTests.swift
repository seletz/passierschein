import Foundation
import Testing
@testable import DeviceApp

@MainActor
struct ApprovalModelTests {
    private let clock = TestClock()
    private final class Sent { var all: [(decision: Decision, reason: String)] = [] }
    private let sent = Sent()

    private func model(command: Bool = false, seconds: Int64 = 120, credentials: Int = 2,
                       lifetimes: [Int64] = [14400, 7200, 900], failure: (any Error)? = nil) -> ApprovalModel {
        let clock = clock, sent = sent
        return ApprovalModel(
            offer: FakeDaemon().offer(command: command, seconds: seconds, credentials: credentials, lifetimes: lifetimes),
            hash: "hash", clock: { clock.now }) { decision, reason in
                if let failure { throw failure }
                sent.all.append((decision, reason))
            }
    }

    private func pass(_ seconds: TimeInterval, _ model: ApprovalModel) {
        clock.now += seconds
        model.tick()
    }

    // T90: no check box is set. T89, step 4: no selection, no approval.
    @Test func nothingIsSelectedAtTheStart() async {
        let m = model()
        pass(5, m)
        #expect(m.selected.isEmpty)
        #expect(!m.canApprove)
        m.holdBegan()
        #expect(!m.holding)
        await m.holdCompleted()
        await m.approve()
        #expect(sent.all.isEmpty)
    }

    // T89, step 3: a hold that starts before 1.5 s never counts, also when it
    // ends later.
    @Test func aHoldBeforeTheDelayDoesNotCount() async {
        let m = model()
        m.toggle("c1")
        pass(1.0, m)
        m.holdBegan()
        pass(1.0, m)
        await m.holdCompleted()
        #expect(sent.all.isEmpty)
        m.holdBegan()
        #expect(m.holding)
        await m.holdCompleted()
        #expect(sent.all.count == 1)
    }

    // T89, step 1 and 2: the view reports the end of a short touch, and no
    // completed hold. Nothing is sent.
    @Test func aShortTouchSendsNothing() {
        let m = model()
        m.toggle("c1")
        pass(2, m)
        m.holdBegan()
        m.holdEnded()
        #expect(!m.holding)
        #expect(sent.all.isEmpty)
    }

    /// One hold gives at most one decision.
    @Test func aHoldCountsOneTime() async {
        let m = model()
        m.toggle("c1")
        pass(2, m)
        m.holdBegan()
        await m.holdCompleted()
        await m.holdCompleted()
        #expect(sent.all.count == 1)
    }

    @Test func theDecisionCarriesTheSelectionAndTheLifetime() async throws {
        let m = model(credentials: 3)
        m.toggle("c3")
        m.toggle("c1")
        m.toggle("c2")
        m.toggle("c2")
        m.toggle("c9")
        m.select(lifetime: 900)
        m.select(lifetime: 99999)
        pass(2, m)
        await m.approve()
        let d = try #require(sent.all.first)
        #expect(d.decision == Decision(v: 1, requestId: "req-1", viewHash: "hash", decision: .approve, scope: ["c1", "c3"],
                                       lifetimeSeconds: 900, expiresAt: 1120, nonce: "n-1", device: m.offer.device))
        #expect(d.reason == "approve 2 credentials of dev for project beispielprojekt")
    }

    /// A device approves each environment, so each step names it.
    @Test(arguments: [("dev", nil, "dev"), ("test", nil, "TEST"), ("prod", nil, "PROD"), ("dev", "prod", "PROD, dev")] as [(String, String?, String)])
    func eachStepNamesTheEnvironment(name: String, mixed: String?, shown: String) {
        for command in [false, true] {
            let facts = FakeDaemon().offer(command: command, environment: name, mixed: mixed).facts
            #expect(UIText.confirmTitle(facts, count: 2).contains("2 credentials of \(shown)"))
            #expect(UIText.authReason(facts, count: 2).contains("2 credentials of \(shown) for project"))
            #expect(UIText.footerEnvironment(facts) == (shown == "dev" ? nil : "Environment \(shown)"))
        }
    }

    /// "Select all" is only for a request that is completely in dev.
    @Test func selectAllIsOnlyForDev() {
        for (name, mixed) in [("prod", nil), ("dev", "prod")] as [(String, String?)] {
            let offer = FakeDaemon().offer(credentials: 5, environment: name, mixed: mixed)
            let m = ApprovalModel(offer: offer, hash: "", clock: { 0 }) { _, _ in }
            #expect(m.groups.map(\.offersSelectAll) == [false])
        }
    }

    /// Without a lifetime the approval is for exactly this command, as for prod.
    @Test func theBannerNamesAnApprovalForOneCommand() {
        let once = FakeDaemon().offer(command: true, lifetimes: [], environment: "prod").facts
        #expect(UIText.banner(once) == "Environment PROD. You approve only this one command.")
        let grant = FakeDaemon().offer(command: true, environment: "test").facts
        #expect(UIText.banner(grant) == "Environment TEST")
    }

    /// The daemon sets the time limit; the app has no own one.
    @Test(arguments: [120, 300, 7] as [Int64])
    func theTimeLimitComesFromTheRequest(limit: Int64) {
        let o = FakeDaemon().offer()
        let offer = Offer(v: 1, device: o.device, requestId: o.requestId, facts: o.facts, claims: o.claims,
                          issuedAt: 1000, expiresAt: 1000 + limit, nonce: o.nonce)
        #expect(ApprovalModel(offer: offer, hash: "", clock: { 0 }) { _, _ in }.secondsLeft == Int(limit))
    }

    // T90, step 4: a command needs each variable.
    @Test func aCommandNeedsEachVariable() async {
        let m = model(command: true, lifetimes: [])
        m.toggle("c1")
        pass(2, m)
        #expect(!m.canApprove)
        m.toggle("c2")
        #expect(m.canApprove)
        await m.approve()
        #expect(sent.all.first?.decision.lifetimeSeconds == 0)
        #expect(sent.all.first?.reason == "run a command with 2 credentials of dev for project beispielprojekt")
    }

    // T89, step 6: a rejection needs no delay and no selection.
    @Test func aRejectionGoesAtOnce() async {
        let m = model()
        await m.deny()
        #expect(sent.all.map(\.decision.decision) == [.deny])
        #expect(sent.all.first?.decision.scope == [])
        #expect(sent.all.first?.decision.lifetimeSeconds == 0)
    }

    @Test func anExpiredRequestIsLocked() async {
        let m = model(seconds: 10)
        m.toggle("c1")
        pass(9.5, m)
        #expect(m.secondsLeft == 1)
        #expect(m.canApprove)
        pass(0.5, m)
        #expect(m.expired)
        await m.approve()
        await m.deny()
        #expect(sent.all.isEmpty)
    }

    /// Face ID stopped: the card stays, and the human can decide again.
    @Test func aFailedSignatureKeepsTheRequest() async {
        struct Stopped: LocalizedError { var errorDescription: String? { UIText.keyCancelled("Face ID") } }
        let m = model(failure: Stopped())
        m.toggle("c1")
        pass(2, m)
        await m.approve()
        #expect(m.message == "Face ID was stopped. Try again or deny the request.")
        #expect(m.canApprove && m.canDeny)
    }

    @Test func selectAllExistsForFourAndMore() {
        #expect(model(credentials: 3).groups.map(\.offersSelectAll) == [false])
        let m = model(credentials: 4)
        #expect(m.groups.map(\.offersSelectAll) == [true])
        m.selectAll(m.groups[0])
        #expect(m.selected.count == 4)
    }
}
