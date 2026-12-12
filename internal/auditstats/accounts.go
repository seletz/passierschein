package auditstats

import (
	"slices"
	"strings"

	"github.com/seletz/passierschein/internal/protocol"
)

// ReferenceText returns a reference with the account of its vault before
// it, "privat · op://vault/item/field" (D74). Without account it is the
// reference alone. The text is clean (Clean).
func ReferenceText(r protocol.Reference, account string) string {
	if account == "" {
		return Clean(r.String())
	}
	return Clean(account + " · " + r.String())
}

// AccountsText returns the accounts of an entry, each once, in the order
// of the references, separated by ", ". Without account it is "".
func AccountsText(accounts []string) string {
	var out []string
	for _, a := range accounts {
		if a != "" && !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	return Clean(strings.Join(out, ", "))
}
