// One request on one scrolling card, in the order of the app on the Mac:
// environment, verified facts, command, claims, selection, lifetime. The
// check boxes are at the end, so the human passes each fact first.
import SwiftUI

struct RequestCard: View {
    let model: ApprovalModel

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView {
                VStack(alignment: .leading, spacing: 18) {
                    Banner(facts: model.facts)
                    VerifiedSection(facts: model.facts)
                    if let command = model.facts.command {
                        Divider()
                        CommandSection(command: command)
                    }
                    ClaimsSection(claims: model.offer.claims)
                    SelectionSection(model: model)
                    LifetimeSection(model: model).id("end")
                }
                .padding(20)
                .frame(maxWidth: 620)
                .background(Color(.secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 20))
                .padding(12)
                .frame(maxWidth: .infinity)
            }
            .scrollIndicatorsFlash(onAppear: true)
            #if DEBUG && targetEnvironment(simulator)
            .onAppear { if TestSwitches.scrollToEnd { proxy.scrollTo("end", anchor: .bottom) } }
            #endif
        }
        .background(Color(.systemGroupedBackground))
        .safeAreaInset(edge: .bottom, spacing: 0) { Footer(model: model) }
    }
}

private struct Banner: View {
    let facts: Facts

    private var title: String {
        if facts.command != nil { return UIText.bannerCommand }
        return facts.existingGrant == nil ? UIText.bannerCredentials : UIText.bannerDeviation
    }

    var body: some View {
        HStack(spacing: 12) {
            Image(systemName: facts.command == nil ? "key.fill" : "terminal.fill").font(.title2)
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 2) {
                Text(title).font(.headline)
                Text(UIText.banner(facts)).font(.subheadline.bold())
            }
            Spacer(minLength: 0)
        }
        .foregroundStyle(.white)
        .padding(12)
        .frame(maxWidth: .infinity)
        .background(Theme.environment(facts), in: RoundedRectangle(cornerRadius: 12))
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(.isHeader)
        .accessibilityIdentifier("banner")
    }
}

private struct SectionHeading: View {
    let text: String
    var icon: String?
    var color: Color = .primary

    var body: some View {
        HStack(spacing: 6) {
            if let icon { Image(systemName: icon).accessibilityHidden(true) }
            Text(text).fixedSize(horizontal: false, vertical: true)
        }
        .font(.subheadline.bold())
        .foregroundStyle(color)
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(.isHeader)
    }
}

