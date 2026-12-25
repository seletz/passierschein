package sqlite

import (
	"bytes"
	"context"
	"reflect"
	"testing"

	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/session"
)

// vmEvent returns ev as an event of a VM of the world welt-a.
func vmEvent(ev audit.Event) audit.Event {
	ev.Verified = session.Facts{SessionID: "s-1", Origin: session.OriginVM, Project: "beispielprojekt", World: "welt-a",
		NodeID: "nBeispiel1CNTRL", VMName: "vm-beispiel", Tags: []string{"tag:agent", "tag:beispiel"}}
	return ev
}

// D90, G61: an entry of a VM uses the form a38-audit-v4, with and without
// an account and a command. The local entries keep their forms; the golden
// hashes are in TestCanonicalVersionWithAccount.
func TestCanonicalVersionOfVM(t *testing.T) {
	for name, ev := range map[string]audit.Event{
		"MCP way":       event(audit.EventDelivery, "beispielprojekt", refDB()),
		"exec way":      execEvent(),
		"accounts":      accountEvent(),
		"exec accounts": accountExecEvent(),
	} {
		local := audit.Entry{Seq: 1, Time: t0, Event: ev, PrevHash: genesisHash}
		if got := version(local); got == "a38-audit-v4" {
			t.Errorf("%s: a local entry has the form %s", name, got)
		}
		vm := local
		vm.Event = vmEvent(ev)
		if got := version(vm); got != "a38-audit-v4" {
			t.Errorf("%s: version = %s, want a38-audit-v4", name, got)
		}
	}
}

// T59 (step 4), D90: the hash covers each field of the way over the
// tailnet, and no text can move from one field into the next.
func TestCanonicalOfVMUnambiguous(t *testing.T) {
	base := audit.Entry{Seq: 1, Time: t0, Event: vmEvent(accountExecEvent()), PrevHash: genesisHash}
	for name, change := range map[string]func(*session.Facts){
		"world":         func(f *session.Facts) { f.World = "welt-b" },
		"node ID":       func(f *session.Facts) { f.NodeID = "nBeispiel2CNTRL" },
		"VM name":       func(f *session.Facts) { f.VMName = "vm-anders" },
		"tags":          func(f *session.Facts) { f.Tags = []string{"tag:agent"} },
		"joined tags":   func(f *session.Facts) { f.Tags = []string{"tag:agenttag:beispiel"} },
		"shifted text":  func(f *session.Facts) { f.World, f.NodeID = "welt-an", "Beispiel1CNTRL" },
		"local request": func(f *session.Facts) { f.World, f.NodeID, f.VMName, f.Tags = "", "", "", nil },
	} {
		e := base
		change(&e.Verified)
		if bytes.Equal(canonical(e), canonical(base)) || entryHash(e) == entryHash(base) {
			t.Errorf("%s: the hash does not change", name)
		}
	}
}

// T59 (steps 1, 3 and 4), D90: the file keeps the fields, and Verify finds
// each change of them.
func TestVMRoundTrip(t *testing.T) {
	for name, tamper := range map[string]string{
		"world":      `UPDATE entries SET tailnet = replace(tailnet, 'welt-a', 'welt-b') WHERE seq = 2`,
		"node ID":    `UPDATE entries SET tailnet = replace(tailnet, 'nBeispiel1', 'nBeispiel2') WHERE seq = 2`,
		"VM name":    `UPDATE entries SET tailnet = replace(tailnet, 'vm-beispiel', 'vm-anders') WHERE seq = 2`,
		"tags":       `UPDATE entries SET tailnet = replace(tailnet, 'tag:agent', 'tag:pa') WHERE seq = 2`,
		"tag order":  `UPDATE entries SET tailnet = replace(tailnet, '"tag:agent","tag:beispiel"', '"tag:beispiel","tag:agent"') WHERE seq = 2`,
		"origin":     `UPDATE entries SET origin = 'local' WHERE seq = 2`,
		"way":        `UPDATE entries SET tailnet = replace(tailnet, '"tailnet"', '"unix"') WHERE seq = 2`,
		"removed":    `UPDATE entries SET tailnet = '' WHERE seq = 2`,
		"extra key":  `UPDATE entries SET tailnet = replace(tailnet, '{"way"', '{"note":"x","way"') WHERE seq = 2`,
		"double key": `UPDATE entries SET tailnet = replace(tailnet, '{"way"', '{"world":"welt-b","way"') WHERE seq = 2`,
		"text after": `UPDATE entries SET tailnet = tailnet || ' ' WHERE seq = 2`,
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			s, path, _ := openTemp(t)
			want := vmEvent(accountExecEvent())
			for _, ev := range []audit.Event{event(audit.EventRequest, "beispielprojekt", refDB()), want, accountEvent()} {
				if _, err := s.Append(ctx, ev); err != nil {
					t.Fatal(err)
				}
			}
			got, err := s.List(ctx, audit.Filter{})
			if err != nil || len(got) != 3 || !reflect.DeepEqual(got[1].Event, want) {
				t.Fatalf("List = %+v, %v", got, err)
			}
			if got[0].Verified.World != "" || got[0].Verified.Tags != nil {
				t.Errorf("the local entry has %+v", got[0].Verified)
			}
			if v, err := s.Verify(ctx); err != nil || !v.OK || v.Entries != 3 {
				t.Fatalf("Verify = %+v, %v", v, err)
			}
			rawExec(t, path, tamper)
			if v, err := s.Verify(ctx); err != nil || v.OK || v.FirstBadSeq != 2 {
				t.Errorf("Verify after the change = %+v, %v; want entry 2", v, err)
			}
		})
	}
}

