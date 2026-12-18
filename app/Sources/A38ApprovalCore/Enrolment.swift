// The enrolment of a device on the Mac (UC21, D108, D121): the message, the
// answer and the state of the window.
//
// The daemon starts the app one time for each step: open (auth key and
// Touch ID), show (QR code) and confirm (fingerprint, name and Touch ID).
// The auth key and the text of the QR code are the only secrets that the app
// sees. They never reach the standard error or an error message.
import Foundation
import Observation

/// The step of the enrolment that the app shows.
public enum EnrolmentStep: String, Sendable, Equatable {
    case open
    case show
    case confirm
}

/// The message of the type "device_enrolment". The fields of another step are
/// nil: the decoder rejects them.
public struct EnrolmentRequest: Sendable, Equatable {
    public var enrolmentID: String
    public var step: EnrolmentStep
    public var timeoutSeconds: Int
    /// show: the text of the QR code. It holds the auth key and the code.
    public var qr: String?
    /// confirm: the fingerprint over both keys of the device, 32 hex digits.
    public var fingerprint: String?
    /// confirm: the name that the node gives itself. Not verified.
    public var claimedName: String?
    /// confirm: the names of the enrolled devices.
    public var takenNames: [String]

    public init(enrolmentID: String, step: EnrolmentStep, timeoutSeconds: Int, qr: String? = nil,
                fingerprint: String? = nil, claimedName: String? = nil, takenNames: [String] = []) {
        self.enrolmentID = enrolmentID
        self.step = step
        self.timeoutSeconds = timeoutSeconds
        self.qr = qr
        self.fingerprint = fingerprint
        self.claimedName = claimedName
        self.takenNames = takenNames
    }
}

/// The answer of the human to one step, one line on the standard output. The
/// outcomes and the exit codes are those of a decision.
public struct EnrolmentAnswer: Sendable, Equatable {
    public var enrolmentID: String
    public var outcome: Outcome
    /// open: the auth key.
    public var authKey: String?
    /// confirm: the name of the device.
    public var name: String?
    public var auth: AuthResult?
    public var error: DecisionError?

    public init(enrolmentID: String, outcome: Outcome, authKey: String? = nil, name: String? = nil,
                auth: AuthResult? = nil, error: DecisionError? = nil) {
        self.enrolmentID = enrolmentID
        self.outcome = outcome
        self.authKey = authKey
        self.name = name
        self.auth = auth
        self.error = error
    }

    static func failure(_ id: String, _ code: ErrorCode, _ message: String, auth: AuthResult? = nil) -> EnrolmentAnswer {
        EnrolmentAnswer(enrolmentID: id, outcome: .error, auth: auth, error: DecisionError(code: code, message: message))
    }

    public var exitCode: ExitCode {
        ExitCode.of(Decision(requestID: enrolmentID, outcome: outcome, error: error, elapsedMS: 0))
    }
}

/// The last barrier before the app writes an answer: a confirmed step needs a
/// passed Touch ID and the value of its step. The step show confirms nothing.
public func guardEnrolment(_ answer: EnrolmentAnswer, request: EnrolmentRequest,
                           testSwitches: Bool = TestSwitches.compiledIn) -> EnrolmentAnswer {
    guard answer.outcome == .approved else { return answer }
    func reject(_ why: String) -> EnrolmentAnswer {
        .failure(request.enrolmentID, .internal, "the app blocked a confirmation: \(why)")
    }
    guard answer.enrolmentID == request.enrolmentID else { return reject("the enrolment ID does not match") }
    guard let auth = answer.auth, auth.ok else { return reject("no passed authentication") }
    if !testSwitches && auth.policy != biometricsPolicy { return reject("the policy is not biometrics") }
    switch request.step {
    case .open where EnrolmentRules.isAuthKey(answer.authKey ?? "") && answer.name == nil: return answer
    case .confirm where EnrolmentRules.nameProblem(answer.name ?? "", taken: request.takenNames) == nil && answer.authKey == nil:
        return answer
    default: return reject("the answer does not fit the step")
    }
}

/// Encodes the answer as one line of JSON. Only a confirmed step holds the auth
/// key or the name.
public func encodeEnrolment(_ answer: EnrolmentAnswer) -> String {
    var object: [String: Any] = [
        "version": protocolVersion, "type": MessageType.enrolmentAnswer,
        "enrolment_id": answer.enrolmentID, "outcome": answer.outcome.rawValue,
    ]
    if answer.outcome == .approved {
        if let key = answer.authKey { object["auth_key"] = key }
        if let name = answer.name { object["name"] = name }
    }
    if let auth = answer.auth { object["auth"] = ["policy": auth.policy, "ok": auth.ok] }
    if let error = answer.error { object["error"] = ["code": error.code.rawValue, "message": error.message] }
    let data = (try? JSONSerialization.data(withJSONObject: object, options: [.sortedKeys, .withoutEscapingSlashes])) ?? Data()
    return String(decoding: data, as: UTF8.self)
}

/// The rules for the input of the human. The daemon checks the name again
/// (Go: config.ValidDeviceName).
public enum EnrolmentRules {
    /// The longest auth key and the longest name, in characters.
    static let maxAuthKey = 512
    static let maxName = 64

    /// An auth key is one word of visible ASCII characters.
    public static func isAuthKey(_ text: String) -> Bool {
        !text.isEmpty && text.count <= maxAuthKey && text.unicodeScalars.allSatisfy { $0.value > 0x20 && $0.value < 0x7F }
    }

