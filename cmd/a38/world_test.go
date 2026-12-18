package main

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tailscale.com/tsnet"

	"github.com/seletz/passierschein/internal/client"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/tailnet/tailnettest"
)

// worldKey is an invented key of the test control server.
const worldKey = "a38-test-aaaa-aaaa-aaaa"

// worldSetup is a configuration with the world welt-a and a tailnet in the
// test process.
type worldSetup struct {
	net      *tailnettest.Tailnet
	dir      string // temporary directory with all files
	config   string
	fakeFile string
	state    string // state directory of welt-a
}

// newWorldSetup starts a tailnet and writes the configuration. The commands
// of the test use the test control server.
func newWorldSetup(t *testing.T, key string) *worldSetup {
	t.Helper()
	path, _, fakeFile := writeConfig(t)
	s := &worldSetup{net: tailnettest.Start(t, key), dir: filepath.Dir(path), config: path, fakeFile: fakeFile}
	s.state = filepath.Join(s.dir, "worlds", "welt-a")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, "worlds:\n  - name: welt-a\n"...)
	data = bytes.Replace(data, []byte("paths:\n"), fmt.Appendf(nil, "paths:\n  worlds_dir: %s\n", filepath.Join(s.dir, "worlds")), 1)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	old := worldControlURL
	worldControlURL = func(string) string { return s.net.URL }
	t.Cleanup(func() { worldControlURL = old })
	return s
}

// join runs "a38 world join" with the input on a pipe.
func (s *worldSetup) join(input string, args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = runWorldWith(append([]string{"join", "--config", s.config}, args...), &out, &errOut,
		worldDeps{stdin: strings.NewReader(input), timeout: 20 * time.Second})
	return code, out.String(), errOut.String()
}

// wantNoKey fails if a file below the directory of the setup or a text
// holds the key.
func (s *worldSetup) wantNoKey(t *testing.T, key string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if strings.Contains(text, key) {
			t.Error("an output holds the key")
		}
	}
	err := filepath.WalkDir(s.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		data, err := os.ReadFile(path)
		if bytes.Contains(data, []byte(key)) {
			t.Errorf("%s holds the key", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// T53 (steps 1, 2 and 6): the command reads the key from a pipe on stdin,
// and the key is in no file, in no output and in no log of the daemon.
func TestWorldJoin(t *testing.T) {
	s := newWorldSetup(t, worldKey)
	code, out, errOut := s.join(worldKey+"\n", "welt-a")
	if code != exitOK {
		t.Fatalf("exit code %d: %s", code, errOut)
	}
	if !strings.Contains(out, "welt-a") || !strings.Contains(out, "tag:a38-host") || !strings.Contains(out, "estart") {
		t.Errorf("output = %q, want the world, the tag and the restart", out)
	}
	s.wantNoKey(t, worldKey, out, errOut)

	code, out, errOut = s.join(worldKey+"\n", "welt-a")
	if code != exitFailure || !strings.Contains(errOut, "has a state already") {
		t.Errorf("second join: exit code %d, %q", code, errOut)
	}
	s.wantNoKey(t, worldKey, out, errOut)
}

// T53 (steps 4 and 5), UC18: each wrong call ends without a state and
// without the key in the output.
func TestWorldJoinRejects(t *testing.T) {
	s := newWorldSetup(t, worldKey)
	const wrong = "a38-test-falscher-schluessel-0004"
	for _, tt := range []struct {
		name, input string
		args        []string
		env         string
		code        int
		want, key   string
	}{
		{name: "key as argument", args: []string{"welt-a", worldKey}, code: exitUsage, want: "never an argument", key: worldKey},
		{name: "key as the world", args: []string{worldKey}, code: exitUsage, want: "not in the configuration", key: worldKey},
		{name: "key as flag", args: []string{"welt-a", "--auth-key=" + worldKey}, code: exitUsage, want: "auth-key", key: worldKey},
		{name: "key in the environment", args: []string{"welt-a"}, input: worldKey, env: worldKey, code: exitFailure, want: "TS_AUTHKEY", key: worldKey},
		{name: "empty stdin", args: []string{"welt-a"}, code: exitFailure, want: "standard input is empty", key: worldKey},
		{name: "wrong key", args: []string{"welt-a"}, input: wrong + "\n", code: exitFailure, want: "refused the node", key: wrong},
		{name: "two lines", args: []string{"welt-a"}, input: worldKey + "\n" + worldKey + "\n", code: exitFailure, want: "one line", key: worldKey},
		{name: "too long", args: []string{"welt-a"}, input: strings.Repeat("a", 5000), code: exitFailure, want: "longer than", key: strings.Repeat("a", 5000)},
		{name: "no world", code: exitUsage, want: "give the name of the world", key: worldKey},
		{name: "unknown world", args: []string{"welt-z"}, input: worldKey, code: exitUsage, want: "not in the configuration", key: worldKey},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.env != "" {
				t.Setenv("TS_AUTHKEY", tt.env)
			}
			code, out, errOut := s.join(tt.input, tt.args...)
			if code != tt.code || !strings.Contains(errOut, tt.want) {
				t.Errorf("exit code %d, want %d; stderr %q, want it to contain %q", code, tt.code, errOut, tt.want)
			}
			s.wantNoKey(t, tt.key, out, errOut)
			if _, err := os.Stat(s.state); err == nil {
				t.Error("a state is left")
			}
		})
	}
}

// serveInTest runs the daemon in the test process until the end of the test.
// It returns the log.
func serveInTest(t *testing.T, config, fakeFile string) *syncBuffer {
	t.Helper()
	return serveInTestWith(t, config, fakeFile, "--ui", "auto-approve")
}

func serveInTestWith(t *testing.T, config, fakeFile string, ui ...string) *syncBuffer {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	log := &syncBuffer{}
	exited := make(chan struct{})
	code := -1
	go func() {
		defer close(exited)
		code = serve(ctx, append([]string{"--config", config, "--backend", "fake", "--fake-file", fakeFile}, ui...), log, log)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-exited:
			if code != exitOK {
				t.Errorf("serve: exit code %d: %s", code, log.String())
			}
		case <-time.After(30 * time.Second):
			t.Error("serve did not stop")
		}
	})
	waitDaemonStarted(t, log, exited)
	return log
}

