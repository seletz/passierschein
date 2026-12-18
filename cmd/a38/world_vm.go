package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/seletz/passierschein/internal/protocol"
)

// runWorldVMs shows the waiting, the rejected and the admitted VMs of each world (D87).
func runWorldVMs(args []string, stdout, stderr io.Writer) int {
	var af adminFlags
	fs := newFlagSet("world vms", stderr)
	af.register(fs)
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return exitUsage
	}
	if len(pos) != 0 {
		_, _ = fmt.Fprintln(stderr, "a38 world vms: unexpected argument")
		return exitUsage
	}
	s, err := dialAdmin(af.configPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "a38 world vms: %v\n", err)
		return exitFailure
	}
	defer s.close()
	res, err := s.conn.VMsList(s.ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "a38 world vms: %s\n", adminError(err))
		return exitFailure
	}
	if af.asJSON {
		_ = json.NewEncoder(stdout).Encode(map[string]any{"worlds": res.Worlds})
		return exitOK
	}
	renderVMs(stdout, res.Worlds)
	return exitOK
}

// renderVMs prints one line for each VM. The name of a waiting or rejected
// VM is a statement of the node, and the output says so.
func renderVMs(w io.Writer, worlds []protocol.WorldVMs) {
	if len(worlds) == 0 {
		_, _ = fmt.Fprintln(w, "The daemon has no world.")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "WORLD\tSTATE\tNODE ID\tNAME\tPROJECT\tTAGS\tTIME")
	waiting := ""
	for _, world := range worlds {
		for _, v := range world.Waiting {
			_, _ = fmt.Fprintf(tw, "%s\twaiting\t%s\t%s (claimed)\t-\t%s\tsince %s\n", dash(world.World), dash(v.NodeID),
				dash(v.ClaimedName), dash(strings.Join(v.Tags, ",")), v.FirstSeen.Local().Format(time.DateTime))
			if waiting == "" {
				waiting = world.World + " " + v.NodeID
			}
		}
		for _, v := range world.Rejected {
			_, _ = fmt.Fprintf(tw, "%s\trejected\t%s\t%s (claimed)\t-\t%s\tuntil %s\n", dash(world.World), dash(v.NodeID),
				dash(v.ClaimedName), dash(strings.Join(v.Tags, ",")), v.Until.Local().Format(time.DateTime))
		}
		for _, v := range world.Admitted {
			_, _ = fmt.Fprintf(tw, "%s\tadmitted\t%s\t%s\t%s\t-\t-\n", dash(world.World), dash(v.NodeID), dash(v.Name), dash(v.Project))
		}
		if len(world.Waiting)+len(world.Rejected)+len(world.Admitted) == 0 {
			_, _ = fmt.Fprintf(tw, "%s\tno VM\t-\t-\t-\t-\t-\n", dash(world.World))
		}
	}
	_ = tw.Flush()
	if waiting != "" {
		_, _ = fmt.Fprintf(w, "\nCompare the node ID with the admin console of the tailnet. The node sets its name itself.\n"+
			"Then admit the VM: a38 world admit %s --name NAME --project PROJECT\n"+
			"Or reject it:      a38 world discard %s\n", waiting, waiting)
	}
}

// runWorldChange admits, updates, removes or discards a VM over the admin
// socket. The daemon writes the configuration (D91).
func runWorldChange(action string, args []string, stdout, stderr io.Writer) int {
	say := func(format string, a ...any) {
		_, _ = fmt.Fprintf(stderr, "a38 world "+action+": "+format+"\n", a...)
	}
	var af adminFlags
	req := &protocol.VMChange{Action: action}
	fs := newFlagSet("world "+action, stderr)
	af.register(fs)
	assigns := action == protocol.VMAdmit || action == protocol.VMUpdate
	if assigns {
		fs.StringVar(&req.Name, "name", "", "name of the VM in a38")
		fs.StringVar(&req.Project, "project", "", "project of the VM; the world must list it")
	}
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return exitUsage
	}
	if len(pos) != 2 {
		say("give the world and the node ID")
		return exitUsage
	}
	req.World, req.NodeID = pos[0], pos[1]
	if assigns && (req.Name == "" || req.Project == "") {
		say("give --name and --project")
		return exitUsage
	}
	s, err := dialAdmin(af.configPath)
	if err != nil {
		say("%v", err)
		return exitFailure
	}
	defer s.close()
	res, err := s.conn.VMChange(s.ctx, req)
	if err != nil {
		say("%s", adminError(err))
		return exitFailure
	}
	if af.asJSON {
		_ = json.NewEncoder(stdout).Encode(map[string]any{"action": action, "world": req.World, "node_id": req.NodeID, "ended_sessions": res.EndedSessions})
		return exitOK
	}
	switch action {
	case protocol.VMAdmit:
		_, _ = fmt.Fprintf(stdout, "Admitted %s in the world %s as %s, project %s. The configuration names the VM.\n", req.NodeID, req.World, req.Name, req.Project)
	case protocol.VMUpdate:
		_, _ = fmt.Fprintf(stdout, "Changed %s in the world %s: name %s, project %s. Ended sessions: %d.\n", req.NodeID, req.World, req.Name, req.Project, res.EndedSessions)
	case protocol.VMDiscard:
		_, _ = fmt.Fprintf(stdout, "Rejected %s in the world %s. \"a38 world vms\" shows until when its attempts do not wait. You can still admit it.\n", req.NodeID, req.World)
	default:
		_, _ = fmt.Fprintf(stdout, "Removed %s from the world %s. Ended sessions: %d.\nRemove the node also in the admin console of the tailnet.\n", req.NodeID, req.World, res.EndedSessions)
	}
	return exitOK
}
