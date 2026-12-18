// The messages between the app and the daemon, and the checks on their bytes.
//
// The daemon sets the format: docs/reference/87-protokoll-des-geraets.md
// (issue 223). This file is the only one that knows names of fields, paths,
// domains and codes.
import CryptoKit
import Foundation

/// Separates the signatures from each other and from any other use of a key.
enum Domain {
    static let offer = "a38-offer-v1\n"
    static let approval = "a38-approval-v1\n"
    static let reject = "a38-reject-v1\n"
    static let fetch = "a38-fetch-v1\n"
    static let enrol = "a38-enrol-v1\n"
}

enum Path {
    static let enrol = "v1/enrol"
    static let challenge = "v1/challenge"
    static let pending = "v1/pending"
    static func decision(_ id: String) -> String { "v1/requests/\(id)/decision" }
}

/// Why the daemon refused a message. `rejected` does not tell the reason: an
/// unconfirmed device, a removed one and a wrong binding get the same code.
enum Refusal: Equatable, Sendable {
    case rejected, enrolmentClosed, invalidRequest, notFound, decided, expired, unavailable, unknown

    init(code: String?) {
        switch code {
        case "rejected": self = .rejected
        case "enrolment_closed": self = .enrolmentClosed
        case "invalid_request": self = .invalidRequest
        case "not_found": self = .notFound
        case "decided": self = .decided
        case "expired": self = .expired
        case "unavailable": self = .unavailable
        default: self = .unknown
        }
    }
}

struct ErrorReply: Codable, Sendable { let error: String }

/// A message with a signature over the domain and the exact bytes of
/// `payload`. No side encodes a message again: Go and Swift write the same
/// JSON differently.
struct Signed: Codable, Sendable {
    let payload: Data
    let signature: Data  // ASN.1 DER
}

/// One credential of a request. It never holds a value.
struct Credential: Codable, Identifiable, Sendable, Hashable {
    let id: String
    /// The 1Password account of the vault, or nil (as on the Mac).
    let account: String?
    let vault, title, field: String
    let environment: String?
    /// The variables that get the value. Only a command has them.
    let variables: [String]?
    let deviation: Deviation?
}

/// How a credential goes beyond the grant that the session already has.
enum Deviation: String, Codable, Sendable {
    case newItem = "new_item"
    case newVault = "new_vault"
}

struct ExistingGrant: Codable, Sendable, Equatable {
    let itemCount: Int
    let vaults: [String]
    let expiresAt: Int64
}

struct Command: Codable, Sendable, Equatable {
    let program: String
    let args: [String]
    let directory: String
    /// "none", "program" or "command".
    let binding: String
}

/// What the daemon checked itself.
struct Facts: Codable, Sendable, Equatable {
    /// An empty `vmName` is a local process. Then `process` and `cwd` name it.
    let world, vmName: String
    let nodeId: String?
    let tags: [String]?
    let process, cwd: String?
    let project, environment, sessionId: String
    let credentials: [Credential]
    let command: Command?
    /// The offered lifetimes in seconds, longest first. Empty: one time.
    let lifetimes: [Int64]
    let existingGrant: ExistingGrant?

    /// Each environment of the request, the most critical one first. The
    /// credentials can name others than the request as a whole.
    var environments: [String] {
        func rank(_ name: String) -> Int { name == "dev" ? 2 : name == "test" ? 1 : 0 }
        return Set([environment] + credentials.compactMap(\.environment)).sorted { (rank($0), $0) < (rank($1), $1) }
    }
}

/// The daemon leaves out an empty list.
extension KeyedDecodingContainer {
    func decode(_ type: [Int64].Type, forKey key: Key) throws -> [Int64] { try decodeIfPresent(type, forKey: key) ?? [] }
    func decode(_ type: [String].Type, forKey key: Key) throws -> [String] { try decodeIfPresent(type, forKey: key) ?? [] }
}

/// What the agent says. Nobody checked it.
struct Claims: Codable, Sendable, Equatable {
    let sessionName, agent, task, reason: String
}

/// The request, signed by the daemon for one device.
struct Offer: Codable, Sendable, Equatable {
    let v: Int
    let device, requestId: String
    let facts: Facts
    let claims: Claims
    let issuedAt, expiresAt: Int64
    let nonce: String

    /// Two answers for one request differ only in `issuedAt` and `nonce`.
    func showsTheSame(as other: Offer) -> Bool {
        device == other.device && requestId == other.requestId && facts == other.facts && claims == other.claims
            && expiresAt == other.expiresAt
    }
}

/// The decision, signed by the device for one offer.
struct Decision: Codable, Sendable, Equatable {
    enum Kind: String, Codable, Sendable { case approve, deny }

    let v: Int
    let requestId, viewHash: String
    let decision: Kind
    let scope: [String]
    let lifetimeSeconds, expiresAt: Int64
    let nonce, device: String
}

