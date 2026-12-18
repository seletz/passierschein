// The two ways to the daemon. `makePlatformTransport` is the only place that
// selects one.
import Foundation
#if canImport(TailscaleKit)
import TailscaleKit
#endif

@Sendable func makePlatformTransport(_ route: Route, _ authKey: String?) throws -> any Transport {
    guard let control = route.control else { return DirectTransport(url: route.url) }
    #if canImport(TailscaleKit)
    #if targetEnvironment(simulator)
    guard URL(string: control)?.host() == "127.0.0.1" else { throw TransportError.realTailnet }
    #endif
    return NodeTransport(url: route.url, control: control, authKey: authKey, folder: Store.standard.nodeFolder)
    #else
    throw TransportError.noNode
    #endif
}

private func send(_ body: Data, to url: URL, over session: URLSession) async throws -> (status: Int, body: Data) {
    var request = URLRequest(url: url)
    request.httpMethod = "POST"
    request.httpBody = body
    request.setValue("application/json", forHTTPHeaderField: "Content-Type")
    let (data, response) = try await session.data(for: request)
    guard let status = (response as? HTTPURLResponse)?.statusCode else { throw URLError(.badServerResponse) }
    return (status, data)
}

/// Uses the network of the device. It reaches the daemon when the device
/// itself is in the tailnet, and the stub on the loopback interface.
struct DirectTransport: Transport {
    let url: URL
    private let session: URLSession

    init(url: URL) {
        self.url = url
        let configuration = URLSessionConfiguration.ephemeral
        configuration.timeoutIntervalForRequest = 10
        configuration.requestCachePolicy = .reloadIgnoringLocalCacheData
        session = URLSession(configuration: configuration)
    }

    func open() async throws {}

    func post(_ path: String, _ body: Data) async throws -> (status: Int, body: Data) {
        try await send(body, to: url.appending(path: path), over: session)
    }

    func close() async { session.invalidateAndCancel() }
}

#if canImport(TailscaleKit)
/// The own node of the app in the tailnet. It needs no VPN of the device and
/// not the app of Tailscale. The app makes a new one at each opening.
actor NodeTransport: Transport {
    private let url: URL
    private let control: String
    private var authKey: String?
    private let folder: URL
    private var node: TailscaleNode?
    private var session: URLSession?
    private var closed = false

    init(url: URL, control: String, authKey: String?, folder: URL) {
        self.url = url
        self.control = control
        self.authKey = authKey
        self.folder = folder
    }

    func open() async throws {
        // The state file holds the key of the node in clear text.
        try Store.makePrivate(folder)
        let node = try TailscaleNode(
            config: Configuration(hostName: "a38-device", path: folder.path(), authKey: authKey, controlURL: control),
            logger: nil)
        authKey = nil
        self.node = node
        try await node.up()
        guard !closed else { throw TransportError.closed }
        let (configuration, _) = try await URLSessionConfiguration.tailscaleSession(node)
        configuration.timeoutIntervalForRequest = 10
        configuration.requestCachePolicy = .reloadIgnoringLocalCacheData
        configuration.urlCache = nil
        session = URLSession(configuration: configuration)
    }

    func post(_ path: String, _ body: Data) async throws -> (status: Int, body: Data) {
        guard !closed, let session else { throw TransportError.closed }
        return try await send(body, to: url.appending(path: path), over: session)
    }

    func close() async {
        closed = true
        session?.invalidateAndCancel()
        session = nil
        let old = node
        node = nil
        try? await old?.close()
    }
}
#endif
