package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/daemon"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/tailnet"
	"github.com/seletz/passierschein/internal/token"
)

const deviceUsage = `Usage:
  a38 device join   [--config FILE]
  a38 device status [--config FILE] [--json]

A device is an iPhone or an iPad of the human that approves requests. The
daemon has a node for it in a tailnet of its own. This tailnet is not a
world: it has no VM. The section device_approval of the configuration
switches the node on.

"join" joins the node one time. It reads the auth key of the tailnet from
standard input, as "a38 world join" does. The key is never an argument and
never an environment variable. a38 does not store it and does not show it.
Make a key for one use with the tag tag:a38-host. Restart the daemon after
the join. "join" never overwrites a state.

"status" shows the state of the node. It asks the daemon. It exits with 1
if the node is not joined.
`

// deviceControlURL returns the address of the control server of the tailnet
// of the approval. Empty is the server of Tailscale. Only a test replaces
// it.
var deviceControlURL = func() string { return "" }

// newDeviceNode returns the node of the approval. It does not start it. The
// configuration has the section device_approval.
func newDeviceNode(cfg *config.Config) daemon.World {
	return tailnet.New(tailnet.Options{
		Approval: true, Dir: cfg.DeviceNodeDir(), Port: cfg.DeviceApproval.Port, ControlURL: deviceControlURL(),
	})
}

// runDevice manages the approval on an own device (F33).
func runDevice(args []string, stdout, stderr io.Writer) int {
	deps := worldDeps{stdin: os.Stdin}
	if isTerminal(os.Stdin) {
		deps.readSecret = func(prompt string) ([]byte, error) {
			return readSecretLine(os.Stdin, stderr, prompt, maxJoinKey)
		}
	}
	return runDeviceWith(args, stdout, stderr, deps)
}

func runDeviceWith(args []string, stdout, stderr io.Writer, deps worldDeps) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, deviceUsage)
		return exitUsage
	}
	switch args[0] {
	case "join":
		return runDeviceJoin(args[1:], stdout, stderr, deps)
	case "status":
		return runDeviceStatus(args[1:], stdout, stderr)
	case "-h", "--help", "help":
		_, _ = fmt.Fprint(stdout, deviceUsage)
		return exitOK
	}
	// Never echo the argument: it can be a key.
	_, _ = fmt.Fprintf(stderr, "a38 device: unknown subcommand\n\n%s", deviceUsage)
	return exitUsage
}

// runDeviceJoin joins the node of the approval with a key from standard
// input (D86, D105). No output repeats an argument: it can be the key.
func runDeviceJoin(args []string, stdout, stderr io.Writer, deps worldDeps) int {
	say := func(format string, a ...any) { _, _ = fmt.Fprintf(stderr, "a38 device join: "+format+"\n", a...) }
	var configPath string
	fs := newFlagSet("device join", stderr)
	fs.StringVar(&configPath, "config", "", "configuration file (default: the standard location)")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return exitUsage
	}
	if len(pos) != 0 {
		say("unexpected argument; the key is never an argument: the command reads it from standard input. If you gave a key, revoke it in the admin console of the tailnet")
		return exitUsage
	}
	_, _, cfg, err := loadConfigFile(configPath)
	if err != nil {
		say("%v; nothing read", err)
		return exitFailure
	}
	if cfg.DeviceApproval == nil {
		say("the configuration has no section device_approval; add it first")
		return exitUsage
	}
	dir := cfg.DeviceNodeDir()
	// Refuse before the human pastes the key. Join checks again.
	if err := tailnet.CheckJoin(dir); err != nil {
		say("%v; nothing read", err)
		return exitFailure
	}
	raw, err := readJoinKey("the approval on a device", deps)
	if err != nil {
		say("%v; the node is not joined", err)
		return exitFailure
	}
	key := token.New(string(raw))
	clear(raw)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	_, _ = fmt.Fprintln(stderr, "Joining the node of the approval ...")
	info, err := tailnet.Join(ctx, tailnet.JoinOptions{
		Approval: true, Dir: dir, Key: key, ControlURL: deviceControlURL(), Timeout: deps.timeout,
	})
	if err != nil {
		say("%v; the node is not joined", err)
		return exitFailure
	}
	_, _ = fmt.Fprintf(stdout, "Joined the node of the approval.\n  Node     %s (%s)\n  Address  %s, port %d\n  Tags     %s\n  State    %s\n"+
		"a38 did not store the key. Next steps: restart the daemon, check the node with \"a38 device status\", and revoke the key in the admin console of the tailnet.\n",
		info.Name, info.NodeID, info.Address, cfg.DeviceApproval.Port, strings.Join(info.Tags, ", "), dir)
	return exitOK
}

// runDeviceStatus shows the state of the node of the approval.
func runDeviceStatus(args []string, stdout, stderr io.Writer) int {
	var af adminFlags
	fs := newFlagSet("device status", stderr)
	af.register(fs)
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return exitUsage
	}
	if len(pos) != 0 {
		_, _ = fmt.Fprintln(stderr, "a38 device status: unexpected argument")
		return exitUsage
	}
	s, err := dialAdmin(af.configPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "a38 device status: %v\n", err)
		return exitFailure
	}
	defer s.close()
	st, err := s.conn.Status(s.ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "a38 device status: %s\n", adminError(err))
		return exitFailure
	}
	n := st.DeviceNode
	switch {
	case af.asJSON:
		_ = json.NewEncoder(stdout).Encode(map[string]any{"node": n})
	case n == nil:
		_, _ = fmt.Fprintln(stdout, "The approval on a device is off: the configuration has no section device_approval.")
	default:
		_, _ = fmt.Fprintf(stdout, "Node     %s\nState    %s\nAddress  %s, port %d\n", dash(n.Name), dash(n.State), dash(n.Address), n.Port)
		if n.Reason != "" {
			_, _ = fmt.Fprintf(stdout, "\n%s\n", dash(n.Reason))
		}
	}
	if n != nil && n.State != protocol.WorldJoined {
		return exitFailure
	}
	return exitOK
}
