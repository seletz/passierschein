package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tailscale.com/tsnet"

	"github.com/seletz/passierschein/internal/tailnet/tailnettest"
)

// deviceSetup is a configuration with the section device_approval and a
// tailnet of the approval in the test process.
type deviceSetup struct {
	net      *tailnettest.Tailnet
	dir      string
	config   string
	fakeFile string
	base     []byte
}

func newDeviceSetup(t *testing.T, key string) *deviceSetup {
	t.Helper()
	path, _, fakeFile := writeConfig(t)
	s := &deviceSetup{net: tailnettest.Start(t, key), dir: filepath.Dir(path), config: path, fakeFile: fakeFile}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s.base = bytes.Replace(data, []byte("paths:\n"), fmt.Appendf(nil, "paths:\n  worlds_dir: %s\n  device_dir: %s\n",
		filepath.Join(s.dir, "worlds"), filepath.Join(s.dir, "device-approval")), 1)
	s.write(t, "device_approval: {}\n")
	old := deviceControlURL
	deviceControlURL = func() string { return s.net.URL }
	t.Cleanup(func() { deviceControlURL = old })
	return s
}

// write writes the configuration with extra sections.
func (s *deviceSetup) write(t *testing.T, sections string) {
	t.Helper()
	if err := os.WriteFile(s.config, append(bytes.Clone(s.base), sections...), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (s *deviceSetup) join(input string, args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = runDeviceWith(append([]string{"join", "--config", s.config}, args...), &out, &errOut,
		worldDeps{stdin: strings.NewReader(input), timeout: 20 * time.Second})
	return code, out.String(), errOut.String()
}

// address waits until the node of the approval has an address.
func (s *deviceSetup) address(t *testing.T) string {
	t.Helper()
	ctx := tailnettest.Context(t)
	for {
		c, err := dialAdmin(s.config)
		if err != nil {
			t.Fatal(err)
		}
		st, err := c.conn.Status(ctx)
		c.close()
		if err != nil {
			t.Fatal(err)
		}
		if st.DeviceNode != nil && st.DeviceNode.Address != "" {
			return st.DeviceNode.Address
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// publicKey returns a new public key in the form of the configuration.
func publicKey(t *testing.T) string {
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

// callNode sends a message from a node to the node of the approval.
func callNode(t *testing.T, from *tsnet.Server, address, path string) (int, string) {
	t.Helper()
	conn := tailnettest.Dial(t, from, address, 8439)
	c := &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{DisableKeepAlives: true,
		DialContext: func(context.Context, string, string) (net.Conn, error) { return conn, nil }}}
	res, err := c.Post("http://a38-freigabe"+path, "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

// T77 (steps 1 to 4), T71 (steps 1 and 2): the daemon has the node of the
// approval in its own tailnet, next to a world. A listed device reaches the
// protocol of the device. A foreign node and the assistant do not. A VM of
// the world does not reach the node at all.
func TestServeDeviceNode(t *testing.T) {
	s := newDeviceSetup(t, "")
	if code, out, errOut := s.join(worldKey + "\n"); code != exitOK || !strings.Contains(out, "a38-freigabe") {
		t.Fatalf("join: exit code %d: %s%s", code, out, errOut)
	}
	world := tailnettest.Start(t, "")
	old := worldControlURL
	worldControlURL = func(string) string { return world.URL }
	t.Cleanup(func() { worldControlURL = old })

	device := s.net.Node(t, "geraet-beispiel")
	s.write(t, fmt.Sprintf("worlds:\n  - name: welt-a\ndevice_approval:\n  devices:\n    - {name: geraet-beispiel, node_id: %s, key: %s, plain_key: %s, confirmed_with: touch_id}\n",
		nodeID(t, device), publicKey(t), publicKey(t)))
	log := serveInTest(t, s.config, s.fakeFile)
	address := s.address(t)

	if status, body := callNode(t, device, address, "/v1/challenge"); status != http.StatusServiceUnavailable {
		t.Errorf("device: %d %s", status, body)
	}
	if status, body := callNode(t, device, address, "/v1/grants"); status != http.StatusNotFound {
		t.Errorf("device, unknown call: %d %s", status, body)
	}
	if status, body := callNode(t, s.net.Node(t, "fremdes-geraet"), address, "/v1/challenge"); status != http.StatusForbidden {
		t.Errorf("foreign node: %d %s", status, body)
	}
	if status, body := callNode(t, s.net.Node(t, "assistent", "tag:pa"), address, "/v1/enrol"); status != http.StatusForbidden {
		t.Errorf("assistant: %d %s", status, body)
	}
	vm := world.Node(t, "vm-beispiel", "tag:agent")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if c, err := vm.Dial(ctx, "tcp", net.JoinHostPort(address, "8439")); err == nil {
		_ = c.Close()
		t.Error("a VM of a world reached the node of the approval")
	}

	var out, errOut bytes.Buffer
	if code := runDevice([]string{"status", "--config", s.config}, &out, &errOut); code != exitOK || !strings.Contains(out.String(), "joined") {
		t.Errorf("status: exit code %d: %s%s", code, out.String(), errOut.String())
	}
	if strings.Contains(log.String(), worldKey) {
		t.Error("the log holds the key")
	}
}

// T77 (step 6): without the section, the daemon starts no node, makes no
// directory and says so.
func TestServeWithoutDeviceNode(t *testing.T) {
	s := newDeviceSetup(t, "")
	s.write(t, "")
	serveInTest(t, s.config, s.fakeFile)
	var out, errOut bytes.Buffer
	if code := runDevice([]string{"status", "--config", s.config}, &out, &errOut); code != exitOK || !strings.Contains(out.String(), "is off") {
		t.Errorf("status: exit code %d: %s%s", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(filepath.Join(s.dir, "device-approval")); !os.IsNotExist(err) {
		t.Errorf("the directory of the approval exists: %v", err)
	}
	if code, _, errOut := s.join(worldKey); code != exitUsage || !strings.Contains(errOut, "device_approval") {
		t.Errorf("join: exit code %d: %s", code, errOut)
	}
}

// D86, D105: the join of the node never repeats the key, never overwrites a
// state and takes no key as an argument.
func TestDeviceJoinRejects(t *testing.T) {
	s := newDeviceSetup(t, worldKey)
	if code, _, errOut := s.join("", worldKey); code != exitUsage || strings.Contains(errOut, worldKey) {
		t.Errorf("key as argument: exit code %d: %s", code, errOut)
	}
	if code, _, _ := s.join(worldKey); code != exitOK {
		t.Fatal("join failed")
	}
	if code, _, errOut := s.join(worldKey); code != exitFailure || !strings.Contains(errOut, "has a state already") {
		t.Errorf("second join: exit code %d: %s", code, errOut)
	}
	(&worldSetup{dir: s.dir}).wantNoKey(t, worldKey)
}

// F33: "a38 config show" names the node of the approval and each device
// with its fingerprint.
func TestConfigShowDevices(t *testing.T) {
	s := newDeviceSetup(t, "")
	s.write(t, fmt.Sprintf("device_approval:\n  devices:\n    - {name: geraet-beispiel, node_id: n1, key: %s, plain_key: %s, confirmed_with: touch_id}\n", publicKey(t), publicKey(t)))
	var out, errOut bytes.Buffer
	if code := runConfig([]string{"show", "--config", s.config}, &out, &errOut); code != exitOK {
		t.Fatalf("exit code %d: %s", code, errOut.String())
	}
	for _, want := range []string{"Approval on a device", "8439", "geraet-beispiel (n1), fingerprint ", "touch_id", "paths.device_dir"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output does not hold %q:\n%s", want, out.String())
		}
	}
}
