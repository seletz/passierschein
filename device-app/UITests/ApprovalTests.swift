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

    func enrol(_ stub: Stub, _ arguments: [String] = []) -> XCUIApplication { enrol(line: stub.line, arguments) }

    func enrol(line text: String, _ arguments: [String] = []) -> XCUIApplication {
        let app = launch(["-reset", "YES"] + arguments)
        let line = wait(app, "line")
        // On a slow Mac the first tap can come before the page is ready.
        let focused = NSPredicate(format: "hasKeyboardFocus == true")
        for _ in 0..<3 {
            line.tap()
            if XCTWaiter().wait(for: [XCTNSPredicateExpectation(predicate: focused, object: line)], timeout: 5) == .completed { break }
        }
        line.typeText(text)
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
        for _ in 0..<40 where target.frame.maxY > footer.frame.minY - 12 { app.swipeUp(velocity: .slow) }
        XCTAssertLessThan(target.frame.maxY, footer.frame.minY, "\(id) is behind the footer")
        return target
    }

    /// Waits for one of the pages. Returns each page on the way, so that a
    /// failure on a slow runner tells what the app did.
    func pages(_ app: XCUIApplication, until ends: [String], _ seconds: TimeInterval) -> [String] {
        let known = ends + ["hold", "connecting", "idle", "unreachable", "no-connection", "removed", "not-accepted", "unavailable", "incompatible",
                            "bad-offer", "compare", "enrol-page", "decided", "unknown"]
        let page = app.descendants(matching: .any).matching(NSPredicate(format: "identifier IN %@", known))
        let limit = Date(timeIntervalSinceNow: seconds)
        var seen: [String] = []
        while Date() < limit {
            // One snapshot: the page can change between two queries.
            let found = (try? page.firstMatch.snapshot().identifier) ?? "(none)"
            if seen.last != found { seen.append(found) }
            if ends.contains(found) { break }
            Thread.sleep(forTimeInterval: 0.2)
        }
        return seen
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

    // T90, steps 2 to 4, for test and prod, at the default and at the largest
    // text size.
    func testTheCardShowsTheWholeCommandForTest() throws { try wholeCommand("test") }
    func testTheCardShowsTheWholeCommandForProd() throws { try wholeCommand("prod") }
    func testTheLargestTextShowsTheWholeCommandForTest() throws { try wholeCommand("test", Self.largestText) }
    func testTheLargestTextShowsTheWholeCommandForProd() throws { try wholeCommand("prod", Self.largestText) }

    private static let largestText = ["-UIPreferredContentSizeCategoryName", "UICTContentSizeCategoryAccessibilityXXXL"]

    private func wholeCommand(_ environment: String, _ arguments: [String] = []) throws {
        let prod = environment == "prod"
        let stub = try Stub(prod ? "prod" : "command")
        let app = enrol(stub, arguments)
        wait(app, "verified")
        XCTAssertTrue(element(app, "banner").label.contains("Environment \(environment.uppercased())"))
        XCTAssertEqual(element(app, "banner").label.contains("You approve only this one command."), prod)
        XCTAssertEqual(element(app, "verified").label, "Verified by the daemon")
        XCTAssertEqual(element(app, "fact-World").label, "World: welt-a")
        XCTAssertEqual(element(app, "fact-VM").label, "VM: vm-beispiel-1")
        XCTAssertEqual(element(app, "fact-Node ID").label, "Node ID: nBEISPIEL1")
        XCTAssertEqual(element(app, "fact-Project").label, "Project: beispielprojekt")
        XCTAssertEqual(element(app, "command-Program").label, "Program: /usr/bin/psql")
        XCTAssertEqual(element(app, "argument-2").label, "Argument 2: datenbank-\(environment).beispiel.internal")
        XCTAssertEqual(element(app, "argument-5").label, "Argument 5: $'select a.nummer, a.status, k.bezeichnung from "
            + "auftrag a join kategorie k on k.id = a.kategorie_id\\nwhere a.status = \\'offen\\' and a.angelegt > now() - "
            + "interval \\'30 days\\' order by a.angelegt desc limit 100'")
        XCTAssertFalse(element(app, "argument-6").exists)
        XCTAssertEqual(element(app, "command-Directory").label, "Directory: /home/beispiel/develop/beispielprojekt")
        XCTAssertEqual(element(app, "fact-Task").label, "Not verified. Task: Count the open orders in \(environment)")
        // Verified facts are above the claims, and both are on the same page.
        XCTAssertLessThan(element(app, "fact-Session ID").frame.maxY, element(app, "command-Program").frame.minY)
        XCTAssertLessThan(element(app, "command-Directory").frame.maxY, element(app, "claims").frame.minY)
        XCTAssertLessThan(element(app, "claims").frame.maxY, element(app, "credential-c1").frame.minY)
        XCTAssertEqual(element(app, "lifetime").exists, !prod, "prod has no lifetime to select")
        XCTAssertEqual(element(app, "once").exists, prod)
        if prod { XCTAssertEqual(element(app, "once").label, "Only this command, one time") }
        // For the open question of the small screen (gap G79).
        let top = element(app, "banner").frame.minY
        let room = element(app, "footer-environment").frame.minY - top
        let length = element(app, "credential-c2").frame.maxY - top
        print(String(format: "MEASURE %@%@: card %.0f pt, room %.0f pt, %.1f screens", environment,
                     arguments.isEmpty ? "" : " largest text", length, room, length / room))

        XCTAssertEqual(element(app, "count").label, "0 of 2 selected")
        show(app, "credential-c1").tap()
        XCTAssertEqual(element(app, "count").label, "1 of 2 selected")
        // The banner can be out of view; the environment is next to the button.
        let strip = element(app, "footer-environment")
        XCTAssertEqual(strip.label, "Environment \(environment.uppercased())")
        XCTAssertTrue(strip.isHittable)
        XCTAssertLessThanOrEqual(strip.frame.maxY, element(app, "hold").frame.minY)
        Thread.sleep(forTimeInterval: 2)
        element(app, "hold").press(forDuration: 1.5)
        try assertNothingSent(stub, "a command without each variable was approved")
        show(app, "credential-c2").tap()
        element(app, "hold").press(forDuration: 1.5)
        wait(app, "approved")
        let sent = try XCTUnwrap(try stub.decisions.first)
        XCTAssertEqual(sent.scope, ["c1", "c2"])
        XCTAssertEqual(sent.lifetime_seconds ?? 0, prod ? 0 : 1800)
    }

    /// The human looks longer than 16 nonces live (32 s), so the app must sign
    /// a newer answer.
    func testALongLookIsNoProblem() throws {
        let stub = try Stub("credentials")
        let app = enrol(stub)
        show(app, "credential-c1").tap()
        Thread.sleep(forTimeInterval: 36)
        element(app, "hold").press(forDuration: 1.5)
        wait(app, "approved")
        XCTAssertEqual(try stub.decisions.map(\.decision), ["approve"])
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
        let first = pages(app, until: ["hold", "expired", "gone"], 15)
        XCTAssertEqual(first.last, "hold", "the app showed \(first)")
        // The daemon can answer "no request" before the clock of the app ends.
        // It does not tell the reason, so the app has another page for that.
        let seen = pages(app, until: ["expired", "gone"], 45)
        XCTAssertTrue(["expired", "gone"].contains(seen.last), "the app showed \(seen)")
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
        let diagnosis = element(again, "diagnosis").label
        XCTAssertTrue(diagnosis.contains("Last answer: ") && diagnosis.contains("Last error: "), diagnosis)
        XCTAssertFalse(diagnosis.contains("127.0.0.1"), "the diagnosis shows the address")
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
