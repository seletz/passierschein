import CryptoKit
import Foundation
import Testing
@testable import DeviceApp

@MainActor
struct SessionTests {
    private let daemon = FakeDaemon()
    private let clock = TestClock()
    private let store = Store(folder: .temporaryDirectory.appending(path: "a38-test-\(UUID().uuidString)", directoryHint: .isDirectory))

    private func session(openHangs: Bool = false, closeHangs: Bool = false) -> Session {
        let daemon = daemon, clock = clock
        return Session(store: store, openLimit: .milliseconds(50), clock: { clock.now }) { _, _ in
            FakeTransport(daemon: daemon, openHangs: openHangs, closeHangs: closeHangs)
        }
    }

    private func enrolled(closeHangs: Bool = false) async throws -> Session {
        let s = session(closeHangs: closeHangs)
        await s.enrol(daemon.line(), deviceName: "geraet-beispiel")
        try #require(s.enrolment != nil)
        return s
    }

    private func withRequest(_ offer: ((FakeDaemon) -> Offer)? = nil) async throws -> (Session, ApprovalModel) {
        let s = try await enrolled()
        daemon.waiting = offer?(daemon) ?? daemon.offer()
        await s.step()
        guard case .request(let model) = s.phase else {
            Issue.record("no request: \(s.phase)")
            throw CancellationError()
        }
        return (s, model)
    }

    private func name(_ s: Session) -> String {
        switch s.phase {
        case .ended(let e): return "ended \(e)"
        case .trouble(let t): return "trouble \(t)"
        case .request(let m): return "request \(m.offer.requestId)"
        default: return "\(s.phase)"
        }
    }

    // MARK: Enrolment

    // T75 (part of the app), step 7 and 10.
    @Test func enrolmentNeverSendsTheCode() async throws {
        let s = try await enrolled()
        #expect(name(s) == "waitingForMac")
        #expect(s.enrolment?.daemonKey == daemon.publicKey)
        #expect(s.enrolment?.keys.approvalPublic != s.enrolment?.keys.plainPublic)
        for body in daemon.bodies {
            #expect(!String(decoding: body, as: UTF8.self).contains("AAAQEAYEAUDAOCAJBIFQYDIOB4"))
            #expect(!String(decoding: body, as: UTF8.self).contains(daemon.code.base64EncodedString()))
        }
        await s.step()
        #expect(name(s) == "idle")
        #expect(store.load()?.confirmed == true)
    }

    @Test func aForeignDaemonIsNotEnrolled() async {
        let s = session()
        await s.enrol(daemon.line(fingerprint: String(repeating: "0", count: 32)), deviceName: "geraet-beispiel")
        #expect(name(s) == "notEnrolled")
        #expect(s.enrolError == UIText.enrolForeignDaemon)
        #expect(store.load() == nil)
    }

    @Test(arguments: ["", "{}", "{\"url\":\"file:///x\",\"code\":\"AAAQEAYEAUDAOCAJBIFQYDIOB4\",\"fingerprint\":\"0\"}",
                      "{\"url\":\"http://127.0.0.1\",\"code\":\"AAAQ\",\"fingerprint\":\"0\"}"])
    func aBadLineIsRefused(line: String) async {
        let s = session()
        await s.enrol(line, deviceName: "geraet-beispiel")
        #expect(s.enrolError == UIText.enrolBadLine)
        #expect(daemon.opened == 0)
    }

