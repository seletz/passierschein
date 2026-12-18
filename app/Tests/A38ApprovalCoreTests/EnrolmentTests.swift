// T75 (part): the enrolment window of the app (UC21, D108, D121). Each test uses
// the fake authenticator: no Touch ID, no window.
import Foundation
import Testing
@testable import A38ApprovalCore

private let fingerprint = "3f7a91c25d0e48b6a1f4c7029be8d513"
private let secretKey = "beispiel-auth-key-marker"

@MainActor
@Suite("Enrolment of a device (T75, part)")
struct EnrolmentTests {
    private let clock = TestClock()

    private func request(_ step: EnrolmentStep) -> EnrolmentRequest {
        EnrolmentRequest(enrolmentID: "enrol-1", step: step, timeoutSeconds: 60, qr: step == .show ? "{}" : nil,
                         fingerprint: step == .confirm ? fingerprint : nil,
                         claimedName: step == .confirm ? "a\u{202E}b" : nil, takenNames: ["tablet-beispiel"])
    }

    private func model(_ step: EnrolmentStep, _ outcome: AuthOutcome = .success) -> EnrolmentViewModel {
        let clock = clock
        return EnrolmentViewModel(request: request(step), authenticator: FakeAuthenticator(outcome: outcome),
                                  startedAt: clock.now, clock: { clock.now })
    }

    @Test("Open needs an auth key, the delay and Touch ID")
    func open() async {
        let m = model(.open)
        await m.confirm()
        #expect(m.answer == nil)
        clock.advance(2)
        await m.confirm()
        #expect(m.answer == nil, "no auth key")
        m.authKey = "two words"
        await m.confirm()
        #expect(m.answer == nil)
        m.authKey = secretKey + "\n"
        await m.confirm()
        #expect(m.answer?.outcome == .approved)
        #expect(m.answer?.authKey == secretKey)
        #expect(m.authKey.isEmpty, "the window forgets the key")
    }

    @Test("Confirm needs the comparison and a free name")
    func confirm() async {
        let m = model(.confirm)
        clock.advance(2)
        #expect(m.fingerprintText == "3f7a 91c2 5d0e 48b6 a1f4 c702 9be8 d513")
        #expect(m.claimedNameText == "a\u{FFFD}b")
        #expect(m.name.isEmpty, "the claimed name is no proposal")
        m.name = "geraet-beispiel"
        await m.confirm()
        #expect(m.answer == nil, "not compared")
        m.compared = true
        for bad in ["", "a/b", " a", "a\u{7}", "tablet-beispiel", String(repeating: "a", count: 65)] {
            m.name = bad
            await m.confirm()
            #expect(m.answer == nil, "\(bad)")
        }
        m.name = "geraet-beispiel"
        await m.confirm()
        #expect(m.answer?.name == "geraet-beispiel")
        #expect(m.answer?.auth?.ok == true)
    }

    @Test("Without a passed Touch ID nothing is confirmed",
          arguments: [(AuthOutcome.cancelled, nil), (.unavailable("x"), ErrorCode.authUnavailable), (.failed("x"), .authFailed)])
    func noAuth(outcome: AuthOutcome, code: ErrorCode?) async {
        let m = model(.confirm, outcome)
        clock.advance(2)
        m.compared = true
        m.name = "geraet-beispiel"
        await m.confirm()
        #expect(m.answer?.error?.code == code)
        #expect(m.answer?.outcome != .approved)
        #expect(m.canConfirm == (code == nil))
    }

    @Test("The window ends with the time or with Cancel", arguments: [EnrolmentStep.open, .show, .confirm])
    func ends(step: EnrolmentStep) {
        let late = model(step)
        clock.advance(60)
        late.tick()
        #expect(late.answer?.outcome == .timeout)
        let stopped = model(step)
        stopped.cancel()
        #expect(stopped.answer?.outcome == .denied)
    }

