// The way to the daemon: enrol, fetch, decide. The app trusts only what the
// pinned key of the daemon signed.
import CryptoKit
import Foundation
import Observation

enum ClientError: LocalizedError {
    case payload, code, foreignDaemon, foreignReceipt, badOffer
    case daemon(String)

    var errorDescription: String? {
        switch self {
        case .payload: return "The text is not an enrolment line of a38."
        case .code: return "The code has a wrong format."
        case .foreignDaemon: return "The daemon has another key than the Mac shows. Stop the enrolment."
        case .foreignReceipt: return "The answer of the daemon names another device."
        case .badOffer: return "The request has no valid signature of your daemon. The app does not show it."
        case .daemon(let text): return "The daemon refused: \(text)."
        }
    }
}

struct Enrolment: Codable, Sendable {
    let url: URL
    let daemonKey: Data
    let keys: DeviceKeys
    let node: NodeSettings?

    static var file: URL { URL.applicationSupportDirectory.appending(path: "enrolment.json") }

    static func load() -> Enrolment? {
        guard let data = try? Data(contentsOf: file) else { return nil }
        return try? JSONDecoder().decode(Enrolment.self, from: data)
    }

    func save() throws {
        try FileManager.default.createDirectory(at: .applicationSupportDirectory, withIntermediateDirectories: true)
        try JSONEncoder().encode(self).write(to: Self.file, options: [.atomic, .completeFileProtection])
    }

    static func forget() { try? FileManager.default.removeItem(at: file) }
}

enum Client {
    private static func call(_ url: URL, _ node: NodeSettings?, authKey: String? = nil, post body: Data) async throws -> (Int, Data) {
        var session = URLSession.shared
        if let node { session = try await TailnetRoute.shared.urlSession(node, authKey: authKey) }
        var r = URLRequest(url: url, cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: 10)
        r.httpMethod = "POST"
        r.httpBody = body
        r.setValue("application/json", forHTTPHeaderField: "Content-Type")
        let (data, response) = try await session.data(for: r)
        let status = (response as? HTTPURLResponse)?.statusCode ?? 0
        guard (200..<300).contains(status) else {
            let text = (try? Wire.decode([String: String].self, data))?["error"] ?? "HTTP \(status)"
            throw ClientError.daemon(text)
        }
        return (status, data)
    }

    static func enrol(_ line: String, node: NodeSettings?, authKey: String?) async throws -> Enrolment {
        guard let p = try? Wire.decode(EnrolPayload.self, Data(line.utf8)), let url = URL(string: p.url) else {
            throw ClientError.payload
        }
        guard let code = Wire.base32(p.code), code.count == 16 else { throw ClientError.code }
        let keys = try DeviceKeys.create()
        // The code does not cross the network, only a proof over both keys.
        let proof = HMAC<SHA256>.authenticationCode(
            for: Data(Domain.enrol.utf8) + keys.approvalPublic + keys.plainPublic, using: SymmetricKey(data: code))
        let body = try Wire.encode(EnrolRequest(name: "geraet-beispiel", key: keys.approvalPublic,
                                                plainKey: keys.plainPublic, proof: Data(proof)))
        let (_, data) = try await call(url.appending(path: "v1/enrol"), node, authKey: authKey, post: body)
        let signed = try Wire.decode(Signed.self, data)
        let receipt = try Wire.decode(EnrolReceipt.self, signed.payload)
        guard Wire.fingerprint(receipt.daemonKey) == p.fingerprint,
              Wire.verify(signed, domain: Domain.enrol, key: receipt.daemonKey) else { throw ClientError.foreignDaemon }
        guard receipt.device == keys.fingerprint, receipt.plainKey == Wire.fingerprint(keys.plainPublic) else {
            throw ClientError.foreignReceipt
        }
        return Enrolment(url: url, daemonKey: receipt.daemonKey, keys: keys, node: node)
    }

    /// Returns nil when no request waits.
    static func pending(_ e: Enrolment) async throws -> (Offer, String)? {
        let ask = try Wire.encode(Fetch(device: e.keys.fingerprint, time: Int64(Date().timeIntervalSince1970)))
        let asked = Signed(payload: ask, signature: try await e.keys.signPlain(Domain.fetch, ask))
        let (status, data) = try await call(e.url.appending(path: "v1/devices/\(e.keys.fingerprint)/pending"), e.node,
                                            post: Wire.encode(asked))
        if status == 204 { return nil }
        let signed = try Wire.decode(Signed.self, data)
        guard Wire.verify(signed, domain: Domain.offer, key: e.daemonKey) else { throw ClientError.badOffer }
        let offer = try Wire.decode(Offer.self, signed.payload)
        guard offer.v == 1, offer.device == e.keys.fingerprint else { throw ClientError.badOffer }
        return (offer, Wire.hash(signed.payload))
    }

    static func decide(_ e: Enrolment, _ b: Binding38, reason: String) async throws -> DecisionReply {
        let payload = try Wire.encode(b)
        let signature = b.decision == "approve"
            ? try await e.keys.signApproval(payload, reason: reason)
            : try await e.keys.signPlain(Domain.reject, payload)
        let (_, data) = try await call(
            e.url.appending(path: "v1/devices/\(e.keys.fingerprint)/requests/\(b.requestId)/decision"), e.node,
            post: Wire.encode(Signed(payload: payload, signature: signature)))
        return try Wire.decode(DecisionReply.self, data)
    }
}

/// What the app shows as a whole.
@MainActor @Observable
final class Session {
    enum Phase {
        case notEnrolled
        case waitingForMac
        case idle
        case request(ApprovalModel)
        case result(String)
    }

    var phase: Phase = .notEnrolled
    var error: String?
    private(set) var enrolment: Enrolment?

    init() {
        enrolment = Enrolment.load()
        if enrolment != nil { phase = .idle }
    }

    func enrol(_ line: String, node: NodeSettings?, authKey: String?) async {
        error = nil
        do {
            let e = try await Client.enrol(line, node: node, authKey: authKey)
            try e.save()
            enrolment = e
            phase = .waitingForMac
        } catch {
            self.error = error.localizedDescription
        }
    }

    func forget() {
        Enrolment.forget()
        enrolment = nil
        phase = .notEnrolled
    }

    /// Asks the daemon twice a second while no request is open.
    func poll() async {
        while !Task.isCancelled {
            if let enrolment, canPoll {
                do {
                    if let (offer, hash) = try await Client.pending(enrolment) {
                        phase = .request(ApprovalModel(offer: offer, hash: hash) { [weak self] binding, reason in
                            let reply = try await Client.decide(enrolment, binding, reason: reason)
                            self?.phase = .result(Self.text(reply))
                        })
                    } else if case .waitingForMac = phase {
                        phase = .idle
                    }
                    error = nil
                } catch ClientError.daemon {
                    // Not confirmed at the Mac yet.
                } catch {
                    self.error = error.localizedDescription
                }
            }
            try? await Task.sleep(for: .milliseconds(500))
        }
    }

    private var canPoll: Bool {
        switch phase {
        case .waitingForMac, .idle: return true
        default: return false
        }
    }

    private static func text(_ r: DecisionReply) -> String {
        guard r.decision == "approve" else { return "The daemon recorded: rejected." }
        return "The daemon recorded: approved, \(Texts.credentials(r.credentials)), \(Texts.duration(r.lifetimeSeconds))."
    }
}
