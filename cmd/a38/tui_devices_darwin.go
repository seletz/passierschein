//go:build darwin

package main

import (
	"context"
	"errors"
	"net"
	"strconv"

	"github.com/seletz/passierschein/internal/client"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/tui"
)

// devicesSource returns the source of the view "devices" and the function that
// removes a device (F34). Both are nil if the configuration does not load or
// has no section device_approval. Both talk to the daemon on the admin socket.
func (a *auditFlags) devicesSource() (func(context.Context) (tui.DeviceList, error), func(context.Context, string) (tui.DeviceRemoval, error)) {
	cfgPath := a.configPath
	if cfgPath == "" {
		var err error
		if cfgPath, err = config.DefaultPath(); err != nil {
			return nil, nil
		}
	}
	cfg, err := config.Load(cfgPath)
	if err != nil || cfg.DeviceApproval == nil {
		return nil, nil
	}
	socket := cfg.AdminSocket()
	list := func(ctx context.Context) (tui.DeviceList, error) {
		ctx, cancel := context.WithTimeout(ctx, adminTimeout)
		defer cancel()
		c, err := client.DialAdmin(ctx, socket)
		if err != nil {
			return tui.DeviceList{}, err
		}
		defer func() { _ = c.Close() }()
		st, err := c.Status(ctx)
		if err != nil {
			return tui.DeviceList{}, err
		}
		if st.DeviceNode == nil {
			return tui.DeviceList{}, errors.New("the daemon does not know the node of the approval; restart it")
		}
		res, err := c.DevicesList(ctx)
		if err != nil {
			return tui.DeviceList{}, err
		}
		n := st.DeviceNode
		l := tui.DeviceList{State: n.State, Reason: n.Reason}
		if n.Address != "" {
			l.Address = net.JoinHostPort(n.Address, strconv.Itoa(n.Port))
		}
		for _, d := range res.Devices {
			l.Devices = append(l.Devices, tui.Device(d))
		}
		return l, nil
	}
	remove := func(ctx context.Context, name string) (tui.DeviceRemoval, error) {
		ctx, cancel := context.WithTimeout(ctx, adminTimeout)
		defer cancel()
		c, err := client.DialAdmin(ctx, socket)
		if err != nil {
			return tui.DeviceRemoval{}, err
		}
		defer func() { _ = c.Close() }()
		res, err := c.DeviceRemove(ctx, name)
		if err != nil {
			return tui.DeviceRemoval{}, err
		}
		return tui.DeviceRemoval{EndedGrants: res.EndedGrants, Finding: res.Finding}, nil
	}
	return list, remove
}
