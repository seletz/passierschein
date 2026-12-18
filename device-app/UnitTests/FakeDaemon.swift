// A daemon in the test process: it signs offers with a software key and
// records what the app sends.
import CryptoKit
import Foundation
@testable import DeviceApp

final class FakeDaemon: @unchecked Sendable {
    private let lock = NSLock()
    private let signer: P256.Signing.PrivateKey
    let code = Data((0..<16).map { UInt8($0) })
    private(set) var devicePublic = Data()
    private(set) var plainPublic = Data()
    private var _waiting: Offer?
    private var _decisions: [(path: String, message: Signed)] = []
    private var _opened = 0
    private var _closed = 0
    private var _answer: (@Sendable (String) throws -> (status: Int, body: Data)?)?
    private var _bodies: [Data] = []
    private var _lastOfferHash = ""

    init(signer: P256.Signing.PrivateKey = .init()) { self.signer = signer }

    var publicKey: Data { signer.publicKey.x963Representation }
    /// The request that waits, or nil.
    var waiting: Offer? {
        get { lock.withLock { _waiting } }
        set { lock.withLock { _waiting = newValue } }
    }
    /// Replaces the answer to a path: an error, or a status and a body.
    var answer: (@Sendable (String) throws -> (status: Int, body: Data)?)? {
        get { lock.withLock { _answer } }
        set { lock.withLock { _answer = newValue } }
    }
    var decisions: [(path: String, message: Signed)] { lock.withLock { _decisions } }
    var opened: Int { lock.withLock { _opened } }
    var closed: Int { lock.withLock { _closed } }
    /// The hash of the bytes of the last signed offer.
    var lastOfferHash: String { lock.withLock { _lastOfferHash } }
    var bodies: [Data] { lock.withLock { _bodies } }

    func line(authKey: String? = nil, fingerprint: String? = nil) -> String {
        var fields = ["url": "http://127.0.0.1:1", "code": "AAAQEAYEAUDAOCAJBIFQYDIOB4",
                      "fingerprint": fingerprint ?? Wire.fingerprint(publicKey)]
        fields["auth_key"] = authKey
        return String(decoding: try! JSONEncoder().encode(fields), as: UTF8.self)
    }

    func sign(_ value: some Encodable, _ domain: String) -> Signed {
        let payload = try! Wire.encode(value)
        return Signed(payload: payload, signature: try! signer.signature(for: Data(domain.utf8) + payload).derRepresentation)
    }

    static func refusal(_ text: String, status: Int = 409) -> (status: Int, body: Data) {
        (status, try! JSONEncoder().encode(["error": text]))
    }

    func receive(_ path: String, _ body: Data) throws -> (status: Int, body: Data) {
        lock.withLock { _bodies.append(body) }
        if let answer = try answer?(path) { return answer }
        if path == "v1/enrol" {
            let request = try Wire.decode(EnrolRequest.self, body)
            guard request.proof == Wire.enrolProof(code: code, key: request.key, plainKey: request.plainKey) else {
                return Self.refusal("proof of the code does not match", status: 403)
            }
            lock.withLock { (devicePublic, plainPublic) = (request.key, request.plainKey) }
            let receipt = EnrolReceipt(daemonKey: publicKey, device: Wire.fingerprint(request.key),
                                       plainKey: Wire.fingerprint(request.plainKey))
            return (200, try Wire.encode(sign(receipt, Domain.enrol)))
        }
        let message = try Wire.decode(Signed.self, body)
        if path.hasSuffix("/pending") {
            guard Wire.verify(message, domain: Domain.fetch, key: plainPublic) else {
                return Self.refusal("signature does not verify", status: 403)
            }
            guard let waiting else { return (204, Data()) }
            let offer = sign(waiting, Domain.offer)
            lock.withLock { _lastOfferHash = Wire.hash(offer.payload) }
            return (200, try Wire.encode(offer))
        }
        lock.withLock { _decisions.append((path, message)) }
        let decision = try Wire.decode(Decision.self, message.payload)
        waiting = nil
        return (200, try Wire.encode(DecisionReply(decision: decision.decision, credentials: decision.scope.count,
                                                   lifetimeSeconds: decision.lifetimeSeconds)))
    }

    func offer(id: String = "req-1", device: String? = nil, command: Bool = false, seconds: Int64 = 120,
               nonce: String = "n-1", credentials: Int = 2, lifetimes: [Int64] = [14400, 7200, 900]) -> Offer {
        Offer(v: 1, device: device ?? Wire.fingerprint(devicePublic), requestId: id,
              facts: Facts(world: "welt-a", vmName: "vm-beispiel-1", project: "beispielprojekt", environment: "dev",
                           sessionId: "s-1",
                           credentials: (1...credentials).map {
                               Credential(id: "c\($0)", account: nil, vault: "beispiel.app.k8s-dev", title: "datenbank-dev",
                                          field: "field-\($0)", variable: command ? "VAR_\($0)" : nil)
                           },
                           command: command ? Command(program: "/usr/bin/psql", args: [], directory: "/", binding: "command") : nil,
                           lifetimes: lifetimes),
              claims: Claims(sessionName: "beispiel", agent: "coding-agent", task: "t", reason: "r"),
              issuedAt: 1000, expiresAt: 1000 + seconds, nonce: nonce)
    }

    fileprivate func countOpen() { lock.withLock { _opened += 1 } }
    fileprivate func countClose() { lock.withLock { _closed += 1 } }
}

struct FakeTransport: Transport {
    let daemon: FakeDaemon
    var openHangs = false
    var closeHangs = false

    func open() async throws {
        daemon.countOpen()
        if openHangs { await Self.hang() }
    }
    func post(_ path: String, _ body: Data) async throws -> (status: Int, body: Data) { try daemon.receive(path, body) }
    func close() async {
        daemon.countClose()
        if closeHangs { await Self.hang() }
    }

    /// Ignores the cancellation, as the node of Tailscale does.
    private static func hang() async {
        await withCheckedContinuation { done in
            DispatchQueue.global().asyncAfter(deadline: .now() + 5) { done.resume() }
        }
    }
}

/// A clock that the test moves.
@MainActor final class TestClock {
    var now: TimeInterval = 100
}
