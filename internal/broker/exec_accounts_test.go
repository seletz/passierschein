package broker

import (
	"context"
	"testing"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/approval/fakeui"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/protocol"
)

// T52, F25, D73: a request_exec with references from two accounts delivers
// both values to the command. With one account locked, the request ends
// with the error of request_credentials in that case, delivers no value
// and leaves no grant. The account of the other vault does not matter.
func TestExecTwoAccounts(t *testing.T) {
	s := sess("s-1", "beispielprojekt")
	// refPass belongs to privat, refInfra to firma.
	vars := []string{"DB_PASSWORD", refPass, "INFRA_PASSWORD", refInfra}

	t.Run("both accounts deliver", func(t *testing.T) {
		h := newHarness(t, withTwoAccounts())
		h.rec.Enqueue(fakeui.ReplyApproveAll())
		r := h.exec(s, execReq(t, "/usr/bin/true", nil, vars...))
		if r.err != nil {
			t.Fatalf("result: %v", r.err)
		}
		if got := r.value("DB_PASSWORD"); got != marker {
			t.Errorf("value of privat is not delivered")
		}
		if got := r.value("INFRA_PASSWORD"); got != "beispiel-wert-6" {
			t.Errorf("value of firma is not delivered")
		}
		if h.be.ReadsOf(ref(t, refPass)) != 1 || h.be.ReadsOf(ref(t, refInfra)) != 1 {
			t.Errorf("reads = %d, %d; want 1 each", h.be.ReadsOf(ref(t, refPass)), h.be.ReadsOf(ref(t, refInfra)))
		}
	})

	// The error of request_credentials with the same locked account.
	want := func(t *testing.T, account string, refs ...string) *protocol.Error {
		h := newHarness(t, withTwoAccounts())
		h.lockAccount(account, true)
		r := h.do(s, refs...)
		if r.creds != nil || r.code() != protocol.CodeBackendLocked {
			t.Fatalf("request_credentials: %v, %v; want backend_locked", r.creds, r.err)
		}
		return r.err
	}

	for _, tt := range []struct {
		name    string
		account string
		vars    []string
		refs    []string
	}{
		{"firma locked", "firma", vars, []string{refPass, refInfra}},
		{"privat locked", "privat", vars, []string{refPass, refInfra}},
		{"firma locked, order reversed", "firma", []string{"INFRA_PASSWORD", refInfra, "DB_PASSWORD", refPass}, []string{refInfra, refPass}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			wantErr := want(t, tt.account, tt.refs...)
			h := newHarness(t, withTwoAccounts())
			h.lockAccount(tt.account, true)
			r := h.exec(s, execReq(t, "/usr/bin/true", nil, tt.vars...))
			if r.creds != nil || r.code() != protocol.CodeBackendLocked {
				t.Fatalf("result = %v, %v; want backend_locked", r.creds, r.err)
			}
			if r.err.Error() != wantErr.Error() {
				t.Errorf("error = %q, want the error of request_credentials %q", r.err, wantErr)
			}
			if h.approvals() != 0 || h.be.Reads() != 0 {
				t.Errorf("approvals = %d, reads = %d; want 0, 0", h.approvals(), h.be.Reads())
			}
			if len(h.grants()) != 0 {
				t.Errorf("grants = %+v; want none", h.grants())
			}
			errs := h.eventsOf(audit.EventError)
			if len(errs) != 1 || errs[0].Result.Code != protocol.CodeBackendLocked {
				t.Errorf("error events = %+v", errs)
			}
			if n := len(h.eventsOf(audit.EventDelivery)); n != 0 {
				t.Errorf("delivery events = %d; want none", n)
			}
		})
	}

	t.Run("the account fails after the approval", func(t *testing.T) {
		// The account locks between the approval and the read: no value.
		h := newHarness(t, withTwoAccounts())
		h.rec.Enqueue(func(ctx context.Context, req approval.Request) (approval.Decision, error) {
			h.lockAccount("firma", true)
			return fakeui.AutoApprove{}.Approve(ctx, req)
		})
		r := h.exec(s, execReq(t, "/usr/bin/true", nil, vars...))
		if r.creds != nil || r.code() != protocol.CodeBackendLocked {
			t.Fatalf("result = %v, %v; want backend_locked", r.creds, r.err)
		}
		if h.be.ReadsOf(ref(t, refInfra)) != 0 {
			t.Errorf("a locked account was read")
		}
	})

	t.Run("a locked account does not lock the other", func(t *testing.T) {
		h := newHarness(t, withTwoAccounts())
		h.lockAccount("firma", true)
		h.rec.Enqueue(fakeui.ReplyApproveAll())
		r := h.exec(s, execReq(t, "/usr/bin/true", nil, "DB_PASSWORD", refPass))
		if r.err != nil || r.value("DB_PASSWORD") != marker {
			t.Fatalf("result: %v; want the value of privat", r.err)
		}
	})
}
