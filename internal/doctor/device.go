package doctor

import (
	"context"
	"fmt"
	"strings"

	"github.com/seletz/passierschein/internal/protocol"
)

// deviceCheck has one line for the node of the approval on a device (D105).
// It has none if the configuration does not switch the node on.
type deviceCheck struct{}

func (deviceCheck) Name() string { return "device approval" }

func (c deviceCheck) Run(_ context.Context, st *State) []Result {
	if st.Config == nil || st.Status == nil || st.Config.DeviceApproval == nil {
		return nil
	}
	node := st.Status.DeviceNode
	if node == nil {
		return []Result{finding(c.Name(), "the daemon does not know the node of the approval",
			"the configuration file changed after the start of the daemon", "restart the daemon")}
	}
	switch node.State {
	case protocol.WorldJoined, protocol.WorldStarting:
	case protocol.WorldNotJoined:
		return []Result{finding(c.Name(), "the node is not joined", detailOr(node.Reason, "the node has no state"),
			"join the node: a38 device join, then restart the daemon")}
	default:
		return []Result{finding(c.Name(), "the node does not run", detailOr(node.Reason, "the daemon does not name the cause"),
			"read the log of the daemon, then restart it")}
	}
	state := node.State
	if node.Address != "" {
		state += fmt.Sprintf(", %s:%d", node.Address, node.Port)
	}
	a := st.Config.DeviceApproval
	envs := make([]string, len(a.Environments))
	for i, e := range a.Environments {
		envs[i] = string(e)
	}
	line := ok
	if node.State == protocol.WorldStarting {
		line = note
	}
	return []Result{line(c.Name(), "%s; devices %d; environments %s", state, len(a.Devices), strings.Join(envs, ", "))}
}
