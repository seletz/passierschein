// The contrast of each colour of the app, computed from its values: at least
// 4.5 to 1 (WCAG 2, level AA) in the light and in the dark appearance.
import SwiftUI
import Testing
import UIKit
@testable import DeviceApp

@MainActor
struct ThemeTests {
    private static func luminance(_ color: UIColor, _ style: UIUserInterfaceStyle) -> Double {
        var r: CGFloat = 0, g: CGFloat = 0, b: CGFloat = 0, a: CGFloat = 0
        color.resolvedColor(with: UITraitCollection(userInterfaceStyle: style)).getRed(&r, green: &g, blue: &b, alpha: &a)
        func linear(_ c: CGFloat) -> Double { c <= 0.04045 ? Double(c) / 12.92 : pow((Double(c) + 0.055) / 1.055, 2.4) }
        return 0.2126 * linear(r) + 0.7152 * linear(g) + 0.0722 * linear(b)
    }

    private static func contrast(_ one: UIColor, _ two: UIColor, _ style: UIUserInterfaceStyle) -> Double {
        let values = [luminance(one, style), luminance(two, style)].sorted()
        return (values[1] + 0.05) / (values[0] + 0.05)
    }

    @Test(arguments: [UIUserInterfaceStyle.light, .dark])
    func eachTextIsReadable(style: UIUserInterfaceStyle) {
        #expect(abs(Self.contrast(.white, .black, style) - 21) < 0.01)
        for name in ["dev", "test", "prod"] {
            #expect(Self.contrast(.white, UIColor(Theme.environment(name)), style) >= 4.5, "white on \(name)")
        }
        #expect(Self.contrast(.white, UIColor(Theme.action), style) >= 4.5, "white on the button")
        for (name, color) in [("verified", Theme.verified), ("claims", Theme.claims), ("failure", Theme.failure),
                              ("secondary", Theme.secondary)] {
            for ground in [UIColor.secondarySystemGroupedBackground, .systemBackground] {
                #expect(Self.contrast(UIColor(color), ground, style) >= 4.5, "\(name)")
            }
        }
    }
}
