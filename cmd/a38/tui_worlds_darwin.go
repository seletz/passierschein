//go:build darwin

package main

import (
	"context"

	"github.com/seletz/passierschein/internal/client"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/tui"
)

// worldsSource returns the source of the view "worlds" and the function for
// a change of a VM (F29). Both are nil if the configuration does not load
// or has no world. Both talk to the daemon on the admin socket; a38 tui
// never writes the configuration itself (D91).
func (a *auditFlags) worldsSource() (func(context.Context) ([]tui.World, error), func(context.Context, tui.VMChange) (int, error)) {
	cfgPath := a.configPath
	if cfgPath == "" {
		var err error
		if cfgPath, err = config.DefaultPath(); err != nil {
			return nil, nil
		}
	}
	cfg, err := config.Load(cfgPath)
	if err != nil || len(cfg.Worlds) == 0 {
		return nil, nil
	}
	socket := cfg.AdminSocket()
	worlds := func(ctx context.Context) ([]tui.World, error) {
		ctx, cancel := context.WithTimeout(ctx, adminTimeout)
		defer cancel()
		c, err := client.DialAdmin(ctx, socket)
		if err != nil {
			return nil, err
		}
		defer func() { _ = c.Close() }()
		st, err := c.Status(ctx)
		if err != nil {
			return nil, err
		}
		vms, err := c.VMsList(ctx)
		if err != nil {
			return nil, err
		}
		return tuiWorlds(cfg, st.Worlds, vms.Worlds), nil
	}
	change := func(ctx context.Context, ch tui.VMChange) (int, error) {
		ctx, cancel := context.WithTimeout(ctx, adminTimeout)
		defer cancel()
		c, err := client.DialAdmin(ctx, socket)
		if err != nil {
			return 0, err
		}
		defer func() { _ = c.Close() }()
		res, err := c.VMChange(ctx, &protocol.VMChange{Action: ch.Action, World: ch.World, NodeID: ch.NodeID, Name: ch.Name, Project: ch.Project})
		if err != nil {
			return 0, err
		}
		return res.EndedSessions, nil
	}
	return worlds, change
}

// tuiWorlds joins the states and the VMs from the daemon. The environments
// come from the configuration file.
func tuiWorlds(cfg *config.Config, states []protocol.WorldStatus, vms []protocol.WorldVMs) []tui.World {
	out := make([]tui.World, 0, len(vms))
	for _, v := range vms {
		w := tui.World{Name: v.World, State: "unknown", Projects: v.Projects}
		for _, s := range states {
			if s.Name == v.World {
				w.State, w.Reason, w.Address = s.State, s.Reason, s.Address
			}
		}
		if cw, ok := cfg.World(v.World); ok {
			for _, e := range cw.Environments {
				w.Environments = append(w.Environments, string(e))
			}
		}
		for _, n := range v.Waiting {
			w.Waiting = append(w.Waiting, tui.WaitingVM{NodeID: n.NodeID, Tags: n.Tags, ClaimedName: n.ClaimedName, FirstSeen: n.FirstSeen})
		}
		for _, n := range v.Rejected {
			w.Rejected = append(w.Rejected, tui.RejectedVM{NodeID: n.NodeID, Tags: n.Tags, ClaimedName: n.ClaimedName, Until: n.Until})
		}
		for _, n := range v.Admitted {
			w.Admitted = append(w.Admitted, tui.AdmittedVM(n))
		}
		out = append(out, w)
	}
	return out
}
