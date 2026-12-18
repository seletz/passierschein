// The three calls to the daemon: enrol, fetch, decide. The app trusts only
// what the pinned key of the daemon signed.
import Foundation

/// The daemon answered with an error. The stub sends only a text; this is
/// the one place that gives the texts a meaning (an assumption, issue 223).
enum Refusal: Equatable, Sendable {
    case unknownDevice, expired, decided
    case other(String)

    init(_ text: String) {
        switch text {
        case "unknown or unconfirmed device key": self = .unknownDevice
        case "offer expired": self = .expired
        case "request already decided": self = .decided
        default: self = .other(String(DisplayText.clean(text).prefix(120)))
        }
    }
}

enum ClientError: Error, Equatable {
    case refused(Refusal)
    /// No valid signature of the pinned daemon for this device.
    case badOffer
    case foreignDaemon
}

struct DaemonClient: Sendable {
    let transport: any Transport
    let keys: any DeviceKeys
    let daemonKey: Data

    private static func call(_ transport: any Transport, _ path: String, _ body: Data) async throws -> (status: Int, body: Data) {
        let reply = try await transport.post(path, body)
        guard (200..<300).contains(reply.status) else {
            let text = (try? Wire.decode([String: String].self, reply.body))?["error"]
            throw ClientError.refused(Refusal(text ?? "HTTP \(reply.status)"))
        }
        return reply
    }

    /// Sends both public keys and the proof of the code. Returns the key of
    /// the daemon after the check against the fingerprint of the QR code.
    static func enrol(_ payload: EnrolPayload, code: Data, name: String, keys: any DeviceKeys,
                      over transport: any Transport) async throws -> Data {
        let request = EnrolRequest(
            name: name, key: keys.approvalPublic, plainKey: keys.plainPublic,
            proof: Wire.enrolProof(code: code, key: keys.approvalPublic, plainKey: keys.plainPublic))
        let signed = try Wire.decode(Signed.self, try await call(transport, "v1/enrol", Wire.encode(request)).body)
        let receipt = try Wire.decode(EnrolReceipt.self, signed.payload)
        guard Wire.fingerprint(receipt.daemonKey) == payload.fingerprint,
              Wire.verify(signed, domain: Domain.enrol, key: receipt.daemonKey),
              receipt.device == keys.fingerprint,
              receipt.plainKey == Wire.fingerprint(keys.plainPublic)
        else { throw ClientError.foreignDaemon }
        return receipt.daemonKey
    }

    /// Gets the waiting request and the hash of its signed bytes, or nil.
    func pending(now: Date = Date()) async throws -> (offer: Offer, hash: String)? {
        let fetch = try Wire.encode(Fetch(device: keys.fingerprint, time: Int64(now.timeIntervalSince1970)))
        let signed = Signed(payload: fetch, signature: try await keys.signPlain(.fetch, fetch))
        let reply = try await Self.call(transport, "v1/devices/\(keys.fingerprint)/pending", Wire.encode(signed))
        if reply.status == 204 { return nil }
        guard let message = try? Wire.decode(Signed.self, reply.body),
              Wire.verify(message, domain: Domain.offer, key: daemonKey),
              let offer = try? Wire.decodeStrict(Offer.self, message.payload),
              offer.isValid(for: keys.fingerprint)
        else { throw ClientError.badOffer }
        return (offer, Wire.hash(message.payload))
    }

    /// Signs a decision. Only an approval uses the key with biometry.
    func sign(_ decision: Decision, reason: String) async throws -> Signed {
        let payload = try Wire.encode(decision)
        let signature = switch decision.decision {
        case .approve: try await keys.signApproval(payload, reason: reason)
        case .deny: try await keys.signPlain(.reject, payload)
        }
        return Signed(payload: payload, signature: signature)
    }

    func send(_ decision: Signed, requestID: String) async throws -> DecisionReply {
        let path = "v1/devices/\(keys.fingerprint)/requests/\(requestID)/decision"
        return try Wire.decode(DecisionReply.self, try await Self.call(transport, path, Wire.encode(decision)).body)
    }
}

extension Offer {
    /// The rules that the card depends on. The signature is checked before.
    func isValid(for device: String) -> Bool {
        let ids = facts.credentials.map(\.id)
        return v == 1 && self.device == device && issuedAt < expiresAt
            && !ids.isEmpty && Set(ids).count == ids.count
            && facts.lifetimes.allSatisfy { $0 > 0 }
            && facts.credentials.allSatisfy { ($0.variable == nil) == (facts.command == nil) }
            // The ID is a part of the path.
            && !requestId.isEmpty && requestId.utf8.allSatisfy { c in
                (0x30...0x39).contains(c) || (0x41...0x5A).contains(c) || (0x61...0x7A).contains(c) || c == 0x2D || c == 0x5F
            }
    }
}
