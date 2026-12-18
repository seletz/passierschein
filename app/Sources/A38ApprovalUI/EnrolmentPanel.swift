// The panel of the enrolment. It is the only panel with text fields.
import AppKit

/// An [ApprovalPanel] with text input. Return and Enter still have no
/// function. The app has no menu, so the panel maps the keys for paste,
/// cut and select all itself.
final class EnrolmentPanel: ApprovalPanel {
    private static let spaceKey: UInt16 = 49
    private static let escapeKey: UInt16 = 53

    /// The editor of the text field with the keyboard focus.
    private var editor: NSTextView? { firstResponder as? NSTextView }

    override func sendEvent(_ event: NSEvent) {
        // The editor of a text field uses Esc for itself.
        if event.type == .keyDown, event.keyCode == Self.escapeKey {
            onCancel()
            return
        }
        super.sendEvent(event)
    }

    override func performKeyEquivalent(with event: NSEvent) -> Bool {
        guard let editor else { return super.performKeyEquivalent(with: event) }
        if event.modifierFlags.contains(.command) {
            switch event.charactersIgnoringModifiers {
            case "v": editor.paste(self); return true
            case "x": editor.cut(self); return true
            case "a": editor.selectAll(self); return true
            default: break
            }
        } else if event.keyCode == Self.spaceKey {
            return false // a space of the text
        }
        return super.performKeyEquivalent(with: event)
    }
}
