package daemon

import (
	"maps"
	"sync"
	"time"
)

// Limits of the log for the nodes of the worlds. A node of the tailnet can
// connect in a loop.
const (
	logInterval = time.Minute
	maxLogKeys  = 256
	// sessionLogLines is the number of sessions of one VM that the log
	// names in each interval.
	sessionLogLines = 10
)

// logKey is one kind of event of a node.
type logKey struct{ world, nodeID, kind string }

// logLimit decides which events go to the log: for each kind the first ones
// of each interval, then the number of skipped ones.
type logLimit struct {
	lines   int // in each interval
	mu      sync.Mutex
	entries map[logKey]*logEntry
}

type logEntry struct {
	since   time.Time // start of the interval
	written int
	skipped int
}

func newLogLimit(lines int) *logLimit {
	return &logLimit{lines: lines, entries: map[logKey]*logEntry{}}
}

// note counts an event. It reports whether the log gets a line, and how
// many events of this kind had no line in the interval before. If there are
// too many kinds, the other ones of a world share their lines.
func (l *logLimit) note(key logKey, now time.Time) (write bool, skipped int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[key]
	if !ok && len(l.entries) >= maxLogKeys {
		maps.DeleteFunc(l.entries, func(_ logKey, e *logEntry) bool { return now.Sub(e.since) >= logInterval })
		if len(l.entries) >= maxLogKeys {
			key = logKey{world: key.world}
			e, ok = l.entries[key]
		}
	}
	switch {
	case !ok:
		l.entries[key] = &logEntry{since: now, written: 1}
		return true, 0
	case now.Sub(e.since) >= logInterval:
		skipped = e.skipped
		*e = logEntry{since: now, written: 1}
		return true, skipped
	case e.written < l.lines:
		e.written++
		return true, 0
	}
	e.skipped++
	return false, 0
}
