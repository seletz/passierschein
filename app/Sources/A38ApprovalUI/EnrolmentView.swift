// The layout of the enrolment of a device (UC21, D108, D121). The view shows
// the state of the EnrolmentViewModel; it has no rules of its own. No button is
// the default button (D31).
import A38ApprovalCore
import CoreImage
import CoreImage.CIFilterBuiltins
import SwiftUI

struct EnrolmentView: View {
    @Bindable var model: EnrolmentViewModel
    static let width: CGFloat = 540

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            banner
            switch model.request.step {
            case .open: openSection
            case .show: showSection
            case .confirm: confirmSection
            }
            if let message = model.message {
                Text(message).font(.callout).foregroundStyle(.red)
            }
            Divider()
            footer
        }
        .padding(16)
        .frame(width: Self.width)
    }

    private var banner: some View {
        HStack(spacing: 10) {
            Image(systemName: "iphone.badge.checkmark").font(.title2)
            VStack(alignment: .leading, spacing: 2) {
                Text(UIText.enrolTitle(model.request.step)).font(.headline)
                Text(UIText.enrolDetail(model.request.step)).font(.callout)
            }
            Spacer()
            Text(UIText.brand).font(.caption.monospaced()).opacity(0.8)
        }
        .foregroundStyle(.white)
        .padding(10)
        .frame(maxWidth: .infinity)
        .background(Color.purple, in: RoundedRectangle(cornerRadius: 8))
    }

    private var openSection: some View {
        VStack(alignment: .leading, spacing: 8) {
            text(UIText.enrolOpenText)
            HStack {
                Text(UIText.enrolKeyLabel)
                // The input stays hidden (D121).
                SecureField(UIText.enrolKeyLabel, text: $model.authKey)
                    .labelsHidden()
                    .textFieldStyle(.roundedBorder)
                    .disabled(!model.canEdit)
            }
        }
    }

    private var showSection: some View {
        VStack(spacing: 10) {
            if let image = Self.qrImage(model.request.qr ?? "") {
                // Black on white in each appearance: a camera needs it.
                Image(decorative: image, scale: 1)
                    .interpolation(.none)
                    .resizable()
                    .frame(width: 320, height: 320)
                    .padding(12)
                    .background(.white, in: RoundedRectangle(cornerRadius: 8))
            } else {
                Text(UIText.enrolQRFailed).foregroundStyle(.red)
            }
            text(UIText.enrolShowText)
            text(UIText.enrolShowNext).foregroundStyle(.secondary)
        }
        .frame(maxWidth: .infinity)
    }

    private var confirmSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(UIText.enrolFingerprint).font(.subheadline.bold())
            Text(model.fingerprintText)
                .font(.title2.monospaced().bold())
                .fixedSize(horizontal: false, vertical: true)
                .padding(10)
                .frame(maxWidth: .infinity)
                .overlay(RoundedRectangle(cornerRadius: 6).strokeBorder(.separator))
            text(UIText.enrolDifferent).foregroundStyle(.secondary)
            Toggle(UIText.enrolCompared, isOn: $model.compared)
                .toggleStyle(.checkbox)
                .focusable(false)
                .disabled(!model.canEdit)
            HStack {
                Text(UIText.enrolNameLabel)
                TextField(UIText.enrolNameHint, text: $model.name)
                    .textFieldStyle(.roundedBorder)
                    .disabled(!model.canEdit)
            }
            HStack(alignment: .firstTextBaseline) {
                Text(UIText.enrolClaimedName).foregroundStyle(.orange)
                Text(model.claimedNameText).lineLimit(2)
            }
            .font(.callout)
        }
    }

    private func text(_ value: String) -> Text { Text(value).font(.callout) }

    private var footer: some View {
        HStack {
            Button(UIText.enrolCancel) { model.cancel() }.focusable(false)
            Text(UIText.enrolClosesIn(model.secondsLeft))
                .font(.caption.monospacedDigit())
                .foregroundStyle(.secondary)
            Spacer()
            if model.request.step != .show {
                VStack(alignment: .trailing, spacing: 4) {
                    Button {
                        Task { await model.confirm() }
                    } label: {
                        Label(model.confirmTitle, systemImage: "touchid")
                    }
                    .disabled(!model.canConfirm)
                    .focusable(false)
                    if let missing = model.missing {
                        Text(missing).font(.caption).foregroundStyle(.secondary)
                    }
                }
            }
        }
    }

    /// Draws the QR code. The text goes to no file.
    static func qrImage(_ text: String) -> CGImage? {
        let filter = CIFilter.qrCodeGenerator()
        filter.message = Data(text.utf8)
        filter.correctionLevel = "M"
        guard let image = filter.outputImage else { return nil }
        return CIContext().createCGImage(image, from: image.extent)
    }
}
