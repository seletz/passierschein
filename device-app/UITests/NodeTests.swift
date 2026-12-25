// The app over its own node in the tailnet, without the app of Tailscale. The
// test tailnet of device-app/scripts/node-test.sh runs on 127.0.0.1.
import XCTest

@MainActor
final class NodeTests: AppTestCase {
    private func start(_ scenario: String) throws -> Stub {
        let environment = ProcessInfo.processInfo.environment
        guard let control = environment["A38_NODE_CONTROL"], let url = environment["A38_NODE_URL"],
              let port = environment["A38_NODE_PORT"] else {
            throw XCTSkip("only mise run device-app:test:node sets up the test tailnet")
        }
        let stub = try Stub(scenario, query: "?port=\(port)&url=\(url)&control=\(control)")
        // Each test uses the same port.
        addTeardownBlock { try? stub.stop() }
        return stub
    }

    // T88, step 1: a new node from the stored state, without a key to join.
    func testApproveAfterTheBackground() throws {
        let stub = try start("credentials")
        let app = enrol(stub)
        wait(app, "hold", 40)
        show(app, "credential-c1").tap()
        XCUIDevice.shared.press(.home)
        XCTAssertTrue(app.wait(for: .runningBackground, timeout: 10))
        app.activate()
        wait(app, "hold", 40)
        XCTAssertEqual(element(app, "count").label, "0 of 2 selected")
        show(app, "credential-c1").tap()
        Thread.sleep(forTimeInterval: 2)
        element(app, "hold").press(forDuration: 1.5)
        wait(app, "approved")
        XCTAssertEqual(try stub.decisions.map(\.decision), ["approve"])
    }

    // UC23, then UC25: the node works, but the daemon does not answer.
    func testDenyAndThenNoDaemon() throws {
        let stub = try start("two")
        let app = enrol(stub)
        wait(app, "deny", 40).tap()
        wait(app, "denied")
        XCTAssertEqual(try stub.decisions.map(\.decision), ["deny"])
        element(app, "done").tap()
        wait(app, "hold")
        try stub.stop()
        wait(app, "unreachable", 30)
        XCTAssertFalse(element(app, "hold").exists)
    }
}
