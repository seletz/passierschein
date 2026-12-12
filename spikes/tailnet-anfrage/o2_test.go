package tailnetspike

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func shortTempDir(t *testing.T) string {
	t.Helper()
	d, err := os.MkdirTemp("", "a38o")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(d) })
	return d
}

func o2Daemon(notify func(Notice)) *Daemon {
	var mu sync.Mutex
	var ap []ApprovalRequest
	d := newDaemon(&ap, &mu)
	d.Notify = notify
	return d
}

var o2ID = Identity{World: "welt-a", Project: "beispielprojekt", Env: "dev", NodeID: "n1", VMName: "vm-beispiel", Tags: []string{"tag:agent"}, Way: "tailnet"}

// TestO2NoticeNamesOnly: the notice to pa reaches a 0600 Unix socket and
// has names only.
func TestO2NoticeNamesOnly(t *testing.T) {
	dir := shortTempDir(t)
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "pa-hinweis.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	got := make(chan string, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		line, _ := bufio.NewReader(c).ReadString('\n')
		got <- line
	}()
	sent := make(chan error, 1)
	d := o2Daemon(UnixNotifier(path, 200*time.Millisecond, func(_ Notice, err error) { sent <- err }))
	resp := d.handle(o2ID, Request{Type: "request_credentials", Refs: []string{refDev}, SessionName: "beispiel-agent", Task: "t", Reason: "r"})
	if resp.Code != "ok" {
		t.Fatalf("code %q", resp.Code)
	}
	line := <-got
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	if strings.Contains(line, valueDev) || strings.Contains(line, "password") {
		t.Fatalf("notice has a value or a field name: %s", line)
	}
	var n Notice
	dec := json.NewDecoder(strings.NewReader(line))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&n); err != nil {
		t.Fatal(err)
	}
	t.Logf("measured: notice to pa: %s", strings.TrimSpace(line))
	for _, e := range d.Audit() {
		if e.Event == "decision" {
			t.Logf("measured: decision audit notice_via=%v", e.NoticeVia)
		}
	}
}

// TestO2PaAbsentOrStuck: without pa, or with a pa that never reads, the
// request is not blocked and not failed.
func TestO2PaAbsentOrStuck(t *testing.T) {
	dir := shortTempDir(t)
	// Case 1: no socket.
	errs := make(chan error, 1)
	d := o2Daemon(UnixNotifier(filepath.Join(dir, "fehlt.sock"), 200*time.Millisecond, func(_ Notice, err error) { errs <- err }))
	start := time.Now()
	resp := d.handle(o2ID, Request{Type: "request_credentials", Refs: []string{refDev}, Task: "t", Reason: "r"})
	took := time.Since(start)
	if resp.Code != "ok" {
		t.Fatalf("code %q", resp.Code)
	}
	t.Logf("measured: pa absent: request %v in %v; notice error: %v", resp.Code, took, <-errs)

	// Case 2: pa accepts but never reads; the socket buffer may take the
	// small notice, so the deadline only bounds the goroutine.
	path := filepath.Join(dir, "haengt.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			defer c.Close() // never read
		}
	}()
	d = o2Daemon(UnixNotifier(path, 200*time.Millisecond, func(_ Notice, err error) { errs <- err }))
	start = time.Now()
	resp = d.handle(o2ID, Request{Type: "request_credentials", Refs: []string{refDev}, Task: "t", Reason: "r"})
	took = time.Since(start)
	if resp.Code != "ok" || took > 100*time.Millisecond {
		t.Fatalf("code %q took %v", resp.Code, took)
	}
	t.Logf("measured: pa stuck: request %v in %v; notice result: %v", resp.Code, took, <-errs)
}
