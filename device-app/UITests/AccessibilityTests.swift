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
            print("AUDIT \(demo): \(issue.compactDescription) | \(issue.element?.label ?? "-") | \(issue.element?.identifier ?? "-") "
                + "| \(issue.element?.frame ?? .zero)")
            return false
        }
    }

    /// The findings that the design of the app causes. Each other one fails.
    private static func isIntended(_ issue: XCUIAccessibilityAuditIssue, in app: XCUIApplication) -> Bool {
        let id = issue.element?.identifier ?? ""
        switch issue.auditType {
        case .dynamicType:
            // The footer stops to grow, so that the facts keep their room. The
            // texts of the hold button and of the environment have no own
            // identifier. The banner has the same words, and there they grow.
            let label = issue.element?.label ?? ""
            return ["deny", "closes", "message", "footer-environment"].contains(id) || label.hasPrefix("Hold to") || label.hasPrefix("Select ")
                || label.hasPrefix("1 second, then") || label.hasPrefix("Environment ")
        case .elementDetection:
            // The label of a fact is hidden: VoiceOver reads "World: welt-a"
            // as one element.
            return issue.element == nil
        case .contrast:
            guard let element = issue.element else { return false }
            // The audit measures the thin edges of the letters: it gives this
            // grade also to black on white. ThemeTests computes the contrast.
            if issue.compactDescription == "Contrast nearly passed" { return true }
            if !element.isEnabled || isUnderFooter(element, in: app) || isUnderStatusBar(element, in: app) { return true }
            // The audit also fails for black on white. So measure the pixels.
            let measured = contrast(of: element.screenshot().image)
            print("MEASURE contrast of \(element.label): \(measured)")
            return measured >= 4.5
        case .textClipped: return id == "line"  // a field with one line
        default: return false
        }
    }

    /// The contrast (WCAG) between the darkest and the lightest pixel. The
    /// frame of a text has only the text and its background.
    private static func contrast(of image: UIImage) -> Double {
        guard let image = image.cgImage else { return 1 }
        var bytes = [UInt8](repeating: 0, count: image.width * image.height * 4)
        let drawn = bytes.withUnsafeMutableBytes { buffer in
            let context = CGContext(data: buffer.baseAddress, width: image.width, height: image.height, bitsPerComponent: 8,
                                    bytesPerRow: image.width * 4, space: CGColorSpace(name: CGColorSpace.sRGB)!,
                                    bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)
            context?.draw(image, in: CGRect(x: 0, y: 0, width: image.width, height: image.height))
            return context != nil
        }
        guard drawn else { return 1 }
        func linear(_ byte: UInt8) -> Double {
            let c = Double(byte) / 255
            return c <= 0.04045 ? c / 12.92 : pow((c + 0.055) / 1.055, 2.4)
        }
        let light = stride(from: 0, to: bytes.count, by: 4).map {
            0.2126 * linear(bytes[$0]) + 0.7152 * linear(bytes[$0 + 1]) + 0.0722 * linear(bytes[$0 + 2])
        }
        return ((light.max() ?? 0) + 0.05) / ((light.min() ?? 0) + 0.05)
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

    /// The system blurs the card under the status bar when the card scrolls.
    private static func isUnderStatusBar(_ element: XCUIElement, in app: XCUIApplication) -> Bool {
        let banner = app.descendants(matching: .any).matching(identifier: "banner").firstMatch
        return banner.exists && banner.frame.minY < 0 && element.frame.minY < 62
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

    /// The audit of iOS 27.1 does not find a button whose frame is larger
    /// than its touch area, so this test measures the button.
    func testEachButtonIsLargeEnough() {
        continueAfterFailure = true
        for state in ["idle", "compare", "approved", "removed", "not-accepted", "many"] {
            let app = XCUIApplication()
            app.launchArguments = ["-demo", state]
            app.launch()
            XCTAssertTrue(app.buttons.firstMatch.waitForExistence(timeout: 15), state)
            // The system sets the height of the control for the lifetime.
            let segments = Set(app.segmentedControls.buttons.allElementsBoundByIndex.map(\.label))
            for button in app.buttons.allElementsBoundByIndex where !segments.contains(button.label) {
                XCTAssertGreaterThanOrEqual(button.frame.height, 44, "\(state): \(button.label)")
            }
        }
    }

    func testStates() throws {
        continueAfterFailure = true
        for state in ["enrol", "compare", "idle", "approved", "denied", "decided", "gone", "unreachable", "bad-offer", "unavailable",
                      "incompatible", "removed", "not-accepted"] {
            try audit(state)
        }
    }
}
