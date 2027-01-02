// The test app of the prototype: enrolment, waiting, one request, result.
import SwiftUI

@main
struct A38DeviceApp: App {
    init() {
        if ProcessInfo.processInfo.environment["A38_RESET"] == "1" { Enrolment.forget() }
    }

    var body: some Scene {
        WindowGroup {
            if let model = Demo.model {
                RequestView(model: model, template: Demo.template)
            } else {
                RootView()
            }
        }
    }
}

/// The launch arguments for the screenshots, for example
/// `-template B -demo command -selected YES`. They need no daemon and send
/// nothing.
@MainActor
enum Demo {
    private static let args = UserDefaults.standard
    static var template: Template { Template(rawValue: args.string(forKey: "template") ?? "A") ?? .a }
    static var selected: Bool { args.bool(forKey: "selected") }
    static var scrollEnd: Bool { args.bool(forKey: "end") }
    static var sheet: Bool { args.bool(forKey: "sheet") }
    static var hold: Bool { args.string(forKey: "gesture") == "hold" }
    static var step: Int { args.integer(forKey: "step") }

    static let model: ApprovalModel? = {
        guard let name = args.string(forKey: "demo"),
              let url = Bundle.main.url(forResource: "demo-\(name)", withExtension: "json"),
              let offer = try? Wire.decode(Offer.self, Data(contentsOf: url)) else { return nil }
        let model = ApprovalModel(offer: offer, hash: "", frozen: 96) { _, _ in }
        if selected { model.selected = Set(offer.facts.credentials.map(\.id)) }
        return model
    }()
}

struct RootView: View {
    @State private var session = Session()
    @State private var line = ProcessInfo.processInfo.environment["A38_ENROL"] ?? ""
    @State private var useNode = ProcessInfo.processInfo.environment["A38_NODE_CONTROL"] != nil
    @State private var control = ProcessInfo.processInfo.environment["A38_NODE_CONTROL"] ?? "https://controlplane.tailscale.com"
    @State private var authKey = ""
    @Environment(\.scenePhase) private var scene
    @AppStorage("chosenTemplate") private var chosen = "A"

    private var template: Template {
        UserDefaults.standard.string(forKey: "template").flatMap(Template.init) ?? Template(rawValue: chosen) ?? .a
    }

    var body: some View {
        Group {
            if case .request(let model) = session.phase {
                RequestView(model: model, template: template)
                    .overlay { if model.expired { expired } }
            } else {
                page
            }
        }
        // Polling, and with it the node, lives only while the app is open.
        .task {
            // scripts/device-test.sh: the enrolment needs no typing. The human
            // still compares the fingerprint at the Mac.
            if ProcessInfo.processInfo.environment["A38_AUTO"] == "1", case .notEnrolled = session.phase {
                await session.enrol(line, node: nil, authKey: nil)
            }
        }
        .task(id: scene == .background) {
            if scene == .background { await TailnetRoute.shared.stop() } else { await session.poll() }
        }
    }

    private var expired: some View {
        Button("The request expired. Close") { session.phase = .idle }
            .buttonStyle(.borderedProminent)
    }

    private var page: some View {
        VStack(spacing: 20) {
            Spacer()
            switch session.phase {
            case .notEnrolled:
                Text("Enrol this device").font(.largeTitle.bold())
                Text("Paste the line that the Mac shows.").foregroundStyle(.secondary)
                TextField("Enrolment line", text: $line, axis: .vertical)
                    .font(.footnote.monospaced()).lineLimit(3...6)
                    .textInputAutocapitalization(.never).autocorrectionDisabled()
                    .textFieldStyle(.roundedBorder)
                if TailnetRoute.linked {
                    Toggle("Use the own node of the app", isOn: $useNode)
                    if useNode {
                        TextField("Control server", text: $control)
                            .textInputAutocapitalization(.never).autocorrectionDisabled()
                        SecureField("Auth key, used one time", text: $authKey)
                    }
                }
                Button("Enrol") {
                    Task {
                        await session.enrol(line, node: useNode ? NodeSettings(control: control) : nil,
                                            authKey: authKey.isEmpty ? nil : authKey)
                        authKey = ""
                    }
                }
                    .buttonStyle(.borderedProminent).disabled(line.isEmpty)
                    .accessibilityIdentifier("enrol")
            case .waitingForMac:
                Text("Compare with the Mac").font(.largeTitle.bold())
                Text(grouped(session.enrolment?.keys.fingerprint ?? ""))
                    .font(.title2.monospaced()).multilineTextAlignment(.center)
                    .accessibilityIdentifier("fingerprint")
                Text("Confirm this fingerprint at the Mac.").foregroundStyle(.secondary)
            case .idle:
                Image(systemName: "checkmark.shield").font(.largeTitle)
                Text("No request waits").font(.title2.bold()).accessibilityIdentifier("idle")
                Picker("Template", selection: $chosen) {
                    ForEach(Template.allCases, id: \.rawValue) { Text("Template \($0.rawValue)").tag($0.rawValue) }
                }
                .pickerStyle(.segmented)
                Button("Forget the daemon", role: .destructive) { session.forget() }.font(.footnote)
            case .result(let text):
                Text(text).font(.title3).multilineTextAlignment(.center).accessibilityIdentifier("result")
                Button("Done") { session.phase = .idle }.buttonStyle(.borderedProminent)
                    .accessibilityIdentifier("done")
            case .request:
                EmptyView()
            }
            if let error = session.error {
                Text(error).font(.footnote).foregroundStyle(.red).accessibilityIdentifier("error")
            }
            Spacer()
            Text(DeviceKeys.kind).font(.caption).foregroundStyle(.secondary)
        }
        .padding(24)
        .frame(maxWidth: 560)
    }

    private func grouped(_ hex: String) -> String {
        stride(from: 0, to: hex.count, by: 4).map { i in
            String(hex.dropFirst(i).prefix(4))
        }.joined(separator: " ")
    }
}
