// Every screen without a request: enrolment, waiting, the end of a request
// and the troubles.
import SwiftUI
import UIKit

struct StatePage: View {
    let session: Session
    @State private var line = ""
    @State private var scanning = false
    @State private var askForget = false

    private struct Content {
        let id, icon, title, text: String
        var color: Color = .primary
    }

    var body: some View {
        GeometryReader { area in
            ScrollView {
                VStack(spacing: 18) {
                    page
                    diagnosis
                }
                .multilineTextAlignment(.center)
                .padding(24)
                .frame(maxWidth: 560)
                .frame(maxWidth: .infinity, minHeight: area.size.height)
            }
        }
        .background(Color(.systemBackground))
        .confirmationDialog(UIText.forgetQuestion, isPresented: $askForget, titleVisibility: .visible) {
            Button(UIText.forget, role: .destructive) { session.forget() }
            Button(UIText.back, role: .cancel) {}
        } message: { Text(UIText.forgetText) }
        .sheet(isPresented: $scanning) {
            CodeScanner { code in
                scanning = false
                enrol(code)
            }
            .ignoresSafeArea()
        }
    }

    @ViewBuilder private var page: some View {
        switch session.phase {
        case .notEnrolled: enrolment
        case .waitingForMac: compare
        case .connecting:
            ProgressView().controlSize(.large)
            heading("connecting", UIText.connectingTitle)
        case .idle:
            show(Content(id: "idle", icon: "checkmark.shield", title: UIText.idleTitle, text: UIText.idleText))
            forgetButton
        case .request: EmptyView()
        case .ended(let ending):
            show(content(ending))
            primary(UIText.done, "done") { session.closeEnding() }
        case .trouble(let trouble):
            show(content(trouble))
            if trouble == .removed {
                primary(UIText.forget, "forget") { askForget = true }
            } else {
                primary(UIText.tryAgain, "retry") { retry() }
                if trouble == .notAccepted { forgetButton }
            }
        }
    }

    private func content(_ ending: Session.Ending) -> Content {
        switch ending {
        case .approved(let count, let seconds):
            return Content(id: "approved", icon: "checkmark.circle.fill", title: UIText.approvedTitle,
                           text: UIText.approvedText(count, seconds), color: Theme.verified)
        case .denied:
            return Content(id: "denied", icon: "xmark.circle.fill", title: UIText.deniedTitle, text: UIText.deniedText,
                           color: Theme.failure)
        case .expired:
            return Content(id: "expired", icon: "clock.badge.xmark", title: UIText.expiredTitle, text: UIText.expiredText)
        case .decidedElsewhere:
            return Content(id: "decided", icon: "desktopcomputer", title: UIText.decidedTitle, text: UIText.decidedText)
        case .gone:
            return Content(id: "gone", icon: "tray", title: UIText.goneTitle, text: UIText.goneText)
        case .unknown:
            return Content(id: "unknown", icon: "questionmark.circle", title: UIText.unknownTitle,
                           text: UIText.unknownText, color: Theme.claims)
        }
    }

    private func content(_ trouble: Session.Trouble) -> Content {
        switch trouble {
        case .noConnection:
            return Content(id: "no-connection", icon: "network.slash", title: UIText.noConnectionTitle, text: UIText.noConnectionText)
        case .macUnreachable:
            return Content(id: "unreachable", icon: "moon.zzz", title: UIText.unreachableTitle, text: UIText.unreachableText)
        case .badOffer:
            return Content(id: "bad-offer", icon: "exclamationmark.shield.fill", title: UIText.badOfferTitle,
                           text: UIText.badOfferText, color: Theme.failure)
        case .unavailable:
            return Content(id: "unavailable", icon: "hourglass", title: UIText.unavailableTitle, text: UIText.unavailableText)
        case .incompatible:
            return Content(id: "incompatible", icon: "arrow.triangle.2.circlepath", title: UIText.incompatibleTitle,
                           text: UIText.incompatibleText, color: Theme.failure)
        case .notAccepted:
            return Content(id: "not-accepted", icon: "signature", title: UIText.notAcceptedTitle, text: UIText.notAcceptedText,
                           color: Theme.failure)
        case .removed:
            return Content(id: "removed", icon: "iphone.slash", title: UIText.removedTitle, text: UIText.removedText,
                           color: Theme.failure)
        }
    }

