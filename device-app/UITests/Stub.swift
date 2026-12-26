// The calls of a test to the test stub (device-app/teststub).
import Foundation
import XCTest

struct Stub {
    struct Event: Decodable, Equatable {
        let event: String
        var request, decision, reason: String?
        var scope: [String]?
        var lifetime_seconds: Int?
    }

    private struct Started: Decodable { let id, line: String }

    private let base: URL
    private let id: String
    let line: String

    init(_ scenario: String, query: String = "") throws {
        let text = try XCTUnwrap(ProcessInfo.processInfo.environment["A38_STUB"], "run mise run device-app:test")
        base = try XCTUnwrap(URL(string: text))
        let url = try XCTUnwrap(URL(string: "\(text)/scenarios/\(scenario)\(query)"))
        let started = try JSONDecoder().decode(Started.self, from: Self.call(url, "POST"))
        id = started.id
        line = started.line
    }

    /// The stub has the last word about a decision, not the app.
    var decisions: [Event] {
        get throws { try log.filter { $0.event == "decision" || $0.event == "refused" } }
    }
    private var log: [Event] {
        get throws { try JSONDecoder().decode([Event].self, from: Self.call(base.appending(path: "running/\(id)/log"), "GET")) }
    }
    func forgetDevice() throws { _ = try Self.call(base.appending(path: "running/\(id)/forget"), "POST") }
    func stop() throws { _ = try Self.call(base.appending(path: "running/\(id)/stop"), "POST") }

    static func call(_ url: URL, _ method: String, timeout: TimeInterval = 10) throws -> Data {
        var request = URLRequest(url: url)
        request.httpMethod = method
        let done = DispatchSemaphore(value: 0)
        nonisolated(unsafe) var result: Result<Data, any Error> = .failure(URLError(.timedOut))
        URLSession.shared.dataTask(with: request) { data, response, error in
            let status = (response as? HTTPURLResponse)?.statusCode ?? 0
            result = error.map { .failure($0) } ?? (status == 200 ? .success(data ?? Data()) : .failure(URLError(.badServerResponse)))
            done.signal()
        }.resume()
        _ = done.wait(timeout: .now() + timeout)
        return try result.get()
    }
}
