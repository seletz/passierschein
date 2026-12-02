package auditdemo

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/audit/sqlite"
	"github.com/seletz/passierschein/internal/auditstats"
	"github.com/seletz/passierschein/internal/clock"
)

func TestGenerateExec(t *testing.T) {
	// T38 (evaluation of D65, G50): the demo of the exec way has the
	// command on request, grant and delivery, one execution per command,
	// and an intact chain.
	start := time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)
	clk := clock.NewFake(start.Add(-time.Hour))
	s, err := sqlite.Open(filepath.Join(t.TempDir(), "audit.db"), sqlite.WithClock(clk))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	ctx := context.Background()
	if err := GenerateExec(ctx, s, clk, start); err != nil {
		t.Fatal(err)
	}
	entries, err := s.List(ctx, audit.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	st := auditstats.Compute(entries, auditstats.Scope{}, time.UTC, 5)
	if st.ExecDeliveries != 2 || st.Executions != 2 || st.ExecutionsFailed != 1 || st.Popups != 2 {
		t.Errorf("stats = %+v", st)
	}
	for _, e := range entries {
		switch e.Type {
		case audit.EventRequest, audit.EventGrant, audit.EventDelivery, audit.EventExecution:
			if e.Command == nil || e.Command.Way != audit.WayExec {
				t.Errorf("entry %d (%s) has no command of the exec way", e.Seq, e.Type)
			}
		}
	}
	v, err := s.Verify(ctx)
	if err != nil || !v.OK {
		t.Errorf("verify = %+v, %v", v, err)
	}
}