private struct VerifiedSection: View {
    let facts: Facts

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            SectionHeading(text: UIText.verifiedHeading, icon: "checkmark.shield.fill", color: Theme.verified)
                .accessibilityIdentifier("verified")
            Grid(alignment: .leadingFirstTextBaseline, horizontalSpacing: 14, verticalSpacing: 6) {
                if facts.vmName.isEmpty {
                    FactRow(label: UIText.factOrigin, value: UIText.originLocal)
                    row(UIText.factProcess, facts.process)
                    row(UIText.factDirectory, facts.cwd)
                } else {
                    FactRow(label: UIText.factWorld, value: DisplayText.clean(facts.world))
                    FactRow(label: UIText.factVM, value: DisplayText.clean(facts.vmName))
                    row(UIText.factNode, facts.nodeId)
                    row(UIText.factTags, facts.tags?.joined(separator: ", "))
                }
                FactRow(label: UIText.factProject, value: DisplayText.clean(facts.project))
                FactRow(label: UIText.factSession, value: DisplayText.clean(facts.sessionId))
                if let grant = facts.existingGrant {
                    FactRow(label: UIText.factActiveGrant, value: UIText.activeGrant(grant))
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    @ViewBuilder private func row(_ label: String, _ value: String?) -> some View {
        if let value, !value.isEmpty { FactRow(label: label, value: DisplayText.clean(value)) }
    }
}

/// The whole command. Each argument has its own line and its number, so the
/// human sees where it starts and ends.
private struct CommandSection: View {
    let command: Command

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            SectionHeading(text: UIText.commandHeading, icon: "terminal")
            part(UIText.commandProgram) { text(command.program, UIText.commandProgram) }
            part(UIText.commandArguments) {
                if command.args.isEmpty { Text(UIText.commandNoArguments).font(.callout) }
                ForEach(Array(command.args.enumerated()), id: \.offset) { index, argument in
                    HStack(alignment: .top, spacing: 8) {
                        Text("\(index + 1)").font(.caption.monospacedDigit()).foregroundStyle(Theme.secondary)
                            .frame(minWidth: 18, alignment: .trailing).padding(.top, 3)
                            .accessibilityHidden(true)
                        let word = DisplayText.shellWord(argument)
                        ExactText(text: word, spoken: UIText.argument(index + 1, word),
                                    identifier: "argument-\(index + 1)")
                    }
                }
            }
            part(UIText.commandDirectory) { text(command.directory, UIText.commandDirectory) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private func text(_ value: String, _ label: String) -> some View {
        let word = DisplayText.shellWord(value)
        return ExactText(text: word, spoken: "\(label): \(word)", identifier: "command-\(label)")
    }

    private func part(_ label: String, @ViewBuilder content: () -> some View) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(label).font(.caption).foregroundStyle(Theme.secondary).accessibilityHidden(true)
            content()
        }
    }
}

private struct ClaimsSection: View {
    let claims: Claims

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            SectionHeading(text: UIText.claimsHeading, icon: "questionmark.bubble", color: Theme.claims)
                .accessibilityIdentifier("claims")
            Grid(alignment: .leadingFirstTextBaseline, horizontalSpacing: 12, verticalSpacing: 6) {
                row(UIText.claimSession, claims.sessionName)
                row(UIText.claimAgent, claims.agent)
                row(UIText.claimTask, claims.task)
                row(UIText.claimReason, claims.reason)
            }
        }
        .padding(12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .overlay(RoundedRectangle(cornerRadius: 10)
            .strokeBorder(Theme.claims, style: StrokeStyle(lineWidth: 1, dash: [5, 4])))
    }

    private func row(_ label: String, _ claim: String) -> some View {
        let value = claim.isEmpty ? UIText.claimMissing : DisplayText.clean(claim)
        return FactRow(label: label, value: value, exact: false, faded: claim.isEmpty,
                       spoken: UIText.spokenClaim(label, value))
    }
}

/// One check box for each credential. No box is set at the start.
private struct SelectionSection: View {
    let model: ApprovalModel
    @Environment(\.dynamicTypeSize) private var size

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            if size.isAccessibilitySize {
                heading
                count
            } else {
                HStack { heading; Spacer(); count }
            }
            if model.isCommand {
                ForEach(model.facts.credentials) { credential in
                    let vault = DisplayText.vaultTitle(account: credential.account, vault: credential.vault)
                    CheckRow(model: model, credential: credential,
                             title: DisplayText.clean((credential.variables ?? [credential.title]).joined(separator: ", ")),
                             detail: "\(vault) › \(DisplayText.clean(credential.title)) › \(DisplayText.clean(credential.field))")
                }
            } else {
                ForEach(model.groups) { group in
                    VStack(alignment: .leading, spacing: 8) {
                        ExactText(text: group.title, style: .footnote, weight: .bold,
                                  spoken: UIText.spokenVault(group.title))
                        if group.offersSelectAll {
                            Button { model.selectAll(group) } label: { TouchLabel(UIText.selectAll(group.items.count)) }
                                .font(.callout)
                                .disabled(!model.canSelect)
                                .accessibilityLabel("\(UIText.selectAll(group.items.count)), \(group.title)")
                        }
                        ForEach(group.items) { credential in
                            CheckRow(model: model, credential: credential, title: DisplayText.clean(credential.title),
                                     detail: UIText.field(DisplayText.clean(credential.field)))
                        }
                    }
                }
            }
        }
    }

    private var heading: some View {
        SectionHeading(text: model.isCommand ? UIText.variablesHeading : UIText.credentialsHeading)
    }

    private var count: some View {
        Text(UIText.selectedCount(model.selected.count, of: model.facts.credentials.count))
            .font(.subheadline.monospacedDigit()).accessibilityIdentifier("count")
    }
}

