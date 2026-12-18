package sqlite

import (
	"bytes"
	"context"
	"encoding/binary"
	"reflect"
	"testing"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/protocol"
)

// refInfra is a reference in a vault of a second account.
func refInfra() protocol.Reference {
	return protocol.Reference{Vault: "beispiel.infra.k8s-dev", Item: "dns-dev", Field: "api-token"}
}

// accountEvent is a delivery of a bundle with one entry of each account.
func accountEvent() audit.Event {
	ev := event(audit.EventDelivery, "beispielprojekt", refDB(), refInfra())
	ev.Accounts = []string{"privat", "firma"}
	return ev
}

// accountExecEvent is a command whose variables come from two accounts.
func accountExecEvent() audit.Event {
	ev := execEvent()
	ev.References = []protocol.Reference{refDB(), refInfra()}
	ev.Accounts = []string{"privat", "firma"}
	ev.Command.Env = []audit.EnvVar{
		{Name: "DB_PASSWORD", Reference: refDB(), Account: "privat"},
		{Name: "DNS_API_TOKEN", Reference: refInfra(), Account: "firma"},
	}
	return ev
}

// version returns the first field of the canonical form.
func version(e audit.Entry) string {
	b := canonical(e)
	n, k := binary.Uvarint(b)
	return string(b[k : k+int(n)])
}

// T48, D93: an entry with at least one account uses the form
// a38-audit-v3. An entry without account keeps a38-audit-v1 or
// a38-audit-v2, and its hash does not change.
func TestCanonicalVersionWithAccount(t *testing.T) {
	onlyEnv := execEvent()
	onlyEnv.Command.Env[0].Account = "privat"
	tests := []struct {
		name string
		ev   audit.Event
		want string
		hash string
	}{
		{"MCP way without account", event(audit.EventDelivery, "beispielprojekt", refDB()), "a38-audit-v1",
			"6bd79feb35a8758ebc8f534d26f537671695ed0212f9b6668dbb5f0a7824198e"},
		{"exec way without account", execEvent(), "a38-audit-v2",
			"278a4e903b0b9966e083d3fba4db65bbafac706d4dd155606c194742b7e540bd"},
		{"MCP way with accounts", accountEvent(), "a38-audit-v3", ""},
		{"exec way with accounts", accountExecEvent(), "a38-audit-v3", ""},
		{"account only at a variable", onlyEnv, "a38-audit-v3", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := audit.Entry{Seq: 1, Time: t0, Event: tt.ev, PrevHash: genesisHash}
			if got := version(e); got != tt.want {
				t.Errorf("version = %q, want %q", got, tt.want)
			}
			if tt.hash != "" && entryHash(e) != tt.hash {
				t.Errorf("hash = %s, want %s: the form without account changed", entryHash(e), tt.hash)
			}
		})
	}
}

// T48, D93: the form a38-audit-v3 starts with the fields of a38-audit-v2.
// The accounts come after them, so that the fields of a38-audit-v2 keep
// their place.
func TestCanonicalV3ExtendsV2(t *testing.T) {
	ev := accountExecEvent()
	with := canonical(audit.Entry{Seq: 1, Time: t0, Event: ev, PrevHash: genesisHash})
	ev.Accounts = nil
	for i := range ev.Command.Env {
		ev.Command.Env[i].Account = ""
	}
	without := canonical(audit.Entry{Seq: 1, Time: t0, Event: ev, PrevHash: genesisHash})
	v2, v3 := []byte("a38-audit-v2"), []byte("a38-audit-v3")
	body := bytes.TrimPrefix(without[1:], v2)
	if !bytes.HasPrefix(with[1:], append(append([]byte{}, v3...), body...)) {
		t.Error("the form a38-audit-v3 does not start with the fields of a38-audit-v2")
	}
}

