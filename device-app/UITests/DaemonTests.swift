// The app over its own node against a real a38 daemon with the fake backend.
// device-app/scripts/daemon-test.sh starts both in a test tailnet on
// 127.0.0.1. The program device-app/teststub/realdaemon stands for the human
// at the Mac and for the agent.
import XCTest

@MainActor
final class DaemonTests: AppTestCase {
    private var base = ""

    override func setUp() async throws {
        try await super.setUp()
        guard let text = ProcessInfo.processInfo.environment["A38_REAL"] else {
            throw XCTSkip("only mise run device-app:test:daemon starts a real daemon")
        }
        base = text
    }

    // T75, steps 4 and 7 (part of the app), UC21: both screens show the same
    // fingerprint, and before the confirmation the device waits. A used code
    // is refused.
    func testEnrolment() throws {
        let line = try openEnrolment()
        let app = enrol(line: line)
        wait(app, "compare", 60)
        let shown = element(app, "fingerprint").label.replacingOccurrences(of: "Fingerprint: ", with: "").replacingOccurrences(of: " ", with: "")
        XCTAssertEqual(shown.count, 32)
        XCTAssertEqual(try macFingerprint(), shown)
        Thread.sleep(forTimeInterval: 5)
        XCTAssertTrue(element(app, "compare").exists, "the device did not wait for the Mac")
        try call("confirm")
        wait(app, "idle", 30)
        app.terminate()

        let again = enrol(line: line)
        let error = wait(again, "enrol-error", 60)
        XCTAssertTrue(error.label.hasPrefix("The daemon refused the enrolment."), error.label)
    }

    // T83, step 6, T76, step 1, and T80, step 3, UC22 and UC24: the daemon
    // accepts the signature of the app. The removal ends the grant.
    func testApproveCredentialsThenRemoveTheDevice() throws {
        let app = try enrolled()
        let question = try ask("both")
        wait(app, "hold", 30)
        XCTAssertEqual(element(app, "fact-Project").label, "Project: beispielprojekt")
        XCTAssertEqual(element(app, "fact-Task").label, "Not verified. Task: Run the migration tests")
        XCTAssertTrue(element(app, "fact-Process").label.hasSuffix("/a38-test"), element(app, "fact-Process").label)
        show(app, "credential-c1").tap()
        show(app, "credential-c2").tap()
        try approve(app)
        XCTAssertEqual(element(app, "state-text").label, "The daemon accepted 2 credentials, for 4 h.")
        XCTAssertEqual(try answer(question), "2 values")
        let decision = try lastDecision()
        XCTAssertEqual(decision["decided_via"] as? String, "device")
        XCTAssertEqual(decision["device"] as? String, "geraet-beispiel")

        element(app, "done").tap()
        wait(app, "idle")
        let removed = try call("remove")["output"] as? String ?? ""
        XCTAssertTrue(removed.contains("Ended grants: 1."), removed)
        wait(app, "removed", 30)
    }

    // T79, step 1, UC23: the rejection goes at once.
    func testDeny() throws {
        let app = try enrolled()
        let question = try ask("both")
        wait(app, "deny", 30).tap()
        wait(app, "denied")
        XCTAssertEqual(try answer(question), "denied")
        XCTAssertEqual(try lastDecision()["decided_via"] as? String, "device")
    }

    // T76, steps 2, 3 and 6 (D136): test has a lifetime, prod has none, and a
    // bundle of dev and prod has the rules of prod.
    func testCommandsOfEachEnvironment() throws {
        let app = try enrolled()
        for (what, banner, credentials) in [("test", "Environment TEST", 1), ("prod", "Environment PROD", 1), ("mixed", "Environment PROD, dev", 2)] {
            let question = try ask(what)
            wait(app, "hold", 30)
            XCTAssertTrue(element(app, "banner").label.contains(banner), element(app, "banner").label)
            XCTAssertEqual(element(app, "command-Program").label, "Program: /usr/bin/true")
            XCTAssertEqual(element(app, "argument-2").label, "Argument 2: $'eins\\nzwei'")
            XCTAssertEqual(element(app, "lifetime").exists, what == "test")
            for number in 1...credentials { show(app, "credential-c\(number)").tap() }
            try approve(app)
            XCTAssertEqual(try answer(question), "exit code 0")
            element(app, "done").tap()
            wait(app, "idle")
        }
    }

