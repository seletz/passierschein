package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/daemon"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/tailnet"
	"github.com/seletz/passierschein/internal/token"
)

const worldUsage = `Usage:
  a38 world join NAME [--config FILE]
  a38 world status    [--config FILE] [--json]
  a38 world vms       [--config FILE] [--json]
  a38 world admit  WORLD NODE-ID --name NAME --project PROJECT [--config FILE] [--json]
  a38 world update WORLD NODE-ID --name NAME --project PROJECT [--config FILE] [--json]
  a38 world remove WORLD NODE-ID [--config FILE] [--json]
  a38 world discard WORLD NODE-ID [--config FILE] [--json]

A world is a tailnet with VMs of agents. The daemon has its own node with
the tag tag:a38-host in each world of the configuration (worlds).

"join" joins the world NAME one time. It reads the auth key of the tailnet
from standard input: in a terminal it asks for the key without echo, or it
reads one line from a pipe. The key is never an argument and never an
environment variable. a38 does not store the key and does not show it. Make
a key for one use with the tag tag:a38-host. Restart the daemon after the
join; it starts the node from the stored state without a key.
"join" never overwrites the state of a world.

"status" shows the state of the node of each world. It asks the daemon. It
exits with 1 if a world is not joined.

"vms" shows the VMs that wait for the admission and the admitted VMs. A new
VM waits after its first attempt. "admit" confirms a waiting VM, "update"
changes its name and project, and "remove" removes it. The daemon writes
the change into the configuration file and applies it without a restart.
"update" and "remove" end the sessions and the grants of the VM.

A waiting VM leaves the list 24 hours after its first attempt; a later
attempt waits again. "discard" rejects a waiting VM: its attempts do not
wait for 24 hours. "vms" shows it as rejected, and "admit" still works.
`

// maxJoinKey is the longest join key that "join" reads.
const maxJoinKey = 4096

// worldControlURL returns the address of the control server of a world.
// Empty is the server of Tailscale. Only a test replaces it.
var worldControlURL = func(string) string { return "" }

// worldDeps are the parts of the world that "a38 world join" uses. A test
// replaces them.
type worldDeps struct {
	// stdin is standard input if it is not a terminal.
	stdin io.Reader
	// readSecret reads one line from the terminal without echo. It is nil
	// if standard input is not a terminal.
	readSecret func(prompt string) ([]byte, error)
	// timeout limits the join. Zero is the default of package tailnet.
	timeout time.Duration
}

// runWorld joins a world and shows the state of the worlds (F27, UC18).
func runWorld(args []string, stdout, stderr io.Writer) int {
	deps := worldDeps{stdin: os.Stdin}
	if isTerminal(os.Stdin) {
		deps.readSecret = func(prompt string) ([]byte, error) {
			return readSecretLine(os.Stdin, stderr, prompt, maxJoinKey)
		}
	}
	return runWorldWith(args, stdout, stderr, deps)
}

func runWorldWith(args []string, stdout, stderr io.Writer, deps worldDeps) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, worldUsage)
		return exitUsage
	}
	switch args[0] {
	case "join":
		return runWorldJoin(args[1:], stdout, stderr, deps)
	case "status":
		return runWorldStatus(args[1:], stdout, stderr)
	case "vms":
		return runWorldVMs(args[1:], stdout, stderr)
	case protocol.VMAdmit, protocol.VMUpdate, protocol.VMRemove, protocol.VMDiscard:
		return runWorldChange(args[0], args[1:], stdout, stderr)
	case "-h", "--help", "help":
		_, _ = fmt.Fprint(stdout, worldUsage)
		return exitOK
	}
	// Never echo the argument: it can be a key.
	_, _ = fmt.Fprintf(stderr, "a38 world: unknown subcommand\n\n%s", worldUsage)
	return exitUsage
}

