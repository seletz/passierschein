package yamlstrict

import (
	"strings"
	"testing"
)

func TestCheckKeys(t *testing.T) {
	// T22 (part): a key that the decoder does not compare with the known
	// fields stops loading (D49). T51: the plain merge key "<<" passes;
	// the merge tag elsewhere, a merge value, an empty key and a null
	// key stop loading (D80). The message names the line and no
	// value.
	tests := []struct {
		name string
		yaml string
		// want is empty for a file without findings; otherwise each
		// part must be in the message.
		want []string
	}{
		{"plain file", "version: 1\ngrant:\n  lifetime: 4h\n", nil},
		{"plain merge key", "version: 1\ngrant:\n  <<: {lifetime: 30m}\n", nil},
		{"top-level plain merge key", "version: 1\n<<: {grant: {lifetime: 24h}}\n", nil},
		{"merge key as a section value", "version: 1\nvaults: <<\n", []string{"line 2:", "merge"}},
		{"merge key as a nested value", "version: 1\ngrant:\n  lifetime: <<\n", []string{"line 3:", "merge"}},
		{"merge key in a list", "version: 1\nvaults: [<<]\n", []string{"line 2:", "merge"}},
		{"merge tag on a value", "version: 1\ngrant: !!merge x\n", []string{"line 2:", "merge"}},
		{"merge tag on a key", "version: 1\n!!merge unbekannt: {grant: {lifetime: 24h}}\n", []string{"line 2:", "merge"}},
		{"merge tag on the merge key", "version: 1\n!!merge <<: {grant: {lifetime: 24h}}\n", []string{"line 2:", "merge"}},
		{"empty key", "version: 1\ngrant: {lifetime: 1h}\n: {grant: {lifetime: 24h}}\n", []string{"line 3:", "empty or null"}},
		{"tilde key", "version: 1\n~: 1\n", []string{"line 2:", "empty or null"}},
		{"null key", "version: 1\nnull: 1\n", []string{"line 2:", "empty or null"}},
		{"explicit empty key", "version: 1\n? \n: 1\n", []string{"empty or null"}},
		{"quoted empty key", "version: 1\n\"\": 1\n", []string{"line 2:", "empty or null"}},
		{"nested null key", "version: 1\ngrant:\n  ~: 4h\n", []string{"line 3:", "empty or null"}},
		{"list as a key", "version: 1\n? [a]\n: 1\n", []string{"line 2:", "single value"}},
		{"verbatim merge tag on a key", "version: 1\n!<tag:yaml.org,2002:merge> unbekannt: {grant: {lifetime: 24h}}\n", []string{"line 2:", "merge"}},
		{"verbatim merge tag on a value", "version: 1\ngrant: !<tag:yaml.org,2002:merge> x\n", []string{"line 2:", "merge"}},
		{"merge tag through a TAG directive", "%TAG !y! tag:yaml.org,2002:\n---\nversion: 1\n!y!merge unbekannt: {grant: {lifetime: 24h}}\n", []string{"line 4:", "merge"}},
		{"null tag on a key", "version: 1\n!!null x: 1\n", []string{"line 2:", "empty or null"}},
		{"verbatim null tag on a key", "version: 1\n!<tag:yaml.org,2002:null> x: 1\n", []string{"line 2:", "empty or null"}},
		{"null tag through a TAG directive", "%TAG !y! tag:yaml.org,2002:\n---\nversion: 1\n!y!null x: 1\n", []string{"line 4:", "empty or null"}},
		{"alias as a key", "a: &k x\n*k : 1\n", []string{"line 2:", "single value"}},
		{"two findings", "~: 1\nvaults: <<\n", []string{"line 1:", "line 2:"}},
		{"not YAML", "version: [1\n", nil},
		{"alias is not followed", "a: &x [<<]\nb: *x\n", []string{"line 1:"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckKeys([]byte(tt.yaml))
			if tt.want == nil {
				if err != nil {
					t.Fatalf("CheckKeys = %v, want no error", err)
				}
				return
			}
			if err == nil {
				t.Fatal("CheckKeys accepted the file")
			}
			for _, w := range tt.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error = %q, want it to contain %q", err, w)
				}
			}
		})
	}
}

func TestCheckKeysFindingsOnOwnLines(t *testing.T) {
	// T22 (part): each finding stands on its own line (D49).
	err := CheckKeys([]byte("~: 1\nnull: 2\n"))
	if err == nil {
		t.Fatal("CheckKeys accepted the file")
	}
	if got := strings.Count(err.Error(), "\n") + 1; got != 2 {
		t.Errorf("lines = %d, want 2: %q", got, err)
	}
}
