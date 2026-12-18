package broker

import (
	"os"
	"slices"
	"testing"

	"github.com/seletz/passierschein/internal/approval/fakeui"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/session"
)

// vmSess returns a session of an admitted VM of the world welt-a.
func vmSess(id string) session.Session {
	return session.Session{
		Facts: session.Facts{SessionID: session.ID(id), Origin: session.OriginVM, Project: "beispielprojekt",
			World: "welt-a", NodeID: "nBeispiel1CNTRL", VMName: "vm-beispiel", Tags: []string{"tag:agent"}},
		Name: "beispiel-koordinator", Agent: "beispiel-agent",
	}
}

// worldsYAML returns the world welt-a with the environments. An empty text
// leaves the key out.
func worldsYAML(environments string) string {
	out := "\nworlds:\n  - name: welt-a\n    projects: [beispielprojekt]\n"
	if environments != "" {
		out += "    environments: " + environments + "\n"
	}
	return out
}

// T58 (steps 1, 3, 4 and 5), D88: a request from a world reaches only the
// environments that the world names. A rejected request has no approval
// request and no call of the backend. A local request has no such limit.
func TestWorldEnvironments(t *testing.T) {
	dev, test, prod := []string{"A_PASSWORD", refPass}, []string{"A_PASSWORD", refTest}, []string{"A_PASSWORD", refProd}
	unknown := vmSess("s-1")
	unknown.Facts.World = "welt-z"
	for _, tt := range []struct {
		name  string
		extra string
		s     session.Session
		env   []string
		want  protocol.Code
	}{
		{"step 1: dev by default", worldsYAML(""), vmSess("s-1"), dev, ""},
		{"step 1: test by default", worldsYAML(""), vmSess("s-1"), test, protocol.CodeNotAllowed},
		{"step 1: prod by default", worldsYAML("") + prodOn, vmSess("s-1"), prod, protocol.CodeNotAllowed},
		{"test is named", worldsYAML("[dev, test]"), vmSess("s-1"), test, ""},
		{"only test is named", worldsYAML("[test]"), vmSess("s-1"), dev, protocol.CodeNotAllowed},
		{"step 3: prod without a delivery way", worldsYAML("[dev, prod]"), vmSess("s-1"), prod, protocol.CodeNotAllowed},
		{"prod is named and has the exec way", worldsYAML("[dev, prod]") + prodOn, vmSess("s-1"), prod, ""},
		{"step 4: dev and prod", worldsYAML("[dev, test]") + prodOn, vmSess("s-1"), append(slices.Clone(dev), "B_PASSWORD", refProd), protocol.CodeNotAllowed},
		{"unknown world", worldsYAML("[dev]"), unknown, dev, protocol.CodeNotAllowed},
		{"step 5: local request", worldsYAML(""), sess("s-1", "beispielprojekt"), test, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, withConfig(tt.extra))
			h.rec.Enqueue(fakeui.ReplyApproveAll())
			r := h.exec(tt.s, execReq(t, "/usr/bin/true", nil, tt.env...))
			if r.code() != tt.want {
				t.Fatalf("code = %q, want %q", r.code(), tt.want)
			}
			if tt.want != "" && (h.approvals() != 0 || h.be.Resolves() != 0) {
				t.Errorf("approvals %d, resolves %d; want 0", h.approvals(), h.be.Resolves())
			}
		})
	}
	// The MCP way gives no hint to the exec way for a closed environment.
	h := newHarness(t, withConfig(worldsYAML("")))
	if r := h.do(vmSess("s-1"), refTest); r.err == nil || r.err.Code != protocol.CodeNotAllowed {
		t.Errorf("request_credentials for test = %v, want not_allowed", r.err)
	}
}

