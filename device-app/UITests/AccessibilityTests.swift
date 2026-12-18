// The accessibility audit of Xcode on each state: contrast, size of the
// touch areas, labels, traits, cut text and dynamic type. The states are
// fixed (test switch -demo); the app connects to nothing.
import XCTest

@MainActor
final class AccessibilityTests: XCTestCase {
    private func audit(_ demo: String, _ arguments: [String] = []) throws {
        let app = XCUIApplication()
        app.launchArguments = ["-demo", demo] + arguments
        app.launch()
        _ = app.descendants(matching: .any)["hold"].waitForExistence(timeout: 2)
        try app.performAccessibilityAudit { issue in
            if Self.isIntended(issue, in: app) { return true }
            print("AUDIT \(demo): \(issue.compactDescription) | \(issue.element?.label ?? "-") | \(issue.element?.identifier ?? "-")")
            return false
        }
    }

    /// The findings that the design of the app causes. Each other one fails.
    private static func isIntended(_ issue: XCUIAccessibilityAuditIssue, in app: XCUIApplication) -> Bool {
        let id = issue.element?.identifier ?? ""
        switch issue.auditType {
        case .dynamicType:
            // The footer stops to grow, so that the facts keep their room. The
            // texts of the hold button have no own identifier.
            let label = issue.element?.label ?? ""
            return ["deny", "closes", "message", "footer-environment"].contains(id) || label.hasPrefix("Hold to") || label.hasPrefix("Select ")
                || label.hasPrefix("1 second, then")
        case .elementDetection:
            // The label of a fact is hidden: VoiceOver reads "World: welt-a"
            // as one element.
            return issue.element == nil
        case .contrast:
            guard let element = issue.element else { return false }
            return !element.isEnabled || isUnderFooter(element, in: app)
        case .textClipped: return id == "line"  // a field with one line
        default: return false
        }
    }

    /// The card scrolls under the footer. The audit measures the pixels of the
    /// footer for a text that it covers in part.
    private static func isUnderFooter(_ element: XCUIElement, in app: XCUIApplication) -> Bool {
        let deny = app.descendants(matching: .any).matching(identifier: "deny").firstMatch
        guard deny.exists else { return false }
        let parts = ["message", "footer-environment"]
        let tops = parts.map { app.descendants(matching: .any).matching(identifier: $0).firstMatch }
            .filter(\.exists).map(\.frame.minY)
        let top = (tops + [deny.frame.minY]).min()! - 12
        return !parts.contains(element.identifier) && element.frame.minY < deny.frame.minY && element.frame.maxY > top
    }

    func testCard() throws {
        continueAfterFailure = true
        try audit("credentials")
        try audit("credentials", ["-selected", "YES"])
        try audit("command", ["-selected", "YES", "-end", "YES"])
        try audit("refused")
        try audit("deviation")
        try audit("once", ["-selected", "YES", "-end", "YES"])
    }

    func testStates() throws {
        continueAfterFailure = true
        for state in ["enrol", "compare", "idle", "approved", "denied", "gone", "unreachable", "bad-offer", "unavailable",
                      "incompatible", "removed"] {
            try audit(state)
        }
    }
}