// D90: an event of a VM without one of the fields writes nothing, and a
// local event must not have them.
func TestAppendRejectsIncompleteVM(t *testing.T) {
	s, _, _ := openTemp(t)
	for name, change := range map[string]func(*session.Facts){
		"no world":         func(f *session.Facts) { f.World = "" },
		"no node ID":       func(f *session.Facts) { f.NodeID = "" },
		"no name":          func(f *session.Facts) { f.VMName = "" },
		"no tags":          func(f *session.Facts) { f.Tags = nil },
		"local with world": func(f *session.Facts) { f.Origin = session.OriginLocal },
	} {
		ev := vmEvent(event(audit.EventRequest, "beispielprojekt", refDB()))
		change(&ev.Verified)
		if _, err := s.Append(context.Background(), ev); err == nil {
			t.Errorf("%s: Append wrote the event", name)
		}
	}
}

// D90, G61: a file from before the way over the tailnet reads and verifies
// unchanged. Open adds the column.
func TestOpenFileWithoutTailnet(t *testing.T) {
	ctx := context.Background()
	s, path, clk := openTemp(t)
	for _, ev := range []audit.Event{event(audit.EventRequest, "beispielprojekt", refDB()), execEvent(), accountExecEvent()} {
		if _, err := s.Append(ctx, ev); err != nil {
			t.Fatal(err)
		}
	}
	_ = s.Close()
	rawExec(t, path, `ALTER TABLE entries DROP COLUMN tailnet`)
	ro, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := ro.Verify(ctx); err != nil || !v.OK || v.Entries != 3 {
		t.Errorf("read-only Verify = %+v, %v", v, err)
	}
	_ = ro.Close()
	s2, err := Open(path, WithClock(clk))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s2.Close() }()
	if _, err := s2.Append(ctx, vmEvent(execEvent())); err != nil {
		t.Fatal(err)
	}
	if v, err := s2.Verify(ctx); err != nil || !v.OK || v.Entries != 4 {
		t.Errorf("Verify after the upgrade = %+v, %v", v, err)
	}
}

// T59 (step 4), D90: the fields of a VM on a local entry are a change of the
// file.
func TestVerifyFindsVMFieldsOnLocalEntry(t *testing.T) {
	ctx := context.Background()
	s, path, _ := openTemp(t)
	for _, ev := range []audit.Event{event(audit.EventRequest, "beispielprojekt", refDB()), vmEvent(accountExecEvent())} {
		if _, err := s.Append(ctx, ev); err != nil {
			t.Fatal(err)
		}
	}
	rawExec(t, path, `UPDATE entries SET tailnet = (SELECT tailnet FROM entries WHERE seq = 2) WHERE seq = 1`)
	if v, err := s.Verify(ctx); err != nil || v.OK || v.FirstBadSeq != 1 {
		t.Errorf("Verify = %+v, %v; want entry 1", v, err)
	}
}

// D126: a local entry has an empty column. An object without the fields of a
// VM is a change of the file, although no field of the entry changes.
func TestVerifyFindsTailnetObjectOnLocalEntry(t *testing.T) {
	for _, text := range []string{`{"way":"tailnet"}`, `{"way":"tailnet","world":"","node_id":"","vm_name":"","tags":null}`, `{}`, `null`} {
		ctx := context.Background()
		s, path, _ := openTemp(t)
		if _, err := s.Append(ctx, event(audit.EventRequest, "beispielprojekt", refDB())); err != nil {
			t.Fatal(err)
		}
		rawExec(t, path, `UPDATE entries SET tailnet = '`+text+`' WHERE seq = 1`)
		if v, err := s.Verify(ctx); err != nil || v.OK || v.FirstBadSeq != 1 {
			t.Errorf("%s: Verify = %+v, %v; want entry 1", text, v, err)
		}
	}
}
