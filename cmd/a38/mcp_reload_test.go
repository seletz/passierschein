package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/daemon"
	"github.com/seletz/passierschein/internal/protocol"
)

// projectConfig returns a configuration whose project has the paths. The
// lists are in block style, so that "a38 config project add-path" can
// change them. dir holds the sockets and the audit file.
func projectConfig(dir string, paths ...string) string {
	var b strings.Builder
	b.WriteString("version: 1\nvaults:\n  - name: beispiel.app.k8s-dev\n    environment: dev\n    account: privat\nprojects:\n  - name: beispielprojekt\n    paths:\n")
	for _, p := range paths {
		fmt.Fprintf(&b, "      - %q\n", p)
	}
	fmt.Fprintf(&b, "    vaults:\n      - beispiel.app.k8s-dev\npaths:\n  socket_dir: %s\n  audit_file: %s\n", filepath.Join(dir, "run"), filepath.Join(dir, "audit.db"))
	fmt.Fprintf(&b, "backend:\n  onepassword:\n    accounts:\n      - name: privat\n        token_source: file\n        token_file: %s\n", filepath.Join(dir, "onepassword-token"))
	return b.String()
}

// callRun calls run_with_credentials and returns the code and the message
// of the error; both are empty if the command ran.
func callRun(ctx context.Context, t *testing.T, cs *mcp.ClientSession) (protocol.Code, string) {
	t.Helper()
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "run_with_credentials", Arguments: map[string]any{
		"command": "/bin/sh",
		"args":    []string{"-c", "exit 0"},
		"env":     map[string]string{"DB_PASSWORD": "op://beispiel.app.k8s-dev/datenbank-dev/password"},
		"task":    "Run the migration of beispielprojekt",
		"reason":  "The migration needs the password of datenbank-dev.",
	}})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Error struct {
			Code    protocol.Code `json:"code"`
			Message string        `json:"message"`
		} `json:"error"`
	}
	sc, _ := json.Marshal(res.StructuredContent)
	if err := json.Unmarshal(sc, &got); err != nil {
		t.Fatal(err)
	}
	return got.Error.Code, got.Error.Message
}

func mustWrite(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMCPReloadsConfiguration(t *testing.T) {
	// T91: a38 mcp runs while the configuration file changes. The next
	// call uses the new projects. An invalid or missing file does not end
	// a38 mcp; the last valid content applies. The handler of the test
	// daemon answers daemon_faulted: the check of a38 mcp has passed.
	const passed, noProject = protocol.CodeDaemonFaulted, protocol.CodeInvalidRequest
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if wd, err = filepath.EvalSymlinks(wd); err != nil {
		t.Fatal(err)
	}
	// other has the length of wd, so that the size of the file stays.
	other := "/" + strings.Repeat("x", len(wd)-1)

	// files are the paths of one test: path is the argument of --config.
	type files struct{ dir, path, target string }
	type step struct {
		change  func(t *testing.T, f files)
		want    protocol.Code
		message string // part of the message
	}
	write := func(paths ...string) func(*testing.T, files) {
		return func(t *testing.T, f files) { mustWrite(t, f.target, projectConfig(f.dir, paths...)) }
	}
	broken := func(t *testing.T, f files) { mustWrite(t, f.target, "version: 1\nprojects: [\n") }
	tests := []struct {
		name  string
		link  bool
		start string
		steps []step
	}{
		{"path added", false, other, []step{{nil, noProject, "in no project"}, {write(other, wd), passed, ""}}},
		{"path removed", false, wd, []step{{nil, passed, ""}, {write(other), noProject, "in no project"}}},
		{"same size and same time", false, other, []step{{nil, noProject, ""}, {func(t *testing.T, f files) {
			fi, err := os.Stat(f.target)
			if err != nil {
				t.Fatal(err)
			}
			write(wd)(t, f)
			if err := os.Chtimes(f.target, fi.ModTime(), fi.ModTime()); err != nil {
				t.Fatal(err)
			}
		}, passed, ""}}},
		{"a38 config project add-path", false, other, []step{{nil, noProject, ""}, {func(t *testing.T, f files) {
			mustA38(t, "config", "project", "add-path", "beispielprojekt", "--path", wd, "--config", f.path)
		}, passed, ""}}},
		{"link, target replaced", true, other, []step{{nil, noProject, ""}, {func(t *testing.T, f files) {
			mustA38(t, "config", "project", "add-path", "beispielprojekt", "--path", wd, "--config", f.target)
		}, passed, ""}}},
		{"link to another file", true, other, []step{{nil, noProject, ""}, {func(t *testing.T, f files) {
			next := filepath.Join(f.dir, "next.yaml")
			mustWrite(t, next, projectConfig(f.dir, wd))
			if err := os.Remove(f.path); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(next, f.path); err != nil {
				t.Fatal(err)
			}
		}, passed, ""}}},
		{"invalid file keeps the project", false, wd, []step{{nil, passed, ""}, {broken, passed, ""}, {write(other), noProject, ""}}},
		{"invalid file is named", false, other, []step{{broken, noProject, "last valid content"}, {write(wd), passed, ""}}},
		{"missing file keeps the project", false, wd, []step{{nil, passed, ""}, {func(t *testing.T, f files) {
			if err := os.Remove(f.target); err != nil {
				t.Fatal(err)
			}
		}, passed, ""}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir, err := os.MkdirTemp("/tmp", "a38-")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.RemoveAll(dir) })
			f := files{dir: dir, path: filepath.Join(dir, "config.yaml")}
			f.target = f.path
			if tt.link {
				f.target = filepath.Join(dir, "target.yaml")
				if err := os.Symlink(f.target, f.path); err != nil {
					t.Fatal(err)
				}
			}
			write(tt.start)(t, f)
			cfg, err := config.Load(f.path)
			if err != nil {
				t.Fatal(err)
			}
			b := &nameBroker{}
			srv, err := daemon.New(daemon.Options{Config: cfg, Agent: b, Admin: b})
			if err != nil {
				t.Fatal(err)
			}
			if err := srv.Listen(); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			served := make(chan error, 1)
			go func() { served <- srv.Serve(ctx) }()
			defer func() {
				cancel()
				if err := <-served; err != nil {
					t.Errorf("Serve() error = %v", err)
				}
			}()
			st, ct := mcp.NewInMemoryTransports()
			var stderr syncBuffer
			done := make(chan int, 1)
			go func() {
				done <- runMCPWith(ctx, []string{"--config", f.path}, st, &stderr, func(string) string { return "" })
			}()
			cs, err := mcp.NewClient(&mcp.Implementation{Name: "coding-agent", Version: "1"}, nil).Connect(ctx, ct, nil)
			if err != nil {
				t.Fatal(err)
			}
			for i, s := range tt.steps {
				if s.change != nil {
					s.change(t, f)
				}
				code, msg := callRun(ctx, t, cs)
				if code != s.want || !strings.Contains(msg, s.message) {
					t.Errorf("step %d: %s: %s; want %s with %q", i, code, msg, s.want, s.message)
				}
				if code == noProject && !strings.Contains(msg, "--config "+f.path) {
					t.Errorf("step %d: the command lacks --config: %s", i, msg)
				}
			}
			_ = cs.Close()
			if code := <-done; code != exitOK {
				t.Errorf("exit code = %d; stderr:\n%s", code, stderr.String())
			}
		})
	}
}

