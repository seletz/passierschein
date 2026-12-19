// The rules of one request. The view shows this state and calls its actions;
// it has no rules of its own. The rules are those of the app on the Mac, and
// in addition the human holds the button before the biometry.
import Foundation
import Observation

/// The credentials of one vault, in the order of the request.
struct VaultGroup: Identifiable, Equatable {
    /// "account · vault", or the vault alone.
    let title: String
    let items: [Credential]
    /// As on the Mac: only for a dev vault with more than three entries.
    let offersSelectAll: Bool
    var id: String { title }
}

@MainActor @Observable
final class ApprovalModel {
    /// Signs and sends a decision. It throws only when the key did not sign;
    /// the owner of the model shows every other outcome.
    typealias Send = @MainActor (Decision, _ reason: String) async throws -> Void

    /// The approval opens this many seconds after the card appears. The
    /// daemon checks the same time itself.
    static let armDelay: TimeInterval = 1.5
    static let holdSeconds: TimeInterval = 1.0

    /// The first answer of the daemon. The later ones show the same.
    let offer: Offer
    /// The answers that the app can sign, oldest first. Only the last 16 nonces
    /// stay valid, and the app asks every two seconds.
    @ObservationIgnored private var answers: [Answer]
    private let clock: () -> TimeInterval
    private let openedAt: TimeInterval
    private let send: Send

    private(set) var elapsed: TimeInterval = 0
    private(set) var busy = false
    private(set) var selected: Set<String> = []
    private(set) var lifetime: Int64
    private(set) var message: String?
    /// The button fills while this is true.
    private(set) var holding = false
    private var holdCounts = false

    private struct Answer {
        let nonce, hash: String
        let at: TimeInterval
    }

    /// - Parameter clock: seconds of a clock that also runs while the device
    ///   sleeps. The app never compares the clock of the device with the
    ///   clock of the daemon.
    init(offer: Offer, hash: String, message: String? = nil, clock: @escaping () -> TimeInterval, send: @escaping Send) {
        self.offer = offer
        self.message = message
        self.clock = clock
        self.send = send
        openedAt = clock()
        answers = [Answer(nonce: offer.nonce, hash: hash, at: openedAt)]
        lifetime = offer.facts.lifetimes.first ?? 0
    }

    var facts: Facts { offer.facts }
    var isCommand: Bool { facts.command != nil }

    var secondsLeft: Int { max(0, Int((Double(offer.expiresAt - offer.issuedAt) - elapsed).rounded(.up))) }
    var expired: Bool { secondsLeft == 0 }
    var armed: Bool { elapsed >= Self.armDelay }
    /// A command needs each variable.
    var selectionComplete: Bool {
        isCommand ? selected.count == facts.credentials.count : !selected.isEmpty
    }
    var canApprove: Bool { armed && selectionComplete && !busy && !expired }
    /// A rejection needs no delay and no hold.
    var canDeny: Bool { !busy && !expired }
    var canSelect: Bool { !busy && !expired }

    var groups: [VaultGroup] {
        var order: [String] = []
        var items: [String: [Credential]] = [:]
        for credential in facts.credentials {
            let title = DisplayText.vaultTitle(account: credential.account, vault: credential.vault)
            if items[title] == nil { order.append(title) }
            items[title, default: []].append(credential)
        }
        return order.map { title in
            let group = items[title] ?? []
            return VaultGroup(title: title, items: group, offersSelectAll: facts.environments == ["dev"] && group.count > 3)
        }
    }

    /// Takes a newer answer for the same request. Returns false if it shows
    /// something else; then this card is not valid any more.
    func refresh(_ newer: Offer, hash: String) -> Bool {
        guard newer.showsTheSame(as: offer) else { return false }
        answers.append(Answer(nonce: newer.nonce, hash: hash, at: clock()))
        // The newest one that is old enough replaces each older one.
        if let ripe = answers.lastIndex(where: isRipe) { answers.removeFirst(ripe) }
        return true
    }

    /// The daemon takes an approval only 1.5 s after the fetch of its nonce.
    private func isRipe(_ answer: Answer) -> Bool { clock() - answer.at >= Self.armDelay }

    func tick() { elapsed = clock() - openedAt }

    func toggle(_ id: String) {
        guard canSelect, facts.credentials.contains(where: { $0.id == id }) else { return }
        selected.formSymmetricDifference([id])
    }

    func selectAll(_ group: VaultGroup) {
        guard canSelect, group.offersSelectAll else { return }
        selected.formUnion(group.items.map(\.id))
    }

    /// Only a lifetime that the daemon offers.
    func select(lifetime: Int64) {
        guard canSelect, facts.lifetimes.contains(lifetime) else { return }
        self.lifetime = lifetime
    }

    // MARK: Hold

    /// The finger is down. A hold that starts while the approval is locked
    /// never counts, also when the approval opens during the hold.
    func holdBegan() {
        tick()
        holdCounts = canApprove
        holding = holdCounts
    }

    func holdEnded() { holding = false }

    /// The finger was down for the full time.
    func holdCompleted() async {
        guard holdCounts else { return }
        holdCounts = false
        holding = false
        await approve()
    }

    // MARK: Decision

    /// Called after the full hold, or after the second step of VoiceOver.
    func approve() async {
        tick()
        guard canApprove, let answer = answers.last(where: isRipe) else { return }
        // The order of the request, not of the touches.
        await decide(.approve, scope: facts.credentials.map(\.id).filter(selected.contains), lifetime: lifetime, answer)
    }

    func deny() async {
        tick()
        guard canDeny, let answer = answers.last else { return }
        await decide(.deny, scope: [], lifetime: 0, answer)
    }

    private func decide(_ kind: Decision.Kind, scope: [String], lifetime: Int64, _ answer: Answer) async {
        busy = true
        message = nil
        defer { busy = false }
        let decision = Decision(v: 1, requestId: offer.requestId, viewHash: answer.hash, decision: kind, scope: scope,
                                lifetimeSeconds: lifetime, expiresAt: offer.expiresAt, nonce: answer.nonce,
                                device: offer.device)
        do {
            try await send(decision, UIText.authReason(facts, count: scope.count))
        } catch {
            message = error.localizedDescription
        }
    }
}
