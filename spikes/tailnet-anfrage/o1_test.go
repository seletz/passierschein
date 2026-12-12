package tailnetspike

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"tailscale.com/tailcfg"
	"tailscale.com/tsnet"
)

// Invented data only.
const (
	refDev   = "op://beispiel.app.k8s-dev/datenbank-dev/password"
	refTest  = "op://beispiel.app.k8s-test/datenbank-test/password"
	valueDev = "spike-wert-dev-0001"
	port     = "8438"
)

func newDaemon(approvals *[]ApprovalRequest, mu *sync.Mutex) *Daemon {
	return &Daemon{
		Backend: map[string]string{refDev: valueDev, refTest: "spike-wert-test-0002"},
		Allowed: map[string][]string{
			"beispielprojekt/dev":  {refDev},
			"beispielprojekt/test": {refTest},
		},
		Approve: func(a ApprovalRequest) bool {
			mu.Lock()
			*approvals = append(*approvals, a)
			mu.Unlock()
			return true // stands in for the approval app with Touch ID
		},
	}
}

type o1Setup struct {
	worldA, worldB   *testWorld
	daemonA, daemonB *tsnet.Server
	d                *Daemon
	approvals        *[]ApprovalRequest
	amu              *sync.Mutex
	wA, wB           *World
}

// startO1 starts two worlds and one daemon with one tsnet node per world,
// all in this one process.
func startO1(t *testing.T, ctx context.Context) *o1Setup {
	t.Helper()
	s := &o1Setup{approvals: &[]ApprovalRequest{}, amu: &sync.Mutex{}}
	s.worldA = startWorld(t, "welt-a", "")
	s.worldB = startWorld(t, "welt-b", "")
	s.daemonA = s.worldA.node(t, ctx, "a38", nodeOpts{tags: []string{"tag:a38-host"}})
	s.daemonB = s.worldB.node(t, ctx, "a38", nodeOpts{tags: []string{"tag:a38-host"}})
	s.d = newDaemon(s.approvals, s.amu)

	lcA, err := s.daemonA.LocalClient()
	if err != nil {
		t.Fatal(err)
	}
	lcB, err := s.daemonB.LocalClient()
	if err != nil {
		t.Fatal(err)
	}
	s.wA = &World{Name: "welt-a", Project: "beispielprojekt", Env: "dev", VMTag: "tag:agent", Enrolled: map[tailcfg.StableNodeID]string{}, WhoIs: lcA}
	s.wB = &World{Name: "welt-b", Project: "beispielprojekt", Env: "test", VMTag: "tag:agent", Enrolled: map[tailcfg.StableNodeID]string{}, WhoIs: lcB}

	lnA, err := s.daemonA.Listen("tcp", ":"+port)
	if err != nil {
		t.Fatal(err)
	}
	lnB, err := s.daemonB.Listen("tcp", ":"+port)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lnA.Close(); lnB.Close() })
	go s.d.ServeWorld(ctx, s.wA, lnA)
	go s.d.ServeWorld(ctx, s.wB, lnB)
	return s
}

func daemonAddr(t *testing.T, s *tsnet.Server) string {
	t.Helper()
	ip4, _ := s.TailscaleIPs()
	return net.JoinHostPort(ip4.String(), port)
}

