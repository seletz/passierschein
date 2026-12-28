// What the app shows as a whole: enrolment, waiting, one request, its end.
import Foundation
import Observation

/// What the app keeps. It has no request and no key to join the tailnet.
struct Enrolment: Codable, Sendable {
    let route: Route
    let daemonKey: Data
    let keys: PlatformKeys
    /// The daemon answered a fetch at least one time, so the human confirmed
    /// the device at the Mac.
    var confirmed: Bool
}

/// The folder of the app. It holds the enrolment and the state of the own
/// node. `forget` removes both.
struct Store: Sendable {
    let folder: URL

    static let standard = Store(folder: .applicationSupportDirectory.appending(path: "Passierschein", directoryHint: .isDirectory))

    private var file: URL { folder.appending(path: "enrolment.json") }
    var nodeFolder: URL { folder.appending(path: "node", directoryHint: .isDirectory) }

    func load() -> Enrolment? {
        (try? Data(contentsOf: file)).flatMap { try? JSONDecoder().decode(Enrolment.self, from: $0) }
    }

    func save(_ enrolment: Enrolment) throws {
        try Self.makePrivate(folder)
        try JSONEncoder().encode(enrolment).write(to: file, options: [.atomic, .completeFileProtection])
    }

    func forget() { try? FileManager.default.removeItem(at: folder) }

    /// A folder that is closed while the device is locked, and that is in no
    /// backup.
    static func makePrivate(_ folder: URL) throws {
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true,
                                                attributes: [.protectionKey: FileProtectionType.complete])
        var folder = folder
        var values = URLResourceValues()
        values.isExcludedFromBackup = true
        try folder.setResourceValues(values)
    }
}

@MainActor @Observable
final class Session {
    enum Phase {
        case notEnrolled
        case waitingForMac
        case connecting
        case idle
        case request(ApprovalModel)
        case ended(Ending)
        case trouble(Trouble)
    }

    enum Ending: Equatable {
        case approved(credentials: Int, lifetime: Int64)
        case denied, expired, decidedElsewhere
        /// The request does not wait any more. The daemon does not tell why.
        case gone
        /// The connection ended after the app sent the decision.
        case unknown
    }

    enum Trouble: Equatable {
        /// The own node did not connect in time.
        case noConnection
        case macUnreachable
        case badOffer
        /// The daemon does not accept this device, mostly because it was removed.
        case removed
        /// The daemon knows the device, but it refuses the signature.
        case notAccepted
        /// The daemon answers, but it cannot do its work now.
        case unavailable
        /// The daemon does not know the message of this app.
        case incompatible
    }

    private(set) var phase: Phase
    private(set) var enrolment: Enrolment?
    private(set) var enrolling = false
    private(set) var enrolError: String?

    private let store: Store
    private let makeTransport: TransportFactory
    private let openLimit: Duration
    private let clock: () -> TimeInterval
    @ObservationIgnored private var transport: (any Transport)?
    /// Changes when the human or the system changes the state. An answer to
    /// an older question then has no effect.
    @ObservationIgnored private var epoch = 0
    /// Why the human sees the same request again.
    @ObservationIgnored private var notice: String?

    /// Lost fetches in a row.
    @ObservationIgnored private var lost = 0

    /// How the last fetches went, for the human who looks for a fault of the
    /// network. It has times and codes only: the text of an error can hold
    /// an address.
    private struct Fetches {
        var answer: (at: TimeInterval, took: TimeInterval)?
        var error: (at: TimeInterval, took: TimeInterval, what: String)?
    }
    private var fetches = Fetches()

    var diagnosis: String? {
        let now = clock()
        let lines = [
            fetches.answer.map { UIText.lastAnswer(ago: now - $0.at, took: $0.took) },
            fetches.error.map { UIText.lastError(ago: now - $0.at, took: $0.took, what: $0.what) },
        ].compactMap(\.self)
        return lines.isEmpty ? nil : lines.joined(separator: "\n")
    }

    /// Seconds that also count while the device sleeps.
    static func continuousSeconds() -> () -> TimeInterval {
        let start = ContinuousClock.now
        return { (ContinuousClock.now - start) / .seconds(1) }
    }

