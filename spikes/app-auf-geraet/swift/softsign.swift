// Makes testdata/cryptokit.json: a decision signed by CryptoKit with a
// SOFTWARE key in memory. No Secure Enclave, no keychain, no Touch ID.
// P256.Signing and SecureEnclave.P256.Signing return the same signature type.
// Run: swift swift/softsign.swift > testdata/cryptokit.json
import CryptoKit
import Foundation

struct Binding: Encodable {
    let v = 1
    let request_id = "req-1"
    let view_hash = String(repeating: "ab", count: 32)
    let decision = "approve"
    let scope = ["beispiel.app.k8s-dev/datenbank-dev/password"]
    let expires_at = 1_797_069_662
    let nonce = "bm9uY2UtYmVpc3BpZWw"
    let device: String
}

let key = P256.Signing.PrivateKey()
let pub = key.publicKey.x963Representation
let fp = SHA256.hash(data: pub).prefix(16).map { String(format: "%02x", $0) }.joined()
let payload = try JSONEncoder().encode(Binding(device: fp))
let sig = try key.signature(for: Data("a38-approval-v1\n".utf8) + payload)
func hex(_ d: Data) -> String { d.map { String(format: "%02x", $0) }.joined() }
let out = [
    "public_x963_hex": hex(pub),
    "payload_hex": hex(payload),
    "signature_hex": hex(sig.derRepresentation),
]
let enc = JSONEncoder()
enc.outputFormatting = [.prettyPrinted, .sortedKeys]
print(String(decoding: try enc.encode(out), as: UTF8.self))
