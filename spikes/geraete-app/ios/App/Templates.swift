// The three templates. Each one shows the same model.
import SwiftUI

enum Template: String, CaseIterable { case a = "A", b = "B", c = "C" }

struct RequestView: View {
    let model: ApprovalModel
    let template: Template
    var body: some View {
        Group {
            switch template {
            case .a: TemplateA(model: model)
            case .b: TemplateB(model: model)
            case .c: TemplateC(model: model)
            }
        }
        .task {
            while !Task.isCancelled {
                model.tick()
                try? await Task.sleep(for: .milliseconds(250))
            }
        }
    }
}

// MARK: A, one scrolling card as on the Mac

/// The order of the Mac: banner, verified facts, command, claims,
/// credentials, lifetime. The check boxes are at the end of the card, so
/// the human passes every fact before the approval opens.
struct TemplateA: View {
    let model: ApprovalModel
    private enum End: Hashable { case end }

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView {
                VStack(alignment: .leading, spacing: 18) {
                    Banner(facts: model.facts)
                    VerifiedFacts(facts: model.facts)
                    if let command = model.facts.command {
                        Divider()
                        CommandFacts(command: command)
                    }
                    ClaimsBox(claims: model.offer.claims)
                    CredentialChoice(model: model)
                    LifetimeChoice(model: model).id(End.end)
                }
                .padding(20)
                .frame(maxWidth: 620)
                .background(Color(.secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 20))
                .padding(12)
                .frame(maxWidth: .infinity)
            }
            .onAppear { if Demo.scrollEnd { proxy.scrollTo(End.end, anchor: .bottom) } }
        }
        .background(Color(.systemGroupedBackground))
        .safeAreaInset(edge: .bottom) {
            VStack(spacing: 8) {
                HStack(spacing: 12) {
                    RejectButton(model: model)
                    // The gesture is a choice of its own: `-gesture hold`.
                    if Demo.hold { HoldToApprove(model: model) } else { ApproveButton(model: model) }
                }
                StatusLine(model: model)
            }
            .frame(maxWidth: 620)
            .padding(.horizontal, 16).padding(.vertical, 10)
            .frame(maxWidth: .infinity)
            .background(.bar)
        }
    }
}

// MARK: B, summary with a sheet for the details

/// One sentence, the check boxes and a slider. The details are in a sheet;
/// on the iPad they are always visible at the right. For a command the
/// slider stays locked until the human opened the sheet, because the
/// summary cuts the command (D65).
struct TemplateB: View {
    let model: ApprovalModel
    @Environment(\.horizontalSizeClass) private var width
    @State private var sheet = Demo.sheet
    @State private var seen = Demo.selected

    private var lock: String? {
        width == .compact && model.isCommand && !seen ? "Open the details first" : nil
    }

    var body: some View {
        if width == .compact {
            summary.sheet(isPresented: $sheet) {
                NavigationStack {
                    ScrollView { details.padding(20) }
                        .navigationTitle("Details").navigationBarTitleDisplayMode(.inline)
                        .toolbar { Button("Done") { sheet = false } }
                }
                .presentationDetents([.large])
            }
        } else {
            HStack(spacing: 0) {
                summary.frame(maxWidth: 440)
                Divider()
                ScrollView { details.padding(32) }
            }
        }
    }

    private var summary: some View {
        VStack(alignment: .leading, spacing: 20) {
            Spacer(minLength: 0)
            EnvironmentBadge(facts: model.facts)
            VStack(alignment: .leading, spacing: 6) {
                Text(Texts.clean(model.facts.project)).font(.largeTitle.bold())
                Text(model.isCommand ? "wants to run a command with \(Texts.credentials(model.facts.credentials.count))."
                                     : "wants \(Texts.credentials(model.facts.credentials.count)).")
                    .font(.title2)
                    .fixedSize(horizontal: false, vertical: true)
                Label("From \(Texts.clean(model.facts.vmName)) in \(Texts.clean(model.facts.world))",
                      systemImage: "checkmark.shield.fill")
                    .font(.subheadline).foregroundStyle(.green)
            }
            if let c = model.facts.command {
                Text(([c.program] + c.args).map(Texts.shellWord).joined(separator: " "))
                    .font(.callout.monospaced()).lineLimit(1).truncationMode(.tail)
                    .padding(10).frame(maxWidth: .infinity, alignment: .leading)
                    .background(Color(.secondarySystemBackground), in: RoundedRectangle(cornerRadius: 8))
            }
            CredentialChoice(model: model)
            if width == .compact {
                Button { sheet = true; seen = true } label: {
                    Label("Show all details and the claims", systemImage: "list.bullet.rectangle")
                }
                .accessibilityIdentifier("details")
            } else {
                LifetimeChoice(model: model)
            }
            Spacer(minLength: 0)
            SlideToApprove(model: model, lock: lock)
            RejectButton(model: model, wide: true)
            StatusLine(model: model)
        }
        .padding(24)
    }