// F27, D81, D84: the daemon starts the node of a joined world from its
// state without a key, and "a38 world status" shows it. The node rejects
// the connection of a VM that the human did not admit.
func TestServeWorld(t *testing.T) {
	s := newWorldSetup(t, "")
	if code, _, errOut := s.join(worldKey+"\n", "welt-a"); code != exitOK {
		t.Fatalf("join: exit code %d: %s", code, errOut)
	}
	log := serveInTest(t, s.config, s.fakeFile)
	t.Cleanup(func() { s.wantNoKey(t, worldKey, log.String()) })

	var address string
	tctx := tailnettest.Context(t)
	for address == "" {
		var out, errOut bytes.Buffer
		if code := runWorld([]string{"status", "--config", s.config}, &out, &errOut); code == exitOK {
			fields := strings.Fields(strings.Split(out.String(), "\n")[1])
			if len(fields) < 4 || fields[0] != "welt-a" || fields[1] != protocol.WorldJoined {
				t.Fatalf("status = %q", out.String())
			}
			address = fields[2]
		} else if tctx.Err() != nil {
			t.Fatalf("the world is not joined: %s%s", out.String(), errOut.String())
		} else {
			time.Sleep(50 * time.Millisecond)
		}
	}

	vm := s.net.Node(t, "vm-beispiel", "tag:agent")
	c := tailnettest.Dial(t, vm, address, 8438)
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil || !strings.Contains(line, string(protocol.CodePeerRejected)) {
		t.Errorf("answer = %q, %v; want peer_rejected", line, err)
	}
}

// D81: without a world in the configuration, the status says so.
func TestWorldStatusNone(t *testing.T) {
	path, _, fakeFile := writeConfig(t)
	serveInTest(t, path, fakeFile)
	var out, errOut bytes.Buffer
	if code := runWorld([]string{"status", "--config", path}, &out, &errOut); code != exitOK || !strings.Contains(out.String(), "no world") {
		t.Errorf("exit code %d, %q %q", code, out.String(), errOut.String())
	}
}

// F27: "a38 config show" names each world with the place of its state.
func TestConfigShowWorlds(t *testing.T) {
	path, _, _ := writeConfig(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, "worlds:\n  - name: welt-a\n    projects: [beispielprojekt]\n    vms:\n      - {node_id: nBeispiel1CNTRL, name: vm-beispiel, project: beispielprojekt}\n"...)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		args []string
		want []string
	}{
		{nil, []string{"Worlds (1)", "welt-a", "8438", "tag:agent", "a38/worlds/welt-a", "vm-beispiel (nBeispiel1CNTRL), project beispielprojekt", "paths.worlds_dir"}},
		{[]string{"--json"}, []string{`"vm_tag":`, `"node_id":`, `"worlds":`}},
	} {
		var out, errOut bytes.Buffer
		if code := runConfig(append([]string{"show", "--config", path}, tt.args...), &out, &errOut); code != exitOK {
			t.Fatalf("exit code %d: %s", code, errOut.String())
		}
		for _, want := range tt.want {
			if !strings.Contains(out.String(), want) {
				t.Errorf("output does not hold %q:\n%s", want, out.String())
			}
		}
	}
}

