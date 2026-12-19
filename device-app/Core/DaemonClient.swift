// The three calls to the daemon: enrol, fetch, decide. The app trusts only
// what the pinned key of the daemon signed.
import Foundation

enum ClientError: Error, Equatable {
    case refused(Refusal)
    /// No valid signature of the pinned daemon for this device.
    case badOffer
    case foreignDaemon
    /// The daemon knows this device, but it refuses a signed fetch two times.
    case notAccepted
}

struct DaemonClient: Sendable {
    let transport: any Transport
    let keys: any DeviceKeys
    let daemonKey: Data

    private static func call(_ transport: any Transport, _ path: String, _ body: Data) async throws -> (status: Int, body: Data) {
        let reply = try await transport.post(path, body)
        guard (200..<300).contains(reply.status) else {
            throw ClientError.refused(Refusal(code: (try? Wire.decode(ErrorReply.self, reply.body))?.error))
        }
        return reply
    }

    /// Sends both public keys and the proof of the code. Returns the key of
    /// the daemon after the check against the fingerprint of the QR code.
    static func enrol(_ payload: EnrolPayload, code: Data, keys: any DeviceKeys,
                      over transport: any Transport) async throws -> Data {
        let request = EnrolRequest(
            key: keys.approvalPublic, plainKey: keys.plainPublic,
            proof: Wire.enrolProof(code: code, key: keys.approvalPublic, plainKey: keys.plainPublic))
        let signed = try Wire.decode(Signed.self, try await call(transport, Path.enrol, Wire.encode(request)).body)
        let receipt = try Wire.decode(EnrolReceipt.self, signed.payload)
        guard Wire.fingerprint(receipt.daemonKey) == payload.fingerprint,
              Wire.verify(signed, domain: Domain.enrol, key: receipt.daemonKey),
              receipt.device == keys.fingerprint,
              receipt.key == Wire.fingerprint(keys.approvalPublic),
              receipt.plainKey == Wire.fingerprint(keys.plainPublic)
        else { throw ClientError.foreignDaemon }
        return receipt.daemonKey
    }

    /// Gets the waiting request and the hash of its signed bytes, or nil.
    func pending() async throws -> (offer: Offer, hash: String)? {
        let reply: (status: Int, body: Data)
        // A device that the daemon does not know fails here.
        let first = try await challenge()
        do {
            reply = try await fetch(first)
        } catch ClientError.refused(.rejected) {
            // The random value can be too old, for example after a pause of the
            // app. With a new one the daemon still knows the device, and a
            // second refusal is about the signature.
            let second = try await challenge()
            do { reply = try await fetch(second) } catch ClientError.refused(.rejected) { throw ClientError.notAccepted }
        }
        if reply.status == 204 { return nil }
        guard let message = try? Wire.decode(Signed.self, reply.body),
              Wire.verify(message, domain: Domain.offer, key: daemonKey),
              let offer = try? Wire.decodeStrict(Offer.self, message.payload),
              offer.isValid(for: keys.fingerprint)
        else { throw ClientError.badOffer }
        return (offer, Wire.hash(message.payload))
    }

    /// Gets a fresh random value. The daemon gives one only to a confirmed
    /// device. The answer has no signature, so it proves nothing.
    private func challenge() async throws -> Challenge {
        try Wire.decode(Challenge.self, try await Self.call(transport, Path.challenge, Data("{}".utf8)).body)
    }

    /// Signs the random value. The clock of the device does not count.
    private func fetch(_ fresh: Challenge) async throws -> (status: Int, body: Data) {
        let fetch = try Wire.encode(Fetch(v: 1, device: keys.fingerprint, challenge: fresh.challenge))
        let signed = Signed(payload: fetch, signature: try await keys.signPlain(.fetch, fetch))
        return try await Self.call(transport, Path.pending, Wire.encode(signed))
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
        return try Wire.decode(DecisionReply.self, try await Self.call(transport, Path.decision(requestID), Wire.encode(decision)).body)
    }
}

extension Offer {
    /// The rules that the card depends on. The signature is checked before.
    func isValid(for device: String) -> Bool {
        let ids = facts.credentials.map(\.id)
        // An older daemon can send equal times in the last second. Such a
        // request is genuine, and the card treats it as expired.
        return v == 1 && self.device == device && issuedAt <= expiresAt
            && !facts.project.isEmpty && !facts.environment.isEmpty && !facts.sessionId.isEmpty
            && !ids.isEmpty && Set(ids).count == ids.count
            && facts.lifetimes.allSatisfy { $0 > 0 }
            // The ID is a part of the path.
            && !requestId.isEmpty && requestId.utf8.allSatisfy { c in
                (0x30...0x39).contains(c) || (0x41...0x5A).contains(c) || (0x61...0x7A).contains(c) || c == 0x2D || c == 0x5F
            }
    }
}