// T58 (step 2), D88: a grant of a VM for test has the binding command, also
// if the environment has the binding program. A local grant and a grant of
// dev keep the binding of the environment.
func TestWorldBinding(t *testing.T) {
	const program = "\nenvironments:\n  dev:\n    binding: program\n  test:\n    binding: program\n"
	for _, tt := range []struct {
		name, ref string
		s         session.Session
		approvals int
	}{
		{"test from a VM", refTest, vmSess("s-1"), 2},
		{"dev from a VM", refPass, vmSess("s-1"), 1},
		{"test on the Mac", refTest, sess("s-1", "beispielprojekt"), 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, withConfig(worldsYAML("[dev, test]")+program))
			for _, arg := range []string{"eins", "zwei"} {
				h.rec.Enqueue(fakeui.ReplyApproveAll())
				if r := h.exec(tt.s, execReq(t, "/opt/beispiel/werkzeug", []string{arg}, "A_PASSWORD", tt.ref)); r.err != nil {
					t.Fatal(r.err)
				}
			}
			if h.approvals() != tt.approvals {
				t.Errorf("approvals = %d, want %d", h.approvals(), tt.approvals)
			}
		})
	}
}

// T59 (steps 1 and 2), D90: each event of a request from a VM names the
// world, the node ID, the name of the VM and the tags. A local event names
// none of them.
func TestWorldAuditFacts(t *testing.T) {
	h := newHarness(t, withConfig(worldsYAML("")))
	h.rec.Enqueue(fakeui.ReplyApproveAll())
	if r := h.approveFlow(vmSess("s-1"), refPass); r.err != nil {
		t.Fatal(r.err)
	}
	seen := map[audit.EventType]bool{}
	for _, e := range h.events() {
		seen[e.Type] = true
		v := e.Verified
		if e.Transport() != audit.TransportTailnet || v.World != "welt-a" || v.NodeID != "nBeispiel1CNTRL" ||
			v.VMName != "vm-beispiel" || !slices.Equal(v.Tags, []string{"tag:agent"}) {
			t.Errorf("event %s: %q, %+v", e.Type, e.Transport(), v)
		}
	}
	for _, typ := range []audit.EventType{audit.EventRequest, audit.EventDecision, audit.EventGrant, audit.EventDelivery} {
		if !seen[typ] {
			t.Errorf("no event %s", typ)
		}
	}
	n := len(h.events())
	h.rec.Enqueue(fakeui.ReplyApproveAll())
	if r := h.approveFlow(sess("s-2", "beispielprojekt"), refPass); r.err != nil {
		t.Fatal(r.err)
	}
	for _, e := range h.events()[n:] {
		if v := e.Verified; e.Transport() != audit.TransportUnix || v.World+v.NodeID+v.VMName != "" || v.Tags != nil {
			t.Errorf("local event %s: %q, %+v", e.Type, e.Transport(), v)
		}
	}
}

// D92 (point 5): the program and the working directory of a VM do not exist
// on the Mac. The daemon does not look them up there.
func TestWorldExecPaths(t *testing.T) {
	for _, tt := range []struct {
		name, program, cwd string
		want               protocol.Code
	}{
		{"paths of the VM", "/opt/vm/bin/werkzeug", "/srv/vm/arbeit", ""},
		{"program with a parent step", "/opt/vm/../bin/werkzeug", "/srv/vm/arbeit", protocol.CodeInvalidRequest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, withConfig(worldsYAML("")))
			h.b.realPath = func(string) (string, error) {
				t.Error("the daemon looked up a path of the VM")
				return "", os.ErrNotExist
			}
			h.rec.Enqueue(fakeui.ReplyApproveAll())
			req := execReq(t, tt.program, nil, "A_PASSWORD", refPass)
			req.Cwd = tt.cwd
			if r := h.exec(vmSess("s-1"), req); r.code() != tt.want {
				t.Fatalf("code = %q, want %q", r.code(), tt.want)
			}
			if tt.want == "" {
				if got := h.lastApproval().Verified; got.World != "welt-a" || got.VMName != "vm-beispiel" {
					t.Errorf("verified = %+v", got)
				}
			}
		})
	}
}
