package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	ctx, cancel := context.WithCancel(context.Background())
	log := &syncBuffer{}
	exited := make(chan struct{})
	code := -1
	go func() {
		defer close(exited)
		code = serve(ctx, []string{"--config", config, "--backend", "fake", "--fake-file", fakeFile, "--ui", "auto-approve"}, log, log)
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
// each connection as long as the daemon cannot identify a VM.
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
