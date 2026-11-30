package fake_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/backend/fake"
)

// parseLimit is the longest time that Parse can use for a file that it
// rejects. The limit only finds a parser that expands aliases without an
// end. It is large because the race detector on a slow CI runner makes the
// file at the alias limit take seconds.
const parseLimit = 30 * time.Second

// TestParseYAMLValues pins the text that the fake backend reads for a
// value that YAML 1.1 reads as a boolean, a number or null.
func TestParseYAMLValues(t *testing.T) {
	// T1 (part): the fake backend gives the value as written in the file
	// (D38). The test values are not secrets.
	tests := []struct{ written, want string }{
		{"yes", "yes"},
		{"no", "no"},
		{"on", "on"},
		{"off", "off"},
		{"true", "true"},
		{"010", "010"},
		{"0o10", "0o10"},
		{"0x1F", "0x1F"},
		{"1_000", "1_000"},
		{"1e3", "1e3"},
		{"+5", "+5"},
		{"~", ""},
		{"null", ""},
		{`"yes"`, "yes"},
		{"'010'", "010"},
	}
	ctx := context.Background()
	for _, tt := range tests {
		t.Run(tt.written, func(t *testing.T) {
			b := mustParse(t, strings.Replace(small, marker, tt.written, 1))
			s, err := b.Read(ctx, good)
			if err != nil {
				t.Fatal(err)
			}
			if got := s.Reveal(); got != tt.want {
				t.Errorf("value = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestParseYAMLRejects pins that the fake backend refuses duplicate keys
// and an alias bomb, fast and without a value in the error.
func TestParseYAMLRejects(t *testing.T) {
	// T8 (part): no value in an error message.
	var bomb strings.Builder
	bomb.WriteString(small + "a0: &a0 [" + marker + ", x, x, x, x, x, x, x, x]\n")
	for i := 1; i <= 8; i++ {
		d := string(rune('0' + i))
		bomb.WriteString("a" + d + ": &a" + d + " [")
		for j := 0; j < 9; j++ {
			if j > 0 {
				bomb.WriteString(", ")
			}
			bomb.WriteString("*a" + string(rune('0'+i-1)))
		}
		bomb.WriteString("]\n")
	}
	tests := []struct {
		name string
		yaml string
	}{
		{"duplicate field key", strings.Replace(small, "            value: "+marker+"\n", "            value: "+marker+"\n            value: x\n", 1)},
		{"duplicate top-level key", small + "vaults: []\n"},
		{"alias bomb", bomb.String()},
		{"alias bomb at the alias limit", aliasLimit()},
		{"merge key as the item list", "vaults:\n  - name: beispiel.app.k8s-dev\n    items: <<\n"},
		{"merge tag on an unknown key", small + "!!merge unbekannt: {vaults: []}\n"},
		{"null key", small + "~: 1\n"},
		{"empty key", small + ": {vaults: []}\n"},
		{"verbatim merge tag on a key", small + "!<tag:yaml.org,2002:merge> unbekannt: {vaults: []}\n"},
		{"verbatim merge tag on a value", "vaults:\n  - name: beispiel.app.k8s-dev\n    items: !<tag:yaml.org,2002:merge> x\n"},
		{"merge tag through a TAG directive", "%TAG !y! tag:yaml.org,2002:\n---\n" + small + "!y!merge unbekannt: {vaults: []}\n"},
		{"null tag on a key", small + "!!null x: 1\n"},
		{"verbatim null tag on a key", small + "!<tag:yaml.org,2002:null> x: 1\n"},
		{"alias as a key", "vaults:\n  - name: &k beispiel.app.k8s-dev\n    items:\n      - name: datenbank-dev\n*k : 1\n"},
		{"value is a list", strings.Replace(small, marker, "["+marker+"]", 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			_, err := fake.Parse([]byte(tt.yaml))
			if d := time.Since(start); d > parseLimit {
				t.Errorf("Parse took %v", d)
			}
			if err == nil {
				t.Fatal("want error")
			}
			if strings.Contains(err.Error(), marker) {
				t.Fatal("value in error")
			}
		})
	}
}

// aliasLimit returns a file with 2000 vaults that share one list of 2000
// items through an alias. Without the alias limit of the decoder the
// file is valid; the decoder must stop at its limit.
func aliasLimit() string {
	var b strings.Builder
	b.WriteString("vaults:\n  - name: v0\n    items: &i [{name: i0}")
	for n := 1; n < 2000; n++ {
		fmt.Fprintf(&b, ", {name: i%d}", n)
	}
	b.WriteString("]\n")
	for n := 1; n < 2000; n++ {
		fmt.Fprintf(&b, "  - name: v%d\n    items: *i\n", n)
	}
	return b.String()
}
