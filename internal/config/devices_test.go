package config

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// deviceKey returns a new public key of a device in the form of the file.
func deviceKey(t *testing.T) string {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	b, err := k.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// deviceItem returns one device of the list.
func deviceItem(name, node, key, plain, confirmed string) string {
	return fmt.Sprintf("    - name: %s\n      node_id: %s\n      key: %s\n      plain_key: %s\n      confirmed_with: %s\n", name, node, key, plain, confirmed)
}

// F33, D105, D115: the section switches the node of the approval on. The
// port and the environments have defaults.
func TestDeviceApproval(t *testing.T) {
	key, plain := deviceKey(t), deviceKey(t)
	cfg, err := Parse([]byte(worldFile("device_approval:\n  devices:\n" + deviceItem("geraet-beispiel", "nGeraet1CNTRL", key, plain, "touch_id"))))
	if err != nil {
		t.Fatal(err)
	}
	a := cfg.DeviceApproval
	if a == nil || a.Port != 8439 || !slices.Equal(a.Environments, []Environment{EnvDev, EnvTest, EnvProd}) || len(a.Devices) != 1 {
		t.Fatalf("DeviceApproval = %+v", a)
	}
	d := a.Devices[0]
	want, _ := base64.StdEncoding.DecodeString(key)
	if d.Name != "geraet-beispiel" || d.NodeID != "nGeraet1CNTRL" || d.ConfirmedWith != ConfirmedTouchID || !bytes.Equal(d.Key, want) || bytes.Equal(d.PlainKey, want) {
		t.Errorf("device = %+v", d)
	}
}

// D115, A12: the configuration can limit a device to some environments.
func TestDeviceEnvironmentsLimited(t *testing.T) {
	cfg, err := Parse([]byte(worldFile("device_approval:\n  environments: [dev, test]\n")))
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.DeviceApproval.Environments; !slices.Equal(got, []Environment{EnvDev, EnvTest}) {
		t.Errorf("Environments = %v", got)
	}
}

// T77 (step 6): without the section there is no node of the approval.
func TestDeviceApprovalAbsent(t *testing.T) {
	cfg, err := Parse([]byte(worldFile("")))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DeviceApproval != nil {
		t.Errorf("DeviceApproval = %+v, want nil", cfg.DeviceApproval)
	}
}

// An empty mapping switches the node on with each default.
func TestDeviceApprovalDefaults(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "/tmp/a38-test/state")
	cfg, err := Parse([]byte(worldFile("device_approval: {}\n")))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DeviceApproval == nil || cfg.DeviceApproval.Port != DefaultDevicePort {
		t.Fatalf("DeviceApproval = %+v", cfg.DeviceApproval)
	}
	if got, want := cfg.DeviceNodeDir(), filepath.Join("/tmp/a38-test/state/a38/device-approval/node"); got != want {
		t.Errorf("DeviceNodeDir() = %q, want %q", got, want)
	}
}

// T76 (step 5), D115: a wrong value stops the start, and the finding names
// it.
func TestDeviceApprovalRejects(t *testing.T) {
	key, plain, other := deviceKey(t), deviceKey(t), deviceKey(t)
	good := deviceItem("geraet-beispiel", "nGeraet1CNTRL", key, plain, "touch_id")
	offCurve := base64.StdEncoding.EncodeToString(append([]byte{4}, make([]byte, 64)...))
	for _, tt := range []struct{ name, yaml, want string }{
		{"empty section", "device_approval:\n", "device_approval"},
		{"unknown environment", "device_approval:\n  environments: [labor]\n", `"labor"`},
		{"no environment", "device_approval:\n  environments: []\n", "empty"},
		{"environment twice", "device_approval:\n  environments: [dev, dev]\n", "more than once"},
		{"port", "device_approval:\n  port: 70000\n", "port"},
		{"unknown key", "device_approval:\n  timeout: 5m\n", "timeout"},
		{"no name", "device_approval:\n  devices:\n" + deviceItem(`""`, "nGeraet1CNTRL", key, plain, "touch_id"), "name"},
		{"node ID", "device_approval:\n  devices:\n" + deviceItem("g", "n-1", key, plain, "touch_id"), "node ID"},
		{"key is no text of base64", "device_approval:\n  devices:\n" + deviceItem("g", "n1", "'%%'", plain, "touch_id"), "key"},
		{"key is not on the curve", "device_approval:\n  devices:\n" + deviceItem("g", "n1", key, offCurve, "touch_id"), "plain_key"},
		{"equal keys", "device_approval:\n  devices:\n" + deviceItem("g", "n1", key, key, "touch_id"), "different"},
		{"confirmation", "device_approval:\n  devices:\n" + deviceItem("g", "n1", key, plain, "ja"), "confirmed_with"},
		{"name twice", "device_approval:\n  devices:\n" + good + deviceItem("geraet-beispiel", "n2", other, deviceKey(t), "touch_id"), "more than once"},
		{"node twice", "device_approval:\n  devices:\n" + good + deviceItem("g2", "nGeraet1CNTRL", other, deviceKey(t), "touch_id"), "more than once"},
		{"key of another device", "device_approval:\n  devices:\n" + good + deviceItem("g2", "n2", other, key, "touch_id"), "another device"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(worldFile(tt.yaml)))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Parse() error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}
