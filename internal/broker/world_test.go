package broker

import (
	"os"
	"testing"

	"github.com/seletz/passierschein/internal/approval/fakeui"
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

// D88: a request from a world reaches only dev, also if the project has
// vaults of test and prod. There is no approval request and no call of the
// backend. A local request does not change.
func TestWorldReachesOnlyDev(t *testing.T) {
	for _, tt := range []struct {
		name string
		s    session.Session
		env  []string
		want protocol.Code
	}{
		{"dev", vmSess("s-1"), []string{"A_PASSWORD", refPass}, ""},
		{"test", vmSess("s-1"), []string{"A_PASSWORD", refTest}, protocol.CodeNotAllowed},
		{"prod", vmSess("s-1"), []string{"A_PASSWORD", refProd}, protocol.CodeNotAllowed},
		{"dev and test", vmSess("s-1"), []string{"A_PASSWORD", refPass, "B_PASSWORD", refTest}, protocol.CodeNotAllowed},
		{"local test", sess("s-1", "beispielprojekt"), []string{"A_PASSWORD", refTest}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, withConfig(prodOn))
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
	// The MCP way gives no hint to the exec way.
	h := newHarness(t)
	if r := h.do(vmSess("s-1"), refTest); r.err == nil || r.err.Code != protocol.CodeNotAllowed {
		t.Errorf("request_credentials for test = %v, want not_allowed", r.err)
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
			h := newHarness(t)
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
