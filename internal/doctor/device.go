package doctor

import (
	"context"
	"fmt"
	"strings"

	"github.com/seletz/passierschein/internal/auditstats"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/protocol"
)

// deviceCheck has one line for the node of the approval on a device (D105).
// It has none if the configuration does not switch the node on.
type deviceCheck struct{ env Env }

func (deviceCheck) Name() string { return "device approval" }

func (c deviceCheck) Run(ctx context.Context, st *State) []Result {
	if st.Config == nil || st.Status == nil || st.Config.DeviceApproval == nil {
		return nil
	}
	node := st.Status.DeviceNode
	if node == nil {
		return []Result{finding(c.Name(), "the daemon does not know the node of the approval",
			"the configuration file changed after the start of the daemon", "restart the daemon")}
	}
	// An older daemon does not name the owner.
	if node.Owner != "" && (node.Owner == protocol.OwnerUser) != st.Config.DeviceApproval.NodeOwner.Untagged() {
		return []Result{finding(c.Name(), "the node of the daemon has another node_owner than the configuration",
			"the configuration file changed after the start of the daemon",
			"remove the state of the node ("+st.Config.DeviceNodeDir()+"), join it with "+st.Config.DeviceApproval.NodeOwner.AuthKey()+": a38 device join, then restart the daemon")}
	}
	switch node.State {
	case protocol.WorldJoined, protocol.WorldStarting:
	case protocol.WorldNotJoined:
		return []Result{finding(c.Name(), "the node is not joined", detailOr(node.Reason, "the node has no state"),
			"join the node with "+st.Config.DeviceApproval.NodeOwner.AuthKey()+": a38 device join, then restart the daemon")}
	default:
		return []Result{finding(c.Name(), "the node does not run", detailOr(node.Reason, "the daemon does not name the cause"),
			"read the log of the daemon, then restart it")}
	}
	state := node.State
	if node.Address != "" {
		state += fmt.Sprintf(", %s:%d", node.Address, node.Port)
	}
	switch node.Owner {
	case protocol.OwnerTag:
		state += ", node with " + config.HostTag
	case protocol.OwnerUser:
		state += ", node of the user without a tag"
	}
	line := ok
	if node.State == protocol.WorldStarting {
		line = note
	}
	res := []Result{line(c.Name(), "%s; %s", state, devicesText(st.Config.DeviceApproval.Devices))}
	if names := c.unconfirmed(ctx, st.Config); len(names) != 0 {
		res = append(res, finding(c.Name(), "the audit log holds no confirmation of: "+strings.Join(names, ", "),
			"another program wrote the device into the configuration, or the audit log is new",
			"compare the fingerprint with your device: a38 device list; if you do not know the device, run a38 device remove"))
	}
	return res
}

// unconfirmed returns the names of the devices that the configuration calls
// confirmed and the audit log does not (RI24). The check of the audit file
// reports a log that it cannot read.
func (c deviceCheck) unconfirmed(ctx context.Context, cfg *config.Config) []string {
	if len(cfg.DeviceApproval.Devices) == 0 {
		return nil
	}
	entries, err := c.env.DeviceEvents(ctx, cfg.Paths.AuditFile)
	if err != nil {
		return nil
	}
	var names []string
	for _, d := range cfg.DeviceApproval.Devices {
		if d.ConfirmedWith == config.ConfirmedTouchID &&
			!auditstats.DeviceConfirmed(entries, device.DeviceFingerprint(d.Key, d.PlainKey), string(d.ConfirmedWith)) {
			names = append(names, auditstats.Clean(d.Name))
		}
	}
	return names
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
