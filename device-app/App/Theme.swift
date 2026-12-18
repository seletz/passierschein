// Colours and small parts. The colours have the meaning of the app on the
// Mac: green for verified facts, orange for the claims of the agent, and
// blue, orange, red for dev, test and each other environment. Each colour
// comes with a text or an icon that says the same. In the light appearance
// they are darker than the system colours, so that the text is readable.
import SwiftUI
import UIKit

enum Theme {
    static let verified = adaptive(light: 0x17692F, dark: 0x4CD273)
    static let claims = adaptive(light: 0x9A4600, dark: 0xFFA640)
    static let failure = adaptive(light: 0xB3001B, dark: 0xFF7A70)
    static let secondary = adaptive(light: 0x55555C, dark: 0xB4B4BC)
    /// The fill of the hold button. White text is readable on it.
    static let action = adaptive(light: 0x0058B8, dark: 0x0A63C9)

    static func environment(_ name: String) -> Color {
        switch name {
        case "dev": return action
        case "test": return adaptive(light: 0x9A4600, dark: 0xA34B00)
        default: return adaptive(light: 0xB3001B, dark: 0xB8001C)
        }
    }

    /// The colour of the most critical environment of the request.
    static func environment(_ facts: Facts) -> Color { environment(facts.environments[0]) }

    private static func adaptive(light: UInt32, dark: UInt32) -> Color {
        Color(UIColor { $0.userInterfaceStyle == .dark ? color(dark) : color(light) })
    }

    private static func color(_ rgb: UInt32) -> UIColor {
        UIColor(red: CGFloat(rgb >> 16 & 0xFF) / 255, green: CGFloat(rgb >> 8 & 0xFF) / 255,
                blue: CGFloat(rgb & 0xFF) / 255, alpha: 1)
    }
}

/// A name or a text of a command: monospaced, wrapped at each character,
/// never cut and never hyphenated. The text of SwiftUI hyphenates large text:
/// "daten-bank-dev" for "datenbank-dev".
struct ExactText: UIViewRepresentable {
    let text: String
    var style: UIFont.TextStyle = .callout
    var weight: UIFont.Weight = .regular
    var color: Color = .primary
    /// What VoiceOver says. nil: another element says it.
    var spoken: String?
    var identifier: String?

    func makeUIView(context: Context) -> UILabel {
        let label = UILabel()
        label.numberOfLines = 0
        label.setContentCompressionResistancePriority(.defaultLow, for: .horizontal)
        return label
    }

    func updateUIView(_ label: UILabel, context: Context) {
        let paragraph = NSMutableParagraphStyle()
        paragraph.lineBreakMode = .byCharWrapping
        paragraph.hyphenationFactor = 0
        // Reading the size here makes SwiftUI update the label with it.
        let traits = UITraitCollection(preferredContentSizeCategory: UIContentSizeCategory(context.environment.dynamicTypeSize))
        let size = UIFont.preferredFont(forTextStyle: style, compatibleWith: traits).pointSize
        label.attributedText = NSAttributedString(string: text, attributes: [
            .font: UIFont.monospacedSystemFont(ofSize: size, weight: weight),
            .foregroundColor: UIColor(color), .paragraphStyle: paragraph,
        ])
        label.isAccessibilityElement = spoken != nil
        label.accessibilityLabel = spoken
        label.accessibilityIdentifier = identifier
    }

    func sizeThatFits(_ proposal: ProposedViewSize, uiView label: UILabel, context: Context) -> CGSize? {
        let width = proposal.width ?? 320
        let size = label.sizeThatFits(CGSize(width: width, height: .greatestFiniteMagnitude))
        return CGSize(width: width, height: ceil(size.height))
    }
}

/// A label and its value. With a very large text the value goes below the
/// label. VoiceOver reads both as one element.
struct FactRow: View {
    let label: String
    let value: String
    /// A name that the human compares. A claim is a plain text.
    var exact = true
    var faded = false
    var spoken: String?
    @Environment(\.dynamicTypeSize) private var size

    var body: some View {
        if size.isAccessibilitySize {
            VStack(alignment: .leading, spacing: 2) {
                title
                text
            }
        } else {
            GridRow {
                title
                text
            }
        }
    }

    private var title: some View {
        Text(label).font(.subheadline).foregroundStyle(Theme.secondary).accessibilityHidden(true)
    }

    @ViewBuilder private var text: some View {
        if exact {
            ExactText(text: value, spoken: "\(label): \(value)", identifier: "fact-\(label)")
        } else {
            Text(value)
                .font(.callout)
                .italic(faded)
                .fixedSize(horizontal: false, vertical: true)
                .frame(maxWidth: .infinity, alignment: .leading)
                .accessibilityLabel(spoken ?? "\(label): \(value)")
                .accessibilityIdentifier("fact-\(label)")
        }
    }
}

/// The text of a button without a background. The whole height reacts to a
/// touch; a frame around the button would only add empty room.
struct TouchLabel: View {
    private let text: String

    init(_ text: String) { self.text = text }

    var body: some View { Text(text).frame(minHeight: 44).contentShape(Rectangle()) }
}