// runWorldJoin joins one world with a key from standard input (D86). No
// output repeats an argument that is not the name of a configured world: it
// can be the key.
func runWorldJoin(args []string, stdout, stderr io.Writer, deps worldDeps) int {
	say := func(format string, a ...any) { _, _ = fmt.Fprintf(stderr, "a38 world join: "+format+"\n", a...) }
	var configPath string
	fs := newFlagSet("world join", stderr)
	fs.StringVar(&configPath, "config", "", "configuration file (default: the standard location)")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return exitUsage
	}
	switch len(pos) {
	case 0:
		say("give the name of the world")
		return exitUsage
	case 1:
	default:
		say("give only the name of the world; the key is never an argument: the command reads it from standard input. If you gave a key, revoke it in the admin console of the tailnet")
		return exitUsage
	}
	_, _, cfg, err := loadConfigFile(configPath)
	if err != nil {
		say("%v; nothing read", err)
		return exitFailure
	}
	world, ok := cfg.World(pos[0])
	if !ok {
		say("the world is not in the configuration; add it to the list worlds first. Worlds of the configuration: %s", worldNames(cfg))
		return exitUsage
	}
	dir := cfg.WorldDir(world.Name)
	// Refuse before the human pastes the key. Join checks again.
	if err := tailnet.CheckJoin(dir); err != nil {
		say("%v; nothing read", err)
		return exitFailure
	}

	raw, err := readJoinKey("the world "+world.Name, deps)
	if err != nil {
		say("%v; the world is not joined", err)
		return exitFailure
	}
	key := token.New(string(raw))
	clear(raw)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	_, _ = fmt.Fprintf(stderr, "Joining the world %s ...\n", world.Name)
	info, err := tailnet.Join(ctx, tailnet.JoinOptions{
		Dir: dir, Key: key, ControlURL: worldControlURL(world.Name), Timeout: deps.timeout,
	})
	if err != nil {
		say("%v; the world is not joined", err)
		return exitFailure
	}
	_, _ = fmt.Fprintf(stdout, "Joined the world %s.\n  Node     %s (%s)\n  Address  %s, port %d\n  Tags     %s\n  State    %s\n"+
		"a38 did not store the key. Next steps: restart the daemon, check the world with \"a38 world status\", and revoke the key in the admin console of the tailnet.\n",
		world.Name, info.Name, info.NodeID, info.Address, world.Port, strings.Join(info.Tags, ", "), dir)
	return exitOK
}

// worldNames lists the worlds of the configuration for a message.
func worldNames(cfg *config.Config) string {
	if len(cfg.Worlds) == 0 {
		return "none"
	}
	names := make([]string, len(cfg.Worlds))
	for i, w := range cfg.Worlds {
		names[i] = w.Name
	}
	return strings.Join(names, ", ")
}

// readJoinKey reads the key from the terminal without echo, or one line
// from a pipe. An error never holds a part of the key.
func readJoinKey(target string, deps worldDeps) ([]byte, error) {
	var raw []byte
	var err error
	if deps.readSecret != nil {
		raw, err = deps.readSecret(fmt.Sprintf("Paste the auth key of the tailnet for %s (no echo), then press Return: ", target))
	} else {
		raw, err = io.ReadAll(io.LimitReader(deps.stdin, maxJoinKey+2))
	}
	if err != nil {
		return nil, err
	}
	key := bytes.TrimSpace(raw)
	switch {
	case len(key) == 0:
		return nil, errors.New("standard input is empty; it must hold the auth key of the tailnet")
	case len(key) > maxJoinKey:
		return nil, fmt.Errorf("the input is longer than %d bytes", maxJoinKey)
	case bytes.ContainsFunc(key, func(r rune) bool { return r <= ' ' || r >= 0x7f }):
		return nil, errors.New("the input must be one line with the auth key and nothing else")
	}
	return key, nil
}

// runWorldStatus shows the state of the node of each world.
func runWorldStatus(args []string, stdout, stderr io.Writer) int {
	var af adminFlags
	fs := newFlagSet("world status", stderr)
	af.register(fs)
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return exitUsage
	}
	if len(pos) != 0 {
		_, _ = fmt.Fprintln(stderr, "a38 world status: unexpected argument")
		return exitUsage
	}
	s, err := dialAdmin(af.configPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "a38 world status: %v\n", err)
		return exitFailure
	}
	defer s.close()
	st, err := s.conn.Status(s.ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "a38 world status: %s\n", adminError(err))
		return exitFailure
	}
	if af.asJSON {
		worlds := st.Worlds
		if worlds == nil {
			worlds = []protocol.WorldStatus{}
		}
		_ = json.NewEncoder(stdout).Encode(map[string]any{"worlds": worlds})
	} else {
		renderWorlds(stdout, st.Worlds)
	}
	for _, w := range st.Worlds {
		if w.State != protocol.WorldJoined {
			return exitFailure
		}
	}
	return exitOK
}

// renderWorlds prints one line for each world and its finding below.
func renderWorlds(w io.Writer, worlds []protocol.WorldStatus) {
	if len(worlds) == 0 {
		_, _ = fmt.Fprintln(w, "The daemon has no world.")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "WORLD\tSTATE\tADDRESS\tPORT")
	for _, s := range worlds {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", dash(s.Name), dash(s.State), dash(s.Address), strconv.Itoa(s.Port))
	}
	_ = tw.Flush()
	for _, s := range worlds {
		if s.Reason != "" {
			_, _ = fmt.Fprintf(w, "\n%s: %s\n", dash(s.Name), dash(s.Reason))
		}
	}
}

// newWorlds returns the node of each world of the configuration. It starts
// none.
func newWorlds(cfg *config.Config) []daemon.World {
	var worlds []daemon.World
	for _, w := range cfg.Worlds {
		worlds = append(worlds, tailnet.New(tailnet.Options{
			World: w.Name, Dir: cfg.WorldDir(w.Name), Port: w.Port, ControlURL: worldControlURL(w.Name),
		}))
	}
	return worlds
}
