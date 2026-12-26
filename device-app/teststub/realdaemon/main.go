// Command realdaemon runs a real a38 daemon for the UI tests of the device
// app (device-app/scripts/daemon-test.sh). The daemon has the fake backend
// with invented values, and its configuration, state and sockets are in a
// temporary directory. The files of an installed a38 are never used.
//
// The daemon starts a program as the approval app of the Mac. Here it starts
// this program again (-app), which stands for the human at the Mac. It shows
// no window and asks for no Touch ID. Such a device is valid with the fake
// backend only.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// The invented key to join the test tailnet.
const joinKey = "beispiel-auth-key"

// The files between the server and the program that stands for the Mac app.
const (
	fileShow    = "show.json"   // the text of the QR code
	fileMac     = "mac.json"    // the step "confirm" with the fingerprint
	fileConfirm = "confirm"     // the human confirms the device
	fileDeny    = "deny-on-mac" // the human denies the request at the Mac
	deviceName  = "geraet-beispiel"
)

func main() {
	app := flag.String("app", "", "stand for the approval app of the Mac, with the files of this directory")
	a38 := flag.String("a38", "", "path of a38")
	control := flag.String("control", "", "control server of the test tailnet on 127.0.0.1")
	addr := flag.String("addr", "127.0.0.1:8790", "loopback address for the tests")
	flag.Parse()
	var err error
	if *app != "" {
		err = standForMac(*app, os.Stdin, os.Stdout)
	} else {
		err = run(*a38, *control, *addr)
	}
	var code exitCode
	if errors.As(err, &code) {
		os.Exit(int(code))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "realdaemon:", err)
		os.Exit(1)
	}
}

type exitCode int

func (c exitCode) Error() string { return "exit " + strconv.Itoa(int(c)) }

// standForMac does one step of the Mac app: one message in, one answer out.
func standForMac(dir string, in io.Reader, out io.Writer) error {
	var m struct {
		Type, Step, QR, Fingerprint string
		RequestID                   string `json:"request_id"`
		EnrolmentID                 string `json:"enrolment_id"`
		TimeoutSeconds              int    `json:"timeout_seconds"`
	}
	text, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(text, &m); err != nil {
		return err
	}
	limit := time.Duration(m.TimeoutSeconds) * time.Second
	answer := map[string]any{"version": 1, "type": "device_enrolment_answer", "enrolment_id": m.EnrolmentID,
		"outcome": "approved", "auth": map[string]any{"policy": "biometrics", "ok": true}}
	switch m.Type + " " + m.Step {
	case "device_enrolment open":
		answer["auth_key"] = joinKey
	case "device_enrolment show":
		if err := write(dir, fileShow, []byte(m.QR)); err != nil {
			return err
		}
		time.Sleep(limit) // The daemon ends this program.
		return exitCode(11)
	case "device_enrolment confirm":
		if err := write(dir, fileMac, text); err != nil {
			return err
		}
		if !waitFile(dir, fileConfirm, limit) {
			return exitCode(11)
		}
		answer["name"] = deviceName
	case "approval_request ":
		if !waitFile(dir, fileDeny, limit) {
			return exitCode(11)
		}
		answer = map[string]any{"version": 1, "type": "approval_decision", "request_id": m.RequestID, "outcome": "denied",
			"approved_credential_ids": []string{}, "elapsed_ms": 1}
	default:
		return nil // a notice
	}
	if err := json.NewEncoder(out).Encode(answer); err != nil {
		return err
	}
	if answer["outcome"] == "denied" {
		return exitCode(10)
	}
	return nil
}

// write makes the whole file visible at once.
func write(dir, name string, data []byte) error {
	tmp := filepath.Join(dir, "."+name)
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, name))
}

// waitFile waits for a file and removes it.
func waitFile(dir, name string, limit time.Duration) bool {
	for end := time.Now().Add(limit); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if os.Remove(filepath.Join(dir, name)) == nil {
			return true
		}
	}
	return false
}

