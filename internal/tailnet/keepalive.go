package tailnet

import (
	"os"
	"sync"
	"time"

	"tailscale.com/envknob"
)

// The keepalive of a connection to the node. tsnet has a default of more
// than two hours. A VM that vanishes sends no end of its connection, and
// its session and grants must end (D33). After the idle time, tsnet sends
// 9 probes: a dead connection ends after two minutes.
//
// A live "a38 mcp" sends its own probes more often, so these values cause
// no more traffic.
var (
	keepaliveIdle     = 30 * time.Second
	keepaliveInterval = 10 * time.Second
)

var keepaliveMu sync.Mutex

// setKeepalive sets the keepalive for all nodes of the process. tsnet takes
// it only from these variables. tsnet reads them without a lock, so the call
// comes before the start of a node, and a second node writes nothing.
func setKeepalive() {
	keepaliveMu.Lock()
	defer keepaliveMu.Unlock()
	for name, d := range map[string]time.Duration{
		"TS_NETSTACK_KEEPALIVE_IDLE":     keepaliveIdle,
		"TS_NETSTACK_KEEPALIVE_INTERVAL": keepaliveInterval,
	} {
		if value := d.String(); os.Getenv(name) != value {
			envknob.Setenv(name, value)
		}
	}
}
