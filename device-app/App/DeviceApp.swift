// The app for iPhone and iPad: approval on an own device.
import SwiftUI

@main
struct DeviceApp: App {
    @State private var session = DeviceApp.makeSession()

    var body: some Scene {
        WindowGroup { RootView(session: session) }
    }

    private static func makeSession() -> Session {
        #if DEBUG && targetEnvironment(simulator)
        if let session = TestSwitches.session() { return session }
        #endif
        return Session(makeTransport: makePlatformTransport)
    }
}

struct RootView: View {
    let session: Session
    @Environment(\.scenePhase) private var scene

    var body: some View {
        Group {
            if case .request(let model) = session.phase {
                RequestCard(model: model)
                    .id(ObjectIdentifier(model))
                    .task { await tickWhileVisible() }
            } else {
                StatePage(session: session)
            }
        }
        // The questions to the daemon, and with them the own node, live only
        // while the app is in the foreground. The dialog of the biometry
        // makes the scene inactive, not a background scene.
        .task(id: scene == .background) {
            if scene == .background { session.suspend() } else { await session.run() }
        }
    }

    private func tickWhileVisible() async {
        while !Task.isCancelled {
            session.tick()
            try? await Task.sleep(for: .milliseconds(250))
        }
    }
}
