package clock

import "time"

// Passed reports whether the time limit is over. It compares the monotonic
// time and the time of the day: the monotonic clock of a Mac stands still
// while the Mac sleeps.
func Passed(now, limit time.Time) bool {
	return !now.Before(limit) || !now.Round(0).Before(limit.Round(0))
}
