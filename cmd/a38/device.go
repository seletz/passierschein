package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/approval/appui"
	"github.com/seletz/passierschein/internal/backend"
	"github.com/seletz/passierschein/internal/broker"
	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/daemon"
	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/tailnet"
	"github.com/seletz/passierschein/internal/token"
)

const deviceUsage = `Usage:
  a38 device join        [--config FILE]
  a38 device status      [--config FILE] [--json]
  a38 device enrol       [--config FILE] [--json]
  a38 device list        [--config FILE] [--json]
  a38 device remove NAME [--config FILE] [--json]

A device is an iPhone or an iPad of the human that approves requests. The
daemon has a node for it in a tailnet of its own. This tailnet is not a
world: it has no VM. The section device_approval of the configuration
switches the node on.

"join" joins the node one time. It reads the auth key of the tailnet from
standard input, as "a38 world join" does. The key is never an argument and
never an environment variable. a38 does not store it and does not show it.
Make a key for one use with the tag tag:a38-host. With "node_owner: user" in
the section device_approval, make a key for one use without a tag: the node is
then a device of yours, and every node that the tailnet lets through reaches
its port. "join" names the key that it needs. Restart the daemon after the
join. "join" never overwrites a state.

"status" shows the state and the owner of the node. It asks the daemon. It exits with 1
if the node is not joined.

"enrol" enrols a device. The approval app on the Mac asks for Touch ID, shows
a QR code for the device and asks for Touch ID again after you compared the
fingerprint. The QR code is valid for five minutes and one time. The command
waits for the end; Ctrl-C ends the enrolment.

"list" shows the confirmed devices. "remove" removes a device at once, without
a restart, and ends the grants that it approved. Remove the node also in the
admin console of the tailnet.
`

// deviceControlURL returns the address of the control server of the tailnet
// of the approval. Empty is the server of Tailscale. Only a test replaces
// it.
var deviceControlURL = func() string { return "" }

// newDeviceNode returns the node of the approval. It does not start it. The
// configuration has the section device_approval.
func newDeviceNode(cfg *config.Config) daemon.World {
	return tailnet.New(tailnet.Options{
		Approval: true, Untagged: cfg.DeviceApproval.NodeOwner.Untagged(), Dir: cfg.DeviceNodeDir(), Port: cfg.DeviceApproval.Port, ControlURL: deviceControlURL(),
	})
}

// newDesk returns the state of the approval on a device. The app on the Mac
// shows the enrolment (UC21). A faked UI has no app: it enrols a device for a
// test with the fake backend (D109).
func newDesk(f serveFlags, cfg *config.Config, file *config.File, node daemon.World, b *broker.Broker, app *appui.UI, log *slog.Logger) (*device.Desk, error) {
	keys, err := deviceKeyStore(f, cfg)
	if err != nil {
		return nil, err
	}
	key, err := device.LoadKey(keys)
	if err != nil {
		return nil, err
	}
	o := device.Options{
		FakeBackend: !backend.Kind(f.backend).Real(),
		Key:         key, Devices: cfg.DeviceApproval.Devices, Store: file, Record: b.RecordDevice, EndGrants: b.EndDeviceGrants, Waiting: b.Waiting, Logger: log,
		PushTokens: filepath.Join(cfg.Paths.DeviceDir, "push-tokens.json"),
		URL: func(ctx context.Context) string {
			st := node.Status(ctx)
			if st.Address == "" {
				return ""
			}
			return "http://" + net.JoinHostPort(st.Address, strconv.Itoa(st.Port))
		},
	}
	if approval.Mode(f.ui).Faked() {
		o.UI, o.Faked = device.FakeEnrolUI{Dir: cfg.Paths.DeviceDir}, true
	} else if app != nil {
		o.UI = app.Enrolment()
	}
	// No Notifier: where the APNs key lives is open (G68).
	log.Info("the approval on a device sends no notice yet: the daemon has no key for the push service")
	return device.New(o)
}

// deviceKeyStore returns the place of the signing key of the daemon (G68,
// assumption): the keychain with a real backend, a file with the fake
// backend. A test never reaches the keychain.
func deviceKeyStore(f serveFlags, cfg *config.Config) (device.KeyStore, error) {
	if backend.Kind(f.backend).Real() {
		return systemKeyStore()
	}
	return device.FileKeyStore{Path: filepath.Join(cfg.Paths.DeviceDir, "signing-key")}, nil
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
	case "enrol":
		return runDeviceEnrol(args[1:], stdout, stderr)
	case "list":
		return runDeviceList(args[1:], stdout, stderr)
	case "remove":
		return runDeviceRemove(args[1:], stdout, stderr)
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
	owner := cfg.DeviceApproval.NodeOwner
	_, _ = fmt.Fprintf(stderr, "node_owner is %s: the node needs %s.\n", owner, owner.AuthKey())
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
		Approval: true, Untagged: owner.Untagged(), Dir: dir, Key: key, ControlURL: deviceControlURL(), Timeout: deps.timeout,
	})
	if err != nil {
		say("%v; the node is not joined", err)
		return exitFailure
	}
	tags := strings.Join(info.Tags, ", ")
	if owner.Untagged() {
		tags = "none (the node belongs to the user)"
	}
	_, _ = fmt.Fprintf(stdout, "Joined the node of the approval.\n  Node     %s (%s)\n  Address  %s, port %d\n  Tags     %s\n  State    %s\n"+
		"a38 did not store the key. Next steps: restart the daemon, check the node with \"a38 device status\", and revoke the key in the admin console of the tailnet.\n",
		info.Name, info.NodeID, info.Address, cfg.DeviceApproval.Port, tags, dir)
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
		_, _ = fmt.Fprintf(stdout, "Node     %s\nState    %s\nOwner    %s\nAddress  %s, port %d\n", dash(n.Name), dash(n.State), ownerText(n.Owner), dash(n.Address), n.Port)
		if n.Reason != "" {
			_, _ = fmt.Fprintf(stdout, "\n%s\n", dash(n.Reason))
		}
	}
	if n != nil && n.State != protocol.WorldJoined {
		return exitFailure
	}
	return exitOK
}

