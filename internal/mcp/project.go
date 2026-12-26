package mcp

import (
	"path/filepath"
	"strings"

	"github.com/seletz/passierschein/internal/client"
	"github.com/seletz/passierschein/internal/protocol"
)

// noProject returns the error for a working directory of a38 mcp that is in
// no project. The message is for the agent and for the human: it names the
// checked directory and the next step. loadErr is the error of
// [Options.Projects]; the log has its text.
func (s *Server) noProject(dir string, loadErr error) *protocol.Error {
	msg := "the working directory of a38 mcp is in no project: %q. Another cwd does not help. " +
		"The human must add this directory, or the directory that holds all worktrees, to the project: %s. " +
		"Then the human restarts the daemon (a38 service restart). a38 mcp reads the file again by itself"
	args := []any{dir, s.configCommand("config", "project", "add-path", "NAME", "--path", "DIR")}
	if loadErr != nil {
		msg += ". The configuration file cannot be loaded now, so a38 mcp uses the last valid content. The human checks the file: %s"
		args = append(args, s.configCommand("config", "validate"))
	}
	return protocol.Errorf(protocol.CodeInvalidRequest, msg, args...)
}

// withStaleDaemon adds the next step to a not_allowed of the daemon if the
// configuration file gives the working directory of a38 mcp another project
// than the daemon did in welcome. The daemon reads the file only at its
// start (D49, G87), so this is the state after a change without a restart.
// The addition holds only what a38 mcp itself read in the file; it does not
// say which rule of the policy failed.
func (s *Server) withStaleDaemon(conn *client.Conn, e *protocol.Error) *protocol.Error {
	if e.Code != protocol.CodeNotAllowed || s.opts.Projects == nil {
		return e
	}
	s.mu.Lock()
	same, daemonProject := s.conn == conn, s.project
	s.mu.Unlock()
	if !same {
		return e
	}
	own, err := s.workDir()
	if err == nil {
		own, err = filepath.EvalSymlinks(own)
	}
	if err != nil {
		return e
	}
	projectFor, _ := s.opts.Projects()
	project, ok := projectFor(own)
	if !ok || project == daemonProject {
		return e
	}
	return protocol.Errorf(e.Code, "%s. The configuration file gives the working directory of a38 mcp the project %q, but the running daemon does not. "+
		"The daemon reads the file only at its start. The human must restart it: a38 service restart, or stop a38 serve and start it again", e.Message, project)
}

// configCommand returns a command for the configuration file in use.
func (s *Server) configCommand(words ...string) string {
	if s.opts.ConfigCommand != nil {
		return s.opts.ConfigCommand(words...)
	}
	return "a38 " + strings.Join(words, " ")
}