    /// Returns why a name is not possible, or nil.
    public static func nameProblem(_ name: String, taken: [String]) -> String? {
        if name.isEmpty { return UIText.enrolNameEmpty }
        if name.count > maxName || name.contains("/") || name.unicodeScalars.contains(where: isHidden)
            || name.trimmingCharacters(in: .whitespacesAndNewlines) != name {
            return UIText.enrolNameInvalid
        }
        return taken.contains(name) ? UIText.enrolNameTaken : nil
    }
}

/// The state of the enrolment window for one step.
@MainActor
@Observable
public final class EnrolmentViewModel {
    public let request: EnrolmentRequest
    private let timeout: TimeInterval
    private let armDelay: TimeInterval
    @ObservationIgnored private let authenticator: any Authenticator
    @ObservationIgnored private let clock: () -> TimeInterval
    @ObservationIgnored private let startedAt: TimeInterval
    @ObservationIgnored public var onFinish: (EnrolmentAnswer) -> Void = { _ in }

    /// The input of the human: the auth key (open) and the name (confirm).
    public var authKey = ""
    public var name = ""
    /// confirm: the human compared the fingerprint on both screens.
    public var compared = false
    public private(set) var armed = false
    public private(set) var secondsLeft: Int
    public private(set) var authInProgress = false
    public private(set) var message: String?
    public private(set) var answer: EnrolmentAnswer?

    public init(request: EnrolmentRequest, authenticator: any Authenticator, startedAt: TimeInterval,
                clock: @escaping () -> TimeInterval, timeoutOverride: TimeInterval? = nil,
                armDelay: TimeInterval = ApprovalViewModel.armDelay) {
        self.request = request
        self.authenticator = authenticator
        self.startedAt = startedAt
        self.clock = clock
        let requested = TimeInterval(request.timeoutSeconds)
        self.timeout = min(requested, timeoutOverride ?? requested)
        self.armDelay = armDelay
        self.secondsLeft = Int(timeout.rounded(.up))
    }

    // MARK: Derived state

    /// A key from the clipboard often ends with a line break.
    private var cleanKey: String { authKey.trimmingCharacters(in: .whitespacesAndNewlines) }

    /// The fingerprint in groups of four digits, as the device shows it.
    public var fingerprintText: String {
        let hex = request.fingerprint ?? ""
        return stride(from: 0, to: hex.count, by: 4).map { String(hex.dropFirst($0).prefix(4)) }.joined(separator: " ")
    }

    /// The name of the node, marked as not verified in the view.
    public var claimedNameText: String {
        request.claimedName.map(DisplayText.clean) ?? UIText.claimMissing
    }

    /// What is missing before Touch ID, or nil.
    public var missing: String? {
        switch request.step {
        case .open: return EnrolmentRules.isAuthKey(cleanKey) ? nil : UIText.enrolKeyMissing
        case .show: return nil
        case .confirm:
            if !compared { return UIText.enrolCompareMissing }
            return EnrolmentRules.nameProblem(name, taken: request.takenNames)
        }
    }

    public var canEdit: Bool { answer == nil && !authInProgress }

    public var canConfirm: Bool { request.step != .show && canEdit && armed && missing == nil }

    public var confirmTitle: String {
        if authInProgress { return UIText.confirmInProgress }
        return request.step == .open ? UIText.enrolOpenConfirm : UIText.enrolConfirm
    }

    // MARK: Actions

    public func tick() {
        guard answer == nil else { return }
        let elapsed = clock() - startedAt
        if !armed && elapsed >= armDelay { armed = true }
        let left = timeout - elapsed
        secondsLeft = max(0, Int(left.rounded(.up)))
        if left <= 0 { end(.timeout) }
    }

    /// The human stops the enrolment: button or Esc.
    public func cancel() { end(.denied) }

    /// The human confirms the step with Touch ID. The values are those at the
    /// click.
    public func confirm() async {
        tick()
        guard canConfirm else { return }
        let id = request.enrolmentID
        let opens = request.step == .open
        let key = opens ? cleanKey : nil
        let chosen = opens ? nil : name
        authInProgress = true
        message = nil
        let reason = chosen.map { UIText.enrolReasonConfirm(name: $0) } ?? UIText.enrolReasonOpen()
        let outcome = await authenticator.authenticate(reason: reason)
        authInProgress = false
        guard answer == nil else { return }
        let policy = authenticator.policyName
        switch outcome {
        case .success:
            finish(EnrolmentAnswer(enrolmentID: id, outcome: .approved, authKey: key, name: chosen,
                                   auth: AuthResult(policy: policy, ok: true)))
        case .cancelled:
            message = UIText.enrolAuthStopped
        case .unavailable(let text):
            finish(.failure(id, .authUnavailable, text, auth: AuthResult(policy: policy, ok: false)))
        case .failed(let text):
            finish(.failure(id, .authFailed, text, auth: AuthResult(policy: policy, ok: false)))
        }
    }

    #if A38_TEST_SWITCHES
    /// Test switch --demo-text: the input of the human.
    public func applyDemo(text: String?) {
        guard let text else { return }
        if request.step == .open { authKey = text } else { name = text }
        compared = true
    }
    #endif

    private func end(_ outcome: Outcome) {
        guard answer == nil else { return }
        if authInProgress { authenticator.cancel() }
        finish(EnrolmentAnswer(enrolmentID: request.enrolmentID, outcome: outcome))
    }

    private func finish(_ result: EnrolmentAnswer) {
        guard answer == nil else { return }
        answer = result
        authKey = ""
        onFinish(result)
    }
}
