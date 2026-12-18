package tailnet

import (
	"reflect"
	"testing"

	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/tailcfg"

	"github.com/seletz/passierschein/internal/daemon"
)

// T54 (step 4), D84: the data of a node from WhoIs, with the mark of a
// shared node. The test control server knows no sharing.
func TestPeerNode(t *testing.T) {
	node := &tailcfg.Node{StableID: "nBeispiel1CNTRL", Name: "vm-beispiel.beispiel.ts.net.", Tags: []string{"tag:agent"}}
	shared := node.Clone()
	shared.Sharer = 7
	sharee := node.Clone()
	sharee.Hostinfo = (&tailcfg.Hostinfo{ShareeNode: true}).View()
	want := daemon.PeerNode{NodeID: "nBeispiel1CNTRL", Name: "vm-beispiel.beispiel.ts.net", Tags: []string{"tag:agent"}}
	wantShared := want
	wantShared.Shared = true
	for _, tt := range []struct {
		name string
		who  *apitype.WhoIsResponse
		want daemon.PeerNode
	}{
		{"own node", &apitype.WhoIsResponse{Node: node}, want},
		{"shared node", &apitype.WhoIsResponse{Node: shared}, wantShared},
		{"node of a tailnet that has a share of a node", &apitype.WhoIsResponse{Node: sharee}, wantShared},
		{"no node", &apitype.WhoIsResponse{}, daemon.PeerNode{}},
		{"no answer", nil, daemon.PeerNode{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := peerNode(tt.who); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("peerNode() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
