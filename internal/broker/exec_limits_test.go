package broker

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/approval/fakeui"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/auditstats"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/session"
)

// orphan sends an exec_result for which no delivery waits.
func (h *harness) orphan(s session.Session, n int) *protocol.Error {
	h.t.Helper()
	_, e := h.b.ExecResult(context.Background(), s, &protocol.ExecResult{ID: "r" + strconv.Itoa(n), RequestID: "none-" + strconv.Itoa(n)})
	return e
}

// fill makes the session hold n deliveries that wait for their
// exec_result. One approval covers the grant for all of them.
func (h *harness) fill(s session.Session, n int) {
	h.t.Helper()
	h.rec.Enqueue(fakeui.ReplyApproveAll())
	for i := 0; i < n; i++ {
		if r := h.exec(s, execReq(h.t, "/usr/bin/true", nil, "DB_PASSWORD", refTest)); r.err != nil {
			h.t.Fatalf("request %d: %v", i+1, r.err)
		}
	}
}

// errorsWith returns the entries of the type error with the detail prefix.
func (h *harness) errorsWith(prefix string) []audit.Entry {
	var out []audit.Entry
	for _, e := range h.eventsOf(audit.EventError) {
		if strings.HasPrefix(e.Result.Detail, prefix) {
			out = append(out, e)
		}
	}
	return out
}

func (h *harness) chainOK() {
	h.t.Helper()
	if v, err := h.inner.Verify(context.Background()); err != nil || !v.OK {
		h.t.Fatalf("Verify = %+v, %v", v, err)
	}
}

// T63: a session writes at most 10 errors for an exec_result without a
// delivery. The next one writes one entry that names the limit, then
// nothing until the session ends. The end writes the number. The answer
// stays invalid_request.
func TestExecResultWithoutDeliveryLimit(t *testing.T) {
	s := sess("s-1", "beispielprojekt")
	h := newHarness(t)
	for i := 1; i <= 10; i++ {
		if e := h.orphan(s, i); e == nil || e.Code != protocol.CodeInvalidRequest {
			t.Fatalf("result %d = %v; want invalid_request", i, e)
		}
	}
	if n := len(h.eventsOf(audit.EventError)); n != 10 {
		t.Fatalf("error events after 10 results = %d, want 10", n)
	}
	for i := 11; i <= 15; i++ {
		if e := h.orphan(s, i); e == nil || e.Code != protocol.CodeInvalidRequest {
			t.Fatalf("result %d = %v; want invalid_request", i, e)
		}
	}
	if n := len(h.eventsOf(audit.EventError)); n != 11 {
		t.Fatalf("error events after 15 results = %d, want 11", n)
	}
	if l := h.errorsWith(audit.DetailExecResultLimit); len(l) != 1 || l[0].Result.Code != protocol.CodeInvalidRequest {
		t.Fatalf("limit entries = %+v, want exactly one", l)
	}
	h.b.SessionEnded(s)
	sum := h.errorsWith(audit.DetailExecResultSuppressed)
	if len(sum) != 1 || !strings.HasSuffix(sum[0].Result.Detail, ": 5") {
		t.Fatalf("summary entries = %+v, want one with the number 5", sum)
	}
	// Another session starts at 0.
	s2 := sess("s-2", "beispielprojekt")
	if e := h.orphan(s2, 1); e == nil || e.Code != protocol.CodeInvalidRequest {
		t.Fatalf("other session = %v", e)
	}
	if n := len(h.eventsOf(audit.EventError)); n != 13 {
		t.Errorf("error events = %d, want 13", n)
	}
	// A session that stays under the limit writes no summary.
	h.b.SessionEnded(s2)
	if n := len(h.errorsWith(audit.DetailExecResultSuppressed)); n != 1 {
		t.Errorf("summary entries = %d, want 1", n)
	}
	h.chainOK()
}

// T63: the limit does not count a result with a delivery.
func TestExecResultLimitIgnoresDeliveries(t *testing.T) {
	s := sess("s-1", "beispielprojekt")
	h := newHarness(t)
	h.fill(s, 3)
	for i := 1; i <= 3; i++ {
		if _, e := h.b.ExecResult(context.Background(), s, &protocol.ExecResult{ID: "r" + strconv.Itoa(i), RequestID: "x" + strconv.Itoa(i)}); e != nil {
			t.Fatal(e)
		}
	}
	for i := 1; i <= 10; i++ {
		_ = h.orphan(s, i)
	}
	if n := len(h.errorsWith(audit.DetailExecResultLimit)); n != 0 {
		t.Errorf("limit entries = %d, want 0", n)
	}
}