const configuration = `version: 1
vaults:
  - {name: beispiel.app.k8s-dev, environment: dev, account: beispiel}
  - {name: beispiel.app.k8s-test, environment: test, account: beispiel}
  - {name: beispiel.app.k8s-prod, environment: prod, account: beispiel}
projects:
  - name: beispielprojekt
    paths: [%[1]q]
    vaults: [beispiel.app.k8s-dev, beispiel.app.k8s-test, beispiel.app.k8s-prod]
environments:
  prod:
    delivery: [exec]
bundle:
  window: 50ms
paths:
  socket_dir: %[2]s/run
  audit_file: %[2]s/audit.db
  worlds_dir: %[2]s/worlds
  device_dir: %[2]s/device-approval
backend:
  onepassword:
    accounts:
      - {name: beispiel, token_source: file, token_file: %[2]s/no-token}
device_approval: {}
`

const values = `vaults:
  - name: beispiel.app.k8s-dev
    items: [{name: datenbank-dev, fields: [{name: username, value: beispiel-wert-1}, {name: password, value: beispiel-wert-2}]}]
  - name: beispiel.app.k8s-test
    items: [{name: datenbank-test, fields: [{name: password, value: beispiel-wert-3}]}]
  - name: beispiel.app.k8s-prod
    items: [{name: datenbank-prod, fields: [{name: password, value: beispiel-wert-4}]}]
`

func ref(env, field string) string {
	return "op://beispiel.app.k8s-" + env + "/datenbank-" + env + "/" + field
}

// question is one call of an agent.
type question struct {
	tool      string
	arguments map[string]any
}

func questions(name string) (question, bool) {
	command := func(env map[string]string) question {
		return question{"run_with_credentials", map[string]any{"command": "/usr/bin/true", "args": []string{"--zeile", "eins\nzwei"},
			"env": env, "task": "Count the open orders", "reason": "The report needs the number."}}
	}
	read := func(fields ...string) question {
		var refs []string
		for _, f := range fields {
			refs = append(refs, ref("dev", f))
		}
		return question{"request_credentials", map[string]any{"references": refs, "task": "Run the migration tests",
			"reason": "The tests need the login."}}
	}
	switch name {
	case "both":
		return read("username", "password"), true
	case "username":
		return read("username"), true
	case "test":
		return command(map[string]string{"PGPASSWORD": ref("test", "password")}), true
	case "prod":
		return command(map[string]string{"PGPASSWORD": ref("prod", "password")}), true
	case "mixed":
		return command(map[string]string{"PGUSER": ref("dev", "username"), "PGPASSWORD": ref("prod", "password")}), true
	}
	return question{}, false
}

// server holds the daemon and the agents.
type server struct {
	a38, control, dir string

	mu      sync.Mutex
	daemon  *exec.Cmd
	enrol   *exec.Cmd
	agents  map[string]*agent
	answers map[string]string
	next    int
}

type agent struct {
	cmd *exec.Cmd
	in  io.WriteCloser
}

func run(a38, control, addr string) error {
	if a38 == "" || control == "" {
		return errors.New("-a38 and -control are necessary")
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("%s is not a loopback address", addr)
	}
	// From here on, a signal also stops a daemon that still starts.
	ctx, end := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer end()
	// A socket path has a limit of about 100 bytes, so not $TMPDIR.
	dir, err := os.MkdirTemp("/private/tmp", "a38-real-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	s := &server{a38: a38, control: control, dir: dir, agents: map[string]*agent{}, answers: map[string]string{}}
	defer s.stop()
	if err := s.prepare(); err != nil {
		return err
	}
	if err := s.start(ctx); err != nil {
		return err
	}
	srv := &http.Server{Addr: addr, Handler: s.handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *server) path(name string) string { return filepath.Join(s.dir, name) }

// prepare writes the files of the daemon and joins its node to the test
// tailnet with "a38 device join".
func (s *server) prepare() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.Mkdir(s.path("projekt"), 0o700); err != nil {
		return err
	}
	for _, f := range []struct {
		name, text string
		mode       os.FileMode
	}{
		{"config.yaml", fmt.Sprintf(configuration, s.path("projekt"), s.dir), 0o600},
		{"fake.yaml", values, 0o600},
		{"mac-app", fmt.Sprintf("#!/bin/sh\nexec '%s' -app '%s'\n", self, s.dir), 0o700},
	} {
		if err := os.WriteFile(s.path(f.name), []byte(f.text), f.mode); err != nil {
			return err
		}
	}
	join := s.command("device", "join")
	join.Stdin = strings.NewReader(joinKey + "\n")
	if out, err := join.CombinedOutput(); err != nil {
		return fmt.Errorf("a38 device join: %w: %s", err, out)
	}
	return nil
}

// command returns a call of a38. Its environment has no other configuration
// and no home directory of the user.
func (s *server) command(args ...string) *exec.Cmd {
	c := exec.Command(s.a38, append(args, "--config", s.path("config.yaml"))...)
	c.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + s.dir, "TMPDIR=" + s.dir, "A38_TEST_CONTROL=" + s.control}
	c.Dir = s.path("projekt")
	return c
}

