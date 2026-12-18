package sqlite

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"strconv"

	"github.com/seletz/passierschein/internal/audit"
)

// genesisHash is the PrevHash of the first entry: 64 zeros.
const genesisHash = "0000000000000000000000000000000000000000000000000000000000000000"

// canonicalVersion is the first field of the canonical form. A change of
// the form needs a new version.
const canonicalVersion = "a38-audit-v1"

// canonicalVersionExec is the first field of the canonical form of an
// entry with a command or the result of a command (D65). An entry without
// both keeps the form "a38-audit-v1", so that the hashes of older entries
// stay valid.
const canonicalVersionExec = "a38-audit-v2"

// canonicalVersionAccount is the first field of the canonical form of an
// entry with at least one account (D93). The form has the fields of
// "a38-audit-v2" and the accounts after them. An entry without account
// keeps "a38-audit-v1" or "a38-audit-v2".
const canonicalVersionAccount = "a38-audit-v3"

// canonicalVersionTailnet is the first field of the canonical form of an
// entry with a field of the way over the tailnet (D90, G61). The form has
// the fields of "a38-audit-v3" and the fields of the VM after them. A local
// entry keeps its form.
const canonicalVersionTailnet = "a38-audit-v4"

// canonicalVersionDevice is the first field of the canonical form of an
// entry with a field of the approval on a device (D119, G71). The form has
// the fields of "a38-audit-v4", with an empty way for a local entry, and
// the fields of the device after them. Each other entry keeps its form.
const canonicalVersionDevice = "a38-audit-v5"

// form says which version of the canonical form an entry uses. The choice
// is in this one place: to extend "a38-audit-v2" with the accounts
// instead of the version "a38-audit-v3" (G52), change only this function.
func form(e audit.Entry) (version string, withExec, withAccounts, withTailnet bool) {
	switch {
	case e.Device != nil:
		return canonicalVersionDevice, true, true, true
	case e.HasTailnet():
		return canonicalVersionTailnet, true, true, true
	case e.HasAccount():
		return canonicalVersionAccount, true, true, false
	case e.Command != nil || e.Execution != nil:
		return canonicalVersionExec, true, false, false
	default:
		return canonicalVersion, false, false, false
	}
}