    // MARK: Enrolment

    @ViewBuilder private var enrolment: some View {
        Image(systemName: "qrcode.viewfinder").font(.system(size: 56)).accessibilityHidden(true)
        heading("enrol-page", UIText.enrolTitle)
        Text(UIText.enrolText).foregroundStyle(Theme.secondary)
        if CodeScanner.available {
            primary(UIText.enrolScan, "scan") { scanning = true }
        }
        // The line can hold a key, so the field hides it.
        SecureField(UIText.enrolField, text: $line)
            .font(.body.monospaced())
            .textInputAutocapitalization(.never).autocorrectionDisabled()
            .padding(12)
            .background(Color(.secondarySystemBackground), in: RoundedRectangle(cornerRadius: 10))
            .accessibilityIdentifier("line")
        primary(UIText.enrolAction, "enrol") { enrol(line) }
            .disabled(line.isEmpty || session.enrolling)
        if session.enrolling { ProgressView() }
        if let error = session.enrolError {
            Label(error, systemImage: "exclamationmark.triangle.fill")
                .font(.callout).foregroundStyle(Theme.failure).accessibilityIdentifier("enrol-error")
        }
    }

    @ViewBuilder private var compare: some View {
        let fingerprint = session.enrolment?.keys.fingerprint ?? ""
        Image(systemName: "desktopcomputer.and.arrow.down").font(.system(size: 56)).accessibilityHidden(true)
        heading("compare", UIText.compareTitle)
        Text(DisplayText.grouped(fingerprint))
            .font(.title2.monospaced())
            .fixedSize(horizontal: false, vertical: true)
            .accessibilityLabel(UIText.spokenFingerprint(fingerprint))
            .accessibilityIdentifier("fingerprint")
        Text(UIText.compareText).foregroundStyle(Theme.secondary)
        Button(role: .destructive) { session.forget() } label: { TouchLabel(UIText.compareStop) }
            .foregroundStyle(Theme.failure)
    }

    private func enrol(_ code: String) {
        line = ""
        Task { await session.enrol(code) }
    }

    private func retry() {
        session.retry()
        Task { await session.step() }
    }

    // MARK: Parts

    @ViewBuilder private func show(_ content: Content) -> some View {
        Image(systemName: content.icon).font(.system(size: 56)).foregroundStyle(content.color).accessibilityHidden(true)
        heading(content.id, content.title)
        Text(content.text).foregroundStyle(Theme.secondary).fixedSize(horizontal: false, vertical: true).accessibilityIdentifier("state-text")
    }

    private func heading(_ id: String, _ text: String) -> some View {
        Text(text).font(.title.bold()).fixedSize(horizontal: false, vertical: true).accessibilityAddTraits(.isHeader).accessibilityIdentifier(id)
    }

    private func primary(_ text: String, _ id: String, action: @escaping () -> Void) -> some View {
        Button(action: action) { Text(text).font(.headline).frame(maxWidth: 320, minHeight: 36) }
            .buttonStyle(.borderedProminent).tint(Theme.action)
            .accessibilityIdentifier(id)
    }

    /// The last answer and the last error. The time goes on while a fetch hangs.
    @ViewBuilder private var diagnosis: some View {
        switch session.phase {
        case .idle, .waitingForMac, .connecting, .trouble:
            if session.diagnosis != nil {
                TimelineView(.periodic(from: .now, by: 1)) { _ in
                    Text(session.diagnosis ?? "")
                        .font(.footnote.monospacedDigit()).foregroundStyle(Theme.secondary)
                        .fixedSize(horizontal: false, vertical: true)
                        .accessibilityIdentifier("diagnosis")
                }
            }
        default: EmptyView()
        }
    }

    private var forgetButton: some View {
        Button(role: .destructive) { askForget = true } label: { TouchLabel(UIText.forget) }
            .font(.callout).foregroundStyle(Theme.failure)
            .accessibilityIdentifier("forget")
    }
}