// start starts the daemon and waits until its node is in the tailnet.
func (s *server) start(ctx context.Context) error {
	c := s.command("serve", "--backend", "fake", "--fake-file", s.path("fake.yaml"), "--ui", "app", "--ui-app", s.path("mac-app"))
	log, err := os.OpenFile(s.path("daemon.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = log.Close() }()
	c.Stderr = log
	if err := c.Start(); err != nil {
		return err
	}
	s.daemon = c
	for range 150 {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if s.command("device", "status").Run() == nil {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	text, _ := os.ReadFile(s.path("daemon.log"))
	return fmt.Errorf("the node of the daemon is not in the tailnet: %s", text)
}

func interrupt(c *exec.Cmd) {
	if c == nil || c.Process == nil {
		return
	}
	_ = c.Process.Signal(os.Interrupt)
	timer := time.AfterFunc(10*time.Second, func() { _ = c.Process.Kill() })
	defer timer.Stop()
	_ = c.Wait()
}

func (s *server) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reset()
	interrupt(s.daemon)
	s.daemon = nil
}

// reset ends the agents and the enrolment and removes the device.
func (s *server) reset() {
	for name, a := range s.agents {
		_ = a.in.Close()
		interrupt(a.cmd)
		delete(s.agents, name)
	}
	interrupt(s.enrol)
	s.enrol = nil
	if s.daemon != nil {
		_ = s.command("device", "remove", deviceName).Run()
	}
	for _, name := range []string{fileShow, fileMac, fileConfirm, fileDeny} {
		_ = os.Remove(s.path(name))
	}
}

// handler serves the calls of the tests:
//
//	POST /enrol             a new enrolment; returns the line of the QR code
//	GET  /mac               what the Mac shows of the device: the step "confirm"
//	POST /confirm           the human confirms the device at the Mac
//	POST /ask/{agent}/{q}   an agent asks; returns the ID of the question
//	GET  /answer/{id}       the answer without a value, or 404 while it waits
//	POST /deny              the human denies the waiting request at the Mac
//	POST /remove            a38 device remove
//	POST /restart           a stop and a start of the daemon
//	GET  /audit             a38 audit list --json, as a list
//	GET  /log               the log of the daemon
func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	handle := func(pattern string, f func(r *http.Request) (any, error)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			s.mu.Lock()
			defer s.mu.Unlock()
			v, err := f(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(v)
		})
	}
	done := map[string]string{}
	handle("GET /ready", func(*http.Request) (any, error) { return done, nil })
	handle("POST /enrol", func(*http.Request) (any, error) { return s.openEnrolment() })
	handle("GET /mac", func(*http.Request) (any, error) {
		var m map[string]any
		text, err := os.ReadFile(s.path(fileMac))
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(text, &m)
		return m, err
	})
	handle("POST /confirm", func(*http.Request) (any, error) {
		if err := write(s.dir, fileConfirm, nil); err != nil {
			return nil, err
		}
		c := s.enrol
		s.enrol = nil
		if c == nil {
			return nil, errors.New("no enrolment runs")
		}
		return done, c.Wait()
	})
	handle("POST /ask/{agent}/{question}", func(r *http.Request) (any, error) {
		return s.ask(r.PathValue("agent"), r.PathValue("question"))
	})
	mux.HandleFunc("GET /answer/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if text, ok := s.answers[r.PathValue("id")]; ok {
			_ = json.NewEncoder(w).Encode(map[string]string{"answer": text})
			return
		}
		http.NotFound(w, r)
	})
	handle("POST /deny", func(*http.Request) (any, error) { return done, write(s.dir, fileDeny, nil) })
	handle("POST /remove", func(*http.Request) (any, error) {
		out, err := s.command("device", "remove", deviceName).CombinedOutput()
		return map[string]string{"output": string(out)}, err
	})
	handle("POST /restart", func(r *http.Request) (any, error) {
		interrupt(s.daemon)
		return done, s.start(r.Context())
	})
	handle("GET /audit", func(*http.Request) (any, error) {
		out, err := s.command("audit", "list", "--json").Output()
		if err != nil {
			return nil, err
		}
		list := []json.RawMessage{}
		for dec := json.NewDecoder(strings.NewReader(string(out))); dec.More(); {
			var e json.RawMessage
			if err := dec.Decode(&e); err != nil {
				return nil, err
			}
			list = append(list, e)
		}
		return list, nil
	})
	mux.HandleFunc("GET /log", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, s.path("daemon.log")) })
	return mux
}

