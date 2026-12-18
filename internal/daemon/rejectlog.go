package daemon

import (
	"maps"
	"sync"
	"time"
)

// Limits of the log for rejected nodes. A node of the tailnet can connect
// in a loop without an admission.
const (
	rejectLogInterval = time.Minute
	maxRejectKeys     = 256
)

// rejectKey is one kind of rejection.
type rejectKey struct{ world, nodeID, reason string }

// rejectLog decides which rejections go to the log: for each kind the first
// one, then at most one in each interval with the number of skipped ones.
type rejectLog struct {
	mu      sync.Mutex
	entries map[rejectKey]*rejectEntry
}

type rejectEntry struct {
	written time.Time
	skipped int
}

func newRejectLog() *rejectLog { return &rejectLog{entries: map[rejectKey]*rejectEntry{}} }

// note counts a rejection. It reports whether the log gets a line, and how
// many rejections of this kind had no line since the last one. If there are
// too many kinds, the other ones of a world share one line.
func (l *rejectLog) note(key rejectKey, now time.Time) (write bool, skipped int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[key]
	if !ok && len(l.entries) >= maxRejectKeys {
		maps.DeleteFunc(l.entries, func(_ rejectKey, e *rejectEntry) bool { return now.Sub(e.written) >= rejectLogInterval })
		if len(l.entries) >= maxRejectKeys {
			key = rejectKey{world: key.world}
			e, ok = l.entries[key]
		}
	}
	if !ok {
		l.entries[key] = &rejectEntry{written: now}
		return true, 0
	}
	if now.Sub(e.written) < rejectLogInterval {
		e.skipped++
		return false, 0
	}
	skipped = e.skipped
	*e = rejectEntry{written: now}
	return true, skipped
}
