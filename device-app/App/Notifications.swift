// What happens with a notification of the daemon. The app does not register
// for notifications yet and never asks for the permission.
//
// iOS makes the text from Localizable.xcstrings. The app reads nothing from
// the payload: number and name are not signed, and only a signed request of
// the daemon shows facts.
import UserNotifications

final class NotificationHandler: NSObject, UNUserNotificationCenterDelegate {
    private let opened: @MainActor @Sendable () -> Void

    init(opened: @escaping @MainActor @Sendable () -> Void) { self.opened = opened }

    /// An open app shows the request itself.
    func userNotificationCenter(_ center: UNUserNotificationCenter, willPresent notification: UNNotification,
                                withCompletionHandler done: @escaping (UNNotificationPresentationOptions) -> Void) {
        done([])
    }

    func userNotificationCenter(_ center: UNUserNotificationCenter, didReceive response: UNNotificationResponse,
                                withCompletionHandler done: @escaping () -> Void) {
        if response.actionIdentifier == UNNotificationDefaultActionIdentifier {
            let opened = opened
            Task { @MainActor in opened() }
        }
        done()
    }
}
