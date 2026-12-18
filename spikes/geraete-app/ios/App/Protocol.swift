// The messages between the app and the daemon stub. The names follow the Go
// side (signing.go, broker.go, enrol.go).
import CryptoKit
import Foundation

enum Domain {
    static let offer = "a38-offer-v1\n"
    static let decision = "a38-approval-v1\n"
    static let reject = "a38-reject-v1\n"
    static let fetch = "a38-fetch-v1\n"
    static let enrol = "a38-enrol-v1\n"
}

/// The receiver checks the exact bytes of `payload`. No side encodes a
/// message again, because Go and Swift write the same JSON differently.
struct Signed: Codable, Sendable {
    let payload: Data
    let signature: Data  // ASN.1 DER
}

struct Credential: Codable, Identifiable, Sendable, Hashable {
    let id, vault, title, field: String
    let variable: String?
}

struct Command: Codable, Sendable {
    let program: String
    let args: [String]
    let directory: String
    let binding: String
}

struct Facts: Codable, Sendable {
    let world, vmName, project, environment, sessionId: String
    let credentials: [Credential]
    let command: Command?
    let lifetimes: [Int64]
}

struct Claims: Codable, Sendable {
    let sessionName, agent, task, reason: String
}

struct Offer: Codable, Sendable {
    let v: Int
    let device, requestId: String
    let facts: Facts
    let claims: Claims
    let issuedAt, expiresAt: Int64
    let nonce: String
}

struct Binding38: Codable, Sendable {
    let v: Int
    let requestId, viewHash, decision: String
    let scope: [String]
    let lifetimeSeconds, expiresAt: Int64
    let nonce, device: String
}

struct Fetch: Codable, Sendable {
    let device: String
    let time: Int64
}

struct EnrolPayload: Codable, Sendable {
    let url, code, fingerprint: String
}

struct EnrolRequest: Codable, Sendable {
    let name: String
    let key, plainKey, proof: Data
}

struct EnrolReceipt: Codable, Sendable {
    let daemonKey: Data
    let device, plainKey: String
}

struct DecisionReply: Codable, Sendable {
    let decision: String
    let credentials: Int
    let lifetimeSeconds: Int64
}

enum Wire {
    static func encode(_ value: some Encodable) throws -> Data {
        let e = JSONEncoder()
        e.keyEncodingStrategy = .convertToSnakeCase
        return try e.encode(value)
    }

    static func decode<T: Decodable>(_ type: T.Type, _ data: Data) throws -> T {
        let d = JSONDecoder()
        d.keyDecodingStrategy = .convertFromSnakeCase
        return try d.decode(type, from: data)
    }

    static func hex(_ bytes: some Sequence<UInt8>) -> String {
        bytes.map { String(format: "%02x", $0) }.joined()
    }

    /// SHA-256 over the X9.63 form of a key, first 16 bytes.
    static func fingerprint(_ key: Data) -> String { hex(SHA256.hash(data: key).prefix(16)) }

    static func hash(_ payload: Data) -> String { hex(SHA256.hash(data: payload)) }

    static func verify(_ s: Signed, domain: String, key: Data) -> Bool {
        guard let pub = try? P256.Signing.PublicKey(x963Representation: key),
              let sig = try? P256.Signing.ECDSASignature(derRepresentation: s.signature) else { return false }
        return pub.isValidSignature(sig, for: Data(domain.utf8) + s.payload)
    }

    /// RFC 4648 base32 without padding, for the code of the enrolment.
    static func base32(_ text: String) -> Data? {
        let alphabet = Array("ABCDEFGHIJKLMNOPQRSTUVWXYZ234567")
        var out = Data(), buffer = 0, bits = 0
        for c in text.uppercased() {
            guard let v = alphabet.firstIndex(of: c) else { return nil }
            buffer = (buffer << 5 | v) & 0xFFF
            bits += 5
            if bits >= 8 {
                bits -= 8
                out.append(UInt8(buffer >> bits & 0xFF))
            }
        }
        return out
    }
}
