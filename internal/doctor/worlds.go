package doctor

import (
	"context"
	"fmt"
	"strings"

	"github.com/seletz/passierschein/internal/protocol"
)

// worldCheck has one line for each world of the configuration (F29): the
// state of the node, the number of the VMs and the environments.
type worldCheck struct {
	vms func(ctx context.Context, socket string) ([]protocol.WorldVMs, error)
}

func (worldCheck) Name() string { return "world" }

func (c worldCheck) Run(ctx context.Context, st *State) []Result {
	if st.Config == nil || st.Status == nil || len(st.Config.Worlds) == 0 {
		return nil
	}
	list, listErr := c.vms(ctx, st.Config.AdminSocket())
	var out []Result
	for _, w := range st.Config.Worlds {
		name := c.Name() + " " + w.Name
		var node *protocol.WorldStatus
		for i := range st.Status.Worlds {
			if st.Status.Worlds[i].Name == w.Name {
				node = &st.Status.Worlds[i]
			}
		}
		if node == nil {
			out = append(out, finding(name, "the daemon does not know the world", "the configuration file changed after the start of the daemon", "restart the daemon"))
			continue
		}
		switch node.State {
		case protocol.WorldJoined, protocol.WorldStarting:
		case protocol.WorldNotJoined:
			out = append(out, finding(name, "the node is not joined", detailOr(node.Reason, "the world has no state"),
				"join the world: a38 world join "+w.Name+", then restart the daemon"))
			continue
		default:
			out = append(out, finding(name, "the node does not run", detailOr(node.Reason, "the daemon does not name the cause"), "read the log of the daemon, then restart it"))
			continue
		}
		state := node.State
		if node.Address != "" {
			state += fmt.Sprintf(", %s:%d", node.Address, node.Port)
		}
		vms, waiting := "VMs unknown", 0
		if listErr == nil {
			admitted := 0
			for _, l := range list {
				if l.World == w.Name {
					admitted, waiting = len(l.Admitted), len(l.Waiting)
				}
			}
			vms = fmt.Sprintf("%d VMs admitted", admitted)
			if admitted == 1 {
				vms = "1 VM admitted"
			}
			if waiting > 0 {
				vms += fmt.Sprintf(", %d waiting (a38 world vms)", waiting)
			}
		}
		envs := make([]string, len(w.Environments))
		for i, e := range w.Environments {
			envs[i] = string(e)
		}
		line := ok
		if waiting > 0 || listErr != nil || node.State == protocol.WorldStarting {
			line = note
		}
		out = append(out, line(name, "%s; %s; environments %s", state, vms, strings.Join(envs, ", ")))
	}
	return out
}
