package broker

import (
	"context"
	"testing"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/approval/fakeui"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/protocol"
)

// T48: the approval request names the account of each entry, in both
// ways. The account comes from the configuration (D74, D70), never from
// the request of the agent. refPass is in a vault of privat, refInfra in a
// vault of firma.
func TestApprovalRequestNamesAccount(t *testing.T) {
	s := sess("s-1", "beispielprojekt")
	want := map[string]string{
		"beispiel.app.k8s-dev":   "privat",
		"beispiel.infra.k8s-dev": "firma",
	}
	for _, tt := range []struct {
		name string
		run  func(h *harness)
	}{
		{"request_credentials", func(h *harness) {
			if r := h.approveFlow(s, refPass, refInfra); r.err != nil {
				t.Fatalf("result: %v", r.err)
			}
		}},
		{"request_exec", func(h *harness) {
			r := h.exec(s, execReq(t, "/usr/bin/true", nil, "DB_PASSWORD", refPass, "INFRA_PASSWORD", refInfra))
			if r.err != nil {
				t.Fatalf("result: %v", r.err)
			}
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, withTwoAccounts())
			h.rec.Enqueue(fakeui.ReplyApproveAll())
			tt.run(h)
			reqs := h.rec.Requests()
			if len(reqs) != 1 {
				t.Fatalf("approval requests = %d; want 1", len(reqs))
			}
			creds := reqs[0].Credentials
			if len(creds) != 2 {
				t.Fatalf("credentials = %+v; want 2", creds)
			}
			seen := map[string]bool{}
			for _, c := range creds {
				if c.Account == "" {
					t.Errorf("entry %s (%s) has no account", c.ID, c.Vault)
				}
				if c.Account != want[c.Vault] {
					t.Errorf("entry %s: account = %q, want %q from the configuration", c.ID, c.Account, want[c.Vault])
				}
				seen[c.Account] = true
			}
			if !seen["privat"] || !seen["firma"] {
				t.Errorf("accounts = %v; want privat and firma", seen)
			}
		})
	}
}

// T48: the deviation of an existing grant names the account of the new
// entry too.
func TestApprovalRequestNamesAccountOnDeviation(t *testing.T) {
	s := sess("s-1", "beispielprojekt")
	h := newHarness(t, withTwoAccounts())
	h.rec.Enqueue(fakeui.ReplyApproveAll(), fakeui.ReplyApproveAll())
	if r := h.approveFlow(s, refPass); r.err != nil {
		t.Fatalf("first request: %v", r.err)
	}
	if r := h.approveFlow(s, refInfra); r.err != nil {
		t.Fatalf("second request: %v", r.err)
	}
	reqs := h.rec.Requests()
	if len(reqs) != 2 {
		t.Fatalf("approval requests = %d; want 2", len(reqs))
	}
	got := reqs[1].Credentials
	if len(got) != 1 || got[0].Account != "firma" || got[0].Deviation != approval.DeviationNewVault {
		t.Errorf("deviation entries = %+v; want one entry of firma with new_vault", got)
	}
}

// T48, D74: a38 grants list names the account of each reference of a live
// grant, from the configuration. The answer to grant_status (agent socket)
// carries no account, like the other fields of the admin socket.
func TestGrantsListNamesAccount(t *testing.T) {
	s := sess("s-1", "beispielprojekt")
	h := newHarness(t, withTwoAccounts())
	h.rec.Enqueue(fakeui.ReplyApproveAll())
	if r := h.approveFlow(s, refPass, refInfra); r.err != nil {
		t.Fatalf("result: %v", r.err)
	}
	grants := h.grants()
	if len(grants) != 1 {
		t.Fatalf("grants = %+v; want 1", grants)
	}
	g := grants[0]
	if len(g.Accounts) != len(g.References) {
		t.Fatalf("accounts = %v for %d references; want one account per reference", g.Accounts, len(g.References))
	}
	want := map[string]string{"beispiel.app.k8s-dev": "privat", "beispiel.infra.k8s-dev": "firma"}
	for i, r := range g.References {
		if g.Accounts[i] != want[r.Vault] {
			t.Errorf("reference %s: account = %q, want %q", r, g.Accounts[i], want[r.Vault])
		}
	}
	st, e := h.b.GrantStatus(context.Background(), s, &protocol.GrantStatus{ID: "st1"})
	if e != nil {
		t.Fatalf("grant_status: %v", e)
	}
	for _, g := range st.Grants {
		if g.Accounts != nil {
			t.Errorf("grant_status names accounts %v; the agent socket gets none", g.Accounts)
		}
	}
}

