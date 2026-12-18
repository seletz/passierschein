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
	end := time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)
	clk := clock.NewFake(end.Add(-time.Hour))
	s, err := sqlite.Open(filepath.Join(t.TempDir(), "audit.db"), sqlite.WithClock(clk))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	ctx := context.Background()
	if err := GenerateExec(ctx, s, clk, end); err != nil {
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
	// The events have their own times before the end: the command of test
	// starts 20 minutes before the end, the command of prod 10 minutes
	// later, and the events of a command are 2 seconds apart.
	if len(entries) != 12 {
		t.Fatalf("entries = %d, want 12", len(entries))
	}
	for i, e := range entries {
		want := end.Add(-20*time.Minute + time.Duration(i/6)*10*time.Minute + time.Duration(i%6)*2*time.Second)
		if !e.Time.Equal(want) {
			t.Errorf("entry %d (%s) at %s, want %s", e.Seq, e.Type, e.Time.Format(time.RFC3339), want.Format(time.RFC3339))
		}
		if !e.Time.Before(end) {
			t.Errorf("entry %d is not before the end", e.Seq)
		}
	}
	v, err := s.Verify(ctx)
	if err != nil || !v.OK {
		t.Errorf("verify = %+v, %v", v, err)
	}
}

func TestGenerateExecClockAfterStart(t *testing.T) {
	// T38 (evaluation of D65, G50): a clock after the first time of the
	// demo is an error, not a row of events with the same time.
	end := time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)
	clk := clock.NewFake(end.Add(-time.Minute))
	s, err := sqlite.Open(filepath.Join(t.TempDir(), "audit.db"), sqlite.WithClock(clk))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if err := GenerateExec(context.Background(), s, clk, end); err == nil {
		t.Error("no error for a clock after the start")
	}
}
