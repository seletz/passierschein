// The own node of the app in the tailnet (TailscaleKit, report 81). The
// framework is optional: without ios/node.xcconfig the app builds without it
// and uses the network of the device.
import Foundation
#if canImport(TailscaleKit)
import TailscaleKit
#endif

struct NodeSettings: Codable, Sendable {
    let control: String
}

enum NodeError: LocalizedError {
    case notLinked, realTailnet, timeout
    var errorDescription: String? {
        switch self {
        case .notLinked: return "This build has no own node."
        case .realTailnet: return "The simulator joins only the test tailnet on this Mac."
        case .timeout: return "No connection to the tailnet after 20 s."
        }
    }
}

/// One node per opening of the app. The app closes it in the background and
/// never uses it again after that (report 81, issue 21353 of Tailscale).
actor TailnetRoute {
    static let shared = TailnetRoute()

    #if canImport(TailscaleKit)
    static let linked = true
    private var node: TailscaleNode?
    private var session: URLSession?

    func urlSession(_ settings: NodeSettings, authKey: String?) async throws -> URLSession {
        if let session { return session }
        #if targetEnvironment(simulator)
        guard URL(string: settings.control)?.host() == "127.0.0.1" else { throw NodeError.realTailnet }
        #endif
        let begin = ContinuousClock.now
        var dir = URL.applicationSupportDirectory.appending(path: "node", directoryHint: .isDirectory)
        // The state file holds the node key in clear text. Keep it out of the
        // backup and closed while the device is locked.
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true,
                                                attributes: [.protectionKey: FileProtectionType.complete])
        var values = URLResourceValues()
        values.isExcludedFromBackup = true
        try dir.setResourceValues(values)
        let n = try TailscaleNode(config: Configuration(hostName: "geraet-beispiel", path: dir.path(), authKey: authKey,
                                                        controlURL: settings.control), logger: nil)
        // up() has no time limit of its own and does not stop on a
        // cancellation, so the app does not wait for it after the limit.
        let (done, signal) = AsyncThrowingStream<Void, Error>.makeStream()
        Task {
            do { try await n.up(); signal.yield(()) } catch { signal.finish(throwing: error) }
        }
        Task {
            try? await Task.sleep(for: .seconds(20))
            signal.finish(throwing: NodeError.timeout)
        }
        for try await _ in done { break }
        let (config, _) = try await URLSessionConfiguration.tailscaleSession(n)
        config.timeoutIntervalForRequest = 10
        let s = URLSession(configuration: config)
        node = n
        session = s
        let ms = (ContinuousClock.now - begin) / .milliseconds(1)
        print("a38 node up after \(Int(ms)) ms")
        return s
    }

    func stop() async {
        let old = node
        node = nil
        session = nil
        try? await old?.close()
    }
    #else
    static let linked = false
    func urlSession(_ settings: NodeSettings, authKey: String?) async throws -> URLSession { throw NodeError.notLinked }
    func stop() async {}
    #endif
}
