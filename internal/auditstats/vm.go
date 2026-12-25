package auditstats

import "github.com/seletz/passierschein/internal/audit"

// VMText returns the world and the name of the VM of an entry, for example
// "welt-a/vm-beispiel" (D90). It is empty for a local entry.
func VMText(e audit.Entry) string {
	if e.Transport() != audit.TransportTailnet {
		return ""
	}
	return e.Verified.World + "/" + e.Verified.VMName
}
