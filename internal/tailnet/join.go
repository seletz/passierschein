package tailnet

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tsnet"

	"github.com/seletz/passierschein/internal/token"
)

// DefaultJoinTimeout limits a join.
const DefaultJoinTimeout = time.Minute

// logoutTimeout limits the removal of a node that has the wrong tags.
const logoutTimeout = 10 * time.Second

// joinPrefix starts the name of the temporary directory of a join. The name
// of a world never starts with a dot.
const joinPrefix = ".join-"

// oldJoin is the age after which no join can still use its temporary
// directory. It is much longer than the timeout of a join.
const oldJoin = time.Hour

// ErrHasState means that the directory has the state of a node already. A join
// never overwrites it.
var ErrHasState = errors.New("the node has a state already; a38 does not overwrite it")

// JoinOptions describes one join.
type JoinOptions struct {
	// Dir is the directory for the state of the node. It must not have a
	// state.
	Dir string
	// Approval joins the node of the approval (D105), not the node of a
	// world.
	Approval bool
	// Untagged joins the node of the approval without a tag (D141). The
	// node of a world ignores it.
	Untagged bool
	// Key is the join key: an auth key of the tailnet with tag:a38-host, or
	// without a tag for an untagged node.
	// Join gives it to tsnet and keeps no copy.
	Key token.Token
	// ControlURL is the address of the control server. Empty is the
	// server of Tailscale. Only a test sets it.
	ControlURL string
	// Timeout limits the join. Zero is [DefaultJoinTimeout].
	Timeout time.Duration
}

// untagged reports whether the node gets no tag. The node of a world always
// has one (D81).
func (o JoinOptions) untagged() bool { return o.Approval && o.Untagged }

// Info describes the node after a join.
type Info struct {
	// NodeID is the stable ID of the node.
	NodeID string
	// Name is the DNS name of the node in the tailnet.
	Name string
	// Address is the IP address of the node.
	Address string
	// Tags lists the tags of the node.
	Tags []string
}

// CheckJoin checks if a join to the directory is possible: the environment
// has no key, and the directory has no state.
func CheckJoin(dir string) error {
	if err := checkStart(); err != nil {
		return err
	}
	found, err := hasState(dir)
	if err != nil {
		return err
	}
	if found {
		return fmt.Errorf("%w (%s)", ErrHasState, dir)
	}
	return nil
}

// Join joins a tailnet one time with the join key and writes the state of
// the node to opts.Dir (D86). It works in a temporary directory next to
// opts.Dir and renames it at the end, so a failed join leaves no state. The
// node is not online after the return; the daemon starts it.
//
// No error holds the key.
func Join(ctx context.Context, opts JoinOptions) (Info, error) {
	if err := CheckJoin(opts.Dir); err != nil {
		return Info{}, err
	}
	if opts.Key.Empty() {
		return Info{}, errors.New("the key is empty")
	}
	parent := filepath.Dir(opts.Dir)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return Info{}, err
	}
	if err := checkDir(parent); err != nil {
		return Info{}, err
	}
	if err := removeOldJoins(parent, time.Now()); err != nil {
		return Info{}, err
	}
	// MkdirTemp makes the directory with the mode 0700.
	tmp, err := os.MkdirTemp(parent, joinPrefix+"*")
	if err != nil {
		return Info{}, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	timeout := opts.Timeout
	if timeout == 0 {
		timeout = DefaultJoinTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	info, err := joinIn(ctx, tmp, opts)
	if err != nil {
		return Info{}, err
	}
	if err := restrict(tmp); err != nil {
		return Info{}, err
	}
	// A rename never replaces a directory with files: a join that ran at
	// the same time wins.
	if err := os.Rename(tmp, opts.Dir); err != nil {
		return Info{}, fmt.Errorf("cannot move the state to %s: %w", opts.Dir, err)
	}
	return info, nil
}

// removeOldJoins removes the temporary directories of joins that were
// killed. Each can hold a node key.
func removeOldJoins(parent string, now time.Time) error {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), joinPrefix) {
			continue
		}
		info, err := e.Info()
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if now.Sub(info.ModTime()) < oldJoin {
			continue
		}
		if err := os.RemoveAll(filepath.Join(parent, e.Name())); err != nil {
			return fmt.Errorf("cannot remove the directory of an old join: %w", err)
		}
	}
	return nil
}

// joinIn runs the node in dir until it is in the tailnet, checks its tags
// and stops it.
func joinIn(ctx context.Context, dir string, opts JoinOptions) (Info, error) {
	s := &tsnet.Server{
		Dir:           dir,
		Hostname:      hostname(opts.Approval),
		AdvertiseTags: advertised(opts.untagged()),
		AuthKey:       opts.Key.Reveal(),
		ControlURL:    opts.ControlURL,
		Logf:          discard,
		UserLogf:      discard,
	}
	defer func() { _ = s.Close() }()
	st, err := s.Up(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return Info{}, errors.New("the tailnet did not accept the node in time; check the key (one use, not expired, " + tagText(opts.untagged()) + ") and the network")
		}
		return Info{}, fmt.Errorf("the tailnet refused the node: %s", redact(err, opts.Key))
	}
	info := describe(st)
	if err := checkTags(opts.untagged(), info.Tags); err != nil {
		// The node is in the tailnet with the wrong tags. Remove it there.
		lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), logoutTimeout)
		defer cancel()
		if lc, lerr := s.LocalClient(); lerr == nil {
			_ = lc.Logout(lctx)
		}
		return Info{}, err
	}
	return info, nil
}

// redact returns the text of err without the key.
func redact(err error, key token.Token) string {
	return strings.ReplaceAll(err.Error(), key.Reveal(), key.String())
}

// describe reads the data of the own node.
func describe(st *ipnstate.Status) Info {
	var info Info
	if len(st.TailscaleIPs) > 0 {
		info.Address = st.TailscaleIPs[0].String()
	}
	if st.Self == nil {
		return info
	}
	info.NodeID = string(st.Self.ID)
	info.Name = strings.TrimSuffix(st.Self.DNSName, ".")
	if st.Self.Tags != nil {
		info.Tags = st.Self.Tags.AsSlice()
	}
	return info
}

// restrict sets the mode 0700 on each directory and 0600 on each file of a
// state.
func restrict(dir string) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir():
			return os.Chmod(path, 0o700)
		case d.Type().IsRegular():
			return os.Chmod(path, 0o600)
		}
		return nil
	})
}