    init(store: Store = .standard, openLimit: Duration = .seconds(20),
         clock: @escaping () -> TimeInterval = Session.continuousSeconds(),
         makeTransport: @escaping TransportFactory) {
        self.store = store
        self.openLimit = openLimit
        self.clock = clock
        self.makeTransport = makeTransport
        let stored = store.load()
        enrolment = stored
        phase = stored == nil ? .notEnrolled : .connecting
    }

    /// A session with a fixed state, for a picture.
    init(showing phase: Phase, enrolment: Enrolment? = nil) {
        store = Store(folder: .temporaryDirectory.appending(path: "a38-no-store"))
        openLimit = .zero
        clock = { 0 }
        makeTransport = { _, _ in throw CancellationError() }
        self.phase = phase
        self.enrolment = enrolment
    }

    // MARK: Enrolment

    /// - Parameter line: the content of the QR code. It can hold the key to
    ///   join the tailnet, so it goes into no store and no message.
    func enrol(_ line: String) async {
        guard !enrolling else { return }
        enrolling = true
        enrolError = nil
        defer { enrolling = false }
        guard let payload = try? Wire.decode(EnrolPayload.self, Data(line.utf8)), payload.v == 1,
              let url = URL(string: payload.url), ["http", "https"].contains(url.scheme), url.host() != nil,
              let code = Wire.base32(payload.code), code.count == 16
        else {
            enrolError = UIText.enrolBadLine
            return
        }
        let ownNode = payload.authKey != nil || payload.controlUrl != nil
        let route = Route(url: url, control: ownNode ? payload.controlUrl ?? "https://controlplane.tailscale.com" : nil)
        guard let keys = try? PlatformKeys.create() else {
            enrolError = UIText.enrolNoKey
            return
        }
        store.forget()
        do {
            let transport = try makeTransport(route, payload.authKey)
            self.transport = transport
            try await limited(openLimit) { try await transport.open() }
            let daemonKey = try await DaemonClient.enrol(payload, code: code, keys: keys, over: transport)
            let enrolment = Enrolment(route: route, daemonKey: daemonKey, keys: keys, confirmed: false)
            try store.save(enrolment)
            self.enrolment = enrolment
            phase = .waitingForMac
        } catch {
            drop()
            store.forget()
            enrolError = switch error {
            case ClientError.refused: UIText.enrolRefused
            case ClientError.foreignDaemon, is DecodingError: UIText.enrolForeignDaemon
            case TransportError.noNode: UIText.enrolNoNode
            default: UIText.enrolNoConnection
            }
        }
    }

    func forget() {
        drop()
        store.forget()
        enrolment = nil
        enrolError = nil
        fetches = Fetches()
        phase = .notEnrolled
    }

    // MARK: Life of the connection

    /// The app is in the background. The request and the connection go away;
    /// the app never uses a connection from before the background again.
    func suspend() {
        drop()
        if enrolment == nil { return }
        switch phase {
        case .ended, .notEnrolled, .waitingForMac: break
        default: phase = .connecting
        }
    }

    /// Asks the daemon until the task ends. It runs only in the foreground.
    func run(every interval: Duration = .seconds(2)) async {
        while !Task.isCancelled {
            await step()
            try? await Task.sleep(for: interval)
        }
    }

    func retry() {
        drop()
        phase = .connecting
    }

    /// The human read the end of a request.
    func closeEnding() {
        guard case .ended = phase else { return }
        epoch += 1
        phase = .idle
    }

    /// The human tapped a notification. The next question brings the request;
    /// the app only makes place for it.
    func notificationOpened() {
        switch phase {
        case .ended(.unknown): break // The human must read this one.
        case .ended: closeEnding()
        case .trouble(.noConnection): retry()
        default: break
        }
    }

    /// The time goes on. An expired request leaves the screen.
    func tick() {
        guard case .request(let model) = phase else { return }
        model.tick()
        if model.expired, !model.busy { end(.expired) }
    }

    private func drop() {
        epoch += 1
        notice = nil
        lost = 0
        // A close that hangs must not stop the app.
        if let old = transport { Task.detached { await old.close() } }
        transport = nil
    }

    private var asks: Bool {
        switch phase {
        case .notEnrolled, .ended, .trouble(.noConnection): return false
        case .request(let model): return !model.busy
        default: return !enrolling
        }
    }

    // MARK: One question to the daemon

