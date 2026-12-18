// The keys of the enrolment panel (D31). No panel appears on the screen, and
// no test reads the clipboard.
import AppKit
import Testing
@testable import A38ApprovalUI

/// Records a paste and does not touch the clipboard.
private final class RecordingEditor: NSTextView {
    var pastes = 0
    override func paste(_ sender: Any?) { pastes += 1 }
}

@MainActor
@Suite("Keys of the enrolment panel")
struct EnrolmentPanelTests {
    private func key(_ code: UInt16, _ text: String, _ flags: NSEvent.ModifierFlags = [], in panel: NSPanel) throws -> NSEvent {
        try #require(NSEvent.keyEvent(with: .keyDown, location: .zero, modifierFlags: flags, timestamp: 0,
                                      windowNumber: panel.windowNumber, context: nil, characters: text,
                                      charactersIgnoringModifiers: text, isARepeat: false, keyCode: code))
    }

    private func panel() -> (EnrolmentPanel, RecordingEditor) {
        let panel = EnrolmentPanel(width: 300)
        let editor = RecordingEditor(frame: NSRect(x: 0, y: 0, width: 200, height: 30))
        panel.contentView?.addSubview(editor)
        panel.makeFirstResponder(editor)
        return (panel, editor)
    }

    @Test("Cmd-V pastes into the text field: the app has no Edit menu")
    func paste() throws {
        let (panel, editor) = panel()
        #expect(panel.performKeyEquivalent(with: try key(9, "v", .command, in: panel)))
        #expect(editor.pastes == 1)
    }

    @Test("Space reaches the text field; Return has no function")
    func spaceAndReturn() throws {
        let (panel, _) = panel()
        #expect(!panel.performKeyEquivalent(with: try key(49, " ", in: panel)))
        #expect(panel.performKeyEquivalent(with: try key(36, "\r", in: panel)))
        panel.makeFirstResponder(nil)
        #expect(panel.performKeyEquivalent(with: try key(49, " ", in: panel)))
    }

    @Test("Esc cancels, also from a text field")
    func escape() throws {
        let (panel, _) = panel()
        var cancelled = 0
        panel.onCancel = { cancelled += 1 }
        panel.sendEvent(try key(53, "\u{1B}", in: panel))
        #expect(cancelled == 1)
    }
}
