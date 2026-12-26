package mcp_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	a38mcp "github.com/seletz/passierschein/internal/mcp"
	"github.com/seletz/passierschein/internal/protocol"
)

// lookup returns a project lookup that gives each directory the project;
// the empty name means no project.
func lookup(project string) a38mcp.ProjectLookup {
	return func(string) (string, bool) { return project, project != "" }
}

// testCommand stands for the commands of the configuration in use.
func testCommand(words ...string) string {
	return "a38 " + strings.Join(words, " ") + " --config /tmp/beispiel.yaml"
}

func TestNoProjectMessage(t *testing.T) {
	// T92: the message names the checked path and the next step, and it
	// says that cwd does not help. The daemon gets no request.
	tests := []struct {
		name    string
		loadErr error
		want    []string
		without []string
	}{
		{"valid file", nil, []string{
			"Another cwd does not help",
			"a38 config project add-path NAME --path DIR --config /tmp/beispiel.yaml",
			"a38 service restart",
			"reads the file again by itself",
		}, []string{"last valid"}},
		{"invalid file", errors.New("the file is not valid"), []string{
			"a38 config project add-path NAME --path DIR --config /tmp/beispiel.yaml",
			"uses the last valid content",
			"a38 config validate --config /tmp/beispiel.yaml",
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newExecSetup(t, func(o *a38mcp.Options) {
				o.Projects = func() (a38mcp.ProjectLookup, error) { return lookup(""), tt.loadErr }
				o.ConfigCommand = testCommand
			})
			for _, cwd := range []string{"", s.project, filepath.Dir(s.project)} {
				args := runArgs(t, "exit", "0")
				if cwd != "" {
					args["cwd"] = cwd
				}
				res := callWithin(t, s.cs, args, testTimeout)
				if got := errCode(t, res); got != protocol.CodeInvalidRequest {
					t.Errorf("cwd %q: code = %q, want invalid_request", cwd, got)
				}
				for _, want := range append(tt.want, `is in no project: "`+s.project+`"`) {
					if !strings.Contains(text(res), want) {
						t.Errorf("cwd %q: the message lacks %q:\n%s", cwd, want, text(res))
					}
				}
				for _, not := range tt.without {
					if strings.Contains(text(res), not) {
						t.Errorf("cwd %q: the message has %q:\n%s", cwd, not, text(res))
					}
				}
			}
			if n, _ := s.daemon.counts(); n != 0 {
				t.Errorf("the daemon got %d requests, want 0", n)
			}
		})
	}
}

func TestDaemonWithOldProjects(t *testing.T) {
	// T92: the configuration file gives the working directory a project
	// that the running daemon does not know. A not_allowed names the
	// restart of the daemon. If both agree, the text of the daemon stays.
	const hint = "a38 service restart"
	tests := []struct {
		name     string
		daemon   string
		file     string
		code     protocol.Code
		wantHint bool
	}{
		{"daemon has no project", "", "beispielprojekt", protocol.CodeNotAllowed, true},
		{"daemon has another project", "anderes-projekt", "beispielprojekt", protocol.CodeNotAllowed, true},
		{"both agree", "beispielprojekt", "beispielprojekt", protocol.CodeNotAllowed, false},
		{"another code", "", "beispielprojekt", protocol.CodeDenied, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newExecSetup(t, func(o *a38mcp.Options) {
				o.Projects = func() (a38mcp.ProjectLookup, error) { return lookup(tt.file), nil }
			})
			s.daemon.project = tt.daemon
			s.daemon.answer = func(*protocol.RequestExec) (*protocol.ExecCredentials, *protocol.Error) {
				return nil, protocol.Errorf(tt.code, "the text of the daemon")
			}
			res := callWithin(t, s.cs, runArgs(t, "exit", "0"), testTimeout)
			if got := errCode(t, res); got != tt.code {
				t.Errorf("code = %q, want %q", got, tt.code)
			}
			if !strings.Contains(text(res), "the text of the daemon") || strings.Contains(text(res), hint) != tt.wantHint {
				t.Errorf("message = %s; want the text of the daemon, hint %v", text(res), tt.wantHint)
			}
		})
	}
}
