// Package tailnet runs the node of the daemon in one world. A world is a
// tailnet with VMs of agents; the daemon has its own tsnet node in each
// world (D81).
//
// [Join] makes the state of a node one time with a join key. [Node] starts
// the node from this state, without a key (D86). The package does not know
// the agent protocol; the socket layer (package daemon) serves the
// listener of a node.
package tailnet

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"syscall"

	"tailscale.com/feature/buildfeatures"
	"tailscale.com/util/testenv"

	"github.com/seletz/passierschein/internal/config"
)

// nodeHostname is the name of the node of the daemon in each world.
const nodeHostname = "a38"

// ApprovalHostname is the name of the node of the approval in its own
// tailnet (D105).
const ApprovalHostname = "a38-freigabe"

// hostname returns the name of the node of the approval or of a world.
func hostname(approval bool) string {
	if approval {
		return ApprovalHostname
	}
	return nodeHostname
}

// environment lists the variables from which tsnet reads a credential or
// the address of the control server. D86: a38 never takes a key from the
// environment. A different control server could give out false identities.
var environment = []string{
	"TS_AUTHKEY", "TS_AUTH_KEY", "TS_CLIENT_SECRET", "TS_CLIENT_ID",
	"TS_ID_TOKEN", "TS_AUDIENCE", "TS_CONTROL_URL",
}

// checkStart checks what must be true before any node starts. The error
// never holds the value of a variable.
func checkStart() error {
	// D89: a build without the tag ts_omit_logtail sends the logs of tsnet
	// to Tailscale. In a test, tsnet never does this.
	if buildfeatures.HasLogTail && !testenv.InTest() {
		return errors.New("this a38 was built without the build tag ts_omit_logtail and would send logs to Tailscale; use a release or build it with \"mise run build\"")
	}
	for _, name := range environment {
		if os.Getenv(name) != "" {
			return fmt.Errorf("the environment variable %s is set; a38 takes no key and no control server from the environment. Remove the variable", name)
		}
	}
	return nil
}

// hasState reports whether the directory has the state of a node. A
// directory without a file has none.
func hasState(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return len(entries) > 0, nil
}

// checkDir checks the directory of a state: a real directory of the user
// with the mode 0700. The state holds the private key of the node. a38
// does not correct the mode: a different mode is a finding for the human.
func checkDir(dir string) error {
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		return fmt.Errorf("%s is not a directory", dir)
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); !ok || int(st.Uid) != os.Getuid() {
		return fmt.Errorf("%s does not belong to the user of a38", dir)
	}
	if perm := fi.Mode().Perm(); perm != 0o700 {
		return fmt.Errorf("%s has the mode %04o; it must be 0700 (chmod 700 %s)", dir, perm, dir)
	}
	return nil
}

// discard drops the log of tsnet. The log of tsnet can hold a login URL and
// names of other nodes; the state of the node is in [Node.Status].
func discard(string, ...any) {}

// advertised are the tags that the node of the daemon asks for.
func advertised(untagged bool) []string {
	if untagged {
		return nil
	}
	return []string{config.HostTag}
}

// tagText names the tag of an auth key in a message.
func tagText(untagged bool) string {
	if untagged {
		return "without a tag"
	}
	return "with " + config.HostTag
}

// checkTags checks the tags of a node after its join.
func checkTags(untagged bool, tags []string) error {
	switch {
	case untagged && len(tags) != 0:
		return fmt.Errorf("the node got %s; make a key without a tag", strings.Join(tags, ", "))
	case !untagged && !slices.Contains(tags, config.HostTag):
		return fmt.Errorf("the node did not get %s; make a key with this tag", config.HostTag)
	}
	return nil
}
