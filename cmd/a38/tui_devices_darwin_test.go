//go:build darwin

package main

import (
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/protocol"
)

// F34, UC24, T80 (part): a38 tui gets the devices from the daemon and removes
// one. The configuration does not name it any more.
func TestTUIDevices(t *testing.T) {
	s := newDeviceSetup(t, "")
	if code, _, errOut := s.join(worldKey); code != exitOK {
		t.Fatal(errOut)
	}
	s.write(t, fmt.Sprintf("device_approval:\n  devices:\n    - {name: geraet-beispiel, node_id: nBeispiel1CNTRL, key: %s, plain_key: %s, confirmed_with: touch_id}\n",
		publicKey(t), publicKey(t)))
	serveInTest(t, s.config, s.fakeFile)
	address := s.address(t)

	list, remove := (&auditFlags{configPath: s.config}).devicesSource()
	if list == nil || remove == nil {
		t.Fatal("no source for the devices")
	}
	got, err := list(t.Context())
	for end := time.Now().Add(20 * time.Second); err == nil && got.State == protocol.WorldStarting && time.Now().Before(end); got, err = list(t.Context()) {
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil || got.State != protocol.WorldJoined || got.Address != net.JoinHostPort(address, "8439") || len(got.Devices) != 1 {
		t.Fatalf("devices = %+v, %v", got, err)
	}
	if d := got.Devices[0]; d.Name != "geraet-beispiel" || d.NodeID != "nBeispiel1CNTRL" || len(d.Fingerprint) != 32 || d.ConfirmedWith != "touch_id" {
		t.Errorf("device = %+v", d)
	}
	if _, err := remove(t.Context(), "geraet-fremd"); err == nil {
		t.Error("the daemon removed a device that is not in the list")
	}
	if r, err := remove(t.Context(), "geraet-beispiel"); err != nil || r.Finding != "" {
		t.Fatalf("remove = %+v, %v", r, err)
	}
	if got, err = list(t.Context()); err != nil || len(got.Devices) != 0 {
		t.Errorf("devices after the removal = %+v, %v", got, err)
	}
	if data, err := os.ReadFile(s.config); err != nil || strings.Contains(string(data), "geraet-beispiel") {
		t.Errorf("the configuration still names the device: %v", err)
	}
}

// D131: without device_approval, a38 tui has no source for the tab.
func TestTUIWithoutDevices(t *testing.T) {
	path, _, _ := writeConfig(t)
	if list, remove := (&auditFlags{configPath: path}).devicesSource(); list != nil || remove != nil {
		t.Error("a source without device_approval")
	}
}
