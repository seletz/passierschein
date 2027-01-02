// Runs the app against the daemon stub (scripts/roundtrip.sh): enrolment
// and decisions with each template. Each gesture first gets a touch
// that must NOT approve.
import XCTest

@MainActor
final class RoundTripTests: XCTestCase {
    /// Each test has its own stub (A38_ENROL_A, _AH, _B, _C) and enrols itself.
    private func launchAndEnrol(_ template: String, stub: String? = nil, gesture: String = "button") -> XCUIApplication {
        continueAfterFailure = false
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments = ["-template", template, "-gesture", gesture]
        app.launchEnvironment["A38_RESET"] = "1"
        app.launchEnvironment["A38_ENROL"] = env["A38_ENROL_\(stub ?? template)"] ?? ""
        if let control = env["A38_NODE_CONTROL"] { app.launchEnvironment["A38_NODE_CONTROL"] = control }
        app.launch()
        XCTAssertTrue(any(app, "enrol").waitForExistence(timeout: 20))
        any(app, "enrol").tap()
        return app
    }

    private func any(_ app: XCUIApplication, _ id: String) -> XCUIElement {
        app.descendants(matching: .any).matching(identifier: id).firstMatch
    }

    /// Scrolls until the element is above the footer. `isHittable` is true
    /// also for an element behind the footer.
    private func scrollTo(_ app: XCUIApplication, _ e: XCUIElement) {
        let footer = any(app, "reject")
        for _ in 0..<6 where e.frame.maxY > footer.frame.minY { app.swipeUp(velocity: .slow) }
        XCTAssertLessThan(e.frame.maxY, footer.frame.minY, "\(e) is behind the footer")
    }

    private func result(_ app: XCUIApplication) -> String {
        let text = any(app, "result")
        XCTAssertTrue(text.waitForExistence(timeout: 10), "no answer of the daemon")
        return text.label
    }

    /// The decision must not exist after a touch that is not the gesture.
    private func assertNoDecision(_ app: XCUIApplication, _ text: String) {
        XCTAssertFalse(any(app, "result").waitForExistence(timeout: 1), text)
    }

    func testTemplateAButton() {
        let app = launchAndEnrol("A")
        let approve = any(app, "approve")
        XCTAssertTrue(approve.waitForExistence(timeout: 20), "no request after the enrolment")
        Thread.sleep(forTimeInterval: 1.6)
        XCTAssertFalse(approve.isEnabled, "the approval is open without a selection")
        let first = any(app, "credential-c1")
        scrollTo(app, first)
        first.tap()
        XCTAssertTrue(approve.isEnabled)
        approve.tap()
        XCTAssertEqual(result(app), "The daemon recorded: approved, 1 credential, 4 h.")
    }

    /// The combination that the report recommends.
    func testTemplateAHold() {
        let app = launchAndEnrol("A", stub: "AH", gesture: "hold")
        let hold = any(app, "hold")
        XCTAssertTrue(hold.waitForExistence(timeout: 20), "no request after the enrolment")
        Thread.sleep(forTimeInterval: 1.6)
        hold.press(forDuration: 1.6)
        assertNoDecision(app, "the approval is open without a selection")
        let first = any(app, "credential-c1")
        scrollTo(app, first)
        first.tap()
        XCTAssertTrue(hold.label.hasPrefix("Hold"), "the tap did not select: \(hold.label)")
        hold.tap()
        assertNoDecision(app, "a tap approved")
        hold.press(forDuration: 1.6)
        XCTAssertEqual(result(app), "The daemon recorded: approved, 1 credential, 30 min.")
    }

    func testTemplateBSlide() {
        let app = launchAndEnrol("B")
        let slide = any(app, "slide")
        XCTAssertTrue(slide.waitForExistence(timeout: 20), "no request after the enrolment")
        any(app, "credential-c1").tap()
        Thread.sleep(forTimeInterval: 1.6)
        if any(app, "details").exists {  // iPhone: locked before the details
            drag(slide, to: 0.97)
            assertNoDecision(app, "the locked slider approved")
            any(app, "details").tap()
            app.buttons["Done"].tap()
        }
        slide.tap()
        drag(slide, to: 0.6)
        assertNoDecision(app, "a tap or a short drag approved")
        drag(slide, to: 0.99)
        XCTAssertEqual(result(app), "The daemon recorded: approved, 1 credential, 30 min.")
    }

    func testTemplateCHoldAndReject() {
        let app = launchAndEnrol("C")
        let next = any(app, "next")
        XCTAssertTrue(next.waitForExistence(timeout: 20), "no request after the enrolment")
        XCTAssertFalse(any(app, "hold").exists, "the approval exists on step 1")
        next.tap()
        XCTAssertFalse(next.isEnabled, "step 2 ends without a selection")
        any(app, "credential-c2").tap()
        next.tap()
        any(app, "hold").tap()
        assertNoDecision(app, "a tap approved")
        any(app, "reject").tap()
        XCTAssertEqual(result(app), "The daemon recorded: rejected.")
        any(app, "done").tap()

        XCTAssertTrue(next.waitForExistence(timeout: 20))
        next.tap()
        any(app, "credential-c1").tap()
        next.tap()
        any(app, "hold").press(forDuration: 1.6)
        XCTAssertEqual(result(app), "The daemon recorded: approved, 1 credential, 30 min.")
    }

    private func drag(_ slide: XCUIElement, to x: CGFloat) {
        let y = 0.5
        slide.coordinate(withNormalizedOffset: CGVector(dx: 0.06, dy: y))
            .press(forDuration: 0.1, thenDragTo: slide.coordinate(withNormalizedOffset: CGVector(dx: x, dy: y)))
    }
}
