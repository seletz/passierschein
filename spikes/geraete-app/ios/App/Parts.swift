// The parts that all templates use. Colours, headings and terms follow the
// app on the Mac: green shield for verified facts, orange dashed frame for
// the claims of the agent, blue/orange/red for dev/test/prod.
import SwiftUI
import UIKit

extension Facts {
    var color: Color {
        switch environment {
        case "dev": return .blue
        case "test": return .orange
        default: return .red
        }
    }
    var badge: String { environment == "dev" ? "dev" : environment.uppercased() }
}

/// A text for a command: monospaced, wrapped, never cut and never
/// hyphenated (CommandText of the app on the Mac).
struct CommandText: UIViewRepresentable {
    let text: String

    func makeUIView(context: Context) -> UILabel {
        let label = UILabel()
        label.numberOfLines = 0
        label.adjustsFontForContentSizeCategory = true
        label.setContentCompressionResistancePriority(.defaultLow, for: .horizontal)
        return label
    }

    func updateUIView(_ label: UILabel, context: Context) {
        let style = NSMutableParagraphStyle()
        style.lineBreakMode = .byWordWrapping
        style.hyphenationFactor = 0
        style.lineBreakStrategy = []
        let size = UIFont.preferredFont(forTextStyle: .callout).pointSize
        label.attributedText = NSAttributedString(string: text, attributes: [
            .font: UIFont.monospacedSystemFont(ofSize: size, weight: .regular),
            .foregroundColor: UIColor.label, .paragraphStyle: style,
        ])
        label.accessibilityLabel = text
    }

    func sizeThatFits(_ proposal: ProposedViewSize, uiView label: UILabel, context: Context) -> CGSize? {
        let width = proposal.width ?? 320
        let size = label.sizeThatFits(CGSize(width: width, height: .greatestFiniteMagnitude))
        return CGSize(width: width, height: ceil(size.height))
    }
}

struct EnvironmentBadge: View {
    let facts: Facts
    var body: some View {
        Text(facts.badge)
            .font(.callout.monospaced().bold())
            .padding(.horizontal, 8).padding(.vertical, 2)
            .foregroundStyle(.white)
            .background(facts.color, in: RoundedRectangle(cornerRadius: 5))
    }
}

struct Banner: View {
    let facts: Facts
    var body: some View {
        HStack(spacing: 12) {
            Image(systemName: facts.command == nil ? "key.fill" : "terminal.fill").font(.title2)
            VStack(alignment: .leading, spacing: 2) {
                Text(facts.command == nil ? "Credential request" : "Run a command with credentials").font(.headline)
                Text("Environment \(facts.badge)").font(.subheadline)
            }
            Spacer(minLength: 0)
        }
        .foregroundStyle(.white)
        .padding(12)
        .frame(maxWidth: .infinity)
        .background(facts.color, in: RoundedRectangle(cornerRadius: 12))
    }
}

struct Row: View {
    let label: String
    let value: String
    var mono = true
    var body: some View {
        GridRow {
            Text(label).foregroundStyle(.secondary).font(.subheadline)
            Text(Texts.clean(value)).font(mono ? .callout.monospaced() : .callout)
                .fixedSize(horizontal: false, vertical: true)
                .frame(maxWidth: .infinity, alignment: .leading)
        }
    }
}

struct VerifiedFacts: View {
    let facts: Facts
    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Label("Verified by the daemon", systemImage: "checkmark.shield.fill")
                .font(.subheadline.bold()).foregroundStyle(.green)
            Grid(alignment: .leadingFirstTextBaseline, horizontalSpacing: 14, verticalSpacing: 6) {
                Row(label: "World", value: facts.world)
                Row(label: "VM", value: facts.vmName)
                Row(label: "Project", value: facts.project)
                Row(label: "Session ID", value: facts.sessionId)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

struct CommandFacts: View {
    let command: Command
    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Label("Command", systemImage: "terminal").font(.subheadline.bold())
            part("Program", Texts.clean(command.program))
            part("Arguments", command.args.isEmpty ? "(none)" : command.args.map(Texts.shellWord).joined(separator: " "))
            part("Directory", Texts.clean(command.directory))
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private func part(_ label: String, _ text: String) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(label).font(.caption).foregroundStyle(.secondary)
            CommandText(text: text)
        }
    }
}

struct ClaimsBox: View {
    let claims: Claims
    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Label("Claims of the agent. NOT verified.", systemImage: "questionmark.bubble")
                .font(.subheadline.bold()).foregroundStyle(.orange)
            Grid(alignment: .leadingFirstTextBaseline, horizontalSpacing: 12, verticalSpacing: 6) {
                Row(label: "Session", value: claims.sessionName, mono: false)
                Row(label: "Agent", value: claims.agent, mono: false)
                Row(label: "Task", value: claims.task, mono: false)
                Row(label: "Reason", value: claims.reason, mono: false)
            }
        }
        .padding(12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .overlay(RoundedRectangle(cornerRadius: 10)
            .strokeBorder(Color.orange.opacity(0.7), style: StrokeStyle(lineWidth: 1, dash: [5, 4])))
    }
}

