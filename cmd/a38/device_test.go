package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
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

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/audit/sqlite"
	"github.com/seletz/passierschein/internal/client"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/device/devicetest"
	"github.com/seletz/passierschein/internal/protocol"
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

// callNode sends an empty message from a node to the node of the approval.
func callNode(t *testing.T, from *tsnet.Server, address, path string) (int, string) {
	t.Helper()
	return sendNode(t, from, address, path, "{}")
}

func sendNode(t *testing.T, from *tsnet.Server, address, path, body string) (int, string) {
	t.Helper()
	conn := tailnettest.Dial(t, from, address, 8439)
	c := &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{DisableKeepAlives: true,
		DialContext: func(context.Context, string, string) (net.Conn, error) { return conn, nil }}}
	res, err := c.Post("http://a38-freigabe"+path, "application/json", strings.NewReader(body))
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

	phone := s.net.Node(t, "geraet-beispiel")
	s.write(t, fmt.Sprintf("worlds:\n  - name: welt-a\ndevice_approval:\n  devices:\n    - {name: geraet-beispiel, node_id: %s, key: %s, plain_key: %s, confirmed_with: touch_id}\n",
		nodeID(t, phone), publicKey(t), publicKey(t)))
	log := serveInTest(t, s.config, s.fakeFile)
	address := s.address(t)

	if status, body := callNode(t, phone, address, "/v1/challenge"); status != http.StatusOK {
		t.Errorf("device: %d %s", status, body)
	}
	if status, body := callNode(t, phone, address, "/v1/grants"); status != http.StatusNotFound {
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

// T95 (steps 2, 3 and 5), T71 (steps 1 and 2): the node of the approval runs
// without a tag. A listed device reaches it. A foreign node of the same user,
// also an assistant without its tag, and an assistant with the tag do not.
func TestServeDeviceNodeOfUser(t *testing.T) {
	s := newDeviceSetup(t, "")
	s.write(t, "device_approval:\n  node_owner: user\n")
	code, out, errOut := s.join(worldKey + "\n")
	if code != exitOK || !strings.Contains(out, "none (the node belongs to the user)") || strings.Contains(out, "tag:a38-host") {
		t.Fatalf("join: exit code %d: %s%s", code, out, errOut)
	}
	if !strings.Contains(errOut, "auth key for one use without a tag") {
		t.Errorf("join does not name the key: %s", errOut)
	}
	phone := s.net.Node(t, "geraet-beispiel")
	s.write(t, fmt.Sprintf("device_approval:\n  node_owner: user\n  devices:\n    - {name: geraet-beispiel, node_id: %s, key: %s, plain_key: %s, confirmed_with: touch_id}\n",
		nodeID(t, phone), publicKey(t), publicKey(t)))
	serveInTest(t, s.config, s.fakeFile)
	address := s.address(t)
	if status, body := callNode(t, phone, address, "/v1/challenge"); status != http.StatusOK {
		t.Errorf("device: %d %s", status, body)
	}
	untagged := s.net.Node(t, "assistent-ohne-tag")
	for _, path := range []string{"/v1/challenge", "/v1/enrol", "/v1/pending", "/v1/decide"} {
		if status, body := callNode(t, untagged, address, path); status != http.StatusForbidden {
			t.Errorf("assistant without a tag, %s: %d %s", path, status, body)
		}
	}
	if status, body := callNode(t, s.net.Node(t, "assistent", "tag:pa"), address, "/v1/enrol"); status != http.StatusForbidden {
		t.Errorf("assistant: %d %s", status, body)
	}
	var stdout, stderr bytes.Buffer
	if code := runDevice([]string{"status", "--config", s.config}, &stdout, &stderr); code != exitOK || !strings.Contains(stdout.String(), "Owner    the user (no tag)") {
		t.Errorf("status: exit code %d: %s%s", code, stdout.String(), stderr.String())
	}
}

// T95 (step 5): "a38 config validate" and "a38 config show" name the owner
// of the node and the auth key for it.
func TestConfigNodeOwner(t *testing.T) {
	for _, tt := range []struct{ section, key, owner string }{
		{"device_approval: {}\n", "auth key for one use with tag:a38-host", "node_owner tag"},
		{"device_approval:\n  node_owner: user\n", "auth key for one use without a tag", "node_owner user"},
	} {
		p := writeEnvConfig(t, "version: 1\n"+tt.section)
		if out := mustA38(t, "config", "validate", "--config", p); !strings.Contains(out, tt.key) || !strings.Contains(out, tt.owner) {
			t.Errorf("validate lacks %q or %q:\n%s", tt.key, tt.owner, out)
		}
		if out := mustA38(t, "config", "show", "--config", p); !strings.Contains(out, tt.owner) {
			t.Errorf("show lacks %q:\n%s", tt.owner, out)
		}
	}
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

// enrolmentFile waits for the QR code of the fake UI.
func enrolmentFile(t *testing.T, dir string) (url, code string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		data, err := os.ReadFile(filepath.Join(dir, "device-approval", device.FakeEnrolFile))
		var qr struct{ URL, Code string }
		if err == nil && json.Unmarshal(data, &qr) == nil {
			return qr.URL, qr.Code
		}
		if time.Now().After(deadline) {
			t.Fatal("no QR code")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// T75 (step 7), T80 (steps 3 and 5, part), T82 (steps 2 and 4), UC21, UC24:
// a device enrols over the node of the approval. The configuration names it,
// a real backend refuses it, and after the removal it is out at once.
func TestServeEnrolment(t *testing.T) {
	const pushToken = "a38a38a38a38" // invented
	s := newDeviceSetup(t, "")
	if code, _, errOut := s.join(worldKey); code != exitOK {
		t.Fatal(errOut)
	}
	log := serveInTest(t, s.config, s.fakeFile)
	address := s.address(t)
	phone := s.net.Node(t, "geraet-beispiel")

	var out, errOut bytes.Buffer
	done := make(chan int, 1)
	go func() { done <- runDevice([]string{"enrol", "--config", s.config}, &out, &errOut) }()
	url, code := enrolmentFile(t, s.dir)
	if url != "http://"+net.JoinHostPort(address, "8439") {
		t.Errorf("address of the QR code = %q", url)
	}
	key, _ := base64.StdEncoding.DecodeString(publicKey(t))
	plain, _ := base64.StdEncoding.DecodeString(publicKey(t))
	proof, err := device.EnrolProof(code, key, plain)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(device.EnrolRequest{Key: key, PlainKey: plain, Proof: proof, PushToken: pushToken})
	if err != nil {
		t.Fatal(err)
	}
	if status, answer := sendNode(t, phone, address, "/v1/enrol", string(body)); status != http.StatusOK || !strings.Contains(answer, "signature") {
		t.Fatalf("enrol: %d %s", status, answer)
	}
	if exit := <-done; exit != exitOK || strings.Contains(out.String(), "without Touch ID") ||
		!strings.Contains(out.String(), "enrolled with the fake backend. It is valid only with the fake backend.") {
		t.Fatalf("a38 device enrol: exit code %d: %s%s", exit, out.String(), errOut.String())
	}
	if status, answer := callNode(t, phone, address, "/v1/challenge"); status == http.StatusForbidden {
		t.Errorf("the enrolled device is refused: %s", answer)
	}

	cfg, err := config.Load(s.config)
	if err != nil {
		t.Fatal(err)
	}
	if d := cfg.DeviceApproval.Devices; len(d) != 1 || d[0].NodeID != nodeID(t, phone) || d[0].ConfirmedWith != config.ConfirmedNone {
		t.Fatalf("devices of the configuration = %+v", d)
	}
	name := cfg.DeviceApproval.Devices[0].Name
	tokens := filepath.Join(s.dir, "device-approval", "push-tokens.json")
	if b, err := os.ReadFile(tokens); err != nil || !strings.Contains(string(b), pushToken) {
		t.Errorf("the state of the daemon has no device token: %v", err)
	}
	var real bytes.Buffer
	if exit := serve(t.Context(), []string{"--config", s.config, "--backend", "1password", "--ui", "app"}, &real, &real); exit != exitFailure || !strings.Contains(real.String(), name) {
		t.Errorf("real backend: exit code %d: %s", exit, real.String())
	}

	// T82 (step 1): a real backend accepts no UI without Touch ID.
	real.Reset()
	if exit := serve(t.Context(), []string{"--config", s.config, "--backend", "1password", "--ui", "auto-approve"}, &real, &real); exit == exitOK || !strings.Contains(real.String(), "needs --ui app") {
		t.Errorf("real backend with auto-approve: exit code %d: %s", exit, real.String())
	}

	out.Reset()
	if exit := runDevice([]string{"list", "--config", s.config}, &out, &errOut); exit != exitOK || !strings.Contains(out.String(), name) ||
		!strings.Contains(out.String(), "none (test only: fake backend)") {
		t.Errorf("list: exit code %d: %s", exit, out.String())
	}
	// The format for programs keeps its two values.
	out.Reset()
	if exit := runDevice([]string{"list", "--json", "--config", s.config}, &out, &errOut); exit != exitOK || !strings.Contains(out.String(), `"confirmed_with":"none"`) {
		t.Errorf("list --json: exit code %d: %s", exit, out.String())
	}
	if !strings.Contains(log.String(), `confirmed_with=none note="test only: the daemon uses the fake backend"`) {
		t.Errorf("the log does not name the reason for none:\n%s", log.String())
	}
	if exit := runDevice([]string{"remove", name, "--config", s.config}, &out, &errOut); exit != exitOK {
		t.Fatalf("remove: exit code %d: %s", exit, errOut.String())
	}
	if status, _ := callNode(t, phone, address, "/v1/challenge"); status != http.StatusForbidden {
		t.Errorf("a removed device gets %d", status)
	}
	if cfg, err = config.Load(s.config); err != nil || len(cfg.DeviceApproval.Devices) != 0 {
		t.Errorf("the configuration still names the device: %v", err)
	}

	store, err := sqlite.OpenReadOnly(cfg.Paths.AuditFile)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	entries, err := store.List(t.Context(), audit.Filter{Types: []audit.EventType{audit.EventEnrolmentOpened, audit.EventDeviceRegistered, audit.EventDeviceConfirmed, audit.EventDeviceRemoved}})
	if err != nil || len(entries) != 4 || entries[3].Device.Name != name {
		t.Errorf("events = %+v, %v", entries, err)
	}
	if v, err := store.Verify(t.Context()); err != nil || !v.OK {
		t.Errorf("Verify() = %+v, %v", v, err)
	}
	// T87 (step 4): no file holds the code. T80, T81 (step 6): after the
	// removal no file, no log and no audit log holds the device token.
	(&worldSetup{dir: s.dir}).wantNoKey(t, pushToken, out.String(), errOut.String(), log.String())
	(&worldSetup{dir: s.dir}).wantNoKey(t, code, out.String(), errOut.String())
}

// T75 (steps 1, 6 and 7), T87 (steps 1 and 4), UC21: with --ui app the daemon
// starts the app for each step. A script stands for the app and for Touch ID.
func TestServeEnrolmentWithApp(t *testing.T) {
	const authKey = "beispiel-auth-key-marker"
	s := newDeviceSetup(t, "")
	if code, _, errOut := s.join(worldKey); code != exitOK {
		t.Fatal(errOut)
	}
	appDir := t.TempDir() // outside the files of the daemon
	app := filepath.Join(appDir, "Passierschein")
	script := `#!/bin/sh
in=$(cat)
id=$(printf %s "$in" | sed 's/.*"enrolment_id":"\([^"]*\)".*/\1/')
case "$in" in
*'"step":"open"'*) field='"auth_key":"` + authKey + `"' ;;
*'"step":"show"'*) printf %s "$in" > "$(dirname "$0")/show.tmp"; mv "$(dirname "$0")/show.tmp" "$(dirname "$0")/show.json"; exec sleep 60 ;;
*) field='"name":"geraet-beispiel"' ;;
esac
printf '{"version":1,"type":"device_enrolment_answer","enrolment_id":"%s","outcome":"approved",%s,"auth":{"policy":"biometrics","ok":true}}' "$id" "$field"
`
	if err := os.WriteFile(app, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	log := serveInTestWith(t, s.config, s.fakeFile, "--ui", "app", "--ui-app", app)
	address := s.address(t)
	phone := s.net.Node(t, "geraet-beispiel")

	var out, errOut bytes.Buffer
	done := make(chan int, 1)
	go func() { done <- runDevice([]string{"enrol", "--config", s.config}, &out, &errOut) }()
	var show approval.EnrolmentRequest
	for end := time.Now().Add(20 * time.Second); show.QR == "" && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if data, err := os.ReadFile(filepath.Join(appDir, "show.json")); err == nil {
			_ = json.Unmarshal(data, &show)
		}
	}
	var qr struct {
		Code    string
		AuthKey string `json:"auth_key"`
	}
	if err := json.Unmarshal([]byte(show.QR), &qr); err != nil || qr.AuthKey != authKey {
		t.Fatalf("the app got no QR code with the auth key: %v", err)
	}
	key, _ := base64.StdEncoding.DecodeString(publicKey(t))
	plain, _ := base64.StdEncoding.DecodeString(publicKey(t))
	proof, err := device.EnrolProof(qr.Code, key, plain)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(device.EnrolRequest{Key: key, PlainKey: plain, Proof: proof})
	if err != nil {
		t.Fatal(err)
	}
	if status, answer := sendNode(t, phone, address, "/v1/enrol", string(body)); status != http.StatusOK {
		t.Fatalf("enrol: %d %s", status, answer)
	}
	if exit := <-done; exit != exitOK || !strings.Contains(out.String(), "geraet-beispiel") {
		t.Fatalf("a38 device enrol: exit code %d: %s%s", exit, out.String(), errOut.String())
	}
	cfg, err := config.Load(s.config)
	if err != nil {
		t.Fatal(err)
	}
	// T82 (steps 2 to 4), D109: the app answered "biometrics", but a daemon
	// with the fake backend takes any program as the app. A daemon with a real
	// backend does not accept the device.
	if d := cfg.DeviceApproval.Devices; len(d) != 1 || d[0].Name != "geraet-beispiel" || d[0].ConfirmedWith != config.ConfirmedNone {
		t.Errorf("devices of the configuration = %+v", d)
	}
	if err := device.CheckStart(true, cfg.DeviceApproval.Devices); err == nil {
		t.Error("a real backend accepts a device from an enrolment with the fake backend")
	}
	for _, secret := range []string{authKey, qr.Code} {
		(&worldSetup{dir: s.dir}).wantNoKey(t, secret, out.String(), errOut.String(), log.String())
	}
}

// T67, T80, UC22, UC24: an agent asks, the popup waits, and the device
// approves over the node of the approval. The removal of the device ends the
// grant.
func TestServeDeviceApproval(t *testing.T) {
	s := newDeviceSetup(t, "")
	if code, _, errOut := s.join(worldKey); code != exitOK {
		t.Fatal(errOut)
	}
	node := s.net.Node(t, "geraet-beispiel")
	phone := devicetest.New(t, nodeID(t, node))
	s.write(t, fmt.Sprintf("device_approval:\n  devices:\n    - name: geraet-beispiel\n      node_id: %s\n      key: %s\n      plain_key: %s\n      confirmed_with: none\n",
		phone.NodeID, base64.StdEncoding.EncodeToString(phone.Key), base64.StdEncoding.EncodeToString(phone.PlainKey)))
	log := serveInTestWith(t, s.config, s.fakeFile, "--ui", "script", "--ui-script", "/bin/sleep 60")
	address := s.address(t)
	cfg, err := config.Load(s.config)
	if err != nil {
		t.Fatal(err)
	}

	ctx := tailnettest.Context(t)
	agent, err := client.DialAgent(ctx, filepath.Join(cfg.Paths.SocketDir, "agent.sock"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = agent.Close() }()
	if _, err := agent.Hello(ctx, "beispiel", "coding-agent"); err != nil {
		t.Fatal(err)
	}
	ref, _ := protocol.ParseReference("op://beispiel.app.k8s-dev/datenbank-dev/password")
	type reply struct {
		creds *protocol.Credentials
		err   error
	}
	got := make(chan reply, 1)
	go func() {
		c, err := agent.RequestCredentials(ctx, &protocol.RequestCredentials{References: []protocol.Reference{ref}, Task: "Run the tests", Reason: "The tests need the login."})
		got <- reply{c, err}
	}()

	call := func(path string, in, out any) int {
		t.Helper()
		body, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		status, answer := sendNode(t, node, address, path, string(body))
		if status == http.StatusOK {
			if err := json.Unmarshal([]byte(answer), out); err != nil {
				t.Fatal(err)
			}
		}
		return status
	}
	var view device.Signed
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		var c device.Challenge
		if status := call("/v1/challenge", struct{}{}, &c); status != http.StatusOK {
			t.Fatalf("challenge: %d", status)
		}
		if call("/v1/pending", phone.Fetch(c), &view) == http.StatusOK {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the device gets no request")
		}
	}
	o := phone.Offer(view)
	time.Sleep(device.MinDelay) // the clock of the daemon is the real one
	var res device.Result
	if status := call("/v1/requests/"+o.RequestID+"/decision", phone.Approve(view, 900, o.Facts.Credentials[0].ID), &res); status != http.StatusOK || res.Credentials != 1 {
		t.Fatalf("decision: %d %+v: %s", status, res, log.String())
	}
	r := <-got
	if r.err != nil || len(r.creds.Entries) != 1 || r.creds.Entries[0].Value == nil {
		t.Fatalf("the agent gets %v", r.err)
	}
	var out, errOut bytes.Buffer
	if exit := runDevice([]string{"remove", "geraet-beispiel", "--config", s.config}, &out, &errOut); exit != exitOK || !strings.Contains(out.String(), "Ended grants: 1.") {
		t.Errorf("remove: exit code %d: %s%s", exit, out.String(), errOut.String())
	}
}
