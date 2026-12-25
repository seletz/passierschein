package auditstats

import "github.com/seletz/passierschein/internal/audit"

// ConfirmedPrefix starts the detail of an entry device_confirmed. The way of
// the confirmation follows, as in the configuration.
const ConfirmedPrefix = "confirmed with "

// DeviceConfirmed reports whether the audit log holds the confirmation of the
// device with the same way, and no later removal. The configuration alone
// proves nothing: each process of the user can write an entry into the file
// (RI24).
func DeviceConfirmed(entries []audit.Entry, fingerprint, with string) bool {
	for i := len(entries) - 1; i >= 0; i-- {
		e := &entries[i]
		if e.Device == nil || e.Device.KeyFingerprint != fingerprint {
			continue
		}
		switch e.Type {
		case audit.EventDeviceConfirmed:
			return e.Result.Detail == ConfirmedPrefix+with
		case audit.EventDeviceRemoved:
			return false
		}
	}
	return false
}
