// The bytes on the wire against messages that the daemon side made
// (device-app/teststub, TestVectors).
import CryptoKit
import Foundation
import Testing
@testable import DeviceApp

private final class BundleMarker {}

struct Vectors: Decodable {
    struct NamedOffer: Decodable {
        let name: String
        let signed: Signed
        let viewHash: String
    }
    let daemonPub, devicePub, devicePlainPub, proof, receiptSignature: Data
    let daemonFingerprint, device, code: String
    let offers: [NamedOffer]

    /// The receipt of the daemon with the bytes as Go writes them. The file has
    /// only its signature: the secret scan takes the public keys in it for secrets.
    var receipt: Signed {
        let text = #"{"v":1,"daemon_key":"\#(daemonPub.base64EncodedString())","key":"\#(Wire.fingerprint(devicePub))","#
            + #""plain_key":"\#(Wire.fingerprint(devicePlainPub))","device":"\#(device)"}"#
        return Signed(payload: Data(text.utf8), signature: receiptSignature)
    }

    static func load() throws -> Vectors {
        let url = try #require(Bundle(for: BundleMarker.self).url(forResource: "vectors", withExtension: "json"))
        return try Wire.decode(Vectors.self, Data(contentsOf: url))
    }
}

struct WireTests {
    let vectors: Vectors
    init() throws { vectors = try Vectors.load() }

    @Test func fingerprintsMatchTheDaemon() {
        #expect(Wire.fingerprint(vectors.daemonPub) == vectors.daemonFingerprint)
        #expect(Wire.deviceFingerprint(key: vectors.devicePub, plainKey: vectors.devicePlainPub) == vectors.device)
    }

    // T75 (part of the app): the proof over both keys.
    @Test func enrolProofMatchesTheDaemon() throws {
        let code = try #require(Wire.base32(vectors.code))
        #expect(code.count == 16)
        #expect(Wire.enrolProof(code: code, key: vectors.devicePub, plainKey: vectors.devicePlainPub) == vectors.proof)
        #expect(Wire.enrolProof(code: code, key: vectors.devicePlainPub, plainKey: vectors.devicePub) != vectors.proof)
        #expect(Wire.verify(vectors.receipt, domain: Domain.enrol, key: vectors.daemonPub))
    }

    // T83, step 1: the signed request and the hash of the shown facts.
    @Test func offersOfTheDaemonVerify() throws {
        for vector in vectors.offers {
            #expect(Wire.verify(vector.signed, domain: Domain.offer, key: vectors.daemonPub))
            #expect(Wire.hash(vector.signed.payload) == vector.viewHash)
            let offer = try Wire.decodeStrict(Offer.self, vector.signed.payload)
            #expect(offer.isValid(for: vectors.device))
            #expect((offer.facts.command != nil) == (vector.name == "command"))
            #expect((offer.facts.existingGrant != nil) == (vector.name == "deviation"))
            #expect(offer.facts.credentials.count == 2)
        }
    }

    // T83, step 2: each changed byte breaks the signature. Another domain too.
    @Test func changedOffersDoNotVerify() throws {
        let signed = try #require(vectors.offers.first).signed
        var payload = signed.payload
        payload[payload.count / 2] ^= 1
        #expect(!Wire.verify(Signed(payload: payload, signature: signed.signature), domain: Domain.offer, key: vectors.daemonPub))
        #expect(!Wire.verify(signed, domain: Domain.approval, key: vectors.daemonPub))
        #expect(!Wire.verify(signed, domain: Domain.offer, key: P256.Signing.PrivateKey().publicKey.x963Representation))
    }

    /// The human signs the hash of all bytes, so the app must know each field.
    @Test func strictDecodingRefusesAnUnknownField() throws {
        let payload = try #require(vectors.offers.first).signed.payload
        let text = String(decoding: payload, as: UTF8.self)
        for (field, value) in [("\"world\":", "\"extra\":1,\"world\":"), ("\"v\":1", "\"v\":1,\"note\":\"x\"")] {
            let changed = text.replacingOccurrences(of: field, with: value)
            #expect(changed != text)
            #expect(throws: WireError.unknownField) { try Wire.decodeStrict(Offer.self, Data(changed.utf8)) }
        }
    }

