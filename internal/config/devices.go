package config

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"

	"go.yaml.in/yaml/v4"
)

// DefaultDevicePort is the port of the node of the approval (D105).
const DefaultDevicePort = 8439

// DeviceApproval is the approval on an own device of the human (D98). The
// daemon has a node for it in a tailnet of its own, apart from the worlds
// (D105). A device approves each environment; there is no limit to configure
// (D115).
type DeviceApproval struct {
	// Port is the TCP port of the node in the tailnet of the approval.
	Port int
	// NodeOwner says to whom the node belongs in the tailnet (D141).
	NodeOwner NodeOwner
	// Devices lists the devices that the human confirmed (D108).
	Devices []Device
}

// NodeOwner says to whom the node of the approval belongs (D141). The empty
// value is [NodeOwnerTag].
type NodeOwner string

// The owners of the node.
const (
	// NodeOwnerTag: the node has the tag [HostTag].
	NodeOwnerTag NodeOwner = "tag"
	// NodeOwnerUser: the node has no tag and belongs to the user who made
	// the auth key. A policy for the own devices of a user applies to it.
	NodeOwnerUser NodeOwner = "user"
)

// Untagged reports whether the node has no tag.
func (o NodeOwner) Untagged() bool { return o == NodeOwnerUser }

// AuthKey names the auth key with which the node joins.
func (o NodeOwner) AuthKey() string {
	if o.Untagged() {
		return "an auth key for one use without a tag"
	}
	return "an auth key for one use with " + HostTag
}

// Device is one device that approves requests.
type Device struct {
	// Name is the name that the human gave to the device.
	Name string
	// NodeID is the stable ID of the node of the app in the tailnet of the
	// approval.
	NodeID string
	// Key is the public key of the approval, P-256 in X9.63 form (65
	// bytes). The device uses the private key only after biometry (D106).
	Key []byte
	// PlainKey is the public key without biometry. It fetches and rejects
	// and never approves (D123).
	PlainKey []byte
	// ConfirmedWith says how the human confirmed the device.
	ConfirmedWith Confirmation
}

// Confirmation says how a device came into the list (D108, D109).
type Confirmation string

// The kinds of confirmation.
const (
	// ConfirmedTouchID: the human confirmed the device with Touch ID on
	// the Mac.
	ConfirmedTouchID Confirmation = "touch_id"
	// ConfirmedNone: an enrolment with the fake backend, for a test, also
	// after Touch ID in the approval app: any program can be the app then.
	// Only the fake backend accepts the device (D109).
	ConfirmedNone Confirmation = "none"
)

type rawDeviceApproval struct {
	Port      yaml.Node   `yaml:"port"`
	NodeOwner *string     `yaml:"node_owner"`
	Devices   []rawDevice `yaml:"devices"`
}

type rawDevice struct {
	Name          string `yaml:"name"`
	NodeID        string `yaml:"node_id"`
	Key           string `yaml:"key"`
	PlainKey      string `yaml:"plain_key"`
	ConfirmedWith string `yaml:"confirmed_with"`
}

// parseDeviceApproval reads the section. An absent section gives nil: the
// daemon then starts no node for the approval.
func parseDeviceApproval(present bool, raw *rawDeviceApproval, fail func(string, ...any)) *DeviceApproval {
	if !present {
		return nil
	}
	failKey := func(format string, args ...any) { fail("device_approval: %s", fmt.Sprintf(format, args...)) }
	if raw == nil {
		failKey("the value is empty; remove the key, or use {} for the defaults")
		return nil
	}
	a := &DeviceApproval{NodeOwner: NodeOwnerTag}
	var err error
	if a.Port, err = intValue(raw.Port, DefaultDevicePort); err != nil {
		failKey("port: %v", err)
	} else if a.Port < 1 || a.Port > 65535 {
		failKey("port: the value must be 1 to 65535")
	}
	if raw.NodeOwner != nil {
		a.NodeOwner = NodeOwner(*raw.NodeOwner)
	}
	if a.NodeOwner != NodeOwnerTag && a.NodeOwner != NodeOwnerUser {
		failKey("node_owner must be %s or %s", NodeOwnerTag, NodeOwnerUser)
	}
	a.Devices = parseDevices(raw.Devices, failKey)
	return a
}

// parseDevices checks the list of the devices. A node and a key belong to
// exactly one device.
func parseDevices(raw []rawDevice, fail func(string, ...any)) []Device {
	var devices []Device
	for i, rd := range raw {
		d := Device{Name: rd.Name, NodeID: rd.NodeID, ConfirmedWith: Confirmation(rd.ConfirmedWith)}
		if err := checkName(rd.Name); err != nil {
			fail("devices[%d]: the name %v", i, err)
			continue
		}
		if err := ValidNodeID(rd.NodeID); err != nil {
			fail("device %q: the node ID %v", rd.Name, err)
		}
		var err error
		if d.Key, err = parseDeviceKey(rd.Key); err != nil {
			fail("device %q: key: %v", rd.Name, err)
		}
		if d.PlainKey, err = parseDeviceKey(rd.PlainKey); err != nil {
			fail("device %q: plain_key: %v", rd.Name, err)
		}
		if len(d.Key) > 0 && bytes.Equal(d.Key, d.PlainKey) {
			fail("device %q: key and plain_key must be different", rd.Name)
		}
		if d.ConfirmedWith != ConfirmedTouchID && d.ConfirmedWith != ConfirmedNone {
			fail("device %q: confirmed_with must be %s or %s", rd.Name, ConfirmedTouchID, ConfirmedNone)
		}
		for _, o := range devices {
			switch {
			case o.Name == d.Name:
				fail("device %q: the name is in the list more than once", d.Name)
			case o.NodeID == d.NodeID:
				fail("device %q: the node ID is in the list more than once", d.Name)
			case o.hasKey(d.Key) || o.hasKey(d.PlainKey):
				fail("device %q: a key belongs to another device", d.Name)
			}
		}
		devices = append(devices, d)
	}
	return devices
}

func (d Device) hasKey(key []byte) bool {
	return len(key) > 0 && (bytes.Equal(d.Key, key) || bytes.Equal(d.PlainKey, key))
}

// parseDeviceKey reads a public key: base64 of the X9.63 form.
func parseDeviceKey(text string) ([]byte, error) {
	key, err := base64.StdEncoding.Strict().DecodeString(text)
	if err != nil || text == "" {
		return nil, errors.New("the value must be a public key in base64")
	}
	if err := ValidDeviceKey(key); err != nil {
		return nil, err
	}
	return key, nil
}

// ValidDeviceKey checks that key is a point on the curve P-256 in X9.63
// form.
func ValidDeviceKey(key []byte) error {
	if _, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), key); err != nil {
		return errors.New("the value is not a public key of P-256")
	}
	return nil
}

// DeviceNodeDir returns the directory of the state of the node of the
// approval. The state holds the private key of the node.
func (c *Config) DeviceNodeDir() string { return filepath.Join(c.Paths.DeviceDir, "node") }

// DefaultDeviceDir returns the default directory of the state of the
// approval on a device: $XDG_STATE_HOME/a38/device-approval, or
// ~/.local/state/a38/device-approval.
func DefaultDeviceDir() (string, error) {
	dir, err := stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "device-approval"), nil
}
