// The app in the simulator against the test stub: enrolment, card, gesture,
// decision and states. The keys are software keys; no dialog of Face ID or
// Touch ID appears.
import XCTest

@MainActor
class AppTestCase: XCTestCase {
    override func setUp() async throws { continueAfterFailure = false }

    func launch(_ arguments: [String] = []) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments = arguments
        app.launch()
        return app
    }

    func element(_ app: XCUIApplication, _ id: String) -> XCUIElement {
        app.descendants(matching: .any).matching(identifier: id).firstMatch
    }

    @discardableResult
    func wait(_ app: XCUIApplication, _ id: String, _ seconds: TimeInterval = 15) -> XCUIElement {
        let found = element(app, id)
        XCTAssertTrue(found.waitForExistence(timeout: seconds), "no element \(id)")
        return found
    }

    func enrol(_ stub: Stub) -> XCUIApplication {
        let app = launch(["-reset", "YES"])
        let line = wait(app, "line")
        line.tap()
        line.typeText(stub.line)
        // The keyboard can hide the button.
        line.typeText("\n")
        let button = wait(app, "enrol")
        if button.isHittable { button.tap() }
        return app
    }

    /// Scrolls until the element is above the footer.
    func show(_ app: XCUIApplication, _ id: String) -> XCUIElement {
        let target = wait(app, id)
        // The environment is the top of the footer, except for dev.
        let strip = element(app, "footer-environment")
        let footer = strip.exists ? strip : element(app, "deny")
        for _ in 0..<8 where target.frame.maxY > footer.frame.minY - 12 { app.swipeUp(velocity: .slow) }
        XCTAssertLessThan(target.frame.maxY, footer.frame.minY, "\(id) is behind the footer")
        return target
    }

    func assertNothingSent(_ stub: Stub, _ text: String) throws {
        Thread.sleep(forTimeInterval: 1)
        XCTAssertEqual(try stub.decisions, [], text)
    }
}

@MainActor
final class ApprovalTests: AppTestCase {
    // T89, steps 1, 2, 4 and 5. UC21 and UC22 from the line to the result.
    // T83, step 6: the stub in Go checks the signature of the app.
    func testOnlyAFullHoldApproves() throws {
        let stub = try Stub("credentials")
        let app = enrol(stub)
        let hold = wait(app, "hold")
        Thread.sleep(forTimeInterval: 2)
        hold.press(forDuration: 1.5)
        try assertNothingSent(stub, "a hold without a selection sent something")

        show(app, "credential-c2").tap()
        XCTAssertEqual(element(app, "count").label, "1 of 2 selected")
        XCTAssertEqual(hold.label, "Hold to approve 1")
        hold.tap()
        try assertNothingSent(stub, "a tap sent something")
        hold.press(forDuration: 0.5)
        try assertNothingSent(stub, "a short hold sent something")

        hold.press(forDuration: 1.5)
        wait(app, "approved")
        XCTAssertEqual(element(app, "state-text").label, "The daemon accepted 1 credential, for 4 h.")
        let first = try XCTUnwrap(stub.decisions.first)
        XCTAssertEqual(try stub.decisions.count, 1)
        XCTAssertEqual(first.decision, "approve")
        XCTAssertEqual(first.scope, ["c2"])
        XCTAssertEqual(first.lifetime_seconds, 14400)
    }

    // T89, step 6; UC23.
    func testDenyGoesAtOnce() throws {
        let stub = try Stub("credentials")
        let app = enrol(stub)
        wait(app, "deny").tap()
        wait(app, "denied")
        XCTAssertEqual(try stub.decisions.map(\.decision), ["deny"])
        element(app, "done").tap()
        wait(app, "idle")
    }

    /// The next request starts with an empty selection.
    func testTheNextRequestStartsNew() throws {
        let stub = try Stub("two")
        let app = enrol(stub)
        show(app, "credential-c1").tap()
        Thread.sleep(forTimeInterval: 2)
        element(app, "hold").press(forDuration: 1.5)
        wait(app, "approved")
        element(app, "done").tap()
        wait(app, "hold")
        XCTAssertEqual(element(app, "count").label, "0 of 2 selected")
        XCTAssertEqual(try stub.decisions.count, 1)
    }