// openEnrolment starts "a38 device enrol" and returns the text of the QR
// code. It adds the address of the test control server, which the daemon never
// sends; the app accepts it on 127.0.0.1 only.
func (s *server) openEnrolment() (any, error) {
	s.reset()
	s.enrol = s.command("device", "enrol")
	if err := s.enrol.Start(); err != nil {
		return nil, err
	}
	for range 100 {
		if text, err := os.ReadFile(s.path(fileShow)); err == nil {
			var line map[string]any
			if err := json.Unmarshal(text, &line); err != nil {
				return nil, err
			}
			line["control_url"] = s.control
			out, err := json.Marshal(line)
			return map[string]string{"line": string(out)}, err
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil, errors.New("the Mac shows no QR code")
}

// ask sends one call of an agent through "a38 mcp". Two calls of the same
// agent are in the same session.
func (s *server) ask(name, what string) (any, error) {
	q, ok := questions(what)
	if !ok {
		return nil, fmt.Errorf("unknown question %q", what)
	}
	a := s.agents[name]
	if a == nil {
		a = &agent{cmd: s.command("mcp", "--session-name", "beispiel-"+name)}
		var err error
		if a.in, err = a.cmd.StdinPipe(); err != nil {
			return nil, err
		}
		out, err := a.cmd.StdoutPipe()
		if err != nil {
			return nil, err
		}
		if err := a.cmd.Start(); err != nil {
			return nil, err
		}
		s.agents[name] = a
		go s.read(out)
		if _, err := io.WriteString(a.in, `{"jsonrpc":"2.0","id":"start","method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"coding-agent","version":"1"}}}`+"\n"+
			`{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n"); err != nil {
			return nil, err
		}
	}
	s.next++
	id := "q" + strconv.Itoa(s.next)
	err := json.NewEncoder(a.in).Encode(map[string]any{"jsonrpc": "2.0", "id": id, "method": "tools/call",
		"params": map[string]any{"name": q.tool, "arguments": q.arguments}})
	return map[string]string{"id": id}, err
}

// read keeps a short form of each answer, never a value.
func (s *server) read(out io.Reader) {
	lines := bufio.NewScanner(out)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		var m struct {
			ID     string
			Error  *struct{ Message string }
			Result struct {
				StructuredContent struct {
					Entries []struct {
						Value *string
						Error *struct{ Code string }
					}
					ExitCode *int `json:"exit_code"`
					Error    *struct{ Code string }
				}
			}
		}
		if json.Unmarshal(lines.Bytes(), &m) != nil || !strings.HasPrefix(m.ID, "q") {
			continue
		}
		c, text := m.Result.StructuredContent, "no known answer"
		switch {
		case m.Error != nil:
			text = "protocol error"
		case c.Error != nil:
			text = c.Error.Code
		case c.ExitCode != nil:
			text = "exit code " + strconv.Itoa(*c.ExitCode)
		case len(c.Entries) > 0:
			// An entry that the human did not approve has an error.
			values, refused := 0, ""
			for _, e := range c.Entries {
				if e.Value != nil {
					values++
				} else if e.Error != nil {
					refused += ", " + e.Error.Code
				}
			}
			text = strconv.Itoa(values) + " values" + refused
		}
		s.mu.Lock()
		s.answers[m.ID] = text
		s.mu.Unlock()
	}
}
