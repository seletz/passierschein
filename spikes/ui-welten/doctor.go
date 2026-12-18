package main

import (
	"fmt"
	"io"
	"strings"
)

// doctorHead prints some lines of a38 doctor before the worlds, in the
// format of internal/doctor.Render.
func doctorHead(w io.Writer) {
	line(w, "OK", "configuration", "loaded ~/.config/a38/config.toml")
	line(w, "OK", "daemon", "a38 serve 0.4.0 answers; 2 sessions, 1 grant")
	line(w, "OK", "backend", "ok")
}

func line(w io.Writer, label, check, detail string) {
	_, _ = fmt.Fprintf(w, "%-8s %-18s %s\n", label, check, detail)
}

func finding(w io.Writer, check, what, cause, next string) {
	_, _ = fmt.Fprintf(w, "FINDING  %-18s %s\n", check, what)
	_, _ = fmt.Fprintf(w, "         Cause:     %s\n", cause)
	_, _ = fmt.Fprintf(w, "         Next step: %s\n", next)
}

func envText(es []env) string {
	parts := make([]string, 0, len(es))
	for _, e := range es {
		if e.Binding == "none" {
			parts = append(parts, e.Name)
			continue
		}
		parts = append(parts, e.Name+" (binding "+e.Binding+")")
	}
	return strings.Join(parts, ", ")
}

// envShort names the environments only: test and prod always have the
// binding to the command.
func envShort(es []env) string {
	parts := make([]string, 0, len(es))
	for _, e := range es {
		parts = append(parts, e.Name)
	}
	return strings.Join(parts, " ")
}

// doctorCompact prints one line per world (variant 4A). A finding has the
// cause and the next step below, as each finding of a38 doctor.
func doctorCompact(w io.Writer) {
	doctorHead(w)
	for _, wd := range worlds {
		check := "world " + wd.Name
		switch wd.State {
		case "joined":
			line(w, "OK", check, fmt.Sprintf("joined; %s; %s", vmCount(wd), envShort(wd.Envs)))
		case "error":
			finding(w, check, "node "+wd.Node+" is not connected", wd.Reason, "check the network; a38 serve tries again every 30s")
		default:
			line(w, "NOTE", check, "not joined; next step: a38 world join "+wd.Name)
		}
	}
	line(w, "NOTE", "waiting VMs", "1 (welt-a vm-beispiel-3); decide in a38 tui")
	line(w, "OK", "tsnet log upload", "off in each world")
	_, _ = fmt.Fprintln(w, "\n1 finding.")
}

// doctorBlock prints a block per world (variant 4B).
func doctorBlock(w io.Writer) {
	doctorHead(w)
	ind := func(k, v string) { _, _ = fmt.Fprintf(w, "         %-11s%s\n", k, v) }
	for _, wd := range worlds {
		check := "world " + wd.Name
		switch wd.State {
		case "joined":
			line(w, "OK", check, "joined")
		case "error":
			finding(w, check, "node "+wd.Node+" is not connected", wd.Reason, "check the network; a38 serve tries again every 30s")
		default:
			line(w, "NOTE", check, "not joined")
		}
		ind("node", wd.Node+", "+wd.NodeTags)
		ind("env", envText(wd.Envs))
		if len(wd.VMs) == 0 {
			ind("VMs", "none")
		}
		for _, v := range wd.VMs {
			ind("VM", fmt.Sprintf("%-14s %-15s %-9s last %s", v.Name, v.NodeID, v.State, v.Last))
		}
		ind("log upload", "off")
		if wd.State == "not joined" {
			ind("next step", wd.Reason[len("no join key given yet: "):])
		}
	}
	_, _ = fmt.Fprintln(w, "\n1 finding.")
}
