// All texts that the human sees, except the labels of the demo. The terms
// are those of the app on the Mac (app/Sources/A38ApprovalCore/Strings.swift).
import Foundation

enum UIText {
    static let brand = "Passierschein"

    // MARK: Card

    static let bannerCredentials = "Credential request"
    static let bannerCommand = "Run a command with credentials"
    static func environment(_ name: String) -> String { "Environment \(environmentBadge(name))" }
    /// dev is quiet, each other environment stands out.
    static func environmentBadge(_ name: String) -> String {
        name == "dev" ? name : DisplayText.clean(name).uppercased()
    }

    static let verifiedHeading = "Verified by the daemon"
    static let factWorld = "World"
    static let factVM = "VM"
    static let factOrigin = "Origin"
    static let originLocal = "Local process"
    static let factProject = "Project"
    static let factSession = "Session ID"

    static let commandHeading = "Command"
    static let commandProgram = "Program"
    static let commandArguments = "Arguments"
    static let commandNoArguments = "(none)"
    static let commandDirectory = "Directory"
    static func argument(_ number: Int, _ word: String) -> String { "Argument \(number): \(word)" }

    static let claimsHeading = "Claims of the agent. NOT verified."
    static let claimSession = "Session"
    static let claimAgent = "Agent"
    static let claimTask = "Task"
    static let claimReason = "Reason"
    static let claimMissing = "(not given)"
    /// VoiceOver says this before each claim.
    static func spokenClaim(_ label: String, _ value: String) -> String { "Not verified. \(label): \(value)" }

    static let credentialsHeading = "Credentials"
    static let variablesHeading = "Variables"
    static func selectedCount(_ selected: Int, of total: Int) -> String { "\(selected) of \(total) selected" }
    static func selectAll(_ count: Int) -> String { "Select all \(count)" }
    static func spokenVault(_ title: String) -> String { "Vault \(title)" }
    static func field(_ name: String) -> String { "field \(name)" }

    static let lifetimeLabel = "Valid for"
    static let approvalOnce = "Only this command, one time"
    static let approvalOnceCredentials = "Only this request, one time"
    static func binding(_ name: String) -> String {
        switch name {
        case "none": return "Applies to: these credentials, with any command and as MCP answer."
        case "program": return "Applies to: this program with any arguments."
        case "command": return "Applies to: only this exact command (program, arguments, directory)."
        default: return "Applies to: \(DisplayText.clean(name))."
        }
    }

    // MARK: Footer

    static let deny = "Deny"
    static func closesIn(_ seconds: Int) -> String { "Closes in \(seconds) s. No decision means no approval." }
    static let lockExpired = "Expired"
    static let lockBusy = "Wait…"
    static let lockSelect = "Select credentials"
    static let lockSelectAll = "Select every variable"
    static let lockReading = "Read the request…"
    static func hold(_ count: Int, command: Bool) -> String { command ? "Hold to run" : "Hold to approve \(count)" }
    static func thenBiometry(_ name: String) -> String { "1 second, then \(name)" }
    static let holdHint = "Opens a question. The approval needs a second step."
    static func confirmTitle(_ count: Int, command: Bool) -> String {
        command ? "Run the command with \(credentials(count))?" : "Approve \(credentials(count))?"
    }
    static func confirmAction(command: Bool) -> String { command ? "Run" : "Approve" }
    static let back = "Back"

    static func credentials(_ count: Int) -> String { count == 1 ? "1 credential" : "\(count) credentials" }

    /// The text of the system dialog. It has verified facts only.
    static func authReason(_ facts: Facts, count: Int) -> String {
        let project = DisplayText.clean(facts.project)
        guard facts.command != nil else { return "approve \(credentials(count)) for project \(project)" }
        return "run a command with \(credentials(count)) of \(DisplayText.clean(facts.environment)) for project \(project)"
    }

    // MARK: Enrolment

    static let enrolTitle = "Enrol this device"
    static let enrolText = "Start the enrolment at the Mac. Then scan the QR code or paste the line."
    static let enrolScan = "Scan the QR code"
    static let enrolField = "Enrolment line"
    static let enrolAction = "Enrol"
    static let compareTitle = "Compare with the Mac"
    static let compareText = "Confirm at the Mac only if the Mac shows the same fingerprint."
    static let compareStop = "Stop the enrolment"
    static func spokenFingerprint(_ hex: String) -> String {
        "Fingerprint: " + hex.map(String.init).joined(separator: " ")
    }

    static let enrolBadLine = "This is not an enrolment line of Passierschein."
    static let enrolRefused = "The daemon refused the enrolment. The code is wrong, used or older than five minutes. Start again at the Mac."
    static let enrolForeignDaemon = "The daemon has another key than the Mac shows. Do not continue. Start again at the Mac."
    static let enrolNoConnection = "The app did not reach the daemon. Check the network and start again at the Mac."
    static let enrolNoNode = "This build has no own node for the tailnet."
    static let enrolNoKey = "This device cannot make the keys. Set up Face ID or Touch ID first."

    // MARK: States

    static let idleTitle = "No request waits"
    static let idleText = "The app shows a request when an agent asks."
    static let connectingTitle = "Connecting…"
    static let unreachableTitle = "The Mac is not reachable"
    static let unreachableText = "The Mac sleeps, is off, or the daemon does not run. The app tries again."
    static let noConnectionTitle = "No connection"
    static let noConnectionText = "The app did not join the tailnet. Check the network of this device."
    static let badOfferTitle = "Do not trust this request"
    static let badOfferText = "It has no valid signature of your daemon for this device, or this app is too old to show all of it. The app shows no facts. Decide at the Mac."
    static let removedTitle = "This device was removed"
    static let removedText = "The daemon does not know this device. It cannot decide requests. Enrol it again at the Mac."
    static let expiredTitle = "Expired"
    static let expiredText = "The request expired. Nothing was approved on this device."
    static let decidedTitle = "Already decided"
    static let decidedText = "The request ended, for example at the Mac. This device sent no decision."
    static let approvedTitle = "Approved"
    static func approvedText(_ count: Int, _ seconds: Int64) -> String {
        let time = seconds == 0 ? "one time" : "for \(DisplayText.duration(seconds))"
        return "The daemon accepted \(credentials(count)), \(time)."
    }
    static let deniedTitle = "Denied"
    static let deniedText = "The daemon delivers nothing for this request."
    static let unknownTitle = "Result not known"
    static let unknownText = "The connection ended before the daemon answered. Check the result at the Mac."

    static let tryAgain = "Try again"
    static let done = "Done"
    static let forget = "Remove the enrolment"
    static let forgetQuestion = "Remove the keys and the enrolment from this device?"
    static let forgetText = "Remove the device at the Mac too."

    /// The daemon did not take the decision. The request still waits.
    static func refused(_ text: String) -> String { "The daemon refused the decision (\(text)). Decide again." }

    // MARK: Keys

    static let keyNoEnclave = "This device has no Secure Enclave."
    static func keyCancelled(_ biometry: String) -> String { "\(biometry) was stopped. Try again or deny the request." }
    static func keyRefused(_ biometry: String, _ code: String) -> String {
        "The key did not open (\(code)). If you changed \(biometry), enrol this device again."
    }
}
