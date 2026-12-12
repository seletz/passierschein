// T48 (window): the approval request names the 1Password account of each
// entry (D74). The account comes from the configuration of the daemon. A
// request of the fake backend has no account; the window then shows the
// vault alone.
import Foundation
import Testing
@testable import A38ApprovalCore

@MainActor
@Suite("Account of a vault")
struct AccountTests {
    let clock = TestClock()

    func model(_ request: ApprovalRequest) -> ApprovalViewModel {
        let clock = self.clock
        return ApprovalViewModel(request: request, authenticator: FakeAuthenticator(), startedAt: clock.now,
                                 clock: { clock.now }, timeZone: TimeZone(identifier: "Europe/Berlin")!)
    }

    @Test("T48: the samples with two accounts keep the account of each entry",
          arguments: ["accounts", "exec-accounts"])
    func samplesDecode(name: String) throws {
        let request = try Fixtures.sampleRequest(name)
        let accounts = Dictionary(uniqueKeysWithValues: request.credentials.map { ($0.id, $0.account) })
        #expect(request.credentials.allSatisfy { $0.account != nil })
        #expect(Set(accounts.values.compactMap { $0 }) == ["privat", "firma"])
    }

    @Test("T48: a vault group shows the account before the vault")
    func groupTitle() throws {
        let m = model(try Fixtures.sampleRequest("accounts"))
        #expect(m.groups.map(\.title) == ["privat · beispiel.app.k8s-dev", "firma · beispiel.infra.k8s-dev"])
        #expect(m.groups.map(\.account) == ["privat", "firma"])
    }

    @Test("T48: each variable of a command names the account of its credential")
    func variableReference() throws {
        let m = model(try Fixtures.sampleRequest("exec-accounts"))
        #expect(m.variableRows.map(\.reference) == [
            "privat · beispiel.app.k8s-dev › datenbank-dev › password",
            "firma · beispiel.infra.k8s-dev › dns-dev › api-token",
        ])
    }

    @Test("T48: an entry without account (fake backend) shows the vault alone")
    func withoutAccount() throws {
        let m = model(try Fixtures.sampleRequest("bundle"))
        #expect(m.request.credentials.allSatisfy { $0.account == nil })
        #expect(m.groups.map(\.title) == ["beispiel.app.k8s-dev", "beispiel.infra.k8s-dev"])
        let exec = model(try Fixtures.sampleRequest("exec-dev"))
        #expect(exec.variableRows.map(\.reference) == ["beispiel.app.k8s-dev › datenbank-dev › password"])
    }

    @Test("T48: an empty account counts as no account")
    func emptyAccount() throws {
        var tree = Fixtures.requestTree()
        var list = tree["credentials"] as! [[String: Any]]
        list[0]["account"] = ""
        tree["credentials"] = list
        guard case .request(let r) = try decodeMessage(Fixtures.json(tree)) else {
            Issue.record("not a request")
            return
        }
        #expect(r.credentials[0].account == nil)
    }

    /// An account that breaks the rule of the configuration (D71).
    @Test("T48: the app rejects an account that is no account name",
          arguments: ["Privat", "-privat", "privat firma", "privat\u{202E}", String(repeating: "a", count: 33)])
    func invalidAccount(value: String) throws {
        try expectRejected(value)
    }

    @Test("T48: the app rejects an account that is not a string")
    func accountNotString() throws {
        try expectRejected(7)
    }

    private func expectRejected(_ value: Any) throws {
        var tree = Fixtures.requestTree()
        var list = tree["credentials"] as! [[String: Any]]
        list[0]["account"] = value
        tree["credentials"] = list
        let data = Fixtures.json(tree)
        #expect(throws: ProtocolError.self) { try decodeMessage(data) }
    }
}
