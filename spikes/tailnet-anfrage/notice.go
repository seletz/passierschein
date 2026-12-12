package tailnetspike

import (
	"encoding/json"
	"net"
	"time"
)

// UnixNotifier returns a Notify function for option O2. The daemon is the
// client of a Unix socket of pa (mode 0600). The send runs in its own
// goroutine with a short deadline. A missing or slow pa never blocks or
// fails a request; the result goes to sent (for the spike) only.
func UnixNotifier(path string, timeout time.Duration, sent func(n Notice, err error)) func(Notice) {
	return func(n Notice) {
		go func() {
			c, err := net.DialTimeout("unix", path, timeout)
			if err != nil {
				sent(n, err)
				return
			}
			defer c.Close()
			_ = c.SetDeadline(time.Now().Add(timeout))
			err = json.NewEncoder(c).Encode(n)
			sent(n, err)
		}()
	}
}
