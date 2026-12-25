package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"tailscale.com/tsnet"

	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/tailnet/tailnettest"
)

// D81, G19: the address comes from the flag, then from the variable
// A38_ADDRESS. The flag --config selects the local daemon.
func TestMCPAddress(t *testing.T) {
	tests := []struct {
		name string
		args []string
		env  string
		want string
		err  string
	}{
		{name: "nothing"},
		{name: "flag", args: []string{"--address", "100.64.0.1:8438"}, want: "100.64.0.1:8438"},
		{name: "name of the node", args: []string{"--address", "a38-host.beispiel.ts.net:8438"}, want: "a38-host.beispiel.ts.net:8438"},
		{name: "IPv6", args: []string{"--address", "[fd7a:115c:a1e0::1]:8438"}, want: "[fd7a:115c:a1e0::1]:8438"},
		{name: "variable", env: "100.64.0.1:8438", want: "100.64.0.1:8438"},
		{name: "flag wins", args: []string{"--address", "100.64.0.1:8438"}, env: "100.64.0.2:8438", want: "100.64.0.1:8438"},
		{name: "empty flag wins", args: []string{"--address", ""}, env: "100.64.0.2:8438"},
		{name: "the configuration wins over the variable", args: []string{"--config", "a.yaml"}, env: "100.64.0.2:8438"},
		{name: "both flags", args: []string{"--config", "a.yaml", "--address", "100.64.0.1:8438"}, err: "--config"},
		{name: "no port", args: []string{"--address", "100.64.0.1"}, err: "HOST:PORT"},
		{name: "no host", args: []string{"--address", ":8438"}, err: "HOST:PORT"},
		{name: "port 0", args: []string{"--address", "100.64.0.1:0"}, err: "HOST:PORT"},
		{name: "port too large", args: []string{"--address", "100.64.0.1:65536"}, err: "HOST:PORT"},
		{name: "name of a service", args: []string{"--address", "100.64.0.1:http"}, err: "HOST:PORT"},
		{name: "bad variable", env: "100.64.0.1", err: "A38_ADDRESS"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(k string) string {
				if k == "A38_ADDRESS" {
					return tt.env
				}
				return ""
			}
			f, err := parseMCPFlags(tt.args, io.Discard, getenv)
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("error = %v, want one with %q", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if f.address != tt.want {
				t.Errorf("address = %q, want %q", f.address, tt.want)
			}
		})
	}
}

// bridge listens on 127.0.0.1 and sends each connection through the node of
// a VM. It stands for the Tailscale client of the VM, which the process
// "a38 mcp" uses through the operating system.
func bridge(t *testing.T, from *tsnet.Server, address string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	ctx := tailnettest.Context(t)
	go func() {
		for {
			in, err := ln.Accept()
			if err != nil {
				return
			}
			out, err := from.Dial(ctx, "tcp", address)
			if err != nil {
				_ = in.Close()
				continue
			}
			go func() { _, _ = io.Copy(out, in); _ = out.Close() }()
			go func() { _, _ = io.Copy(in, out); _ = in.Close() }()
		}
	}()
	return ln.Addr().String()
}

// mcpInVM starts "a38 mcp" with the address of the daemon. The
// configuration of the variable A38_CONFIG does not exist, as in a VM.
func mcpInVM(t *testing.T, address string) *mcp.ClientSession {
	t.Helper()
	t.Setenv("A38_CONFIG", filepath.Join(t.TempDir(), "missing.yaml"))
	ctx, cancel := context.WithCancel(tailnettest.Context(t))
	st, ct := mcp.NewInMemoryTransports()
	var stderr syncBuffer
	done := make(chan int, 1)
	go func() {
		done <- runMCPWith(ctx, []string{"--address", address, "--session-name", "beispiel"}, st, &stderr, func(string) string { return "" })
	}()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "coding-agent", Version: "1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("connect: %v; stderr:\n%s", err, stderr.String())
	}
	t.Cleanup(func() {
		_ = cs.Close()
		if code := <-done; code != exitOK {
			t.Errorf("exit code = %d; stderr:\n%s", code, stderr.String())
		}
		cancel()
	})
	return cs
}

// callTool returns the structured result as text.
func callTool(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (text string, isError bool) {
	t.Helper()
	res, err := cs.CallTool(tailnettest.Context(t), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	return string(b), res.IsError
}

// T54 (the way of the agent): "a38 mcp" in the admitted VM needs only the
// address. It gets a value and runs a command in a directory that is in no
// project (D92). The same call from a VM that is not admitted ends with
// peer_rejected and without a value.
func TestMCPOverTailnet(t *testing.T) {
	w := newTwoWorlds(t)
	const ref = "op://beispiel.app.k8s-dev/datenbank-dev/password"
	request := map[string]any{"references": []string{ref}, "task": "Check the migration", "reason": "The check needs the database."}

	cs := mcpInVM(t, bridge(t, w.vms["welt-a"], net.JoinHostPort(w.address["welt-a"], "8438")))
	if got, isErr := callTool(t, cs, "request_credentials", request); isErr || !strings.Contains(got, "beispiel-wert-serve") {
		t.Errorf("request_credentials = %s; want the value", got)
	}
	got, isErr := callTool(t, cs, "run_with_credentials", map[string]any{
		"command": "/bin/sh",
		"args":    []string{"-c", `case "$DB_PASSWORD" in beispiel-*-serve) echo same;; esac`},
		"env":     map[string]string{"DB_PASSWORD": ref},
		"cwd":     t.TempDir(),
		"task":    "Check the migration", "reason": "The check needs the database.",
	})
	if isErr || !strings.Contains(got, "same") || strings.Contains(got, "beispiel-wert-serve") {
		t.Errorf("run_with_credentials = %s; want the output and no value", got)
	}
	var out, errOut bytes.Buffer
	if code := runAudit([]string{"list", "--config", w.config, "--type", "execution", "--json"}, &out, &errOut); code != exitOK {
		t.Fatal(errOut.String())
	}
	if !strings.Contains(out.String(), `"vm_name":"vm-beispiel"`) {
		t.Errorf("no execution of the VM in the audit log: %s", out.String())
	}

	cs = mcpInVM(t, bridge(t, w.vms["welt-b"], net.JoinHostPort(w.address["welt-b"], "8438")))
	if got, isErr := callTool(t, cs, "request_credentials", request); !isErr || !strings.Contains(got, string(protocol.CodePeerRejected)) || strings.Contains(got, "beispiel-wert") {
		t.Errorf("request_credentials of a VM that is not admitted = %s; want peer_rejected", got)
	}
}

// UC20: without a daemon at the address each call ends with
// daemon_unavailable, and "a38 mcp" goes on.
func TestMCPAddressWithoutDaemon(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := ln.Addr().String()
	_ = ln.Close()
	cs := mcpInVM(t, address)
	for range 2 {
		if got, isErr := callTool(t, cs, "grant_status", nil); !isErr || !strings.Contains(got, string(protocol.CodeDaemonUnavailable)) {
			t.Errorf("grant_status = %s; want daemon_unavailable", got)
		}
	}
}
