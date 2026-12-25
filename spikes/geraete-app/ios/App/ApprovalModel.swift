// The rules of one request. The templates show this state and call its
// actions; they have no rules of their own.
import Foundation
import Observation

@MainActor @Observable
final class ApprovalModel {
    typealias Send = @MainActor (Binding38, String) async throws -> Void
    static let armDelay: TimeInterval = 1.5  // D31, and the daemon checks it

    let offer: Offer
    private let hash: String
    private let send: Send
    private let opened = Date()
    private let frozen: Int?  // remaining seconds in a screenshot

    private(set) var now = Date()
    private(set) var busy = false
    var selected: Set<String> = []
    var lifetime: Int64
    var message: String?

    init(offer: Offer, hash: String, frozen: Int? = nil, send: @escaping Send) {
        self.offer = offer
        self.hash = hash
        self.frozen = frozen
        self.send = send
        lifetime = offer.facts.lifetimes.first ?? 0
    }

    var facts: Facts { offer.facts }
    var isCommand: Bool { facts.command != nil }

    var remaining: Int { frozen ?? max(0, Int(Double(offer.expiresAt) - now.timeIntervalSince1970)) }
    var expired: Bool { remaining == 0 }
    var armed: Bool { frozen != nil || now.timeIntervalSince(opened) >= Self.armDelay }

    var selectionComplete: Bool {
        isCommand ? selected.count == facts.credentials.count : !selected.isEmpty
    }
    var canApprove: Bool { armed && selectionComplete && !busy && !expired }

    /// Why the approval is locked, or nil.
    var lockText: String? {
        if expired { return "Expired" }
        if busy { return "Wait…" }
        if !selectionComplete { return isCommand ? "Select every variable" : "Select credentials" }
        if !armed { return "Read the request…" }
        return nil
    }

    var approveText: String {
        isCommand ? "Run the command" : "Approve \(selected.count)"
    }

    var countText: String { "\(selected.count) of \(facts.credentials.count) selected" }

    var closesText: String {
        expired ? "The request expired. Nothing was approved." : "\(remaining) s left. No decision means no approval."
    }

    func toggle(_ id: String) {
        if selected.contains(id) { selected.remove(id) } else { selected.insert(id) }
    }

    func tick() { now = Date() }

    func approve() async {
        guard canApprove else { return }
        await decide("approve", scope: facts.credentials.map(\.id).filter(selected.contains), lifetime: lifetime)
    }

    /// A rejection needs no delay.
    func reject() async {
        guard !busy, !expired else { return }
        await decide("deny", scope: [], lifetime: 0)
    }

    private func decide(_ decision: String, scope: [String], lifetime: Int64) async {
        busy = true
        message = nil
        defer { busy = false }
        let b = Binding38(v: 1, requestId: offer.requestId, viewHash: hash, decision: decision, scope: scope,
                          lifetimeSeconds: lifetime, expiresAt: offer.expiresAt, nonce: offer.nonce, device: offer.device)
        // The reason of the system dialog names verified facts only.
        let what = isCommand ? "run a command with \(Texts.credentials(scope.count)) of \(facts.environment)"
                             : "approve \(Texts.credentials(scope.count))"
        do {
            try await send(b, "\(what) for project \(Texts.clean(facts.project))")
        } catch {
            message = error.localizedDescription
        }
    }
}

enum Texts {
    static func credentials(_ n: Int) -> String { n == 1 ? "1 credential" : "\(n) credentials" }

    static func duration(_ s: Int64) -> String {
        if s == 0 { return "one time" }
        return s % 3600 == 0 ? "\(s / 3600) h" : "\(s / 60) min"
    }

    /// As DisplayText.clean of the app on the Mac: no control character and
    /// no invisible format character can hide or turn text around.
    static func clean(_ text: String) -> String {
        var out = String.UnicodeScalarView()
        for s in text.unicodeScalars {
            switch s.properties.generalCategory {
            case .control: out.append(s == "\n" || s == "\r" || s == "\t" ? " " : "\u{FFFD}")
            case .format, .lineSeparator, .paragraphSeparator: out.append("\u{FFFD}")
            default: out.append(s)
            }
        }
        return String(out)
    }

    /// One argument as one word of a POSIX shell.
    static func shellWord(_ arg: String) -> String {
        let plain = CharacterSet(charactersIn: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_@%+=:,./-")
        let a = clean(arg)
        if !a.isEmpty && a.unicodeScalars.allSatisfy(plain.contains) { return a }
        return "'" + a.replacingOccurrences(of: "'", with: "'\\''") + "'"
    }

    static func binding(_ b: String) -> String {
        switch b {
        case "none": return "These credentials, with any command."
        case "program": return "This program, with any arguments."
        default: return "Only this exact command."
        }
    }
}