private struct CheckRow: View {
    let model: ApprovalModel
    let credential: Credential
    let title, detail: String

    private var id: String { credential.id }
    private var spoken: String {
        [title, detail, credential.environment.map { "environment \(UIText.environmentBadge($0))" },
         credential.deviation.map(UIText.deviation)].compactMap { $0 }.joined(separator: ", ")
    }

    var body: some View {
        Toggle(isOn: Binding(get: { model.selected.contains(id) }, set: { _ in model.toggle(id) })) {
            VStack(alignment: .leading, spacing: 2) {
                ExactText(text: title, weight: .bold)
                ExactText(text: detail, style: .footnote, color: Theme.secondary)
                if credential.environment != nil || credential.deviation != nil {
                    HStack(spacing: 6) {
                        if let name = credential.environment {
                            Badge(text: UIText.environmentBadge(name), color: Theme.environment(name))
                        }
                        if let kind = credential.deviation {
                            Badge(text: UIText.deviation(kind), color: Theme.environment("test"))
                        }
                    }
                }
            }
        }
        .toggleStyle(CheckBox())
        .disabled(!model.canSelect)
        .accessibilityLabel(spoken)
        .accessibilityIdentifier("credential-\(id)")
    }
}

private struct Badge: View {
    let text: String
    let color: Color

    var body: some View {
        Text(text).font(.caption.bold()).foregroundStyle(.white)
            .padding(.horizontal, 6).padding(.vertical, 2)
            .background(color, in: RoundedRectangle(cornerRadius: 5))
            .accessibilityHidden(true)
    }
}

/// A box with a check mark. VoiceOver still sees a switch with its value.
private struct CheckBox: ToggleStyle {
    func makeBody(configuration: Configuration) -> some View {
        Button { configuration.isOn.toggle() } label: {
            HStack(alignment: .top, spacing: 12) {
                Image(systemName: configuration.isOn ? "checkmark.square.fill" : "square")
                    .font(.title2).foregroundStyle(configuration.isOn ? Theme.action : Theme.secondary)
                configuration.label
                Spacer(minLength: 0)
            }
            .frame(minHeight: 44)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityRepresentation { Toggle(isOn: configuration.$isOn) { configuration.label } }
    }
}

private struct LifetimeSection: View {
    let model: ApprovalModel
    @Environment(\.dynamicTypeSize) private var size

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            if model.facts.lifetimes.isEmpty {
                Text(model.isCommand ? UIText.approvalOnce : UIText.approvalOnceCredentials).font(.callout.bold())
                    .accessibilityIdentifier("once")
            } else {
                SectionHeading(text: UIText.lifetimeLabel)
                if size.isAccessibilitySize {
                    // The text of a segmented control does not grow.
                    picker.pickerStyle(.menu)
                } else {
                    picker.pickerStyle(.segmented)
                }
            }
            if let command = model.facts.command {
                Text(UIText.binding(command.binding)).font(.footnote).foregroundStyle(Theme.secondary)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
    }

    private var picker: some View {
        Picker(UIText.lifetimeLabel, selection: Binding(get: { model.lifetime }, set: { model.select(lifetime: $0) })) {
            ForEach(model.facts.lifetimes, id: \.self) { Text(DisplayText.duration($0)).tag($0) }
        }
        .disabled(!model.canSelect)
        .accessibilityIdentifier("lifetime")
    }
}

// MARK: Footer

private struct Footer: View {
    let model: ApprovalModel
    @Environment(\.dynamicTypeSize) private var size