    /// Asks for the waiting request one time. While a request is visible, the
    /// answer tells if it still waits.
    func step() async {
        guard asks, let enrolment else { return }
        let asked = epoch
        var start = clock()
        do {
            let client = try await connect(enrolment)
            guard asked == epoch else { return }
            start = clock()
            let found = try await client.pending()
            guard asked == epoch else { return }
            lost = 0
            fetches.answer = (clock(), clock() - start)
            confirm()
            show(found, client)
        } catch {
            guard asked == epoch, !(error is CancellationError) else { return }
            fetches.error = (clock(), clock() - start, UIText.errorCode((error as? OpenFailed)?.cause ?? error))
            // Only lost fetches in a row count.
            let before = lost
            lost = 0
            switch error {
            case ClientError.refused(.rejected):
                phase = enrolment.confirmed ? .trouble(.removed) : .waitingForMac
            case ClientError.refused(.unavailable): phase = .trouble(.unavailable)
            case ClientError.refused(.notFound), ClientError.refused(.invalidRequest): phase = .trouble(.incompatible)
            case ClientError.notAccepted: phase = .trouble(.notAccepted)
            case ClientError.badOffer: phase = .trouble(.badOffer)
            case is OpenFailed:
                drop()
                phase = .trouble(.noConnection)
            default:
                lost = before + 1
                if lost > 1 || !staysAfterOneLoss { phase = .trouble(.macUnreachable) }
            }
        }
    }

    /// One lost fetch is normal when the way to the Mac changes, and the next
    /// one makes a new connection. A page without a request stays that long. A
    /// request goes at once: nobody may approve it without the daemon.
    private var staysAfterOneLoss: Bool {
        switch phase {
        case .idle, .waitingForMac, .connecting: true
        default: false
        }
    }

    private struct OpenFailed: Error { let cause: any Error }

    private func connect(_ enrolment: Enrolment) async throws -> DaemonClient {
        if let transport { return DaemonClient(transport: transport, keys: enrolment.keys, daemonKey: enrolment.daemonKey) }
        do {
            let new = try makeTransport(enrolment.route, nil)
            transport = new
            try await limited(openLimit) { try await new.open() }
            return DaemonClient(transport: new, keys: enrolment.keys, daemonKey: enrolment.daemonKey)
        } catch is CancellationError {
            throw CancellationError()
        } catch {
            throw OpenFailed(cause: error)
        }
    }

    private func confirm() {
        guard var enrolment, !enrolment.confirmed else { return }
        enrolment.confirmed = true
        self.enrolment = enrolment
        try? store.save(enrolment)
    }

    private func show(_ found: (offer: Offer, hash: String)?, _ client: DaemonClient) {
        if case .request(let model) = phase {
            guard let found, found.offer.requestId == model.offer.requestId else {
                end(.gone)
                return
            }
            // The card stays as it is: a new card would move under the finger.
            if model.refresh(found.offer, hash: found.hash) { return }
            // Other facts: the human reads and holds again.
            notice = UIText.changed
        }
        guard let found else {
            phase = .idle
            return
        }
        phase = .request(ApprovalModel(offer: found.offer, hash: found.hash, message: notice, clock: clock) { [weak self] decision, reason in
            try await self?.decide(decision, reason: reason, client)
        })
        notice = nil
    }

    private func end(_ ending: Ending) {
        epoch += 1
        phase = .ended(ending)
    }

    private func decide(_ decision: Decision, reason: String, _ client: DaemonClient) async throws {
        epoch += 1
        let signed = try await client.sign(decision, reason: reason)
        do {
            let reply = try await client.send(signed, requestID: decision.requestId)
            switch reply.decision {
            case _ where reply.decision != decision.decision: end(.unknown)
            case .approve: end(.approved(credentials: reply.credentials, lifetime: reply.lifetimeSeconds))
            case .deny: end(.denied)
            }
        } catch ClientError.refused(let refusal) {
            switch refusal {
            case .expired: end(.expired)
            case .decided: end(.decidedElsewhere)
            default:
                // The one-time value is used, and `rejected` has no reason. The
                // next question brings the request again, or it tells that the
                // device is removed.
                epoch += 1
                notice = UIText.refused
                phase = .connecting
            }
        } catch {
            end(.unknown)
        }
    }
}

enum TransportError: Error, Equatable {
    /// The build has no own node, but the route needs it.
    case noNode
    /// The simulator joins only the test tailnet on this Mac.
    case realTailnet
    case closed
}
