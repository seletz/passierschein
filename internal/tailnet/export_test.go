package tailnet

import (
	"testing"
	"time"
)

// CheckTags checks the tags of a node after its join.
var CheckTags = checkTags

// SetKeepalive changes the keepalive of the nodes that start in the test.
func SetKeepalive(t testing.TB, idle, interval time.Duration) {
	oldIdle, oldInterval := keepaliveIdle, keepaliveInterval
	keepaliveIdle, keepaliveInterval = idle, interval
	t.Cleanup(func() { keepaliveIdle, keepaliveInterval = oldIdle, oldInterval })
}
