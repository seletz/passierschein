// What the logic needs from the device: two keys, and a way to the daemon.
// Both are protocols, so that the tests and a later change replace them.
import Foundation

/// The two keys of the device. `PlatformKeys` names the one type that a build
/// uses: the Secure Enclave on a device, software keys in the simulator.
protocol DeviceKeys: Sendable {
    /// Public keys in X9.63 form.
    var approvalPublic: Data { get }
    var plainPublic: Data { get }

    /// Signs an approval. On a device it asks for Face ID or Touch ID.
    /// `reason` is the text of the system dialog and has verified facts only.
    func signApproval(_ payload: Data, reason: String) async throws -> Data

    /// Signs a fetch or a rejection. It asks for nothing. The domain keeps
    /// the two apart, and the daemon refuses an approval with this key.
    func signPlain(_ use: PlainUse, _ payload: Data) async throws -> Data
}

/// The only uses of the key without biometry.
enum PlainUse: Sendable {
    case fetch, reject

    var domain: String {
        switch self {
        case .fetch: return Domain.fetch
        case .reject: return Domain.reject
        }
    }
}

extension DeviceKeys {
    /// The fingerprint that the human compares with the Mac.
    var fingerprint: String { Wire.deviceFingerprint(key: approvalPublic, plainKey: plainPublic) }
}

/// The address of the daemon and how the app gets there.
struct Route: Codable, Sendable, Equatable {
    let url: URL
    /// The control server of the own node of the app. nil: the app uses the
    /// network of the device.
    let control: String?
}

/// The way to the daemon. One object lives from one opening of the app to
/// the next background. After `close` the app never uses it again.
protocol Transport: Sendable {
    /// Connects. It may hang; the caller sets the time limit.
    func open() async throws
    /// Sends one message and returns the HTTP status and the body.
    func post(_ path: String, _ body: Data) async throws -> (status: Int, body: Data)
    /// Disconnects. It may hang; the caller does not wait for it.
    func close() async
}

/// Makes a transport. The second value is the one-time key to join the
/// tailnet. Only the enrolment has it.
typealias TransportFactory = @Sendable (Route, String?) throws -> any Transport

struct TimeLimitExceeded: Error {}

/// Runs `work` for at most `limit`. It does not wait for work that ignores
/// the cancellation.
func limited(_ limit: Duration, _ work: @escaping @Sendable () async throws -> Void) async throws {
    let (done, signal) = AsyncThrowingStream<Void, any Error>.makeStream()
    let worker = Task {
        do {
            try await work()
            signal.yield()
        } catch {
            signal.finish(throwing: error)
        }
    }
    let timer = Task {
        try await Task.sleep(for: limit)
        signal.finish(throwing: TimeLimitExceeded())
    }
    defer {
        timer.cancel()
        worker.cancel()
    }
    for try await _ in done { return }
    throw CancellationError()
}