// T48, D74, D93: each event of the audit log with a vault names the
// account of each reference from the configuration, in both ways. Each
// variable of a command names the account of its reference. The chain
// stays intact. A denial and the end of a session name the account too.
func TestAuditNamesAccount(t *testing.T) {
	s := sess("s-1", "beispielprojekt")
	want := map[string]string{"beispiel.app.k8s-dev": "privat", "beispiel.infra.k8s-dev": "firma"}
	for _, tt := range []struct {
		name  string
		reply fakeui.Reply
		run   func(t *testing.T, h *harness)
		types []audit.EventType
	}{
		{"request_credentials", fakeui.ReplyApproveAll(), func(t *testing.T, h *harness) {
			if r := h.approveFlow(s, refPass, refInfra); r.err != nil {
				t.Fatalf("result: %v", r.err)
			}
		}, []audit.EventType{audit.EventRequest, audit.EventBundle, audit.EventDecision, audit.EventGrant, audit.EventDelivery}},
		{"request_exec", fakeui.ReplyApproveAll(), func(t *testing.T, h *harness) {
			r := h.exec(s, execReq(t, "/usr/bin/true", nil, "DB_PASSWORD", refPass, "INFRA_PASSWORD", refInfra))
			if r.err != nil {
				t.Fatalf("result: %v", r.err)
			}
		}, []audit.EventType{audit.EventRequest, audit.EventDecision, audit.EventGrant, audit.EventDelivery}},
		{"denial", fakeui.ReplyDeny(), func(t *testing.T, h *harness) {
			_ = h.approveFlow(s, refPass, refInfra)
		}, []audit.EventType{audit.EventRequest, audit.EventDenial}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, withTwoAccounts())
			h.rec.Enqueue(tt.reply)
			tt.run(t, h)
			seen := map[audit.EventType]bool{}
			for _, e := range h.events() {
				if len(e.References) == 0 {
					continue
				}
				seen[e.Type] = true
				if len(e.Accounts) != len(e.References) {
					t.Errorf("%d %s: accounts %v for %d references", e.Seq, e.Type, e.Accounts, len(e.References))
					continue
				}
				for i, r := range e.References {
					if e.Accounts[i] != want[r.Vault] {
						t.Errorf("%d %s: account of %s = %q, want %q", e.Seq, e.Type, r, e.Accounts[i], want[r.Vault])
					}
				}
				if e.Command != nil {
					for _, v := range e.Command.Env {
						if v.Account != want[v.Reference.Vault] {
							t.Errorf("%d %s: account of variable %s = %q, want %q", e.Seq, e.Type, v.Name, v.Account, want[v.Reference.Vault])
						}
					}
				}
			}
			for _, typ := range tt.types {
				if !seen[typ] {
					t.Errorf("no event %s with references; events %v", typ, h.types())
				}
			}
			if v, err := h.inner.Verify(context.Background()); err != nil || !v.OK {
				t.Errorf("Verify = %+v, %v", v, err)
			}
		})
	}
}

// T48: with the fake backend and a vault without account, the events have
// no accounts and keep the old form.
func TestAuditWithoutAccount(t *testing.T) {
	h := newHarness(t)
	for i := range h.cfg.Vaults {
		h.cfg.Vaults[i].Account = ""
	}
	h.rec.Enqueue(fakeui.ReplyApproveAll())
	if r := h.approveFlow(sess("s-1", "beispielprojekt"), refPass); r.err != nil {
		t.Fatalf("result: %v", r.err)
	}
	for _, e := range h.events() {
		if e.Accounts != nil {
			t.Errorf("%d %s: accounts %v; want none", e.Seq, e.Type, e.Accounts)
		}
	}
}