    @Test("The last barrier blocks a wrong confirmation")
    func barrier() {
        let ok = AuthResult(policy: biometricsPolicy, ok: true)
        func outcome(_ a: EnrolmentAnswer, _ step: EnrolmentStep) -> Outcome {
            guardEnrolment(a, request: request(step), testSwitches: false).outcome
        }
        func approved(_ id: String = "enrol-1", key: String? = nil, name: String? = nil, by auth: AuthResult?) -> EnrolmentAnswer {
            EnrolmentAnswer(enrolmentID: id, outcome: .approved, authKey: key, name: name, auth: auth)
        }
        #expect(outcome(approved(key: secretKey, by: ok), .open) == .approved)
        #expect(outcome(approved(name: "geraet-beispiel", by: ok), .confirm) == .approved)
        #expect(outcome(approved("enrol-2", key: secretKey, by: ok), .open) == .error)
        #expect(outcome(approved(key: secretKey, by: nil), .open) == .error)
        #expect(outcome(approved(key: secretKey, by: AuthResult(policy: biometricsPolicy, ok: false)), .open) == .error)
        #expect(outcome(approved(key: secretKey, by: AuthResult(policy: "skipped", ok: true)), .open) == .error)
        #expect(outcome(approved(by: ok), .open) == .error)
        #expect(outcome(approved(name: "tablet-beispiel", by: ok), .confirm) == .error)
        #expect(outcome(approved(by: ok), .show) == .error)
    }

    private func tree(_ step: String, _ extra: [String: Any] = [:]) -> Data {
        var tree: [String: Any] = ["version": 1, "type": "device_enrolment", "enrolment_id": "enrol-1",
                                   "step": step, "timeout_seconds": 60]
        tree.merge(extra) { $1 }
        return Fixtures.json(tree)
    }

    @Test("The decoder is strict: each step has its own fields, no error names a value")
    func decoding() throws {
        let bad: [Data] = [
            tree("other"), tree("open", ["timeout_seconds": 0]), tree("open", ["qr": secretKey]), tree("show"),
            tree("show", ["qr": String(repeating: secretKey, count: 100)]), tree("confirm"),
            tree("confirm", ["fingerprint": secretKey]), tree("confirm", ["fingerprint": fingerprint.uppercased()]), tree("confirm", ["fingerprint": "3f7a"]),
            tree("confirm", ["fingerprint": fingerprint, "qr": secretKey]),
            tree("confirm", ["fingerprint": fingerprint, "taken_names": [1]]),
        ]
        for data in bad {
            do {
                _ = try decodeMessage(data)
                Issue.record("accepted: \(String(decoding: data, as: UTF8.self))")
            } catch {
                #expect(!error.message.contains(secretKey))
            }
        }
        guard case .enrolment(let r) = try decodeMessage(tree("confirm", ["fingerprint": fingerprint])) else {
            Issue.record("no enrolment"); return
        }
        #expect(r.fingerprint == fingerprint && r.takenNames.isEmpty)
    }
}

extension ProcessTests {
    private func enrol(_ sample: String, _ args: [String]) throws -> RunResult {
        try AppProcess.run(["--no-window", "--demo-arm-delay", "0"] + args, input: try Fixtures.sampleData(sample))
    }

    @Test("T75 (part): the fake gives the policy skipped, and no secret reaches the standard error")
    func enrolmentProcess() throws {
        let open = try enrol("enrolment-open", ["--skip-auth", "--demo-text", secretKey, "--demo-confirm"])
        #expect(open.code == 0, "\(open.stderr)")
        let d = try open.decision()
        #expect(d["type"] as? String == "device_enrolment_answer")
        #expect(d["auth_key"] as? String == secretKey)
        #expect(d["auth"] as? [String: AnyHashable] == ["policy": "skipped", "ok": true])
        #expect(!open.stderr.contains(secretKey))

        let show = try enrol("enrolment-show", ["--auto-close", "0.2"])
        #expect(show.code == 11)
        #expect(!(show.stderr + show.stdout).contains("beispiel-auth-key"))

        let confirm = try enrol("enrolment-confirm", ["--skip-auth", "--demo-text", "geraet-beispiel", "--demo-confirm"])
        #expect(confirm.code == 0)
        #expect(try confirm.decision()["name"] as? String == "geraet-beispiel")

        let failed = try enrol("enrolment-open", ["--fake-auth", "fail", "--demo-text", secretKey, "--demo-confirm"])
        #expect(failed.code == 12)
        #expect(!(failed.stderr + failed.stdout).contains(secretKey))
    }
}
