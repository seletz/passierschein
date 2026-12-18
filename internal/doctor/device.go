package doctor

import (
	"context"
	"fmt"
	"strings"

	"github.com/seletz/passierschein/internal/auditstats"
	"github.com/seletz/passierschein/internal/config"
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
	line := ok
	if node.State == protocol.WorldStarting {
		line = note
	}
	return []Result{line(c.Name(), "%s; %s", state, devicesText(st.Config.DeviceApproval.Devices))}
}

// maxDeviceNames is the number of names in the line of the doctor.
const maxDeviceNames = 3

// devicesText counts and names the devices. Without one it names the command
// that enrols a device.
func devicesText(devices []config.Device) string {
	if len(devices) == 0 {
		return "devices 0 (enrol one: a38 device enrol)"
	}
	names := make([]string, 0, maxDeviceNames+1)
	for i, d := range devices {
		if i == maxDeviceNames {
			names = append(names, "…")
			break
		}
		names = append(names, auditstats.Clean(d.Name))
	}
	return fmt.Sprintf("devices %d (%s)", len(devices), strings.Join(names, ", "))
}