// ownerText names the owner of the node of the approval (D141).
func ownerText(owner string) string {
	switch owner {
	case protocol.OwnerTag:
		return config.HostTag
	case protocol.OwnerUser:
		return "the user (no tag)"
	}
	return dash(owner)
}

// enrolTimeout limits "a38 device enrol": the dialog that opens the window,
// the window, and some time for the answer.
const enrolTimeout = approval.DefaultTimeout + device.EnrolLifetime + 10*time.Second

// deviceCommand parses the flags of a command for the devices and connects
// to the daemon. It returns false after an error, with the exit code.
func deviceCommand(name string, args []string, positional int, limit time.Duration, stderr io.Writer) (s *adminSession, af adminFlags, pos []string, code int, ok bool) {
	fs := newFlagSet("device "+name, stderr)
	af.register(fs)
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return nil, af, nil, exitUsage, false
	}
	if len(pos) != positional {
		_, _ = fmt.Fprintf(stderr, "a38 device %s: wrong number of arguments\n", name)
		return nil, af, nil, exitUsage, false
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	s, err = dialAdminFor(ctx, af.configPath, limit)
	if err != nil {
		stop()
		_, _ = fmt.Fprintf(stderr, "a38 device %s: %v\n", name, err)
		return nil, af, nil, exitFailure, false
	}
	end := s.end
	s.end = func() { end(); stop() }
	return s, af, pos, exitOK, true
}

// runDeviceEnrol enrols a device (UC21). The daemon and the human on the Mac
// do the work; the command waits.
func runDeviceEnrol(args []string, stdout, stderr io.Writer) int {
	s, af, _, code, ok := deviceCommand("enrol", args, 0, enrolTimeout, stderr)
	if !ok {
		return code
	}
	defer s.close()
	_, _ = fmt.Fprintln(stderr, "Follow the steps on the Mac. Ctrl-C ends the enrolment.")
	res, err := s.conn.DeviceEnrol(s.ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "a38 device enrol: %s\n", adminError(err))
		return exitFailure
	}
	if af.asJSON {
		_ = json.NewEncoder(stdout).Encode(res.Device)
		return exitOK
	}
	_, _ = fmt.Fprintf(stdout, "Enrolled the device %s.\n  Node         %s\n  Fingerprint  %s\n", res.Device.Name, res.Device.NodeID, res.Device.Fingerprint)
	if res.Device.ConfirmedWith != string(config.ConfirmedTouchID) {
		_, _ = fmt.Fprintln(stdout, "The device was enrolled with the fake backend. It is valid only with the fake backend.")
	}
	return exitOK
}

// confirmedText explains the value none: only an enrolment with the fake
// backend gives it, also after Touch ID in the approval app (D109).
func confirmedText(with string) string {
	if with == string(config.ConfirmedNone) {
		return "none (test only: fake backend)"
	}
	return dash(with)
}

// runDeviceList shows the confirmed devices.
func runDeviceList(args []string, stdout, stderr io.Writer) int {
	s, af, _, code, ok := deviceCommand("list", args, 0, adminTimeout, stderr)
	if !ok {
		return code
	}
	defer s.close()
	res, err := s.conn.DevicesList(s.ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "a38 device list: %s\n", adminError(err))
		return exitFailure
	}
	if af.asJSON {
		_ = json.NewEncoder(stdout).Encode(map[string]any{"devices": res.Devices})
		return exitOK
	}
	if len(res.Devices) == 0 {
		_, _ = fmt.Fprintln(stdout, "No device. Enrol one with: a38 device enrol")
		return exitOK
	}
	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "NAME\tNODE ID\tFINGERPRINT\tCONFIRMED WITH")
	for _, d := range res.Devices {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", dash(d.Name), dash(d.NodeID), dash(d.Fingerprint), confirmedText(d.ConfirmedWith))
	}
	_ = tw.Flush()
	return exitOK
}

// runDeviceRemove removes a device (UC24). It exits with 1 if the
// configuration still names the device.
func runDeviceRemove(args []string, stdout, stderr io.Writer) int {
	s, af, pos, code, ok := deviceCommand("remove", args, 1, adminTimeout, stderr)
	if !ok {
		return code
	}
	defer s.close()
	res, err := s.conn.DeviceRemove(s.ctx, pos[0])
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "a38 device remove: %s\n", adminError(err))
		return exitFailure
	}
	if af.asJSON {
		_ = json.NewEncoder(stdout).Encode(map[string]any{"name": pos[0], "ended_grants": res.EndedGrants, "finding": res.Finding})
	} else {
		_, _ = fmt.Fprintf(stdout, "Removed the device %s. Ended grants: %d.\nRemove the node also in the admin console of the tailnet.\n", pos[0], res.EndedGrants)
	}
	if res.Finding != "" {
		_, _ = fmt.Fprintf(stderr, "a38 device remove: %s\n", res.Finding)
		return exitFailure
	}
	return exitOK
}
