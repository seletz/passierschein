package broker

import (
	"context"
	"testing"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/approval/fakeui"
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