/// A random value of the daemon. It is valid for one fetch.
struct Challenge: Codable, Sendable {
    let challenge: String
}

struct Fetch: Codable, Sendable {
    let v: Int
    let device, challenge: String
}

/// The content of the QR code at the Mac. It does not cross the network.
struct EnrolPayload: Codable, Sendable {
    let v: Int
    let url, code, fingerprint: String
    /// The one-time key to join the tailnet. With it the app uses its own
    /// node. The app never stores it and never shows it.
    let authKey: String?
    /// Another control server. The daemon never sends it; only the test tailnet
    /// of the simulator uses it.
    let controlUrl: String?
}

struct EnrolRequest: Codable, Sendable {
    let key, plainKey, proof: Data
}

struct EnrolReceipt: Codable, Sendable {
    let v: Int
    let daemonKey: Data
    /// The fingerprints of the two keys, and the one of both that the human
    /// compares.
    let key, plainKey, device: String
}

struct DecisionReply: Codable, Sendable {
    let decision: Decision.Kind
    let credentials: Int
    let lifetimeSeconds: Int64
}

enum WireError: Error, Equatable {
    /// The message has a field that this app does not know.
    case unknownField
}

enum Wire {
    static func encode(_ value: some Encodable) throws -> Data {
        let encoder = JSONEncoder()
        encoder.keyEncodingStrategy = .convertToSnakeCase
        return try encoder.encode(value)
    }

    static func decode<T: Decodable>(_ type: T.Type, _ data: Data) throws -> T {
        let decoder = JSONDecoder()
        decoder.keyDecodingStrategy = .convertFromSnakeCase
        return try decoder.decode(type, from: data)
    }

    /// Decodes a message and refuses a field that the app does not know. The
    /// human signs the hash of all bytes, so the app must not hide a part.
    static func decodeStrict<T: Codable>(_ type: T.Type, _ data: Data) throws -> T {
        let value = try decode(type, data)
        let got = try JSONSerialization.jsonObject(with: data)
        let known = try JSONSerialization.jsonObject(with: encode(value))
        guard covers(known, got) else { throw WireError.unknownField }
        return value
    }

    private static func covers(_ known: Any, _ got: Any) -> Bool {
        if let got = got as? [String: Any] {
            guard let known = known as? [String: Any] else { return false }
            return got.allSatisfy { key, value in known[key].map { covers($0, value) } ?? false }
        }
        if let got = got as? [Any] {
            guard let known = known as? [Any], known.count == got.count else { return false }
            return zip(known, got).allSatisfy(covers)
        }
        // An empty list can come as null. It holds nothing to show.
        return got is NSNull || (known as? NSObject) == (got as? NSObject)
    }

    static func hex(_ bytes: some Sequence<UInt8>) -> String {
        bytes.map { String(format: "%02x", $0) }.joined()
    }

    /// Names a public key in X9.63 form: SHA-256, first 16 bytes.
    static func fingerprint(_ key: Data) -> String { hex(SHA256.hash(data: key).prefix(16)) }

    /// Names a device. It covers both public keys. Each has the fixed length of
    /// 65 bytes, so their order is clear.
    static func deviceFingerprint(key: Data, plainKey: Data) -> String { fingerprint(key + plainKey) }

    /// The hash of the shown facts: SHA-256 over the signed bytes.
    static func hash(_ payload: Data) -> String { hex(SHA256.hash(data: payload)) }

    static func verify(_ message: Signed, domain: String, key: Data) -> Bool {
        guard let key = try? P256.Signing.PublicKey(x963Representation: key),
              let signature = try? P256.Signing.ECDSASignature(derRepresentation: message.signature)
        else { return false }
        return key.isValidSignature(signature, for: Data(domain.utf8) + message.payload)
    }

    /// Proves that the app knows the one-time code. The code itself never
    /// crosses the network. Both keys have a fixed length of 65 bytes.
    static func enrolProof(code: Data, key: Data, plainKey: Data) -> Data {
        Data(HMAC<SHA256>.authenticationCode(
            for: Data(Domain.enrol.utf8) + key + plainKey, using: SymmetricKey(data: code)))
    }

    /// RFC 4648 base32 without padding.
    static func base32(_ text: String) -> Data? {
        let alphabet = Array("ABCDEFGHIJKLMNOPQRSTUVWXYZ234567")
        var out = Data()
        var buffer = 0
        var bits = 0
        for character in text.uppercased() {
            guard let value = alphabet.firstIndex(of: character) else { return nil }
            buffer = (buffer << 5 | value) & 0xFFF
            bits += 5
            if bits >= 8 {
                bits -= 8
                out.append(UInt8(buffer >> bits & 0xFF))
            }
        }
        return out
    }
}
