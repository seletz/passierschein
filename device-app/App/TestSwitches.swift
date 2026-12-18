#if DEBUG && targetEnvironment(simulator)
// Launch arguments for the UI tests and the pictures. They exist only in the
// debug build for the simulator.
//
//   -reset YES        forget the enrolment at the start
//   -demo <state>     show a fixed state; the app connects to nothing
//   -selected YES     set each check box of the demo
//   -end YES          scroll the card to its end
import Foundation

@MainActor
enum TestSwitches {
    private static let arguments = UserDefaults.standard
    static var scrollToEnd: Bool { arguments.bool(forKey: "end") }

    static func session() -> Session? {
        if arguments.bool(forKey: "reset") { Store.standard.forget() }
        guard let name = arguments.string(forKey: "demo") else { return nil }
        return demo(name)
    }

    static let demoNames = ["enrol", "compare", "connecting", "idle", "credentials", "many", "command", "once", "refused",
                            "deviation", "approved", "denied", "expired", "decided", "gone", "unknown", "unreachable",
                            "no-connection", "bad-offer", "unavailable", "incompatible", "removed", "not-accepted"]

    private static func demo(_ name: String) -> Session? {
        switch name {
        case "enrol": return Session(showing: .notEnrolled)
        case "compare":
            guard let keys = try? PlatformKeys.create(), let url = URL(string: "http://127.0.0.1") else { return nil }
            return Session(showing: .waitingForMac, enrolment: Enrolment(
                route: Route(url: url, control: nil), daemonKey: Data(), keys: keys, confirmed: false))
        case "connecting": return Session(showing: .connecting)
        case "idle": return Session(showing: .idle)
        case "credentials": return card(credentials(2))
        case "many": return card(credentials(9))
        case "command": return card(command("test", lifetimes: [1800, 900, 300], binding: "program"))
        case "once": return card(command("prod", lifetimes: [], binding: "command"))
        case "refused": return card(credentials(2), message: UIText.refused)
        case "approved": return Session(showing: .ended(.approved(credentials: 2, lifetime: 7200)))
        case "denied": return Session(showing: .ended(.denied))
        case "expired": return Session(showing: .ended(.expired))
        case "decided": return Session(showing: .ended(.decidedElsewhere))
        case "gone": return Session(showing: .ended(.gone))
        case "unavailable": return Session(showing: .trouble(.unavailable))
        case "incompatible": return Session(showing: .trouble(.incompatible))
        case "deviation": return card(deviation())
        case "unknown": return Session(showing: .ended(.unknown))
        case "unreachable": return Session(showing: .trouble(.macUnreachable))
        case "no-connection": return Session(showing: .trouble(.noConnection))
        case "bad-offer": return Session(showing: .trouble(.badOffer))
        case "not-accepted": return Session(showing: .trouble(.notAccepted))
        case "removed": return Session(showing: .trouble(.removed))
        default: return nil
        }
    }

    private static func card(_ facts: Facts, message: String? = nil) -> Session {
        let offer = Offer(v: 1, device: "demo", requestId: "req-demo", facts: facts,
                          claims: Claims(sessionName: "beispiel-koordinator", agent: "coding-agent",
                                         task: facts.command == nil ? "Run the database migration tests" : "Count the open orders",
                                         reason: facts.command == nil ? "The tests need the login for the dev database." : ""),
                          issuedAt: 0, expiresAt: 98, nonce: "demo")
        // The first question is the start; each later one is two seconds on.
        var asked = false
        let model = ApprovalModel(offer: offer, hash: "", message: message, clock: {
            defer { asked = true }
            return asked ? 2 : 0
        }) { _, _ in }
        model.tick()
        if arguments.bool(forKey: "selected") { facts.credentials.forEach { model.toggle($0.id) } }
        return Session(showing: .request(model))
    }

    private static func credentials(_ count: Int) -> Facts {
        let all = [("datenbank-dev", "username"), ("datenbank-dev", "password"), ("objektspeicher-dev", "access-key"),
                   ("objektspeicher-dev", "secret-key"), ("warteschlange-dev", "password"), ("mailversand-dev", "token"),
                   ("suche-dev", "password"), ("cache-dev", "password"), ("protokoll-dev", "token")]
        return facts("dev", all.prefix(count).enumerated().map { index, item in
            Credential(id: "c\(index + 1)", account: nil, vault: index < 6 ? "beispiel.app.k8s-dev" : "beispiel.web.k8s-dev",
                       title: item.0, field: item.1, environment: "dev", variables: nil, deviation: nil)
        }, nil, [14400, 7200, 900, 300])
    }

    private static func command(_ environment: String, lifetimes: [Int64], binding: String) -> Facts {
        let vault = "beispiel.app.k8s-\(environment)"
        return facts(environment, [
            Credential(id: "c1", account: nil, vault: vault, title: "datenbank-\(environment)", field: "username",
                       environment: environment, variables: ["PGUSER"], deviation: nil),
            Credential(id: "c2", account: nil, vault: vault, title: "datenbank-\(environment)", field: "password",
                       environment: environment, variables: ["PGPASSWORD"], deviation: nil),
        ], Command(program: "/usr/bin/psql",
                   args: ["-h", "datenbank-\(environment).beispiel.internal", "-c",
                          "select count(*) from auftrag where status = 'offen'"],
                   directory: "/home/beispiel/develop/beispielprojekt", binding: binding), lifetimes)
    }

    private static func facts(_ environment: String, _ credentials: [Credential], _ command: Command?, _ lifetimes: [Int64]) -> Facts {
        Facts(world: "welt-a", vmName: "vm-beispiel-1", nodeId: "nBEISPIEL1", tags: ["tag:agent-vm"], process: nil, cwd: nil,
              project: "beispielprojekt", environment: environment, sessionId: "s-7f3a9c21", credentials: credentials,
              command: command, lifetimes: lifetimes, existingGrant: nil)
    }

    /// A local process asks for more than its grant has.
    private static func deviation() -> Facts {
        Facts(world: "", vmName: "", nodeId: nil, tags: nil, process: "/usr/local/bin/coding-agent",
              cwd: "/home/beispiel/develop/beispielprojekt", project: "beispielprojekt", environment: "dev",
              sessionId: "s-7f3a9c21", credentials: [
                  Credential(id: "c1", account: nil, vault: "beispiel.app.k8s-dev", title: "suche-dev", field: "password",
                             environment: "dev", variables: nil, deviation: .newItem),
                  Credential(id: "c2", account: "beispiel", vault: "beispiel.web.k8s-dev", title: "cache-dev", field: "password",
                             environment: "dev", variables: nil, deviation: .newVault),
              ], command: nil, lifetimes: [14400, 7200, 900, 300],
              existingGrant: ExistingGrant(itemCount: 1, vaults: ["beispiel.app.k8s-dev"], expiresAt: 1797073200))
    }
}
#endif