// T64: with 64 deliveries that wait, a further request_exec ends with
// invalid_request before the approval request. The broker drops no
// delivery.
func TestExecRejectsWhenSixtyFourWait(t *testing.T) {
	s := sess("s-1", "beispielprojekt")
	h := newHarness(t)
	h.fill(s, 64)
	approvals := h.approvals()
	r := h.exec(s, execReq(t, "/usr/bin/true", nil, "DB_PASSWORD", refTest))
	if r.code() != protocol.CodeInvalidRequest || r.creds != nil {
		t.Fatalf("65th request: %v, %v; want invalid_request", r.creds, r.err)
	}
	if !strings.Contains(r.err.Message, "too many commands wait for their result") {
		t.Errorf("message = %q", r.err.Message)
	}
	if h.approvals() != approvals {
		t.Error("the human saw an approval request")
	}
	den := h.eventsOf(audit.EventDenial)
	if len(den) != 1 || den[0].Result.Code != protocol.CodeInvalidRequest {
		t.Errorf("denial events = %+v", den)
	}
	if n := len(h.eventsOf(audit.EventDelivery)); n != 64 {
		t.Errorf("deliveries = %d, want 64", n)
	}
	// The oldest delivery still takes its result.
	if _, e := h.b.ExecResult(context.Background(), s, &protocol.ExecResult{ID: "r1", RequestID: "x1"}); e != nil {
		t.Fatalf("result of the oldest delivery: %v", e)
	}
	if n := len(h.eventsOf(audit.EventExecution)); n != 1 {
		t.Errorf("execution events = %d, want 1", n)
	}
	// One place is free again.
	if r := h.exec(s, execReq(t, "/usr/bin/true", nil, "DB_PASSWORD", refTest)); r.err != nil {
		t.Errorf("request after a free place: %v", r.err)
	}
	// Another session has its own list.
	h.rec.Enqueue(fakeui.ReplyApproveAll())
	if r := h.exec(sess("s-2", "beispielprojekt"), execReq(t, "/usr/bin/true", nil, "DB_PASSWORD", refTest)); r.err != nil {
		t.Errorf("other session: %v", r.err)
	}
}

// T65: the end of a session writes the event execution without a result
// for each delivery that still waits. The event has the command and the
// grant, no result fields and the note no_result.
func TestExecSessionEndClosesWaitingDeliveries(t *testing.T) {
	s := sess("s-1", "beispielprojekt")
	h := newHarness(t)
	h.fill(s, 3)
	if _, e := h.b.ExecResult(context.Background(), s, &protocol.ExecResult{ID: "r2", RequestID: "x2"}); e != nil {
		t.Fatal(e)
	}
	h.b.SessionEnded(s)
	var none []audit.Entry
	for _, e := range h.eventsOf(audit.EventExecution) {
		if e.Result.Detail == audit.DetailNoResult {
			none = append(none, e)
		}
	}
	if len(none) != 2 {
		t.Fatalf("no_result events = %d, want 2", len(none))
	}
	for i := range none {
		e := none[i]
		if e.Execution != nil || e.Command == nil || e.Command.Program == "" || e.Result.GrantID == "" {
			t.Errorf("event %d = %+v", i, e)
		}
		if e.Verified.SessionID != s.Facts.SessionID {
			t.Errorf("event %d has another session", i)
		}
		if got := auditstats.ExecutionText(e.Execution); got != "no result" {
			t.Errorf("text = %q", got)
		}
	}
	// A second end of the session writes nothing more.
	h.b.SessionEnded(s)
	if n := len(h.eventsOf(audit.EventExecution)); n != 3 {
		t.Errorf("execution events = %d, want 3", n)
	}
	h.chainOK()
}

// T64: parallel requests fill the list while a command waits for its
// approval. The check before the delivery rejects it: no delivery, no
// dropped delivery (D97, point 2).
func TestExecRejectsWhenListFillsDuringApproval(t *testing.T) {
	s := sess("s-1", "beispielprojekt")
	h := newHarness(t)
	h.fill(s, 63)
	open, release := make(chan struct{}), make(chan struct{})
	h.rec.Enqueue(func(ctx context.Context, req approval.Request) (approval.Decision, error) {
		close(open)
		<-release
		return fakeui.ReplyApproveAll()(ctx, req)
	})
	done := make(chan execResult, 1)
	go func() {
		// Another program: the grant of /usr/bin/true does not cover it.
		done <- h.exec(s, execReq(t, "/usr/bin/false", nil, "DB_PASSWORD", refTest))
	}()
	<-open
	if r := h.exec(s, execReq(t, "/usr/bin/true", nil, "DB_PASSWORD", refTest)); r.err != nil {
		t.Fatalf("64th request: %v", r.err)
	}
	close(release)
	r := <-done
	if r.code() != protocol.CodeInvalidRequest || r.creds != nil || !strings.Contains(r.err.Message, "too many commands wait for their result") {
		t.Fatalf("request during the approval: %v, %v; want invalid_request", r.creds, r.err)
	}
	if n := len(h.eventsOf(audit.EventDelivery)); n != 64 {
		t.Errorf("deliveries = %d, want 64", n)
	}
	if n := len(h.eventsOf(audit.EventDenial)); n != 1 {
		t.Errorf("denial events = %d, want 1", n)
	}
	if n := h.b.execPendingCount(s.Facts.SessionID); n != 64 {
		t.Errorf("waiting deliveries = %d, want 64", n)
	}
}