    // T90.
    func testTheCardShowsTheWholeCommand() throws {
        let stub = try Stub("command")
        let app = enrol(stub)
        wait(app, "verified")
        XCTAssertEqual(element(app, "fact-World").label, "World: welt-a")
        XCTAssertEqual(element(app, "fact-VM").label, "VM: vm-beispiel-1")
        XCTAssertEqual(element(app, "fact-Project").label, "Project: beispielprojekt")
        XCTAssertEqual(element(app, "fact-Node ID").label, "Node ID: nBEISPIEL1")
        XCTAssertEqual(element(app, "footer-environment").label, "Environment TEST")
        XCTAssertEqual(element(app, "command-Program").label, "Program: /usr/bin/psql")
        XCTAssertEqual(element(app, "argument-2").label, "Argument 2: datenbank-test.beispiel.internal")
        XCTAssertEqual(element(app, "argument-5").label, "Argument 5: $'select a.nummer, a.status, k.bezeichnung from "
            + "auftrag a join kategorie k on k.id = a.kategorie_id\\nwhere a.status = \\'offen\\' and a.angelegt > now() - "
            + "interval \\'30 days\\' order by a.angelegt desc limit 100'")
        XCTAssertFalse(element(app, "argument-6").exists)
        XCTAssertEqual(element(app, "command-Directory").label, "Directory: /home/beispiel/develop/beispielprojekt")
        XCTAssertEqual(element(app, "fact-Task").label, "Not verified. Task: Count the open orders in test")
        // Verified facts are above the claims, and both are on the same page.
        XCTAssertLessThan(element(app, "fact-Session ID").frame.maxY, element(app, "command-Program").frame.minY)
        XCTAssertLessThan(element(app, "command-Directory").frame.maxY, element(app, "claims").frame.minY)
        XCTAssertLessThan(element(app, "claims").frame.maxY, element(app, "credential-c1").frame.minY)

        XCTAssertEqual(element(app, "count").label, "0 of 2 selected")
        show(app, "credential-c1").tap()
        XCTAssertEqual(element(app, "count").label, "1 of 2 selected")
        Thread.sleep(forTimeInterval: 2)
        element(app, "hold").press(forDuration: 1.5)
        try assertNothingSent(stub, "a command without each variable was approved")
        show(app, "credential-c2").tap()
        element(app, "hold").press(forDuration: 1.5)
        wait(app, "approved")
        XCTAssertEqual(try stub.decisions.first?.scope, ["c1", "c2"])
    }

    /// A device approves each environment. The environment stays visible next to
    /// the button when the banner is out of view. The hold waits longer than 16
    /// nonces live (32 s), so the app must sign a newer answer.
    func testProdStaysVisibleAndALongLookIsNoProblem() throws {
        let stub = try Stub("prod")
        let app = enrol(stub)
        show(app, "credential-c6").tap()
        let strip = wait(app, "footer-environment")
        XCTAssertEqual(strip.label, "Environment PROD")
        XCTAssertTrue(strip.isHittable)
        XCTAssertLessThanOrEqual(strip.frame.maxY, element(app, "hold").frame.minY)
        XCTAssertTrue(element(app, "credential-c6").label.contains("environment PROD"))
        Thread.sleep(forTimeInterval: 36)
        element(app, "hold").press(forDuration: 1.5)
        wait(app, "approved")
        XCTAssertEqual(try stub.decisions.map(\.decision), ["approve"])
        XCTAssertEqual(try stub.decisions.first?.scope, ["c6"])
    }

    func testADeviationShowsTheActiveGrant() throws {
        let app = enrol(try Stub("deviation"))
        wait(app, "banner")
        XCTAssertTrue(element(app, "banner").label.contains("Deviation from active grant"))
        XCTAssertEqual(element(app, "fact-Process").label, "Process: /usr/local/bin/coding-agent")
        XCTAssertTrue(element(app, "fact-Active grant").label.hasPrefix("Active grant: 1 credential in beispiel.app.k8s-dev, valid until"))
        XCTAssertTrue(element(app, "credential-c1").label.contains("NEW ITEM"))
        XCTAssertTrue(element(app, "credential-c2").label.contains("NEW VAULT"))
    }

    // T72 (part of the app): nothing is sent after the deadline.
    func testAnExpiredRequestLeavesTheScreen() throws {
        let stub = try Stub("short")
        let app = enrol(stub)
        wait(app, "hold")
        // The daemon can answer "no request" before the clock of the app ends.
        // It does not tell the reason, so the app has another page for that.
        let end = app.descendants(matching: .any).matching(NSPredicate(format: "identifier IN {'expired', 'gone'}")).firstMatch
        XCTAssertTrue(end.waitForExistence(timeout: 20))
        XCTAssertFalse(element(app, "hold").exists)
        XCTAssertEqual(try stub.decisions, [])
    }

    // UC25 and T83, step 5; UC24 (part of the app).
    func testTheMacIsGoneAndTheDeviceIsRemoved() throws {
        let stub = try Stub("credentials")
        let app = enrol(stub)
        wait(app, "hold")
        try stub.forgetDevice()
        wait(app, "removed")
        XCTAssertFalse(element(app, "hold").exists)
        try stub.stop()
        app.terminate()

        let second = try Stub("credentials")
        let again = enrol(second)
        wait(again, "hold")
        try second.stop()
        wait(again, "unreachable")
        XCTAssertFalse(element(again, "hold").exists, "an old request is visible")
    }

    /// The request does not survive the background (T88, step 1).
    func testTheBackgroundAndBack() throws {
        let stub = try Stub("credentials")
        let app = enrol(stub)
        show(app, "credential-c1").tap()
        XCUIDevice.shared.press(.home)
        XCTAssertTrue(app.wait(for: .runningBackground, timeout: 10))
        app.activate()
        wait(app, "hold")
        XCTAssertEqual(element(app, "count").label, "0 of 2 selected")
    }
}