// twoWorlds is a running daemon in welt-a and welt-b, each with its own
// tailnet. The first VM of each tailnet connects before the daemon starts,
// so that the test can admit the VM of welt-a in the configuration.
type twoWorlds struct {
	nets    map[string]*tailnettest.Tailnet
	vms     map[string]*tsnet.Server
	ids     map[string]string // node ID of the VM
	address map[string]string // address of the node of the daemon
	config  string
}

// nodeID returns the stable ID of a node.
func nodeID(t *testing.T, s *tsnet.Server) string {
	t.Helper()
	lc, err := s.LocalClient()
	if err != nil {
		t.Fatal(err)
	}
	st, err := lc.Status(tailnettest.Context(t))
	if err != nil {
		t.Fatal(err)
	}
	return string(st.Self.ID)
}

func newTwoWorlds(t *testing.T) *twoWorlds {
	t.Helper()
	path, _, fakeFile := writeConfig(t)
	w := &twoWorlds{nets: map[string]*tailnettest.Tailnet{}, vms: map[string]*tsnet.Server{}, ids: map[string]string{}, address: map[string]string{}, config: path}
	for _, name := range []string{"welt-a", "welt-b"} {
		w.nets[name] = tailnettest.Start(t, "")
	}
	old := worldControlURL
	worldControlURL = func(name string) string { return w.nets[name].URL }
	t.Cleanup(func() { worldControlURL = old })

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	worlds := filepath.Join(filepath.Dir(path), "worlds")
	base := bytes.Replace(data, []byte("paths:\n"), fmt.Appendf(nil, "paths:\n  worlds_dir: %s\n", worlds), 1)
	write := func(text string) {
		if err := os.WriteFile(path, append(bytes.Clone(base), text...), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("worlds:\n  - name: welt-a\n  - name: welt-b\n")
	for name, net := range w.nets {
		var out, errOut bytes.Buffer
		if code := runWorldWith([]string{"join", name, "--config", path}, &out, &errOut, worldDeps{stdin: strings.NewReader(worldKey)}); code != exitOK {
			t.Fatalf("join %s: %s", name, errOut.String())
		}
		w.vms[name] = net.Node(t, "vm-beispiel", "tag:agent")
		w.ids[name] = nodeID(t, w.vms[name])
	}
	write("worlds:\n  - name: welt-a\n    projects: [beispielprojekt]\n    vms:\n      - {node_id: " + w.ids["welt-a"] +
		", name: vm-beispiel, project: beispielprojekt}\n  - name: welt-b\n")
	serveInTest(t, path, fakeFile)

	ctx := tailnettest.Context(t)
	for len(w.address) < 2 {
		s, err := dialAdmin(path)
		if err != nil {
			t.Fatal(err)
		}
		st, err := s.conn.Status(ctx)
		s.close()
		if err != nil {
			t.Fatal(err)
		}
		for _, ws := range st.Worlds {
			if ws.State == protocol.WorldJoined {
				w.address[ws.Name] = ws.Address
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	return w
}

// request asks for a credential from a node over the tailnet. It returns
// the value or the error.
func (w *twoWorlds) request(t *testing.T, from *tsnet.Server, address, sessionName string) (string, error) {
	t.Helper()
	c := client.NewAgent(tailnettest.Dial(t, from, address, 8438))
	t.Cleanup(func() { _ = c.Close() })
	ctx := tailnettest.Context(t)
	if _, err := c.Hello(ctx, sessionName, "coding-agent"); err != nil {
		return "", err
	}
	ref, err := protocol.ParseReference("op://beispiel.app.k8s-dev/datenbank-dev/password")
	if err != nil {
		t.Fatal(err)
	}
	creds, err := c.RequestCredentials(ctx, &protocol.RequestCredentials{References: []protocol.Reference{ref}, Task: "Test", Reason: "Test"})
	if err != nil {
		return "", err
	}
	return creds.Entries[0].Value.Reveal(), nil
}

// events returns the number of events in the audit log.
func (w *twoWorlds) events(t *testing.T) int {
	t.Helper()
	var out, errOut bytes.Buffer
	if code := runAudit([]string{"list", "--config", w.config, "--type", "request", "--json"}, &out, &errOut); code != exitOK {
		t.Fatalf("audit list: %s", errOut.String())
	}
	return strings.Count(out.String(), `"session_id"`)
}

// T54, T55: only the admitted VM in its own world gets a credential. Each
// other node is rejected without a request in the audit log.
func TestServeWorldIdentity(t *testing.T) {
	w := newTwoWorlds(t)
	if w.ids["welt-a"] != w.ids["welt-b"] {
		t.Fatalf("the VMs have the node IDs %v; the test needs the same ID in both worlds", w.ids)
	}
	a := w.nets["welt-a"]
	for _, tt := range []struct {
		name  string
		from  *tsnet.Server
		world string
	}{
		{"T54 step 1: node without a tag", a.Node(t, "geraet"), "welt-a"},
		{"T54 step 2: node of the assistant", a.Node(t, "assistent", "tag:pa"), "welt-a"},
		{"T54 step 3: VM that is not admitted", a.Node(t, "vm-neu", "tag:agent"), "welt-a"},
		{"T55 step 2: same node ID in the other world", w.vms["welt-b"], "welt-b"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := w.request(t, tt.from, w.address[tt.world], "beispiel")
			if code := protocol.CodeOf(err); code != protocol.CodePeerRejected {
				t.Errorf("error = %v, want peer_rejected", err)
			}
		})
	}
	if n := w.events(t); n != 0 {
		t.Errorf("the audit log has %d requests of rejected nodes", n)
	}
	// T54 step 5; T55 step 3: both daemon nodes can have the same address,
	// but the VM reaches only the node of its own tailnet. Step 4: the
	// session name does not change the world.
	if w.address["welt-a"] != w.address["welt-b"] {
		t.Logf("the nodes of the daemon have different addresses: %v", w.address)
	}
	got, err := w.request(t, w.vms["welt-a"], w.address["welt-b"], "welt-b")
	if err != nil || got != "beispiel-wert-serve" {
		t.Errorf("the admitted VM got %d bytes, %v", len(got), err)
	}
	if n := w.events(t); n != 1 {
		t.Errorf("the audit log has %d requests, want 1", n)
	}
}

// world runs a subcommand of "a38 world" and returns its result.
func (w *twoWorlds) world(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = runWorld(append(args, "--config", w.config), &out, &errOut)
	return code, out.String(), errOut.String()
}

// file returns the configuration file.
func (w *twoWorlds) file(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(w.config)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// T57 (steps 1 to 6), T54 (step 3): a new VM waits, the human admits it,
// changes it and removes it. The daemon writes the configuration file and
// needs no restart.
func TestWorldAdmission(t *testing.T) {
	w := newTwoWorlds(t)
	vm := w.nets["welt-a"].Node(t, "vm-neu", "tag:agent")
	id := nodeID(t, vm)
	rejected := func(step string) {
		t.Helper()
		if _, err := w.request(t, vm, w.address["welt-a"], "beispiel"); protocol.CodeOf(err) != protocol.CodePeerRejected {
			t.Fatalf("%s: error = %v, want peer_rejected", step, err)
		}
	}
	change := func(want int, args ...string) string {
		t.Helper()
		code, out, errOut := w.world(args...)
		if code != want {
			t.Fatalf("a38 world %v: exit code %d, want %d: %s%s", args, code, want, out, errOut)
		}
		return out + errOut
	}
	before := w.file(t)

	// A VM that never tried to connect cannot be admitted.
	change(exitFailure, "admit", "welt-a", id, "--name", "vm-neu", "--project", "beispielprojekt")
	rejected("step 1")
	out := change(exitOK, "vms")
	for _, want := range []string{"welt-a", "waiting", id, "tag:agent", "(claimed)", "admitted", "vm-beispiel"} {
		if !strings.Contains(out, want) {
			t.Errorf("step 2: the list does not hold %q:\n%s", want, out)
		}
	}
	change(exitFailure, "admit", "welt-a", id, "--name", "vm-neu", "--project", "fremdprojekt")
	change(exitFailure, "admit", "welt-b", id, "--name", "vm-neu", "--project", "beispielprojekt")
	if w.file(t) != before {
		t.Fatal("a refused change wrote the file")
	}

	// D139: the human discards the attempt. It does not wait again, and the
	// human can still admit the VM.
	change(exitUsage, "discard", "welt-a", id, "--name", "vm-neu")
	change(exitOK, "discard", "welt-a", id)
	rejected("after the discard")
	out = change(exitOK, "vms")
	if !strings.Contains(out, "rejected") || strings.Contains(out, "waiting") || !strings.Contains(out, id) {
		t.Errorf("the list after the discard:\n%s", out)
	}
	if w.file(t) != before {
		t.Fatal("the discard wrote the file")
	}

	change(exitOK, "admit", "welt-a", id, "--name", "vm-neu", "--project", "beispielprojekt")
	after := w.file(t)
	if !strings.Contains(after, id) || !strings.Contains(after, "# A token file in the test directory") {
		t.Errorf("step 3: the file =\n%s", after)
	}
	if fi, err := os.Stat(w.config); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("step 3: mode = %v, %v", fi.Mode(), err)
	}
	if got, err := w.request(t, vm, w.address["welt-a"], "eins"); err != nil || got == "" {
		t.Fatalf("step 4: the admitted VM got no value: %v", err)
	}

	// Step 5. The connection of step 4 is open. The change ends it.
	if out := change(exitOK, "update", "welt-a", id, "--name", "vm-anders", "--project", "beispielprojekt"); !strings.Contains(out, "Ended sessions: 1") {
		t.Errorf("step 5: %s", out)
	}
	if !strings.Contains(w.file(t), "vm-anders") {
		t.Error("step 5: the file does not hold the new name")
	}
	if _, err := w.request(t, vm, w.address["welt-a"], "zwei"); err != nil {
		t.Fatalf("step 5: %v", err)
	}
	change(exitOK, "remove", "welt-a", id)
	if strings.Contains(w.file(t), id) {
		t.Error("step 5: the file holds the removed VM")
	}
	var grants, errOut bytes.Buffer
	if code := runGrants([]string{"list", "--config", w.config}, &grants, &errOut); code != exitOK || !strings.Contains(grants.String(), "No active grants") {
		t.Errorf("step 5: grants after the removal: %s%s", grants.String(), errOut.String())
	}
	rejected("step 5")

	// Step 6: the human changed the file. The daemon writes nothing.
	byHand := w.file(t) + "# by hand\n"
	if err := os.WriteFile(w.config, []byte(byHand), 0o600); err != nil {
		t.Fatal(err)
	}
	if out := change(exitFailure, "admit", "welt-a", id, "--name", "vm-neu", "--project", "beispielprojekt"); !strings.Contains(out, "changed since") {
		t.Errorf("step 6: %s", out)
	}
	if w.file(t) != byHand {
		t.Error("step 6: the daemon wrote the file")
	}
	rejected("step 6")
}

// T59 (steps 1 to 4): the audit log of a running daemon names the way, the
// world and the VM, also after the removal of the VM. A change of the world
// in the file breaks the chain.
func TestWorldAudit(t *testing.T) {
	w := newTwoWorlds(t)
	if _, err := w.request(t, w.vms["welt-a"], w.address["welt-a"], "beispiel"); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := w.world("remove", "welt-a", w.ids["welt-a"]); code != exitOK {
		t.Fatal(errOut)
	}
	list := func(args ...string) string {
		t.Helper()
		var out, errOut bytes.Buffer
		if code := runAudit(append([]string{"list", "--config", w.config}, args...), &out, &errOut); code != exitOK {
			t.Fatalf("audit list: %s", errOut.String())
		}
		return out.String()
	}
	lines := strings.Split(strings.TrimSpace(list("--json")), "\n")
	for _, line := range lines {
		for _, want := range []string{`"way":"tailnet"`, `"world":"welt-a"`, `"node_id":"` + w.ids["welt-a"] + `"`, `"vm_name":"vm-beispiel"`, `"tags":["tag:agent"]`} {
			if !strings.Contains(line, want) {
				t.Errorf("the entry does not hold %s: %s", want, line)
			}
		}
	}
	if table := list(); !strings.Contains(table, "welt-a/vm-beispiel") {
		t.Errorf("the table does not name the VM:\n%s", table)
	}

	cfg, err := config.Load(w.config)
	if err != nil {
		t.Fatal(err)
	}
	verify := func() int {
		var out, errOut bytes.Buffer
		return runAudit([]string{"verify", "--config", w.config}, &out, &errOut)
	}
	if code := verify(); code != exitOK {
		t.Fatalf("audit verify: exit code %d", code)
	}
	db, err := sql.Open("sqlite", cfg.Paths.AuditFile)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec(`UPDATE entries SET tailnet = replace(tailnet, 'welt-a', 'welt-b') WHERE seq = 2`); err != nil {
		t.Fatal(err)
	}
	if code := verify(); code == exitOK {
		t.Error("audit verify accepts a changed world")
	}
}
