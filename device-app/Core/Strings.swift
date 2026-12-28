// All texts that the human sees, except the labels of the demo. The terms
// are those of the app on the Mac (app/Sources/A38ApprovalCore/Strings.swift).
import Foundation

enum UIText {
    static let brand = "Passierschein"

    // MARK: Card

    static let bannerCredentials = "Credential request"
    static let bannerCommand = "Run a command with credentials"
    static let bannerDeviation = "Deviation from active grant"
    static func environment(_ facts: Facts) -> String { "Environment \(environments(facts))" }
    /// As on the Mac: for prod the human approves one run of one command.
    static func banner(_ facts: Facts) -> String {
        let once = facts.command != nil && facts.lifetimes.isEmpty
        return once ? "\(environment(facts)). You approve only this one command." : environment(facts)
    }
    private static func environments(_ facts: Facts) -> String {
        facts.environments.map(environmentBadge).joined(separator: ", ")
    }
    /// dev is quiet, each other environment stands out.
    static func environmentBadge(_ name: String) -> String {
        name == "dev" ? name : DisplayText.clean(name).uppercased()
    }

    static let verifiedHeading = "Verified by the daemon"
    static let factWorld = "World"
    static let factVM = "VM"
    static let factOrigin = "Origin"
    static let originLocal = "Local process"
    static let factNode = "Node ID"
    static let factTags = "Tags"
    static let factProcess = "Process"
    static let factDirectory = "Directory"
    static let factActiveGrant = "Active grant"
    static func activeGrant(_ grant: ExistingGrant) -> String {
        let place = grant.vaults.isEmpty ? "" : " in \(grant.vaults.map(DisplayText.clean).joined(separator: ", "))"
        return "\(credentials(grant.itemCount))\(place), valid until \(DisplayText.time(grant.expiresAt))"
    }
    static func deviation(_ kind: Deviation) -> String {
        switch kind {
        case .newItem: return "NEW ITEM"
        case .newVault: return "NEW VAULT"
        }
    }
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
    /// The banner scrolls out of view, so the footer names the environment too.
    static func footerEnvironment(_ facts: Facts) -> String? {
        facts.environments == ["dev"] ? nil : environment(facts)
    }
    static func closesIn(_ seconds: Int) -> String { "Closes in \(seconds) s. No decision means no approval." }
    static let lockExpired = "Expired"
    static let lockBusy = "Wait…"
    static let lockSelect = "Select credentials"
    static let lockSelectAll = "Select every variable"
    static let lockReading = "Read the request…"
    static func hold(_ count: Int, command: Bool) -> String { command ? "Hold to run" : "Hold to approve \(count)" }
    static func thenBiometry(_ name: String) -> String { "1 second, then \(name)" }
    static let holdHint = "Opens a question. The approval needs a second step."
    static func confirmTitle(_ facts: Facts, count: Int) -> String {
        facts.command != nil ? "Run the command with \(credentials(count)) of \(environments(facts))?"
            : "Approve \(credentials(count)) of \(environments(facts))?"
    }
    static func confirmAction(command: Bool) -> String { command ? "Run" : "Approve" }
    static let back = "Back"

    static func credentials(_ count: Int) -> String { count == 1 ? "1 credential" : "\(count) credentials" }

    /// The text of the system dialog. It has verified facts only.
    static func authReason(_ facts: Facts, count: Int) -> String {
        let project = DisplayText.clean(facts.project)
        let what = "\(credentials(count)) of \(environments(facts)) for project \(project)"
        return facts.command == nil ? "approve \(what)" : "run a command with \(what)"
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
    static let removedTitle = "This device is not accepted"
    static let removedText = "Probably it was removed at the Mac. It cannot decide requests. Check the list of devices at the Mac, then enrol it again."
    static let notAcceptedTitle = "The signature is not accepted"
    static let notAcceptedText = "The daemon knows this device, but it refuses its messages. Decide at the Mac. If this stays, remove the device at the Mac and enrol it again."
    static let expiredTitle = "Expired"
    static let expiredText = "The request expired. Nothing was approved on this device."
    static let decidedTitle = "Already decided"
    static let decidedText = "The request was decided before, for example at the Mac. The decision of this device does not count."
    static let goneTitle = "No longer waits"
    static let goneText = "The request expired or was decided at the Mac. This device sent no decision."
    static let unavailableTitle = "The daemon cannot answer"
    static let unavailableText = "The Mac is reachable, but the daemon cannot do its work now. The app tries again."
    static let incompatibleTitle = "App and daemon do not fit"
    static let incompatibleText = "The daemon does not know the message of this app. Update the app and Passierschein on the Mac."
    static let approvedTitle = "Approved"
    static func approvedText(_ count: Int, _ seconds: Int64) -> String {
        let time = seconds == 0 ? "one time" : "for \(DisplayText.duration(seconds))"
        return "The daemon accepted \(credentials(count)), \(time)."
    }
    static let deniedTitle = "Denied"
    static let deniedText = "The daemon delivers nothing for this request."
    static let unknownTitle = "Result not known"
    static let unknownText = "The connection ended before the daemon answered. Check the result at the Mac."

    static func lastAnswer(ago: TimeInterval, took: TimeInterval) -> String {
        "Last answer: \(Int(ago)) s ago, it took \(String(format: "%.1f", took)) s."
    }
    static func lastError(ago: TimeInterval, took: TimeInterval, what: String) -> String {
        "Last error: \(Int(ago)) s ago, after \(String(format: "%.1f", took)) s: \(what)."
    }
    /// Names an error by its kind and its codes. Its own text can hold the
    /// address of the Mac, so it is never shown.
    static func errorCode(_ error: any Error) -> String {
        if case ClientError.refused(let refusal) = error { return "the daemon refused (\(refusal))" }
        var codes: [String] = []
        var next: NSError? = error as NSError
        while let e = next, codes.count < 3 {
            codes.append("\(e.domain) \(e.code)")
            next = e.userInfo[NSUnderlyingErrorKey] as? NSError
        }
        let kind = switch (error as? URLError)?.code {
        case .timedOut: "no answer in time"
        case .networkConnectionLost: "the connection ended"
        case .cannotConnectToHost, .notConnectedToInternet: "no connection"
        default: error is TimeLimitExceeded ? "the node did not start in time" : "error"
        }
        return "\(kind) (\(codes.joined(separator: ", ")))"
    }

    static let tryAgain = "Try again"
    static let done = "Done"
    static let forget = "Remove the enrolment"
    static let forgetQuestion = "Remove the keys and the enrolment from this device?"
    static let forgetText = "Remove the device at the Mac too."

    /// The daemon did not take the decision. The request still waits.
    static let refused = "The daemon did not accept the decision. Decide again."
    /// The same request came with other facts.
    static let changed = "The request changed. Read it again."

    // MARK: Keys

    static let keyNoEnclave = "This device has no Secure Enclave."
    static func keyCancelled(_ biometry: String) -> String { "\(biometry) was stopped. Try again or deny the request." }
    static func keyRefused(_ biometry: String, _ code: String) -> String {
        "The key did not open (\(code)). If you changed \(biometry), enrol this device again."
    }
}
