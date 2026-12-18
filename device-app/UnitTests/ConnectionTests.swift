import Foundation
import Testing
@testable import DeviceApp

/// The real HTTP connection of the app to the test stub. The daemon ends the
/// connection after each rejection.
@MainActor
struct ConnectionTests {
    private struct Started: Decodable { let line: String }

    private func line() async throws -> String {
        let stub = try #require(ProcessInfo.processInfo.environment["A38_STUB"], "run mise run device-app:test")
        var request = URLRequest(url: try #require(URL(string: "\(stub)/scenarios/credentials")))
        request.httpMethod = "POST"
        return try JSONDecoder().decode(Started.self, from: try await URLSession.shared.data(for: request).0).line
    }

    @Test func theAppGoesOnAfterARejection() async throws {
        let payload = try Wire.decode(EnrolPayload.self, Data(try await line().utf8))
        let transport = DirectTransport(url: try #require(URL(string: payload.url)))
        for _ in 1...3 {
            let reply = try await transport.post(Path.challenge, Data("{}".utf8))
            #expect(reply.status == 403)
            #expect(try Wire.decode(ErrorReply.self, reply.body).error == "rejected")
        }
        await transport.close()
    }

    /// A wrong code gives the one answer, and the right line still works.
    @Test func anEnrolmentWithAWrongCodeCanBeRepeated() async throws {
        let good = try await line()
        let code = try Wire.decode(EnrolPayload.self, Data(good.utf8)).code
        let store = Store(folder: .temporaryDirectory.appending(path: "a38-test-\(UUID().uuidString)", directoryHint: .isDirectory))
        let session = Session(store: store) { route, _ in DirectTransport(url: route.url) }
        await session.enrol(good.replacing(code, with: "AAAQEAYEAUDAOCAJBIFQYDIOB4"))
        #expect(session.enrolError == UIText.enrolRefused)
        await session.enrol(good)
        #expect(session.enrolError == nil)
        #expect(session.enrolment != nil)
        session.forget()
    }
}
