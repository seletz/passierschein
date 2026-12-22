package token

import (
	"strings"
	"testing"
)

func TestCheckShape(t *testing.T) {
	// D51, issue 59: the form check of "a38 config onepassword-token set". No error and no
	// warning contains the token.
	long := ExpectedPrefix + strings.Repeat("a", MaxLength)
	tests := []struct {
		name     string
		in       string
		wantErr  string
		wantWarn bool
	}{
		{"good", marker, "", false},
		{"no prefix", "beispiel-marker-ohne-praefix", "", true},
		{"empty", "", "empty", false},
		{"too short", "ops_kurz", "too short", false},
		{"too long", long, "too long", false},
		{"space", "ops_beispiel marker-7f3a", "white space", false},
		{"tab", "ops_beispiel\tmarker-7f3a", "white space", false},
		{"inner newline", "ops_beispiel\nmarker-7f3a", "white space", false},
		{"control character", "ops_beispiel\x01marker-7f3a", "control character", false},
		{"escape", "ops_beispiel\x1b[2Jmarker", "control character", false},
		{"invalid utf-8", "ops_beispiel\xffmarker-7f3a", "UTF-8", false},
		{"non-breaking space", "ops_beispiel marker-7f3a", "white space", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			warns, err := CheckShape(tt.in)
			if tt.wantErr == "" && err != nil {
				t.Fatalf("error = %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("error = %v, want %q", err, tt.wantErr)
			}
			if got := len(warns) > 0; got != tt.wantWarn {
				t.Errorf("warnings = %q, want some: %v", warns, tt.wantWarn)
			}
			text := strings.Join(warns, " ")
			if err != nil {
				text += err.Error()
			}
			if tt.in != "" && strings.Contains(text, "beispiel") {
				t.Errorf("output contains the token: %q", text)
			}
		})
	}
}

func TestSignatureStable(t *testing.T) {
	for kind, want := range map[SignatureKind]bool{
		SignatureDeveloperID: true, SignatureAdhoc: false, SignatureNone: false,
		SignatureOther: false, SignatureUnknown: false,
	} {
		if got := (Signature{Kind: kind}).Stable(); got != want {
			t.Errorf("%s: Stable() = %v", kind, got)
		}
	}
}

func TestDialogExpected(t *testing.T) {
	// Issue 245: a build with a Developer ID gets the partition of its team,
	// not of its hash. Fail closed: any doubt means a dialog.
	const team = "ABCDE12345"
	adhoc := Signature{Path: "/x/a38", Kind: SignatureAdhoc, CDHash: "abcd"}
	devID := Signature{Path: "/x/a38", Kind: SignatureDeveloperID, TeamID: team, CDHash: "abcd"}
	item := func(partitions ...string) StoreInfo {
		return StoreInfo{Exists: true, Trusted: []string{"/x/a38"}, Partitions: partitions}
	}
	with := func(i StoreInfo, change func(*StoreInfo)) StoreInfo { change(&i); return i }
	tests := []struct {
		name         string
		info         StoreInfo
		sig          Signature
		wantReadable bool
		wantDialog   bool
	}{
		{"developer id, own team", item("teamid:" + team), devID, true, false},
		{"developer id, own team, no hash", item("teamid:" + team), Signature{Path: "/x/a38", Kind: SignatureDeveloperID, TeamID: team}, true, false},
		{"developer id, one of two partitions", item("cdhash:ef01", "teamid:"+team), devID, true, false},
		{"developer id, other team", item("teamid:ZYXWV98765"), devID, false, true},
		{"developer id, item of an ad-hoc build", item("cdhash:ef01"), devID, false, true},
		{"developer id without team, empty team partition", item("teamid:"), Signature{Path: "/x/a38", Kind: SignatureDeveloperID, CDHash: "abcd"}, false, true},
		{"developer id, other path", with(item("teamid:"+team), func(i *StoreInfo) { i.Trusted = []string{"/y/a38"} }), devID, false, false},
		{"other certificate, own team", item("teamid:" + team), Signature{Path: "/x/a38", Kind: SignatureOther, TeamID: team, CDHash: "abcd"}, false, true},
		{"ad-hoc, same build", item("cdhash:ABCD"), adhoc, true, false},
		{"ad-hoc, other hash", item("cdhash:ef01"), adhoc, false, true},
		{"ad-hoc, item of a team", item("teamid:" + team), adhoc, false, true},
		{"unsigned", item("cdhash:abcd"), Signature{Path: "/x/a38", Kind: SignatureNone}, false, true},
		{"apple tool", item("apple-tool:"), adhoc, false, true},
		{"no partition", item(), devID, false, true},
		{"access list error", with(item("teamid:"+team), func(i *StoreInfo) { i.AccessListError = "x" }), devID, false, false},
		{"no item", StoreInfo{}, devID, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.info.ReadableBy(tt.sig); got != tt.wantReadable {
				t.Errorf("ReadableBy = %v, want %v", got, tt.wantReadable)
			}
			if got := tt.info.DialogExpected(tt.sig); got != tt.wantDialog {
				t.Errorf("DialogExpected = %v, want %v", got, tt.wantDialog)
			}
		})
	}
}