    private var details: some View {
        VStack(alignment: .leading, spacing: 22) {
            VerifiedFacts(facts: model.facts)
            if let command = model.facts.command {
                Divider()
                CommandFacts(command: command)
            }
            ClaimsBox(claims: model.offer.claims)
            if width == .compact { LifetimeChoice(model: model) }
        }
    }
}

// MARK: C, three steps

/// Who asks, what it gets, the decision. The approval exists only on the
/// last step. The rejection is possible on each step.
struct TemplateC: View {
    let model: ApprovalModel
    @Environment(\.horizontalSizeClass) private var width
    @State private var step = Demo.step

    private static let titles = ["Who asks?", "What does it get?", "Decide"]

    var body: some View {
        if width == .compact {
            VStack(spacing: 0) {
                HStack(spacing: 6) {
                    ForEach(0..<3, id: \.self) { i in
                        Capsule().fill(i <= step ? Color.accentColor : Color.secondary.opacity(0.25)).frame(height: 4)
                    }
                }
                .padding(.horizontal, 20).padding(.top, 12)
                page
                bar
            }
        } else {
            HStack(spacing: 0) {
                VStack(alignment: .leading, spacing: 18) {
                    ForEach(0..<3, id: \.self) { i in
                        Label(Self.titles[i], systemImage: i < step ? "checkmark.circle.fill" : "\(i + 1).circle\(i == step ? ".fill" : "")")
                            .font(i == step ? .title3.bold() : .title3)
                            .foregroundStyle(i <= step ? Color.accentColor : .secondary)
                    }
                    Spacer()
                }
                .padding(32).frame(width: 280, alignment: .leading)
                .background(Color(.secondarySystemBackground))
                VStack(spacing: 0) {
                    page
                    bar
                }
                .frame(maxWidth: 640).frame(maxWidth: .infinity)
            }
        }
    }

    private var page: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 22) {
                Text("Step \(step + 1) of 3").font(.subheadline).foregroundStyle(.secondary)
                Text(Self.titles[step]).font(.largeTitle.bold())
                switch step {
                case 0:
                    EnvironmentBadge(facts: model.facts)
                    VerifiedFacts(facts: model.facts)
                    ClaimsBox(claims: model.offer.claims)
                case 1:
                    if let command = model.facts.command {
                        CommandFacts(command: command)
                        Divider()
                    }
                    CredentialChoice(model: model)
                default:
                    Text(sentence).font(.title3).fixedSize(horizontal: false, vertical: true)
                    EnvironmentBadge(facts: model.facts)
                    LifetimeChoice(model: model)
                }
            }
            .padding(20)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .id(step)
    }

    private var sentence: String {
        let n = Texts.credentials(model.selected.count)
        let who = "\(Texts.clean(model.facts.project)) on \(Texts.clean(model.facts.vmName)) in \(Texts.clean(model.facts.world))"
        return model.isCommand ? "\(who) runs the command with \(n)." : "\(who) gets \(n)."
    }

    private var bar: some View {
        VStack(spacing: 10) {
            if step == 2 { HoldToApprove(model: model) }
            HStack(spacing: 12) {
                RejectButton(model: model)
                Spacer()
                if step > 0 {
                    Button("Back") { step -= 1 }.buttonStyle(.bordered).accessibilityIdentifier("back")
                }
                if step < 2 {
                    Button("Next") { step += 1 }.buttonStyle(.borderedProminent)
                        .disabled(step == 1 && !model.selectionComplete)
                        .accessibilityIdentifier("next")
                }
            }
            StatusLine(model: model)
        }
        .padding(.horizontal, 20).padding(.vertical, 12)
    }
}
