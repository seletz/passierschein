package tailnet_test

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/tailnet"
	"github.com/seletz/passierschein/internal/tailnet/tailnettest"
	"github.com/seletz/passierschein/internal/token"
)

// joinKey is an invented key of the test control server.
const joinKey = "a38-test-aaaa-aaaa-aaaa"

// tree returns the content of each file below dir by its path.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		out[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func joinOptions(net *tailnettest.Tailnet, dir, key string) tailnet.JoinOptions {
	return tailnet.JoinOptions{Dir: dir, Key: token.New(key), ControlURL: net.URL, Timeout: 30 * time.Second}
}

// T53 (steps 1, 2, 3 and 6): the join gives a node with tag:a38-host, the
// state never holds the key, the modes are 0700 and 0600, and a second
// join changes nothing.
func TestJoin(t *testing.T) {
	net := tailnettest.Start(t, joinKey)
	dir := filepath.Join(t.TempDir(), "worlds", "welt-a")
	info, err := tailnet.Join(tailnettest.Context(t), joinOptions(net, dir, joinKey))
	if err != nil {
		t.Fatal(err)
	}
	if info.NodeID == "" || !slices.Contains(info.Tags, "tag:a38-host") {
		t.Errorf("Join() = %+v, want a node ID and tag:a38-host", info)
	}

	before := tree(t, dir)
	if len(before) == 0 {
		t.Fatal("the join wrote no state")
	}
	for path, data := range before {
		if strings.Contains(data, joinKey) {
			t.Errorf("%s holds the join key", path)
		}
	}
	err = filepath.WalkDir(filepath.Dir(dir), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		want := fs.FileMode(0o600)
		if d.IsDir() {
			want = 0o700
		}
		if fi.Mode().Perm() != want {
			t.Errorf("%s has the mode %04o, want %04o", path, fi.Mode().Perm(), want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tailnet.Join(tailnettest.Context(t), joinOptions(net, dir, joinKey)); err == nil || !strings.Contains(err.Error(), "has a state already") {
		t.Errorf("second Join() error = %v, want that the world has a state already", err)
	}
	after := tree(t, dir)
	if len(after) != len(before) {
		t.Errorf("the second join changed the files: %d before, %d after", len(before), len(after))
	}
	for path, data := range before {
		if after[path] != data {
			t.Errorf("the second join changed %s", path)
		}
	}
}

// T53 (step 5): a join with a wrong key or without a key leaves no state,
// and the message does not hold the key.
func TestJoinFails(t *testing.T) {
	net := tailnettest.Start(t, joinKey)
	const wrong = "a38-test-falscher-schluessel-0002"
	for _, tt := range []struct{ name, key, want string }{
		{"wrong key", wrong, "the tailnet refused the node"},
		{"empty key", "", "the key is empty"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			worlds := filepath.Join(t.TempDir(), "worlds")
			opts := joinOptions(net, filepath.Join(worlds, "welt-a"), tt.key)
			_, err := tailnet.Join(tailnettest.Context(t), opts)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Join() error = %v, want it to contain %q", err, tt.want)
			}
			if tt.key != "" && strings.Contains(err.Error(), tt.key) {
				t.Error("the message holds the key")
			}
			if left, _ := filepath.Glob(filepath.Join(worlds, "*")); len(left) != 0 {
				t.Errorf("files left after a failed join: %v", left)
			}
			if left, _ := filepath.Glob(filepath.Join(worlds, ".*")); len(left) != 0 {
				t.Errorf("hidden files left after a failed join: %v", left)
			}
		})
	}
}

// D81: a node that does not get tag:a38-host is not a node of the daemon.
func TestJoinWithoutTag(t *testing.T) {
	net := tailnettest.Start(t, "")
	net.Control.TagOwners = nil // the server gives no tags
	dir := filepath.Join(t.TempDir(), "worlds", "welt-a")
	ctx, cancel := context.WithTimeout(tailnettest.Context(t), 20*time.Second)
	defer cancel()
	_, err := tailnet.Join(ctx, joinOptions(net, dir, joinKey))
	if err == nil || !strings.Contains(err.Error(), "did not get tag:a38-host") {
		t.Fatalf("Join() error = %v, want that the node did not get the tag", err)
	}
	if _, serr := os.Stat(dir); serr == nil {
		t.Error("a state is left")
	}
	if bytes.Contains([]byte(err.Error()), []byte(joinKey)) {
		t.Error("the message holds the key")
	}
}

// T53 (step 4), D86: tsnet reads keys and the address of the control server
// from the environment. a38 refuses to start a node then, and the message
// names the variable without its value.
func TestEnvironmentRefused(t *testing.T) {
	for _, name := range []string{"TS_AUTHKEY", "TS_AUTH_KEY", "TS_CLIENT_SECRET", "TS_CLIENT_ID", "TS_ID_TOKEN", "TS_AUDIENCE", "TS_CONTROL_URL"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, joinKey)
			dir := filepath.Join(t.TempDir(), "welt-a")
			_, err := tailnet.Join(context.Background(), tailnet.JoinOptions{Dir: dir, Key: token.New("a38-test-x"), Timeout: time.Second})
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("Join() error = %v, want it to name %s", err, name)
			}
			if strings.Contains(err.Error(), joinKey) {
				t.Error("the message holds the value")
			}
			n := tailnet.New(tailnet.Options{World: "welt-a", Dir: dir, Port: 8438})
			if _, err := n.Listen(); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("Listen() error = %v, want it to name %s", err, name)
			}
		})
	}
}

// D86: a killed join cannot remove its temporary directory, which holds a
// node key. The next join removes it. It does not touch the directory of a
// join that can still run, or another directory.
func TestJoinRemovesOldTemporaryDirectory(t *testing.T) {
	tn := tailnettest.Start(t, joinKey)
	parent := filepath.Join(t.TempDir(), "worlds")
	old := time.Now().Add(-2 * time.Hour)
	for name, when := range map[string]time.Time{".join-alt": old, ".join-neu": time.Now(), "welt-b": old} {
		dir := filepath.Join(parent, name)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "tailscaled.state"), []byte("beispiel"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(dir, when, when); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tailnet.Join(tailnettest.Context(t), joinOptions(tn, filepath.Join(parent, "welt-a"), joinKey)); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{".join-alt": false, ".join-neu": true, "welt-b": true, "welt-a": true} {
		if _, err := os.Stat(filepath.Join(parent, name)); (err == nil) != want {
			t.Errorf("%s exists = %v, want %v", name, err == nil, want)
		}
	}
}
