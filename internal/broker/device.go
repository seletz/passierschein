package broker

import (
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/protocol"
)

// SetDevices adds the approval on a device. has reports whether the device
// with the fingerprint is in the list. Call it before the first request.
func (b *Broker) SetDevices(has func(fingerprint string) bool) { b.hasDevice = has }

// RecordDevice writes an event of the devices to the audit log (D119). A
// failure locks delivery, as each failed write does (D36).
func (b *Broker) RecordDevice(ev audit.Event) error {
	if e := b.record(ev); e != nil {
		return e
	}
	return nil
}

// EndDeviceGrants ends each live grant that the device approved, and returns
// their number (D120). The caller takes the device out of the list first: a
// grant that is created at the same time then fails in deviceLocked.
func (b *Broker) EndDeviceGrants(fingerprint string) (ended int) {
	defer b.guard("end_device_grants", nil)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.expireLocked()
	now := b.clock.Now()
	for _, g := range b.grants.All(now) {
		if g.Device == "" || g.Device != fingerprint {
			continue
		}
		if _, ok := b.grants.Remove(g.ID, now); !ok {
			continue
		}
		ended++
		_ = b.record(audit.Event{
			Type:       audit.EventRevocation,
			Verified:   g.Facts,
			Claims:     g.Claims,
			References: g.Refs,
			Result:     audit.Result{GrantID: g.ID, Detail: "the device that approved the grant was removed"},
		})
	}
	return ended
}

// deviceLocked returns the fingerprint of the device that decided, or an
// empty text for the Mac. A device that was removed after its decision gets
// no grant. The caller holds the lock.
func (b *Broker) deviceLocked(d *audit.Device) (string, *protocol.Error) {
	if d == nil || d.DecidedVia != audit.DecidedDevice {
		return "", nil
	}
	if e := b.removedLocked(d.KeyFingerprint); e != nil {
		return "", e
	}
	return d.KeyFingerprint, nil
}

// removedLocked returns an error if the device with the fingerprint is not in
// the list any more. An empty fingerprint is the Mac. The caller holds the
// lock.
func (b *Broker) removedLocked(fingerprint string) *protocol.Error {
	if fingerprint == "" || (b.hasDevice != nil && b.hasDevice(fingerprint)) {
		return nil
	}
	return protocol.Errorf(protocol.CodeDenied, "the device that approved the request was removed")
}
