package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/seletz/passierschein/internal/client"
	"github.com/seletz/passierschein/internal/config"
	a38mcp "github.com/seletz/passierschein/internal/mcp"
	"github.com/seletz/passierschein/internal/version"
)

// envSessionName is the environment variable with the start value of the
// session name (D25, G19). The flag --session-name has priority.
const envSessionName = "A38_SESSION_NAME"

// envAddress is the environment variable with the address of the daemon in
// the tailnet (D81). The flags --address and --config have priority.
const envAddress = "A38_ADDRESS"

// runMCP runs the MCP server for one agent session on stdin and stdout
// until the agent tool closes stdin or SIGINT or SIGTERM arrives.
func runMCP(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runMCPWith(ctx, args, &mcp.StdioTransport{}, stderr, os.Getenv)
}

// mcpFlags holds the command line of "a38 mcp".
type mcpFlags struct {
	config      string
	sessionName string
	// address is HOST:PORT of the node of the daemon in the tailnet of the
	// VM. Empty means the agent socket of the configuration.
	address string
}

// parseMCPFlags reads the command line. The session name follows the
// flag, then the environment, else it is empty. The address follows the
// flag, then the environment; --config selects the local daemon.
func parseMCPFlags(args []string, stderr io.Writer, getenv func(string) string) (mcpFlags, error) {
	var f mcpFlags
	fs := flag.NewFlagSet("a38 mcp", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&f.config, "config", "", "path of the configuration file (default: $"+config.EnvConfig+", else $XDG_CONFIG_HOME/a38/config.yaml)")
	fs.StringVar(&f.sessionName, "session-name", "", "name of the session in the agent tool (default: $"+envSessionName+", else no name)")
	fs.StringVar(&f.address, "address", "", "HOST:PORT of the daemon in the tailnet, for an agent in a VM; a38 mcp then reads no configuration file (default: $"+envAddress+", else the agent socket)")
	if err := fs.Parse(args); err != nil {
		return f, err
	}
	if fs.NArg() > 0 {
		return f, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	given := map[string]bool{}
	fs.Visit(func(fl *flag.Flag) { given[fl.Name] = true })
	if !given["session-name"] {
		f.sessionName = getenv(envSessionName)
	}
	source := "--address"
	switch {
	case given["address"] && given["config"]:
		return f, errors.New("use --config for the daemon on this computer or --address for a daemon in the tailnet, not both")
	case !given["address"] && !given["config"]:
		f.address, source = getenv(envAddress), "$"+envAddress
	}
	if f.address != "" && !validAddress(f.address) {
		return f, fmt.Errorf("%s must be HOST:PORT, for example 100.64.0.1:8438", source)
	}
	return f, nil
}

// validAddress reports whether the address has a host and a port number.
func validAddress(address string) bool {
	host, port, err := net.SplitHostPort(address)
	if err != nil || host == "" {
		return false
	}
	n, err := strconv.ParseUint(port, 10, 16)
	return err == nil && n > 0
}

// runMCPWith serves MCP on the transport. Stdout carries only protocol
// traffic, so the log goes to stderr.
func runMCPWith(ctx context.Context, args []string, t mcp.Transport, stderr io.Writer, getenv func(string) string) int {
	f, err := parseMCPFlags(args, stderr, getenv)
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "a38 mcp: %v\n", err)
		return exitUsage
	}
	opts := a38mcp.Options{
		SessionName: f.sessionName,
		Version:     version.Version,
		Logger:      slog.New(slog.NewTextHandler(stderr, nil)),
	}
	if f.address != "" {
		// D81, D92: a VM has no configuration. The daemon takes the project
		// from the assignment of the VM, so there is no check of the cwd.
		opts.Dial = tailnetDialer(f.address)
	} else if err := localDaemon(f.config, &opts); err != nil {
		_, _ = fmt.Fprintf(stderr, "a38 mcp: %v\n", err)
		return exitFailure
	}
	if err := a38mcp.New(opts).Run(ctx, t); err != nil && ctx.Err() == nil {
		_, _ = fmt.Fprintf(stderr, "a38 mcp: %v\n", err)
		return exitFailure
	}
	return exitOK
}

// tailnetDialer connects to the node of the daemon over TCP. The Tailscale
// client of the VM carries the connection; a38 mcp has no node (D81).
func tailnetDialer(address string) a38mcp.Dialer {
	return func(ctx context.Context) (*client.Conn, error) {
		var d net.Dialer
		nc, err := d.DialContext(ctx, "tcp", address)
		if err != nil {
			return nil, err
		}
		return client.NewAgent(nc), nil
	}
}

// localDaemon sets the options for the daemon on this computer: the agent
// socket and the projects of the configuration.
func localDaemon(path string, opts *a38mcp.Options) error {
	// D49: the flag has priority over A38_CONFIG.
	if path == "" {
		var err error
		if path, err = config.DefaultPath(); err != nil {
			return err
		}
	}
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}
	socket := cfg.AgentSocket()
	opts.Dial = func(ctx context.Context) (*client.Conn, error) { return client.DialAgent(ctx, socket) }
	// D64: run_with_credentials accepts only a cwd in the project of the
	// working directory of a38 mcp. The daemon checks again.
	opts.ProjectFor = func(dir string) (string, bool) {
		p, ok := cfg.ProjectFor(dir)
		return p.Name, ok
	}
	return nil
}