    var body: some View {
        VStack(spacing: 8) {
            if let text = UIText.footerEnvironment(model.facts) {
                Label(text, systemImage: "exclamationmark.triangle.fill")
                    .font(.subheadline.bold()).foregroundStyle(.white)
                    .frame(maxWidth: .infinity).padding(.vertical, 6)
                    .background(Theme.environment(model.facts), in: RoundedRectangle(cornerRadius: 8))
                    .accessibilityElement(children: .ignore)
                    .accessibilityLabel(text)
                    .accessibilityIdentifier("footer-environment")
            }
            if let message = model.message {
                Label(message, systemImage: "exclamationmark.triangle.fill")
                    .font(.footnote).foregroundStyle(Theme.failure).accessibilityIdentifier("message")
            }
            let layout = size.isAccessibilitySize ? AnyLayout(VStackLayout(spacing: 8)) : AnyLayout(HStackLayout(spacing: 12))
            layout {
                denyButton
                HoldButton(model: model)
            }
            Text(UIText.closesIn(model.secondsLeft))
                .font(.footnote.monospacedDigit()).foregroundStyle(Theme.secondary)
                .multilineTextAlignment(.center)
                .accessibilityIdentifier("closes")
        }
        // The footer must leave room for the facts.
        .dynamicTypeSize(...DynamicTypeSize.accessibility1)
        .frame(maxWidth: 620)
        .padding(.horizontal, 16).padding(.vertical, 10)
        .frame(maxWidth: .infinity)
        .background(Color(.systemBackground))
        .overlay(alignment: .top) { Divider() }
    }

    private var denyButton: some View {
        Button { Task { await model.deny() } } label: {
            Text(UIText.deny).font(.headline)
                .frame(maxWidth: size.isAccessibilitySize ? .infinity : nil, minHeight: 56)
                .padding(.horizontal, 18)
                .background(Color(.secondarySystemFill), in: RoundedRectangle(cornerRadius: 14))
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .foregroundStyle(Theme.failure)
        .disabled(!model.canDeny)
        .accessibilityIdentifier("deny")
    }
}

/// The human holds the button for one second. A tap has no effect. For
/// VoiceOver, where a hold is hard, the button opens a question; its answer
/// is the second deliberate action. After both comes the biometry.
private struct HoldButton: View {
    let model: ApprovalModel
    @State private var asking = false
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    private var lockText: String? {
        if model.expired { return UIText.lockExpired }
        if model.busy { return UIText.lockBusy }
        if !model.selectionComplete { return model.isCommand ? UIText.lockSelectAll : UIText.lockSelect }
        if !model.armed { return UIText.lockReading }
        return nil
    }

    var body: some View {
        let title = lockText ?? UIText.hold(model.selected.count, command: model.isCommand)
        HStack(spacing: 10) {
            Image(systemName: lockText == nil ? Biometry.icon : "lock.fill").font(.title3)
            VStack(alignment: .leading, spacing: 1) {
                Text(title).font(.headline)
                if lockText == nil { Text(UIText.thenBiometry(Biometry.name)).font(.caption) }
            }
        }
        .foregroundStyle(lockText == nil ? Color.white : Theme.secondary)
        .padding(.horizontal, 8).padding(.vertical, 6)
        .frame(maxWidth: .infinity, minHeight: 56)
        .fixedSize(horizontal: false, vertical: true)
        .background(alignment: .leading) {
            GeometryReader { area in
                Color.black.opacity(0.35)
                    .frame(width: model.holding ? area.size.width : 0)
                    .animation(model.holding && !reduceMotion ? .linear(duration: ApprovalModel.holdSeconds) : nil,
                               value: model.holding)
            }
        }
        .background(lockText == nil ? Theme.action : Color(.secondarySystemFill))
        .clipShape(RoundedRectangle(cornerRadius: 14))
        .contentShape(Rectangle())
        .onLongPressGesture(minimumDuration: ApprovalModel.holdSeconds, maximumDistance: 40) {
            Task { await model.holdCompleted() }
        } onPressingChanged: { down in
            if down { model.holdBegan() } else { model.holdEnded() }
        }
        .sensoryFeedback(.success, trigger: model.busy) { _, busy in busy }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(title)
        .accessibilityHint(lockText == nil ? UIText.holdHint : "")
        .accessibilityAddTraits(.isButton)
        .accessibilityIdentifier("hold")
        .accessibilityAction { if model.canApprove { asking = true } }
        .confirmationDialog(UIText.confirmTitle(model.facts, count: model.selected.count),
                            isPresented: $asking, titleVisibility: .visible) {
            Button(UIText.confirmAction(command: model.isCommand)) { Task { await model.approve() } }
            Button(UIText.back, role: .cancel) {}
        }
    }
}