    // UC22: the second request of a session goes beyond its grant.
    func testDeviation() throws {
        let app = try enrolled()
        let first = try ask("username")
        show(app, "credential-c1").tap()
        try approve(app)
        XCTAssertEqual(try answer(first), "1 values")
        element(app, "done").tap()
        let second = try ask("both")
        wait(app, "hold", 30)
        XCTAssertTrue(element(app, "banner").label.contains("Deviation from active grant"), element(app, "banner").label)
        XCTAssertTrue(element(app, "fact-Active grant").label.hasPrefix("Active grant: 1 credential in beispiel.app.k8s-dev"))
        element(app, "deny").tap()
        wait(app, "denied")
        XCTAssertEqual(try answer(second), "denied")
    }

    // T78, step 2 (D114): the Mac decides first. Then the daemon restarts, and the
    // device stays enrolled.
    func testTheMacDecidesAndRestarts() throws {
        let app = try enrolled()
        let question = try ask("both")
        wait(app, "hold", 30)
        try call("deny")
        wait(app, "gone")
        XCTAssertEqual(try answer(question), "denied")
        element(app, "done").tap()
        wait(app, "idle")
        try call("restart")
        let seen = pages(app, until: ["unreachable"], 5)
        print("MEASURE pages during the restart: \(seen)")
        _ = try ask("both", agent: "second")
        wait(app, "hold", 60)
        element(app, "deny").tap()
        wait(app, "denied")
    }

    // T88, step 1, and T72: the background, an approval after so many fetches
    // that the first of the 16 nonces is gone, and the deadline of the daemon.
    func testTheBackgroundTheLongLookAndTheDeadline() throws {
        let app = try enrolled()
        let first = try ask("both")
        show(app, "credential-c1").tap()
        XCUIDevice.shared.press(.home)
        XCTAssertTrue(app.wait(for: .runningBackground, timeout: 10))
        app.activate()
        wait(app, "hold", 40)
        XCTAssertEqual(element(app, "count").label, "0 of 2 selected")
        show(app, "credential-c1").tap()
        Thread.sleep(forTimeInterval: 36)
        try approve(app)
        // The agent gets only what the human selected.
        XCTAssertEqual(try answer(first), "1 values, denied")
        element(app, "done").tap()

        let second = try ask("both", agent: "second")
        wait(app, "hold", 30)
        let seen = pages(app, until: ["expired", "gone"], 130)
        XCTAssertTrue(["expired", "gone"].contains(seen.last), "the app showed \(seen)")
        XCTAssertEqual(try answer(second), "timeout")
    }

    // MARK: Parts

    private func openEnrolment() throws -> String { try XCTUnwrap(try call("enrol")["line"] as? String) }

    /// A device that the Mac confirmed.
    private func enrolled() throws -> XCUIApplication {
        let app = enrol(line: try openEnrolment())
        wait(app, "compare", 60)
        XCTAssertFalse(try macFingerprint().isEmpty)
        try call("confirm")
        wait(app, "idle", 30)
        return app
    }

    private func approve(_ app: XCUIApplication) throws {
        Thread.sleep(forTimeInterval: 2)
        element(app, "hold").press(forDuration: 1.5)
        wait(app, "approved")
    }

    private func macFingerprint() throws -> String {
        for _ in 0..<20 {
            if let found = try? get("mac") as? [String: Any], let text = found["fingerprint"] as? String { return text }
            Thread.sleep(forTimeInterval: 0.5)
        }
        XCTFail("the Mac shows no fingerprint")
        return ""
    }

    private func ask(_ what: String, agent: String = "first") throws -> String {
        try XCTUnwrap(try call("ask/\(agent)/\(what)")["id"] as? String)
    }

    private func answer(_ id: String) throws -> String {
        for _ in 0..<20 {
            if let found = try? get("answer/\(id)") as? [String: Any], let text = found["answer"] as? String { return text }
            Thread.sleep(forTimeInterval: 0.5)
        }
        return "(none)"
    }

    /// The device in the last event of a decision in the audit log.
    private func lastDecision() throws -> [String: Any] {
        let events = try XCTUnwrap(try get("audit") as? [[String: Any]])
        let event = events.last { ["decision", "denial"].contains($0["type"] as? String) }
        return try XCTUnwrap(event?["device"] as? [String: Any], "no device in \(String(describing: event))")
    }

    private func get(_ path: String) throws -> Any {
        try JSONSerialization.jsonObject(with: Stub.call(XCTUnwrap(URL(string: "\(base)/\(path)")), "GET"))
    }

    @discardableResult
    private func call(_ path: String) throws -> [String: Any] {
        let data = try Stub.call(XCTUnwrap(URL(string: "\(base)/\(path)")), "POST", timeout: 60)
        return try XCTUnwrap(JSONSerialization.jsonObject(with: data) as? [String: Any])
    }
}
