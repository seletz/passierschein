package config

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

// D91, D108, D120: the daemon writes a device into the file and removes it.
// All other bytes stay.
func TestEditDevices(t *testing.T) {
	dec := func(s string) []byte { b, _ := base64.StdEncoding.DecodeString(s); return b }
	dev := func(name, node string) Device {
		return Device{Name: name, NodeID: node, Key: dec(deviceKey(t)), PlainKey: dec(deviceKey(t)), ConfirmedWith: ConfirmedTouchID}
	}
	for name, section := range map[string]string{
		"defaults":   "device_approval: {} # Freigabe\n",
		"empty list": "device_approval:\n  port: 9000 # Port\n  devices: []\n",
		"no list":    "device_approval:\n  port: 9000 # Port\n",
		"owner":      "device_approval:\n  node_owner: user # Besitzer\n",
		"one device": "device_approval:\n  devices:\n" + deviceItem("erstes", "n0", deviceKey(t), deviceKey(t), "none"),
	} {
		t.Run(name, func(t *testing.T) {
			data := []byte(worldFile(section + "\n# Ende\ngrant:\n  lifetime: 1h\n"))
			before, err := Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			n := len(before.DeviceApproval.Devices)
			a, b := dev("geraet-a", "nA"), dev("geraet-b", "nB")
			edit, err := AddDevice(data, a)
			if err != nil {
				t.Fatal(err)
			}
			if edit, err = AddDevice(edit.Data, b); err != nil {
				t.Fatal(err)
			}
			cfg, err := Parse(edit.Data)
			if err != nil {
				t.Fatal(err)
			}
			got := cfg.DeviceApproval.Devices
			if len(got) != n+2 || got[n].Name != "geraet-a" || !bytes.Equal(got[n+1].PlainKey, b.PlainKey) || got[n].ConfirmedWith != ConfirmedTouchID {
				t.Fatalf("devices = %+v", got)
			}
			if cfg.DeviceApproval.Port != before.DeviceApproval.Port || cfg.DeviceApproval.NodeOwner != before.DeviceApproval.NodeOwner || !strings.Contains(string(edit.Data), "# Ende\ngrant:") ||
				strings.Count(string(edit.Data), "#") != strings.Count(string(data), "#") {
				t.Errorf("the edit changed other text:\n%s", edit.Data)
			}
			for _, name := range []string{"geraet-b", "geraet-a"} {
				if edit, err = RemoveDevice(edit.Data, name); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err = Parse(edit.Data)
			if err != nil || cfg.DeviceApproval == nil || len(cfg.DeviceApproval.Devices) != n {
				t.Errorf("after the removal: %+v, %v", cfg, err)
			}
		})
	}
}

// D108: the edit refuses a device that the file would not accept.
func TestEditDevicesRejects(t *testing.T) {
	key, plain := deviceKey(t), deviceKey(t)
	on := []byte(worldFile("device_approval:\n  devices:\n" + deviceItem("geraet-beispiel", "n1", key, plain, "touch_id")))
	cfg, err := Parse(on)
	if err != nil {
		t.Fatal(err)
	}
	known := cfg.DeviceApproval.Devices[0]
	with := func(f func(*Device)) Device {
		d := known
		f(&d)
		return d
	}
	for _, tt := range []struct {
		name string
		data []byte
		dev  Device
	}{
		{"known device", on, known},
		{"known key", on, with(func(d *Device) { d.Name, d.NodeID = "g2", "n2" })},
		{"line break in the name", []byte(worldFile("device_approval: {}\n")), with(func(d *Device) { d.Name = "a\nb" })},
		{"no section", []byte(worldFile("")), known},
	} {
		if _, err := AddDevice(tt.data, tt.dev); err == nil {
			t.Errorf("%s: AddDevice() accepts the device", tt.name)
		}
	}
	if _, err := RemoveDevice(on, "fehlt"); err == nil {
		t.Error("RemoveDevice() removed an unknown device")
	}
}