func TestMCPAddPathEndToEnd(t *testing.T) {
	// T91, T92 (end to end): the real processes "a38 serve" and "a38 mcp"
	// in a directory without a project. After "a38 config project
	// add-path", a38 mcp knows the project, but the daemon answers
	// not_allowed until its restart, and the message says so. After the
	// restart the same a38 mcp runs the command.
	if testing.Short() {
		t.Skip("builds the binary")
	}
	bin := filepath.Join(t.TempDir(), "a38")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	_, _, fakeFile := writeConfig(t)
	dir, err := os.MkdirTemp("/tmp", "a38-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	repo := filepath.Join(dir, "beispielprojekt")
	worktree := filepath.Join(dir, "beispielprojekt__worktrees", "feature-1")
	for _, d := range []string{repo, worktree} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cfgPath := filepath.Join(dir, "config.yaml")
	mustWrite(t, cfgPath, projectConfig(dir, repo))
	serve := func() func() {
		return startServe(t, bin, cfgPath, filepath.Join(dir, "run"), "--backend", "fake", "--fake-file", fakeFile, "--ui", "auto-approve")
	}
	stop := serve()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	connect := func(wd string) *mcp.ClientSession {
		cmd := a38Cmd(ctx, t, bin, "mcp", "--config", cfgPath)
		cmd.Dir = wd
		cs, err := mcp.NewClient(&mcp.Implementation{Name: "coding-agent", Version: "1"}, nil).
			Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = cs.Close() })
		return cs
	}
	cs := connect(worktree)
	if code, msg := callRun(ctx, t, cs); code != protocol.CodeInvalidRequest || !strings.Contains(msg, "beispielprojekt__worktrees/feature-1") {
		t.Errorf("before add-path: %s: %s", code, msg)
	}
	mustA38(t, "config", "project", "add-path", "beispielprojekt", "--path", filepath.Dir(worktree), "--config", cfgPath)
	if code, msg := callRun(ctx, t, cs); code != protocol.CodeNotAllowed || !strings.Contains(msg, "a38 service restart") {
		t.Errorf("after add-path: %s: %s; want not_allowed with the restart", code, msg)
	}
	// A session in the repository with a cwd in the new path.
	inRepo := connect(repo)
	res, err := inRepo.CallTool(ctx, &mcp.CallToolParams{Name: "run_with_credentials", Arguments: map[string]any{
		"command": "/bin/sh", "args": []string{"-c", "exit 0"}, "cwd": worktree,
		"env":  map[string]string{"DB_PASSWORD": "op://beispiel.app.k8s-dev/datenbank-dev/password"},
		"task": "Run the migration", "reason": "The migration needs the password.",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if out := mustJSONText(t, res.StructuredContent); !strings.Contains(out, string(protocol.CodeNotAllowed)) || !strings.Contains(out, "a38 service restart") {
		t.Errorf("cwd in the new path: %s; want not_allowed with the restart", out)
	}
	stop()
	serve()
	if code, msg := callRun(ctx, t, cs); code != "" {
		t.Errorf("after the restart: %s: %s; want no error", code, msg)
	}
}
