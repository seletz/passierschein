package clock

import (
	"testing"
	"time"
)

// The limit itself is over. Go has no way to make a time whose monotonic
// clock differs from its time of the day, so no test shows a sleep of the Mac.
func TestPassed(t *testing.T) {
	now := time.Now()
	for _, tt := range []struct {
		name       string
		now, limit time.Time
		want       bool
	}{
		{"before", now, now.Add(time.Second), false},
		{"at the limit", now, now, true},
		{"after", now.Add(time.Second), now, true},
		{"without a monotonic clock", now.Add(time.Hour).Round(0), now.Add(time.Minute).Round(0), true},
	} {
		if got := Passed(tt.now, tt.limit); got != tt.want {
			t.Errorf("%s: Passed() = %v", tt.name, got)
		}
	}
}