/// One check box per credential. No box is set at the start (D31).
struct CredentialChoice: View {
    let model: ApprovalModel
    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                Text(model.isCommand ? "Variables" : "Credentials").font(.subheadline.bold())
                Spacer()
                Text(model.countText).font(.subheadline.monospacedDigit())
                    .foregroundStyle(model.selected.isEmpty ? .secondary : .primary)
            }
            ForEach(model.facts.credentials) { c in
                let on = model.selected.contains(c.id)
                Button { model.toggle(c.id) } label: {
                    HStack(alignment: .top, spacing: 12) {
                        Image(systemName: on ? "checkmark.square.fill" : "square")
                            .font(.title2).foregroundStyle(on ? Color.accentColor : .secondary)
                        VStack(alignment: .leading, spacing: 2) {
                            Text(Texts.clean(c.variable ?? c.title)).font(.callout.monospaced().bold())
                            Text(Texts.clean(c.variable == nil ? "\(c.vault) › \(c.field)" : "\(c.vault) › \(c.title) › \(c.field)"))
                                .font(.footnote.monospaced()).foregroundStyle(.secondary)
                                .multilineTextAlignment(.leading)
                                .fixedSize(horizontal: false, vertical: true)
                        }
                        Spacer(minLength: 0)
                    }
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .disabled(model.busy)
                .accessibilityIdentifier("credential-\(c.id)")
                .accessibilityAddTraits(on ? .isSelected : [])
            }
        }
    }
}

struct LifetimeChoice: View {
    @Bindable var model: ApprovalModel
    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            if model.facts.lifetimes.isEmpty {
                Text("Only this command, one time").font(.callout.bold())
            } else {
                Text("Valid for").font(.subheadline.bold())
                Picker("Valid for", selection: $model.lifetime) {
                    ForEach(model.facts.lifetimes, id: \.self) { Text(Texts.duration($0)).tag($0) }
                }
                .pickerStyle(.segmented)
                .disabled(model.busy)
            }
            if let command = model.facts.command {
                Text("Applies to: \(Texts.binding(command.binding))")
                    .font(.footnote).foregroundStyle(.secondary)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
    }
}

struct RejectButton: View {
    let model: ApprovalModel
    var wide = false
    var body: some View {
        Button(role: .destructive) { Task { await model.reject() } } label: {
            Text("Reject").frame(maxWidth: wide ? .infinity : nil).padding(.horizontal, 6).padding(.vertical, 5)
        }
        .buttonStyle(.bordered)
        .disabled(model.busy || model.expired)
        .accessibilityIdentifier("reject")
    }
}

struct StatusLine: View {
    let model: ApprovalModel
    var body: some View {
        VStack(spacing: 4) {
            if let message = model.message {
                Text(message).font(.footnote).foregroundStyle(.red).accessibilityIdentifier("message")
            }
            Text(model.closesText).font(.footnote.monospacedDigit()).foregroundStyle(.secondary)
        }
        .multilineTextAlignment(.center)
        .frame(maxWidth: .infinity)
    }
}

// MARK: The three gestures

/// G1: a button, as on the Mac.
struct ApproveButton: View {
    let model: ApprovalModel
    var body: some View {
        Button { Task { await model.approve() } } label: {
            Label(model.lockText ?? ((model.isCommand ? "Run" : model.approveText) + " with \(DeviceKeys.biometry.name)"), systemImage: DeviceKeys.biometry.icon)
                .frame(maxWidth: .infinity).padding(.vertical, 5)
        }
        .buttonStyle(.borderedProminent)
        .disabled(!model.canApprove)
        .accessibilityIdentifier("approve")
    }
}

/// G2: the human drags the knob to the end. A tap has no effect.
struct SlideToApprove: View {
    let model: ApprovalModel
    var lock: String?
    @State private var offset: CGFloat = 0

    private var open: Bool { model.canApprove && lock == nil }

    var body: some View {
        GeometryReader { geo in
            let way = geo.size.width - geo.size.height
            ZStack(alignment: .leading) {
                Capsule().fill(open ? Color.accentColor.opacity(0.2) : Color.secondary.opacity(0.15))
                Text(model.lockText ?? lock ?? "Slide: \(model.approveText)")
                    .font(.callout.bold())
                    .foregroundStyle(open ? Color.primary : .secondary)
                    .frame(maxWidth: .infinity)
                    .padding(.leading, geo.size.height)
                Circle().fill(open ? Color.accentColor : Color.secondary.opacity(0.5))
                    .overlay(Image(systemName: open ? "chevron.right.2" : "lock.fill").foregroundStyle(.white).bold())
                    .padding(4)
                    .frame(width: geo.size.height, height: geo.size.height)
                    .offset(x: offset)
                    .gesture(DragGesture()
                        .onChanged { if open { offset = min(max(0, $0.translation.width), way) } }
                        .onEnded { _ in
                            let done = open && offset >= way * 0.95
                            withAnimation { offset = 0 }
                            if done { Task { await model.approve() } }
                        })
            }
        }
        .frame(height: 56)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(model.lockText ?? lock ?? "Slide: \(model.approveText)")
        .accessibilityIdentifier("slide")
    }
}

/// G3: the human holds the button for one second. A tap has no effect.
struct HoldToApprove: View {
    let model: ApprovalModel
    static let seconds = 1.0
    @State private var pressing = false

    var body: some View {
        Label(model.lockText ?? "Hold: \(model.approveText)", systemImage: DeviceKeys.biometry.icon)
            .font(.headline)
            .foregroundStyle(model.canApprove ? Color.white : .secondary)
            .frame(maxWidth: .infinity, minHeight: 56)
            .background(alignment: .leading) {
                GeometryReader { geo in
                    Color.black.opacity(0.3)
                        .frame(width: pressing ? geo.size.width : 0)
                        .animation(pressing ? .linear(duration: Self.seconds) : .default, value: pressing)
                }
            }
            .background(model.canApprove ? Color.accentColor : Color.secondary.opacity(0.15))
            .clipShape(RoundedRectangle(cornerRadius: 14))
            .onLongPressGesture(minimumDuration: Self.seconds) {
                pressing = false
                Task { await model.approve() }
            } onPressingChanged: { pressing = $0 && model.canApprove }
            .accessibilityIdentifier("hold")
    }
}
