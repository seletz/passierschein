package tailnet_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/tailnet"
	"github.com/seletz/passierschein/internal/tailnet/tailnettest"
)

// approvalNode joins the node of the approval and returns it, not started.
func approvalNode(t *testing.T, tn *tailnettest.Tailnet, joinUntagged, runUntagged bool) *tailnet.Node {
	t.Helper()
	opts := joinOptions(tn, filepath.Join(t.TempDir(), "device-approval", "node"), joinKey)
	opts.Approval, opts.Untagged = true, joinUntagged
	info, err := tailnet.Join(tailnettest.Context(t), opts)
	if err != nil {
		t.Fatal(err)
	}
	if (len(info.Tags) == 0) != joinUntagged {
		t.Fatalf("tags after the join = %v", info.Tags)
	}
	n := tailnet.New(tailnet.Options{Approval: true, Untagged: runUntagged, Dir: opts.Dir, Port: 8439, ControlURL: tn.URL})
	t.Cleanup(func() { _ = n.Close() })
	return n
}

// T95 (steps 2 and 4): the node of the approval joins and runs without a tag.
// If it gets a tag later, its state is an error: the rule for the own devices
// of the user does not apply any more.
func TestNodeWithoutTag(t *testing.T) {
	tn := tailnettest.Start(t, "")
	n := approvalNode(t, tn, true, true)
	if _, err := n.Listen(); err != nil {
		t.Fatal(err)
	}
	if st := waitState(t, n, protocol.WorldJoined); st.Owner != protocol.OwnerUser || st.Reason != "" {
		t.Errorf("status = %+v", st)
	}
	node := tn.Control.AllNodes()[0]
	node.Tags = []string{"tag:beispiel"}
	tn.Control.UpdateNode(node)
	if st := waitState(t, n, protocol.WorldError); !strings.Contains(st.Reason, "tag:beispiel") || !strings.Contains(st.Reason, "without a tag") {
		t.Errorf("status with a tag = %+v", st)
	}
}

// T95 (step 4): each change of the owner needs a new join. The state names
// the reason and never says "joined".
func TestNodeOwnerChanged(t *testing.T) {
	for name, joinUntagged := range map[string]bool{"tag to user": false, "user to tag": true} {
		t.Run(name, func(t *testing.T) {
			tn := tailnettest.Start(t, "")
			tn.Control.TagOwners = map[string][]string{"tag:a38-host": {}}
			n := approvalNode(t, tn, joinUntagged, !joinUntagged)
			if joinUntagged {
				// The user does not own the tag.
				tn.Control.TagOwners = map[string][]string{}
			}
			if _, err := n.Listen(); err != nil {
				t.Fatal(err)
			}
			if st := waitState(t, n, protocol.WorldError); !strings.Contains(st.Reason, "join") && !strings.Contains(st.Reason, "tag:a38-host") {
				t.Errorf("status = %+v", st)
			}
		})
	}
}

// T95 (step 6): the option has no effect on the node of a world.
func TestWorldKeepsTag(t *testing.T) {
	tn := tailnettest.Start(t, "")
	opts := joinOptions(tn, filepath.Join(t.TempDir(), "worlds", "welt-a"), joinKey)
	opts.Untagged = true
	info, err := tailnet.Join(tailnettest.Context(t), opts)
	if err != nil || len(info.Tags) != 1 || info.Tags[0] != "tag:a38-host" {
		t.Fatalf("Join() = %+v, %v, want tag:a38-host", info, err)
	}
	n := tailnet.New(tailnet.Options{World: "welt-a", Untagged: true, Dir: opts.Dir, Port: 8438, ControlURL: tn.URL})
	t.Cleanup(func() { _ = n.Close() })
	if _, err := n.Listen(); err != nil {
		t.Fatal(err)
	}
	if st := waitState(t, n, protocol.WorldJoined); st.Owner != "" {
		t.Errorf("status = %+v", st)
	}
}

// T95 (step 4): a key with a tag gives a node with a tag. The join without a
// tag refuses it. The join with the tag refuses a node without it.
func TestCheckTags(t *testing.T) {
	for _, tt := range []struct {
		name     string
		untagged bool
		tags     []string
		want     string // empty: no error
	}{
		{"tag", false, []string{"tag:a38-host"}, ""},
		{"no tag", false, nil, "did not get tag:a38-host"},
		{"user", true, nil, ""},
		{"user with the tag of the daemon", true, []string{"tag:a38-host"}, "tag:a38-host"},
		{"user with a tag", true, []string{"tag:beispiel"}, "tag:beispiel; make a key without a tag"},
	} {
		err := tailnet.CheckTags(tt.untagged, tt.tags)
		if (err == nil) != (tt.want == "") || (err != nil && !strings.Contains(err.Error(), tt.want)) {
			t.Errorf("%s: error = %v, want %q", tt.name, err, tt.want)
		}
	}
}