// canonical returns the canonical form of an entry. The hash covers it.
//
// The form is a sequence of fields. Each field is written as an unsigned
// varint (the byte length of the field) followed by the bytes of the
// field. The sequence of the fields is fixed:
//
//  1. the version text "a38-audit-v1"
//  2. Seq, in decimal
//  3. Time as Unix nanoseconds (UTC), in decimal
//  4. Type
//  5. Verified.SessionID
//  6. Verified.Origin
//  7. Verified.Project
//  8. Verified.PeerPID, in decimal
//  9. Verified.PeerUID, in decimal
//  10. Verified.Process
//  11. Verified.Cwd
//  12. Claims.SessionName
//  13. Claims.Agent
//  14. Claims.Task
//  15. Claims.Reason
//  16. the number of references, in decimal
//     then for each reference in order: Vault, Item, Field
//     (the count comes first, so that no shift of fields is possible)
//  17. Result.Code
//  18. Result.RequestID
//  19. Result.GrantID
//  20. Result.LifetimeSeconds, in decimal
//  21. Result.Detail
//
// An entry with a command or the result of a command (D65) starts with the
// version text "a38-audit-v2" and adds after field 21:
//
//  22. "command" or the empty text if the entry has no command,
//     then Way, Program, the number of arguments, each argument,
//     ArgsTruncated ("1" or "0"), Cwd, the number of variables, for each
//     variable Name, Vault, Item, Field, TimeoutSeconds and Binding
//  23. "execution" or the empty text if the entry has no result,
//     then ExecRequestID, NotStarted, ExitCode, Signal, TimedOut,
//     DurationMS, StdoutBytes, StderrBytes, StdoutTruncated,
//     StderrTruncated and Masked
//
// An entry with at least one account (D93) starts with the version text
// "a38-audit-v3", has the fields 2 to 23 of "a38-audit-v2" (also without
// a command), and adds:
//
//  24. "accounts", the number of references, then the account of each
//     reference (the empty text for a reference without account)
//  25. the number of variables of the command (0 without a command), then
//     the account of each variable
//
// An entry of a VM (D90) starts with the version text "a38-audit-v4", has
// the fields 2 to 25 of "a38-audit-v3" (also without an account), and adds:
//
//  26. "tailnet" (the way), World, NodeID, VMName, the number of tags, then
//     each tag
//
// An entry with a field of the approval on a device (D119) starts with the
// version text "a38-audit-v5", has the fields 2 to 26 of "a38-audit-v4"
// (for a local entry the way is the empty text), and adds:
//
//  27. "device", DecidedVia, Name, NodeID, KeyFingerprint, Binding,
//     Signature and NoticeSentAt, in decimal
//
// The length prefix makes the form unambiguous: no text of one field can
// move into the next field. The form does not contain PrevHash and Hash;
// [entryHash] adds PrevHash.
func canonical(e audit.Entry) []byte {
	var b []byte
	put := func(s string) {
		b = binary.AppendUvarint(b, uint64(len(s)))
		b = append(b, s...)
	}
	num := func(n int64) { put(strconv.FormatInt(n, 10)) }

	flag := func(v bool) {
		if v {
			put("1")
		} else {
			put("0")
		}
	}
	version, exec, accounts, tailnet := form(e)
	put(version)
	put(strconv.FormatUint(e.Seq, 10))
	num(e.Time.UTC().UnixNano())
	put(string(e.Type))
	put(string(e.Verified.SessionID))
	put(string(e.Verified.Origin))
	put(e.Verified.Project)
	num(int64(e.Verified.PeerPID))
	num(int64(e.Verified.PeerUID))
	put(e.Verified.Process)
	put(e.Verified.Cwd)
	put(e.Claims.SessionName)
	put(e.Claims.Agent)
	put(e.Claims.Task)
	put(e.Claims.Reason)
	num(int64(len(e.References)))
	for _, r := range e.References {
		put(r.Vault)
		put(r.Item)
		put(r.Field)
	}
	put(string(e.Result.Code))
	put(e.Result.RequestID)
	put(e.Result.GrantID)
	num(e.Result.LifetimeSeconds)
	put(e.Result.Detail)
	if !exec {
		return b
	}
	if c := e.Command; c == nil {
		put("")
	} else {
		put("command")
		put(string(c.Way))
		put(c.Program)
		num(int64(len(c.Args)))
		for _, a := range c.Args {
			put(a)
		}
		flag(c.ArgsTruncated)
		put(c.Cwd)
		num(int64(len(c.Env)))
		for _, v := range c.Env {
			put(v.Name)
			put(v.Reference.Vault)
			put(v.Reference.Item)
			put(v.Reference.Field)
		}
		num(int64(c.TimeoutSeconds))
		put(c.Binding)
	}
	if x := e.Execution; x == nil {
		put("")
	} else {
		put("execution")
		put(x.ExecRequestID)
		flag(x.NotStarted)
		num(int64(x.ExitCode))
		put(x.Signal)
		flag(x.TimedOut)
		num(x.DurationMS)
		num(x.StdoutBytes)
		num(x.StderrBytes)
		flag(x.StdoutTruncated)
		flag(x.StderrTruncated)
		num(int64(x.Masked))
	}
	if !accounts {
		return b
	}
	put("accounts")
	num(int64(len(e.References)))
	for i := range e.References {
		put(e.AccountOf(i))
	}
	if e.Command == nil {
		num(0)
	} else {
		num(int64(len(e.Command.Env)))
		for _, v := range e.Command.Env {
			put(v.Account)
		}
	}
	if !tailnet {
		return b
	}
	if e.Device != nil && !e.HasTailnet() {
		put("")
	} else {
		put(string(audit.TransportTailnet))
	}
	put(e.Verified.World)
	put(e.Verified.NodeID)
	put(e.Verified.VMName)
	num(int64(len(e.Verified.Tags)))
	for _, tag := range e.Verified.Tags {
		put(tag)
	}
	if d := e.Device; d != nil {
		put("device")
		put(string(d.DecidedVia))
		put(d.Name)
		put(d.NodeID)
		put(d.KeyFingerprint)
		put(d.Binding)
		put(string(d.Signature))
		num(d.NoticeSentAt)
	}
	return b
}

// entryHash returns SHA-256 over the 32 bytes of the previous hash and the
// canonical form of the entry, as lower-case hex. An entry with a
// PrevHash that is not 64 hex digits gets a hash that no stored value
// matches.
func entryHash(e audit.Entry) string {
	prev, err := hex.DecodeString(e.PrevHash)
	if err != nil || len(prev) != sha256.Size {
		// Hash the text as it is: the result differs from each valid
		// chain, so Verify reports the entry.
		prev = []byte("invalid:" + e.PrevHash)
	}
	h := sha256.New()
	h.Write(prev)
	h.Write(canonical(e))
	return hex.EncodeToString(h.Sum(nil))
}
