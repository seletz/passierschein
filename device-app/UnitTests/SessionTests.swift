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
        await s.enrol(daemon.line())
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

    // MARK: Notification

    /// The human taps the notification: the end of the last request must not
    /// hide the new one.
    @Test func aTapOnTheNotificationShowsTheWaitingRequest() async throws {
        let (s, _) = try await withRequest()
        daemon.waiting = nil
        await s.step()
        try #require(name(s) == "ended gone")
        s.notificationOpened()
        daemon.waiting = daemon.offer()
        await s.step()
        #expect(name(s).hasPrefix("request "))
    }

    /// The human must read that a result is not known. A tap does not close it.
    @Test func aTapDoesNotHideAnUnknownResult() {
        let s = Session(showing: .ended(.unknown))
        s.notificationOpened()
        #expect(name(s) == "ended unknown")
    }

    @Test func aTapTriesTheConnectionAgain() {
        let s = Session(showing: .trouble(.noConnection))
        s.notificationOpened()
        #expect(name(s) == "connecting")
    }

    @Test func aTapChangesNoVisibleRequest() async throws {
        let (s, model) = try await withRequest()
        s.notificationOpened()
        guard case .request(let now) = s.phase else { Issue.record("no request"); return }
        #expect(now === model)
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
        await s.enrol(daemon.line(fingerprint: String(repeating: "0", count: 32)))
        #expect(name(s) == "notEnrolled")
        #expect(s.enrolError == UIText.enrolForeignDaemon)
        #expect(store.load() == nil)
    }

    @Test(arguments: ["", "{}", "{\"v\":1,\"url\":\"file:///x\",\"code\":\"AAAQEAYEAUDAOCAJBIFQYDIOB4\",\"fingerprint\":\"0\"}",
                      "{\"v\":1,\"url\":\"http://127.0.0.1\",\"code\":\"AAAQ\",\"fingerprint\":\"0\"}"])
    func aBadLineIsRefused(line: String) async {
        let s = session()
        await s.enrol(line)
        #expect(s.enrolError == UIText.enrolBadLine)
        #expect(daemon.opened == 0)
    }

    // T87 (part of the app), step 1, 3 and 4: the key to join the tailnet is
    // in no file, no message and no error.
    @Test func theAuthKeyStaysNowhere() async throws {
        let authKey = "tskey-beispiel-nicht-echt"
        let s = session()
        await s.enrol(daemon.line(authKey: authKey))
        #expect(s.enrolment?.route.control != nil)
        let files = try FileManager.default.contentsOfDirectory(at: store.folder, includingPropertiesForKeys: nil)
        #expect(files.count == 1)
        for file in files { #expect(!String(decoding: try Data(contentsOf: file), as: UTF8.self).contains(authKey)) }
        for body in daemon.bodies { #expect(!String(decoding: body, as: UTF8.self).contains(authKey)) }

        let failing = session(openHangs: true)
        await failing.enrol(daemon.line(authKey: authKey))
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
        #expect(sent.path == "v1/requests/req-1/decision")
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

    // D123: the app signs a fresh random value of the daemon, not its clock.
    @Test func eachFetchSignsAFreshChallenge() async throws {
        let s = try await enrolled()
        await s.step()
        await s.step()
        let fetches = try daemon.fetches.map { try Wire.decode(Fetch.self, $0) }
        #expect(fetches.count == 2)
        #expect(Set(fetches.map(\.challenge)).count == 2)
        #expect(fetches.allSatisfy { $0.v == 1 && $0.device == daemon.device })
    }

    // D123: the text that the human compares covers both keys.
    @Test func theFingerprintCoversBothKeys() async throws {
        let s = try await enrolled()
        #expect(s.enrolment?.keys.fingerprint == daemon.device)
        #expect(s.enrolment?.keys.fingerprint != Wire.fingerprint(daemon.devicePublic))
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
            daemon.answer = { path in path.hasSuffix("/pending") ? (200, body) : nil }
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

    /// One lost fetch is normal in a tailnet, for example when the way to the
    /// Mac changes. The page must not jump.
    @Test func oneLostFetchChangesNoPage() async throws {
        let s = try await enrolled()
        for page in ["waitingForMac", "idle"] {
            #expect(name(s) == page)
            daemon.answer = { _ in throw URLError(.timedOut) }
            await s.step()
            #expect(name(s) == page)
            daemon.answer = nil
            await s.step()
            #expect(name(s) == "idle")
        }
        // The good answer between them starts the count again.
        daemon.answer = { _ in throw URLError(.timedOut) }
        await s.step()
        #expect(name(s) == "idle")
        await s.step()
        #expect(name(s) == "trouble macUnreachable")
        await s.step()
        #expect(name(s) == "trouble macUnreachable")
        daemon.answer = nil
        await s.step()
        #expect(name(s) == "idle")
    }

    /// An answer of the daemon between two lost fetches: they are not in a row.
    @Test func aRefusalEndsTheCountOfLostFetches() async throws {
        let s = try await enrolled()
        for _ in 0..<3 {
            daemon.answer = { _ in throw URLError(.networkConnectionLost) }
            await s.step()
            #expect(name(s) == "waitingForMac")
            daemon.answer = { _ in FakeDaemon.refusal("rejected") }
            await s.step()
            #expect(name(s) == "waitingForMac")
        }
    }

    /// Only a lost connection gets a second try. An answer of the daemon counts.
    @Test func aRefusalChangesThePageAtOnce() async throws {
        let s = try await enrolled()
        await s.step()
        daemon.answer = { _ in FakeDaemon.refusal("rejected") }
        await s.step()
        #expect(name(s) == "trouble removed")
    }

    @Test func theDiagnosisNamesTheLastAnswerAndTheLastError() async throws {
        let s = try await enrolled()
        #expect(s.diagnosis == nil)
        let clock = clock
        daemon.answer = { path in
            if path == "v1/challenge" { clock.now += 0.25 }
            return nil
        }
        await s.step()
        clock.now += 3
        #expect(s.diagnosis == "Last answer: 3 s ago, it took 0.2 s." || s.diagnosis == "Last answer: 3 s ago, it took 0.3 s.")
        let secret = "https://beispiel-host.example.invalid/geheim"
        daemon.answer = { _ in
            clock.now += 10
            throw URLError(.timedOut, userInfo: [NSURLErrorFailingURLStringErrorKey: secret, NSLocalizedDescriptionKey: secret,
                                                 NSUnderlyingErrorKey: NSError(domain: "kCFErrorDomainCFNetwork", code: -2102,
                                                                              userInfo: [NSLocalizedDescriptionKey: secret])])
        }
        await s.step()
        clock.now += 2
        let text = try #require(s.diagnosis)
        #expect(text.hasPrefix("Last answer: 15 s ago"))
        #expect(text.hasSuffix("Last error: 2 s ago, after 10.0 s: no answer in time (NSURLErrorDomain -1001, kCFErrorDomainCFNetwork -2102)."))
        #expect(!text.contains("beispiel-host") && !text.contains("geheim"))
        s.forget()
        #expect(s.diagnosis == nil)
    }

    // T72 (part of the app). Times have whole seconds, so an answer in the
    // last second before the deadline has the same time two times.
    @Test func theLastSecondIsNoFalseAlarm() async throws {
        let (s, _) = try await withRequest { $0.offer(seconds: 1) }
        // The same deadline, one second later.
        let first = daemon.offer(seconds: 1)
        daemon.waiting = Offer(v: 1, device: first.device, requestId: first.requestId, facts: first.facts, claims: first.claims,
                               issuedAt: first.expiresAt, expiresAt: first.expiresAt, nonce: "n-2")
        await s.step()
        #expect(name(s) == "request req-1")
        daemon.waiting = nil
        await s.step()
        #expect(name(s) == "ended gone")
    }

    @Test func aRequestInItsLastSecondCannotBeApproved() async throws {
        let (s, model) = try await withRequest { $0.offer(seconds: 0) }
        #expect(!model.canApprove)
        s.tick()
        #expect(name(s) == "ended expired")
        #expect(daemon.decisions.isEmpty)
    }

    @Test func aDeadlineBeforeTheStartIsNotTrusted() async throws {
        let s = try await enrolled()
        daemon.waiting = daemon.offer(seconds: -1)
        await s.step()
        #expect(name(s) == "trouble badOffer")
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
        #expect(name(s) == "ended gone", "204 does not tell the reason")
        daemon.waiting = daemon.offer(id: "req-2")
        await s.step()
        #expect(name(s) == "ended gone", "the human closes the end first")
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
        daemon.answer = { _ in FakeDaemon.refusal("rejected") }
        await s.step()
        #expect(name(s) == "waitingForMac")
        daemon.answer = nil
        await s.step()
        #expect(name(s) == "idle")
        daemon.answer = { _ in FakeDaemon.refusal("rejected") }
        await s.step()
        #expect(name(s) == "trouble removed")
        #expect(store.load() != nil, "an answer without signature deletes nothing")
    }

    @Test(arguments: [("expired", "ended expired"), ("decided", "ended decidedElsewhere")])
    func aRefusedDecisionHasItsOwnEnd(code: String, end: String) async throws {
        let (s, model) = try await withRequest()
        daemon.answer = { path in path.hasSuffix("/decision") ? FakeDaemon.refusal(code, status: 409) : nil }
        await model.deny()
        #expect(name(s) == end)
    }

    /// `rejected` after a decision has no reason. The next question tells if
    /// the device is removed.
    @Test func aRejectedDecisionOfARemovedDevice() async throws {
        let (s, model) = try await withRequest()
        daemon.answer = { _ in FakeDaemon.refusal("rejected") }
        await model.deny()
        #expect(name(s) == "connecting")
        await s.step()
        #expect(name(s) == "trouble removed")
    }

    /// A random value that became too old is no removed device.
    @Test func anOldChallengeIsTriedAgain() async throws {
        let s = try await enrolled()
        await s.step()
        nonisolated(unsafe) var refuse = true
        daemon.answer = { path in
            guard path.hasSuffix("/pending"), refuse else { return nil }
            refuse = false
            return FakeDaemon.refusal("rejected")
        }
        await s.step()
        #expect(name(s) == "idle")
    }

    /// The daemon gives a random value, so it still knows the device. It only
    /// refuses the signature.
    @Test func aRefusedSignatureIsNoRemovedDevice() async throws {
        let s = try await enrolled()
        await s.step()
        daemon.answer = { $0.hasSuffix("/pending") ? FakeDaemon.refusal("rejected") : nil }
        await s.step()
        #expect(name(s) == "trouble notAccepted")
        #expect(store.load() != nil)
        daemon.answer = nil
        await s.step()
        #expect(name(s) == "idle", "the app asks again")
    }

    /// A removed device asks one time, not two times.
    @Test func aRefusedChallengeIsNotRepeated() async throws {
        let s = try await enrolled()
        await s.step()
        let before = daemon.bodies.count
        daemon.answer = { _ in FakeDaemon.refusal("rejected") }
        await s.step()
        #expect(daemon.bodies.count == before + 1)
        #expect(name(s) == "trouble removed")
    }

    @Test(arguments: [("unavailable", 503, "trouble unavailable"), ("not_found", 404, "trouble incompatible"),
                      ("invalid_request", 400, "trouble incompatible")])
    func aDaemonThatCannotAnswer(code: String, status: Int, trouble: String) async throws {
        let s = try await enrolled()
        daemon.answer = { _ in FakeDaemon.refusal(code, status: status) }
        await s.step()
        #expect(name(s) == trouble)
        daemon.answer = nil
        await s.step()
        #expect(name(s) == "idle")
    }

    /// Only the last 16 nonces stay valid, so the app signs the newest answer
    /// that is at least 1.5 s old, with the hash of the same answer.
    @Test func anApprovalUsesTheNewestRipeAnswer() async throws {
        let (s, model) = try await withRequest()
        model.toggle("c1")
        for i in 2...20 {
            clock.now += 2
            daemon.waiting = daemon.offer(nonce: "n-\(i)")
            await s.step()
        }
        let newest = daemon.lastOfferHash
        clock.now += 1
        daemon.waiting = daemon.offer(nonce: "n-21")
        await s.step()
        clock.now += 0.6
        await model.approve()
        let d = try Wire.decode(Decision.self, try #require(daemon.decisions.first).message.payload)
        #expect(d.nonce == "n-20", "n-21 is only 0.6 s old")
        #expect(d.viewHash == newest)
    }

    /// Other facts need a new look and a new hold.
    @Test func changedFactsMakeANewCard() async throws {
        let (s, model) = try await withRequest()
        model.toggle("c1")
        daemon.waiting = daemon.offer(nonce: "n-2", world: "welt-b")
        await s.step()
        guard case .request(let again) = s.phase else { return #expect(Bool(false)) }
        #expect(again !== model)
        #expect(again.selected.isEmpty)
        #expect(again.facts.world == "welt-b")
        #expect(again.message == UIText.changed)
    }

    /// The request still waits: the human sees it again with the reason.
    @Test func anotherRefusalBringsTheRequestAgain() async throws {
        let (s, model) = try await withRequest()
        daemon.answer = { path in
            path.hasSuffix("/decision") ? FakeDaemon.refusal("rejected") : nil
        }
        await model.deny()
        await s.step()
        guard case .request(let again) = s.phase else { return #expect(Bool(false)) }
        #expect(again !== model)
        #expect(again.message == UIText.refused)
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