    /// The table of the fields on the page of the protocol. A missing field or
    /// null is no valid request, except for the optional ones.
    @Test func eachRequiredFieldIsNecessary() throws {
        let offer = FakeDaemon().offer(command: true, lifetimes: [])
        let data = try Wire.encode(offer)
        #expect(try Wire.decodeStrict(Offer.self, data) == offer, "an empty list is valid")
        let required: [(path: [String], names: [String])] = [
            (["facts"], ["project", "environment", "session_id", "credentials", "lifetimes", "world", "vm_name"]),
            (["facts", "credentials"], ["id", "vault", "title", "field", "environment"]),
            (["facts", "command"], ["program", "args", "directory", "binding"]),
            (["claims"], ["session_name", "agent", "task", "reason"]),
        ]
        for (path, names) in required {
            for name in names {
                for empty in [nil, NSNull()] as [Any?] {
                    let object = Self.change(try JSONSerialization.jsonObject(with: data), path[...], name, empty)
                    let changed = try JSONSerialization.data(withJSONObject: object)
                    #expect(throws: (any Error).self, "\(path) \(name)") { try Wire.decodeStrict(Offer.self, changed) }
                }
            }
        }
    }

    private static func change(_ value: Any, _ path: ArraySlice<String>, _ name: String, _ new: Any?) -> Any {
        if let list = value as? [Any] { return list.map { change($0, path, name, new) } }
        guard var object = value as? [String: Any] else { return value }
        if let key = path.first {
            object[key] = object[key].map { change($0, path.dropFirst(), name, new) }
        } else {
            object[name] = new
        }
        return object
    }

    /// The daemon never sends these empty. The card would have a gap there.
    @Test func anEmptyNameIsNoValidRequest() throws {
        let daemon = FakeDaemon()
        let good = daemon.offer()
        #expect(good.isValid(for: good.device))
        for name in ["project", "environment", "session_id"] {
            let object = Self.change(try JSONSerialization.jsonObject(with: Wire.encode(good)), ["facts"], name, "")
            let offer = try Wire.decodeStrict(Offer.self, JSONSerialization.data(withJSONObject: object))
            #expect(!offer.isValid(for: offer.device), "\(name)")
        }
    }

    /// The grant can end while the request waits.
    @Test func aGrantThatEndedIsNoReasonToRefuse() {
        let offer = FakeDaemon().offer(grant: ExistingGrant(itemCount: 1, vaults: ["beispiel.app.k8s-dev"], expiresAt: 900))
        #expect(offer.facts.existingGrant!.expiresAt < offer.issuedAt)
        #expect(offer.isValid(for: offer.device))
    }

    @Test(arguments: ["rejected", "invalid_request", "not_found", "decided", "expired", "unavailable"])
    func eachCodeHasAMeaning(code: String) {
        #expect(Refusal(code: code) != .unknown)
    }

    /// The enrolment has no code of its own.
    @Test func theOldCodeOfTheEnrolmentIsGone() {
        #expect(Refusal(code: "enrolment_closed") == .unknown)
    }

    @Test func base32RefusesOtherCharacters() {
        #expect(Wire.base32("mzxw6") == Data("foo".utf8))
        #expect(Wire.base32("MZXW1") == nil)
        #expect(Wire.base32("MZ W6") == nil)
    }
}

struct DisplayTextTests {
    @Test(arguments: [
        ("plain-word", "plain-word"), ("", "''"), ("two words", "'two words'"), ("it's", "'it'\\''s'"),
        ("a\nb", "$'a\\nb'"), ("a\u{202E}b", "$'a\\U0000202Eb'"), ("a\u{00A0}b", "$'a\\U000000A0b'"),
        ("a\u{1B}[0m'", "$'a\\U0000001B[0m\\''"),
    ])
    func shellWordLosesNothing(word: String, shown: String) {
        #expect(DisplayText.shellWord(word) == shown)
    }

    @Test func cleanShowsHiddenCharacters() {
        #expect(DisplayText.clean("a\u{202E}b\nc\u{7}") == "a\u{FFFD}b c\u{FFFD}")
    }

    @Test func durations() {
        #expect([45, 900, 5400, 14400].map { DisplayText.duration($0) } == ["45 s", "15 min", "1 h 30 min", "4 h"])
    }
}