    // T87 (part of the app), step 1, 3 and 4: the key to join the tailnet is
    // in no file, no message and no error.
    @Test func theAuthKeyStaysNowhere() async throws {
        let authKey = "tskey-beispiel-nicht-echt"
        let s = session()
        await s.enrol(daemon.line(authKey: authKey), deviceName: "geraet-beispiel")
        #expect(s.enrolment?.route.control != nil)
        let files = try FileManager.default.contentsOfDirectory(at: store.folder, includingPropertiesForKeys: nil)
        #expect(files.count == 1)
        for file in files { #expect(!String(decoding: try Data(contentsOf: file), as: UTF8.self).contains(authKey)) }
        for body in daemon.bodies { #expect(!String(decoding: body, as: UTF8.self).contains(authKey)) }

        let failing = session(openHangs: true)
        await failing.enrol(daemon.line(authKey: authKey), deviceName: "geraet-beispiel")
        #expect(failing.enrolError == UIText.enrolNoConnection)
        #expect(failing.enrolError?.contains(authKey) == false)
        #expect(store.load() == nil)
    }

    // MARK: Request

    // T83, step 1 and 6; the stub in Go checks the same in the UI tests.
    @Test func anApprovalIsSignedWithTheKeyForApprovals() async throws {
        let (s, model) = try await withRequest()
        #expect(model.selected.isEmpty)
        model.toggle("c2")
        clock.now += 2
        await model.approve()
        #expect(name(s) == "ended approved(credentials: 1, lifetime: 14400)")
        let sent = try #require(daemon.decisions.first)
        #expect(daemon.decisions.count == 1)
        #expect(sent.path == "v1/devices/\(Wire.fingerprint(daemon.devicePublic))/requests/req-1/decision")
        #expect(Wire.verify(sent.message, domain: Domain.approval, key: daemon.devicePublic))
        let decision = try Wire.decode(Decision.self, sent.message.payload)
        #expect(decision.scope == ["c2"])
        #expect(decision.viewHash == daemon.lastOfferHash)
    }

    // T79, step 1 (part of the app): the key without biometry signs it.
    @Test func aRejectionIsSignedWithThePlainKey() async throws {
        let (s, model) = try await withRequest()
        await model.deny()
        #expect(name(s) == "ended denied")
        let sent = try #require(daemon.decisions.first)
        #expect(Wire.verify(sent.message, domain: Domain.reject, key: daemon.plainPublic))
        #expect(!Wire.verify(sent.message, domain: Domain.approval, key: daemon.devicePublic))
    }

    // T83, step 2 to 4.
    @Test func aRequestWithoutValidSignatureIsNotShown() async throws {
        let s = try await enrolled()
        let good = daemon.offer()
        let foreign = FakeDaemon()
        var changed = daemon.sign(good, Domain.offer)
        changed = Signed(payload: Data(String(decoding: changed.payload, as: UTF8.self)
            .replacingOccurrences(of: "welt-a", with: "welt-b").utf8), signature: changed.signature)
        let bad: [Signed] = [
            changed,
            daemon.sign(daemon.offer(device: "another-device"), Domain.offer),
            foreign.sign(good, Domain.offer),
            daemon.sign(good, Domain.enrol),
            daemon.sign(daemon.offer(id: "../x"), Domain.offer),
        ]
        for message in bad {
            let body = try Wire.encode(message)
            daemon.answer = { _ in (200, body) }
            await s.step()
            #expect(name(s) == "trouble badOffer")
        }
        daemon.answer = nil
        daemon.waiting = good
        await s.step()
        #expect(name(s) == "request req-1")
    }

    // T83, step 5; UC25: the request leaves the screen with the connection.
    @Test func aLostConnectionRemovesTheRequest() async throws {
        let (s, _) = try await withRequest()
        daemon.answer = { _ in throw URLError(.cannotConnectToHost) }
        await s.step()
        #expect(name(s) == "trouble macUnreachable")
        daemon.answer = nil
        daemon.waiting = nil
        await s.step()
        #expect(name(s) == "idle")
    }

    /// The next questions do not change the card under the finger.
    @Test func theCardStaysWhileTheRequestWaits() async throws {
        let (s, model) = try await withRequest()
        model.toggle("c1")
        daemon.waiting = daemon.offer(nonce: "n-2")
        await s.step()
        guard case .request(let now) = s.phase else { return #expect(Bool(false)) }
        #expect(now === model)
        #expect(now.selected == ["c1"])
    }

    // T78 (part of the app): the Mac decided first.
    @Test func aRequestThatTheMacDecidedEnds() async throws {
        let (s, _) = try await withRequest()
        daemon.waiting = nil
        await s.step()
        #expect(name(s) == "ended decidedElsewhere")
        daemon.waiting = daemon.offer(id: "req-2")
        await s.step()
        #expect(name(s) == "ended decidedElsewhere", "the human closes the end first")
        s.closeEnding()
        await s.step()
        #expect(name(s) == "request req-2")
    }

    // T72 (part of the app).
    @Test func anExpiredRequestLeavesTheScreen() async throws {
        let (s, model) = try await withRequest()
        clock.now += 119.5
        s.tick()
        #expect(name(s) == "request req-1")
        clock.now += 1
        s.tick()
        #expect(name(s) == "ended expired")
        await model.approve()
        #expect(daemon.decisions.isEmpty)
    }

    // T80 (part of the app): an unconfirmed device waits, a removed one knows.
    @Test func aRemovedDeviceIsNotAnUnconfirmedOne() async throws {
        let s = try await enrolled()
        daemon.answer = { _ in FakeDaemon.refusal("unknown or unconfirmed device key", status: 403) }
        await s.step()
        #expect(name(s) == "waitingForMac")
        daemon.answer = nil
        await s.step()
        #expect(name(s) == "idle")
        daemon.answer = { _ in FakeDaemon.refusal("unknown or unconfirmed device key", status: 403) }
        await s.step()
        #expect(name(s) == "trouble removed")
        #expect(store.load() != nil, "an answer without signature deletes nothing")
    }

    @Test(arguments: [("offer expired", "ended expired"), ("request already decided", "ended decidedElsewhere"),
                      ("unknown or unconfirmed device key", "trouble removed")])
    func aRefusedDecisionHasItsOwnEnd(text: String, end: String) async throws {
        let (s, model) = try await withRequest()
        daemon.answer = { path in path.hasSuffix("/decision") ? FakeDaemon.refusal(text) : nil }
        await model.deny()
        #expect(name(s) == end)
    }

    /// The request still waits: the human sees it again with the reason.
    @Test func anotherRefusalBringsTheRequestAgain() async throws {
        let (s, model) = try await withRequest()
        daemon.answer = { path in
            path.hasSuffix("/decision") ? FakeDaemon.refusal("decision before the minimum delay") : nil
        }
        await model.deny()
        await s.step()
        guard case .request(let again) = s.phase else { return #expect(Bool(false)) }
        #expect(again !== model)
        #expect(again.message == UIText.refused("decision before the minimum delay"))
    }

    @Test func aLostAnswerIsNotAResult() async throws {
        let (s, model) = try await withRequest()
        daemon.answer = { path in
            if path.hasSuffix("/decision") { throw URLError(.networkConnectionLost) }
            return nil
        }
        await model.deny()
        #expect(name(s) == "ended unknown")
    }

    // MARK: Life of the connection

    // T88, step 1: a new transport from the same enrolment after the background.
    @Test func theBackgroundEndsTheConnectionAndTheRequest() async throws {
        let (s, _) = try await withRequest()
        #expect(daemon.opened == 1)
        s.suspend()
        #expect(name(s) == "connecting")
        await s.step()
        #expect(name(s) == "request req-1")
        #expect(daemon.opened == 2)
        try await Task.sleep(for: .milliseconds(50))
        #expect(daemon.closed == 1)
    }

    // T88, step 2: a close that hangs stops nothing.
    @Test func aHangingCloseDoesNotStopTheApp() async throws {
        let s = try await enrolled(closeHangs: true)
        let start = ContinuousClock.now
        s.suspend()
        await s.step()
        #expect(name(s) == "idle")
        #expect(ContinuousClock.now - start < .seconds(2))
    }

    // T88, step 3: the app sets its own time limit.
    @Test func aConnectionWithoutEndStops() async throws {
        _ = try await enrolled()
        let s = session(openHangs: true)
        let start = ContinuousClock.now
        await s.step()
        #expect(name(s) == "trouble noConnection")
        #expect(ContinuousClock.now - start < .seconds(2))
        let opened = daemon.opened
        await s.step()
        #expect(daemon.opened == opened, "no second node without the human")
        s.retry()
        await s.step()
        #expect(daemon.opened == opened + 1)
    }

    /// The next start of the app knows the enrolment and no request.
    @Test func theAppKeepsNoRequest() async throws {
        _ = try await withRequest()
        for file in try FileManager.default.contentsOfDirectory(at: store.folder, includingPropertiesForKeys: nil) {
            let text = String(decoding: try Data(contentsOf: file), as: UTF8.self)
            #expect(!text.contains("beispielprojekt") && !text.contains("datenbank-dev"))
        }
        #expect(name(session()) == "connecting")
    }

    @Test func forgetRemovesTheKeys() async throws {
        let s = try await enrolled()
        s.forget()
        #expect(name(s) == "notEnrolled")
        #expect(!FileManager.default.fileExists(atPath: store.folder.path()))
    }
}
