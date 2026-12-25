package sqlite

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/seletz/passierschein/internal/audit"
)

// deviceEvent returns ev with the fields of a decision of a device.
func deviceEvent(ev audit.Event) audit.Event {
	ev.Device = &audit.Device{DecidedVia: audit.DecidedDevice, Name: "geraet-beispiel", NodeID: "nGeraet1CNTRL",
		KeyFingerprint: "00ff00ff", Binding: `{"v":1}`, Signature: []byte{0x30, 0xff, 0x00}, NoticeSentAt: 7}
	return ev
}

// T81, D119, G71: an entry with a field of the device has the form v5. Each
// other entry keeps its form, so an older chain stays valid.
func TestCanonicalVersionOfDevice(t *testing.T) {
	for name, tt := range map[string]struct {
		ev   audit.Event
		want string
	}{
		"MCP way":  {event(audit.EventDecision, "beispielprojekt", refDB()), "a38-audit-v1"},
		"exec way": {execEvent(), "a38-audit-v2"},
		"accounts": {accountEvent(), "a38-audit-v3"},
		"VM":       {vmEvent(execEvent()), "a38-audit-v4"},
	} {
		e := audit.Entry{Seq: 1, Time: t0, Event: tt.ev, PrevHash: genesisHash}
		if got := version(e); got != tt.want {
			t.Errorf("%s: version = %s, want %s", name, got, tt.want)
		}
		e.Event = deviceEvent(tt.ev)
		if got := version(e); got != "a38-audit-v5" {
			t.Errorf("%s with a device: version = %s", name, got)
		}
	}
}

// T81, D119: the hash covers each field of the device, and the file keeps
// them.
func TestDeviceRoundTrip(t *testing.T) {
	ctx := context.Background()
	base := audit.Entry{Seq: 1, Time: t0, Event: deviceEvent(vmEvent(execEvent())), PrevHash: genesisHash}
	for name, change := range map[string]func(*audit.Device){
		"place":       func(d *audit.Device) { d.DecidedVia = audit.DecidedMac },
		"name":        func(d *audit.Device) { d.Name = "anderes-geraet" },
		"node":        func(d *audit.Device) { d.NodeID = "nGeraet2CNTRL" },
		"fingerprint": func(d *audit.Device) { d.KeyFingerprint = "00" },
		"binding":     func(d *audit.Device) { d.Binding = `{"v":2}` },
		"signature":   func(d *audit.Device) { d.Signature = []byte{0x30} },
		"notice":      func(d *audit.Device) { d.NoticeSentAt = 8 },
		"shifted":     func(d *audit.Device) { d.Name, d.NodeID = d.Name+"n", d.NodeID[1:] },
	} {
		e := base
		d := *base.Device
		change(&d)
		e.Device = &d
		if entryHash(e) == entryHash(base) {
			t.Errorf("%s: the hash does not change", name)
		}
	}

	s, path, _ := openTemp(t)
	for _, ev := range []audit.Event{deviceEvent(vmEvent(execEvent())), {Type: audit.EventDeviceRemoved, Device: &audit.Device{Name: "geraet-beispiel"}}} {
		if _, err := s.Append(ctx, ev); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.List(ctx, audit.Filter{})
	if err != nil || len(got) != 2 || !reflect.DeepEqual(got[0].Device, base.Device) {
		t.Fatalf("List() = %+v, %v", got, err)
	}
	if v, err := s.Verify(ctx); err != nil || !v.OK {
		t.Errorf("Verify() = %+v, %v", v, err)
	}
	_ = s.Close()
	rawExec(t, path, `UPDATE entries SET device = replace(device, 'geraet-beispiel', 'anderes-geraet') WHERE seq = 1`)
	ro, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ro.Close() }()
	if v, err := ro.Verify(ctx); err != nil || v.OK || v.FirstBadSeq != 1 {
		t.Errorf("Verify() after a change = %+v, %v", v, err)
	}
}

// D119: a decision of a device without its signature is no valid event, and
// a decision on the Mac has none.
func TestAppendRejectsIncompleteDevice(t *testing.T) {
	s, _, _ := openTemp(t)
	for name, change := range map[string]func(*audit.Device){
		"no name":          func(d *audit.Device) { d.Name = "" },
		"no fingerprint":   func(d *audit.Device) { d.KeyFingerprint = "" },
		"no binding":       func(d *audit.Device) { d.Binding = "" },
		"no signature":     func(d *audit.Device) { d.Signature = nil },
		"Mac with binding": func(d *audit.Device) { d.DecidedVia = audit.DecidedMac },
		"unknown place":    func(d *audit.Device) { d.DecidedVia = "uhr" },
	} {
		ev := deviceEvent(event(audit.EventDecision, "beispielprojekt", refDB()))
		change(ev.Device)
		if _, err := s.Append(context.Background(), ev); err == nil {
			t.Errorf("%s: Append() accepts the event", name)
		}
	}
}

// D119: a file of an earlier version gets the column, and its chain stays
// valid.
func TestOpenFileWithoutDevice(t *testing.T) {
	ctx := context.Background()
	s, path, clk := openTemp(t)
	if _, err := s.Append(ctx, vmEvent(execEvent())); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	rawExec(t, path, `ALTER TABLE entries DROP COLUMN device`)
	ro, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := ro.Verify(ctx); err != nil || !v.OK {
		t.Errorf("read-only Verify = %+v, %v", v, err)
	}
	_ = ro.Close()
	s2, err := Open(path, WithClock(clk))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s2.Close() }()
	if _, err := s2.Append(ctx, deviceEvent(execEvent())); err != nil {
		t.Fatal(err)
	}
	if v, err := s2.Verify(ctx); err != nil || !v.OK || v.Entries != 2 {
		t.Errorf("Verify after the upgrade = %+v, %v", v, err)
	}
}

// T81, D119: Verify finds each change of the column, also one that the hash
// does not cover.
func TestVerifyDeviceColumn(t *testing.T) {
	ctx := context.Background()
	for name, tt := range map[string]struct {
		seq uint64
		set string
		ok  bool
	}{
		"no change": {3, `device`, true},
		"extra key": {3, `'{"note":"x",' || substr(device, 2)`, false},
		"a space":   {3, `device || ' '`, false},
		"empty":     {3, `''`, false},
		"no JSON":   {3, `'x'`, false},
		// An entry with an empty device differs from an entry without one.
		"empty device added":   {1, `'{}'`, false},
		"empty device removed": {2, `''`, false},
		"field added":          {2, `'{"notice_sent_at":5}'`, false},
	} {
		t.Run(name, func(t *testing.T) {
			s, path, _ := openTemp(t)
			for _, ev := range []audit.Event{
				event(audit.EventRequest, "beispielprojekt", refDB()),
				{Type: audit.EventEnrolmentOpened, Device: &audit.Device{}},
				deviceEvent(event(audit.EventDecision, "beispielprojekt", refDB())),
			} {
				if _, err := s.Append(ctx, ev); err != nil {
					t.Fatal(err)
				}
			}
			rawExec(t, path, fmt.Sprintf(`UPDATE entries SET device = %s WHERE seq = %d`, tt.set, tt.seq))
			if v, err := s.Verify(ctx); err != nil || v.OK != tt.ok || (!tt.ok && v.FirstBadSeq != tt.seq) {
				t.Errorf("Verify() = %+v, %v", v, err)
			}
		})
	}
}