// T48, D93: the hash covers each account. A change of an account, of its
// position or of the account of a variable changes the hash.
func TestCanonicalAccountUnambiguous(t *testing.T) {
	base := audit.Entry{Seq: 1, Time: t0, Event: accountExecEvent(), PrevHash: genesisHash}
	mutations := map[string]func(*audit.Event){
		"other account":            func(e *audit.Event) { e.Accounts[1] = "privat" },
		"accounts swapped":         func(e *audit.Event) { e.Accounts[0], e.Accounts[1] = e.Accounts[1], e.Accounts[0] },
		"account of a variable":    func(e *audit.Event) { e.Command.Env[1].Account = "privat" },
		"account moved into a ref": func(e *audit.Event) { e.Accounts[0] = "privatf"; e.Accounts[1] = "irma" },
		"no account of a variable": func(e *audit.Event) { e.Command.Env[0].Account = "" },
	}
	h := entryHash(base)
	for name, mut := range mutations {
		t.Run(name, func(t *testing.T) {
			ev := accountExecEvent()
			mut(&ev)
			e := base
			e.Event = ev
			if entryHash(e) == h {
				t.Error("the hash does not change")
			}
		})
	}
}

// T48, D93: the store keeps the account of each reference and of each
// variable. Verify checks it in the chain; a change breaks the chain.
func TestAccountRoundTrip(t *testing.T) {
	tests := []struct {
		name   string
		ev     audit.Event
		tamper string
	}{
		{"MCP way", accountEvent(), `UPDATE entries SET refs = replace(refs, '"firma"', '"privat"') WHERE seq = 2`},
		{"exec way", accountExecEvent(), `UPDATE entries SET command = replace(command, '"firma"', '"privat"') WHERE seq = 2`},
		{"account removed", accountEvent(), `UPDATE entries SET refs = replace(refs, ',"account":"firma"', '') WHERE seq = 2`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, path, _ := openTemp(t)
			ctx := context.Background()
			if _, err := s.Append(ctx, event(audit.EventRequest, "beispielprojekt", refDB())); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Append(ctx, tt.ev); err != nil {
				t.Fatal(err)
			}
			got, err := s.List(ctx, audit.Filter{})
			if err != nil || len(got) != 2 {
				t.Fatalf("List = %d, %v", len(got), err)
			}
			if got[0].Accounts != nil {
				t.Errorf("an entry without account has accounts %v", got[0].Accounts)
			}
			if !reflect.DeepEqual(got[1].Event, tt.ev) {
				t.Errorf("event = %+v\nwant %+v", got[1].Event, tt.ev)
			}
			if v, err := s.Verify(ctx); err != nil || !v.OK {
				t.Fatalf("Verify = %+v, %v", v, err)
			}
			rawExec(t, path, tt.tamper)
			if v, err := s.Verify(ctx); err != nil || v.OK || v.FirstBadSeq != 2 {
				t.Errorf("Verify after the change = %+v, %v; want a broken chain at 2", v, err)
			}
		})
	}
}

// T48, D93: an event has no account or exactly one per reference, each
// a short text. Append rejects each other event and writes nothing.
func TestAppendRejectsAccounts(t *testing.T) {
	tests := []struct {
		name string
		mut  func(*audit.Event)
	}{
		{"fewer accounts than references", func(e *audit.Event) { e.Accounts = e.Accounts[:1] }},
		{"more accounts than references", func(e *audit.Event) { e.Accounts = append(e.Accounts, "privat") }},
		{"control character", func(e *audit.Event) { e.Accounts[0] = "pri\x00vat" }},
		{"too long", func(e *audit.Event) { e.Accounts[0] = "a123456789012345678901234567890123" }},
		{"variable account too long", func(e *audit.Event) {
			e.Command.Env[0].Account = "a123456789012345678901234567890123"
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, _ := openTemp(t)
			ev := accountExecEvent()
			tt.mut(&ev)
			if _, err := s.Append(context.Background(), ev); err == nil {
				t.Fatal("Append accepted the event")
			}
			if got, _ := s.List(context.Background(), audit.Filter{}); len(got) != 0 {
				t.Errorf("entries = %d; want none", len(got))
			}
		})
	}
}