func ask(t *testing.T, ctx context.Context, from *tsnet.Server, addr string, req Request) (Response, error) {
	t.Helper()
	dctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	c, err := from.Dial(dctx, "tcp", addr)
	if err != nil {
		return Response{}, err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	return RoundTrip(c, req)
}

// TestO1TwoWorldsWhoIs: one daemon process, two tsnet nodes in two
// in-process tailnets; identity from WhoIs on the accepting node.
func TestO1TwoWorldsWhoIs(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	s := startO1(t, ctx)

	vmA := s.worldA.node(t, ctx, "vm-beispiel", nodeOpts{tags: []string{"tag:agent"}})
	vmB := s.worldB.node(t, ctx, "vm-beispiel", nodeOpts{tags: []string{"tag:agent"}})
	paA := s.worldA.node(t, ctx, "pa", nodeOpts{tags: []string{"tag:pa"}})
	fremd := s.worldA.node(t, ctx, "vm-fremd", nodeOpts{tags: []string{"tag:agent"}})
	owner := s.worldA.node(t, ctx, "geraet-eigentuemer", nodeOpts{})

	idA, idB := stableID(t, ctx, vmA), stableID(t, ctx, vmB)
	s.wA.Enrolled[idA] = "vm-beispiel (welt-a)"
	s.wB.Enrolled[idB] = "vm-beispiel (welt-b)"
	t.Logf("measured: stable id vm-a=%s vm-b=%s", idA, idB)

	addrA, addrB := daemonAddr(t, s.daemonA), daemonAddr(t, s.daemonB)
	vmAIP, _ := vmA.TailscaleIPs()
	vmBIP, _ := vmB.TailscaleIPs()
	t.Logf("measured: daemon node welt-a=%s welt-b=%s; vm welt-a=%s welt-b=%s", addrA, addrB, vmAIP, vmBIP)

	// 1. Enrolled VM in welt-a, dev: delivery after approval.
	resp, err := ask(t, ctx, vmA, addrA, Request{Type: "request_credentials", Refs: []string{refDev}, SessionName: "beispiel-agent", Task: "Migration pruefen", Reason: "Test", ClaimedWorld: "welt-b"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Code != "ok" || resp.Values[refDev] != valueDev {
		t.Fatalf("welt-a: got code %q", resp.Code)
	}

	// 2. Enrolled VM in welt-b (test): the world gives env test -> exec_required.
	resp, err = ask(t, ctx, vmB, addrB, Request{Type: "request_credentials", Refs: []string{refTest}, SessionName: "beispiel-agent", Task: "t", Reason: "r"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Code != "exec_required" {
		t.Fatalf("welt-b: got %q, want exec_required", resp.Code)
	}
	// welt-b may not ask for a dev reference of welt-a either.
	resp, _ = ask(t, ctx, vmB, addrB, Request{Type: "request_credentials", Refs: []string{refDev}, Task: "t", Reason: "r"})
	if resp.Code != "not_allowed" {
		t.Fatalf("welt-b dev ref: got %q, want not_allowed", resp.Code)
	}

	// 3. Rejected peers: pa node, not enrolled VM, untagged owner device.
	for _, c := range []struct {
		name string
		node *tsnet.Server
		want string
	}{
		{"pa node (tag:pa)", paA, ErrWrongTag.Error()},
		{"vm not enrolled", fremd, ErrNotEnrolled.Error()},
		{"owner device without tag", owner, ErrNotTagged.Error()},
	} {
		resp, err := ask(t, ctx, c.node, addrA, Request{Type: "request_credentials", Refs: []string{refDev}, Task: "t", Reason: "r"})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if resp.Code != "peer_rejected" {
			t.Fatalf("%s: got %q, want peer_rejected", c.name, resp.Code)
		}
		found := false
		for _, e := range s.d.Audit() {
			if e.Event == "rejected_peer" && e.Result == c.want {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s: no audit entry with %q", c.name, c.want)
		}
		t.Logf("measured: %s rejected: %s", c.name, c.want)
	}

	// 4. Admin command over the tailnet: the listener has no admin handler.
	resp, _ = ask(t, ctx, vmA, addrA, Request{Type: "admin_list_grants"})
	if resp.Code != "invalid_request" {
		t.Fatalf("admin over tailnet: got %q", resp.Code)
	}

	// 5. Cross world: vm in welt-a dials the address of the welt-b daemon node.
	resp, err = ask(t, ctx, vmA, addrB, Request{Type: "request_credentials", Refs: []string{refTest}, Task: "t", Reason: "r"})
	t.Logf("measured: vm welt-a -> address of daemon welt-b (%s): code=%q err=%v", addrB, resp.Code, err)
	if err == nil && resp.Code == "exec_required" {
		// Only welt-b grants test refs; reaching it from welt-a would be a leak.
		t.Fatalf("vm of welt-a reached the welt-b listener")
	}

	// 6. Checked facts, claims and audit.
	s.amu.Lock()
	ap := (*s.approvals)[0]
	s.amu.Unlock()
	if ap.Facts.World != "welt-a" || ap.ClaimWorld != "welt-b" {
		t.Fatalf("facts world %q claim %q", ap.Facts.World, ap.ClaimWorld)
	}
	apJSON, _ := json.Marshal(*s.approvals)
	auJSON, _ := json.Marshal(s.d.Audit())
	if strings.Contains(string(apJSON), valueDev) || strings.Contains(string(auJSON), valueDev) {
		t.Fatal("value in approval request or audit")
	}
	t.Logf("measured: approval facts %s", mustJSON(ap.Facts))
	for _, e := range s.d.Audit() {
		if e.Event == "delivery" {
			t.Logf("measured: audit delivery %s", mustJSON(e))
		}
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// TestO1JoinKey: what the state of a world node holds after a join with a
// join key. testcontrol asks for the key on every register request, so the
// claim "the key is needed once" is not measurable here (see report).
func TestO1JoinKey(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	const joinKey = "spike-joinkey-welt-a-erfunden" // invented, not a Tailscale key
	w := startWorld(t, "welt-a", joinKey)

	dir := t.TempDir()
	n1 := w.node(t, ctx, "a38", nodeOpts{tags: []string{"tag:a38-host"}, authKey: joinKey, dir: dir, persistent: true})
	t.Logf("measured: node id after join with key: %s", stableID(t, ctx, n1))
	n1.Close()
	state, err := os.ReadFile(filepath.Join(dir, "tailscaled.state"))
	if err != nil {
		t.Fatal(err)
	}
	has := strings.Contains(string(state), joinKey)
	t.Logf("measured: state file %d bytes, mode %v; contains join key: %v; contains a private node key: %v",
		len(state), fileMode(t, filepath.Join(dir, "tailscaled.state")), has, stateHasNodeKey(t, state))
	if has {
		t.Fatal("join key stored in state")
	}

	// Restart from the state without the key.
	sctx, scancel := context.WithTimeout(ctx, 5*time.Second)
	defer scancel()
	n2 := &tsnet.Server{Dir: dir, ControlURL: w.url, Hostname: "a38", AdvertiseTags: []string{"tag:a38-host"}, Logf: func(string, ...any) {}}
	defer n2.Close()
	_, err = n2.Up(sctx)
	t.Logf("measured: restart from state without key against testcontrol: err=%v", err)

	// Without key and without state: the node does not come up.
	s3 := &tsnet.Server{Dir: t.TempDir(), ControlURL: w.url, Hostname: "ohne-schluessel", Store: newMemStore(), Ephemeral: true, Logf: func(string, ...any) {}}
	defer s3.Close()
	_, err = s3.Up(sctx)
	t.Logf("measured: fresh node without join key: err=%v", err)
	if err == nil {
		t.Fatal("node came up without join key")
	}
}

func fileMode(t *testing.T, p string) os.FileMode {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode().Perm()
}

// stateHasNodeKey decodes the state file (JSON of base64 values) and looks
// for the private node key field. It prints no key.
func stateHasNodeKey(t *testing.T, state []byte) bool {
	t.Helper()
	var m map[string][]byte
	if err := json.Unmarshal(state, &m); err != nil {
		t.Fatal(err)
	}
	for _, v := range m {
		if strings.Contains(string(v), "PrivateNodeKey") || strings.Contains(string(v), "privkey:") {
			return true
		}
	}
	return false
}
