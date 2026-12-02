package config

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// parseLimit is the longest time that a function can use for a file that
// it rejects. The limit only finds a parser that expands aliases without
// an end. It is large because the race detector on a slow CI runner makes
// the file at the alias limit take seconds.
const parseLimit = 30 * time.Second

// TestParseYAMLRejects pins how the YAML parser treats input that a
// strict configuration loader must refuse.
func TestParseYAMLRejects(t *testing.T) {
	// T22 (part): the daemon does not start with a file that is not
	// valid for the format (D49). T51 (part): every merge form except the
	// plain key "<<" stops loading (D80). The cases pin the behaviour of the YAML
	// library: duplicate keys, aliases, YAML 1.1 forms, tags.
	setHome(t)
	tests := []struct {
		name     string
		yaml     string
		wantText string
	}{
		{"duplicate top-level key", "version: 1\nversion: 1\n", "already defined"},
		{"duplicate nested key", minimal + "grant:\n  lifetime: 4h\n  lifetime: 30m\n", "already defined"},
		{"duplicate key in a vault", minimal + privat + "vaults:\n  - name: beispiel.app.k8s-dev\n    environment: dev\n    environment: prod\n    account: privat\n", "already defined"},
		{"duplicate key in a flow mapping", minimal + privat + "vaults:\n  - {name: beispiel.app.k8s-dev, environment: dev, environment: prod, account: privat}\n", "already defined"},
		{"alias as a scalar value", minimal + "grant:\n  lifetime: &l 30m\nbundle:\n  window: *l\n", "bundle.window"},
		{"alias as the version", "session_name:\n  max_length: &v 1\nversion: *v\n", "version: the value must be 1"},
		{"alias bomb at the alias limit", aliasLimit(), "excessive aliasing"},

		// The YAML library v4 accepts these files without an error; the
		// key check rejects them. A null key was also accepted by v3.
		{"merge key as the vault list", minimal + "vaults: <<\n", "line 2: a merge key"},
		{"merge key as the grant section", minimal + "grant: <<\n", "line 2: a merge key"},
		{"merge key as the project list", minimal + "projects: <<\n", "line 2: a merge key"},
		{"merge key as the environments section", minimal + "environments: <<\n", "line 2: a merge key"},
		{"merge tag on a section value", minimal + "grant: !!merge x\n", "line 2: a merge key"},
		{"merge tag on an unknown key", minimal + "!!merge unbekannt: {grant: {lifetime: 24h}}\n", "line 2: the merge tag"},
		{"merge tag on the merge key", minimal + "!!merge <<: {grant: {lifetime: 24h}}\n", "line 2: the merge tag"},
		{"empty key", minimal + "grant: {lifetime: 1h}\n: {grant: {lifetime: 24h}}\n", "line 3: a key is empty or null"},
		{"tilde key", minimal + "~: 1\n", "line 2: a key is empty or null"},
		{"null key", minimal + "null: 1\n", "line 2: a key is empty or null"},
		{"explicit empty key", minimal + "? \n: 1\n", "a key is empty or null"},
		{"verbatim merge tag on a key", minimal + "!<tag:yaml.org,2002:merge> unbekannt: {grant: {lifetime: 24h}}\n", "line 2: the merge tag"},
		{"verbatim merge tag on a value", minimal + "grant: !<tag:yaml.org,2002:merge> x\n", "line 2: a merge key"},
		{"merge tag through a TAG directive", "%TAG !y! tag:yaml.org,2002:\n---\n" + minimal + "!y!merge unbekannt: {grant: {lifetime: 24h}}\n", "line 4: the merge tag"},
		// The decoder rejects these before the key check.
		{"null tag on a key", minimal + "!!null x: 1\n", "as a !!null"},
		{"verbatim null tag on a key", minimal + "!<tag:yaml.org,2002:null> x: 1\n", "as a !!null"},
		{"alias as a key", minimal + "session_name:\n  max_length: &k 20\n*k : 1\n", "line 4: field 20 not found"},
		{"version yes", "version: yes\n", "version"},
		{"version true", "version: true\n", "version"},
		{"version as a string", "version: \"1\"\n", "version"},
		{"version with a str tag", "version: !!str 1\n", "version"},
		{"version 1.0", "version: 1.0\n", "version"},
		{"version octal 0o1", "version: 0o1\n", "version"},
		{"version hex 0x1", "version: 0x1\n", "version"},
		{"max_entries octal 0o10", minimal + "bundle:\n  max_entries: 0o10\n", "bundle.max_entries"},
		{"max_entries hex", minimal + "bundle:\n  max_entries: 0xA\n", "bundle.max_entries"},
		{"max_entries with underscore", minimal + "bundle:\n  max_entries: 1_0\n", "bundle.max_entries"},
		{"max_entries float", minimal + "bundle:\n  max_entries: 1e1\n", "bundle.max_entries"},
		{"max_entries yes", minimal + "bundle:\n  max_entries: yes\n", "bundle.max_entries"},
		{"environment yes", minimal + privat + "vaults:\n  - {name: beispiel.app.k8s-dev, environment: yes, account: privat}\n", `"beispiel.app.k8s-dev"`},
		{"environment on", minimal + privat + "vaults:\n  - {name: beispiel.app.k8s-dev, environment: on, account: privat}\n", `"beispiel.app.k8s-dev"`},
		{"tab indentation", "version: 1\ngrant:\n\tlifetime: 4h\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			cfg, err := Parse([]byte(tt.yaml))
			if d := time.Since(start); d > parseLimit {
				t.Errorf("Parse took %v", d)
			}
			if err == nil {
				t.Fatalf("Parse accepted the configuration: %+v", cfg)
			}
			if !strings.Contains(err.Error(), tt.wantText) {
				t.Errorf("error = %q, want it to contain %q", err, tt.wantText)
			}
		})
	}
}

// aliasLimit returns a file with 2000 projects that share one list of
// 2000 paths through an alias. The decoder must stop at its alias limit.
func aliasLimit() string {
	var b strings.Builder
	b.WriteString(minimal + "projects:\n  - name: p0\n    paths: &p [" + strings.Repeat("/a, ", 1999) + "/a]\n")
	for i := 1; i < 2000; i++ {
		fmt.Fprintf(&b, "  - name: p%d\n    paths: *p\n", i)
	}
	return b.String()
}

// topBomb returns n levels of a "billion laughs" alias bomb as top-level
// keys a1 to an, each with nine references to the level below.
func topBomb(n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		d := string(rune('0' + i))
		b.WriteString("a" + d + ": &a" + d + " [")
		for j := 0; j < 9; j++ {
			if j > 0 {
				b.WriteString(", ")
			}
			b.WriteString("*a" + string(rune('0'+i-1)))
		}
		b.WriteString("]\n")
	}
	return b.String()
}

// TestParseYAMLAccepts pins YAML forms that the loader accepts today, and
// the value it reads from them.
func TestParseYAMLAccepts(t *testing.T) {
	// T22 (part): YAML 1.1 words are text, not booleans, where the format
	// wants text; an integer is decimal.
	setHome(t)
	tests := []struct {
		name  string
		yaml  string
		check func(t *testing.T, c *Config)
	}{
		{"vault name yes", minimal + privat + "vaults:\n  - {name: yes, environment: dev, account: privat}\n", func(t *testing.T, c *Config) {
			if len(c.Vaults) != 1 || c.Vaults[0].Name != "yes" {
				t.Errorf("vaults = %+v, want the name \"yes\"", c.Vaults)
			}
		}},
		{"vault name on", minimal + privat + "vaults:\n  - {name: on, environment: dev, account: privat}\n", func(t *testing.T, c *Config) {
			if len(c.Vaults) != 1 || c.Vaults[0].Name != "on" {
				t.Errorf("vaults = %+v, want the name \"on\"", c.Vaults)
			}
		}},
		{"vault name true", minimal + privat + "vaults:\n  - {name: true, environment: dev, account: privat}\n", func(t *testing.T, c *Config) {
			if len(c.Vaults) != 1 || c.Vaults[0].Name != "true" {
				t.Errorf("vaults = %+v, want the name \"true\"", c.Vaults)
			}
		}},
		{"max_entries 010 is decimal", minimal + "bundle:\n  max_entries: 010\n", func(t *testing.T, c *Config) {
			if c.Bundle.MaxEntries != 10 {
				t.Errorf("max_entries = %d, want 10", c.Bundle.MaxEntries)
			}
		}},
		{"max_entries +5", minimal + "bundle:\n  max_entries: +5\n", func(t *testing.T, c *Config) {
			if c.Bundle.MaxEntries != 5 {
				t.Errorf("max_entries = %d, want 5", c.Bundle.MaxEntries)
			}
		}},
		{"alias for a vault list in a project", minimal + privat + "vaults:\n  - {name: &v beispiel.app.k8s-dev, environment: dev, account: privat}\nprojects:\n  - {name: beispielprojekt, paths: [/home/beispiel/a], vaults: [*v]}\n", func(t *testing.T, c *Config) {
			if len(c.Projects) != 1 || len(c.Projects[0].Vaults) != 1 || c.Projects[0].Vaults[0] != "beispiel.app.k8s-dev" {
				t.Errorf("projects = %+v", c.Projects)
			}
		}},
		// T51: the plain merge key "<<" in a section is valid (D80).
		{"merge key in a section", minimal + "grant:\n  <<: {lifetime: 30m}\n", func(t *testing.T, c *Config) {
			if c.Grant.Lifetime != 30*time.Minute {
				t.Errorf("grant.lifetime = %v, want 30m", c.Grant.Lifetime)
			}
		}},
		{"version 01 is 1", "version: 01\n", func(t *testing.T, c *Config) {}},
		{"document start and end markers", "---\nversion: 1\n...\n", func(t *testing.T, c *Config) {}},
		{"comment only after the document", "version: 1\n# comment\n", func(t *testing.T, c *Config) {}},
		// T51: the plain merge key "<<" at the top level sets keys of
		// other sections (D80). v3 accepted it too.
		{"top-level plain merge key", minimal + "<<: {grant: {lifetime: 24h}}\n", func(t *testing.T, c *Config) {
			if c.Grant.Lifetime != 24*time.Hour {
				t.Errorf("grant.lifetime = %v, want 24h", c.Grant.Lifetime)
			}
		}},
		// v4 accepts these files and v3 did not. They follow YAML 1.2
		// and change no value; the loader accepts them.
		{"line with only a tab", minimal + "\t\ngrant: {lifetime: 1h}\n", func(t *testing.T, c *Config) {
			if c.Grant.Lifetime != time.Hour {
				t.Errorf("grant.lifetime = %v, want 1h", c.Grant.Lifetime)
			}
		}},
		{"document end marker before the document", "...\nversion: 1\n", func(t *testing.T, c *Config) {}},
		{"anchor name with a slash", minimal + "grant: {lifetime: &a/b 1h}\n", func(t *testing.T, c *Config) {
			if c.Grant.Lifetime != time.Hour {
				t.Errorf("grant.lifetime = %v, want 1h", c.Grant.Lifetime)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Parse([]byte(tt.yaml))
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			tt.check(t, cfg)
		})
	}
}

// TestQuote pins the YAML text that "a38 config" writes for a value.
func TestQuote(t *testing.T) {
	// T22 (part): a38 config writes a value so that Parse reads the same
	// text (D55); the quoting must not change between library versions.
	tests := []struct{ in, want string }{
		{"beispiel.app.k8s-dev", "beispiel.app.k8s-dev"},
		{"/home/beispiel/develop/beispielprojekt", "/home/beispiel/develop/beispielprojekt"},
		{"~/develop/beispielprojekt__worktrees/", "~/develop/beispielprojekt__worktrees/"},
		{"datenbank-dev", "datenbank-dev"},
		{"", `""`},
		{"yes", `"yes"`},
		{"no", `"no"`},
		{"on", `"on"`},
		{"off", `"off"`},
		{"true", `"true"`},
		{"null", `"null"`},
		{"~", `"~"`},
		{"010", `"010"`},
		{"0o10", `"0o10"`},
		{"1e3", `"1e3"`},
		{"30m", "30m"},
		{"a: b", `'a: b'`},
		{"#kommentar", `'#kommentar'`},
		{" leer", `' leer'`},
		{"it's", "it's"},
		{"tab\tin", `"tab\tin"`},
		{"mit ü", "mit ü"},
		{"- item", `'- item'`},
		{"*alias", `'*alias'`},
		{"&anker", `'&anker'`},
	}
	for _, tt := range tests {
		if got := quote(tt.in); got != tt.want {
			t.Errorf("quote(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
}

// TestEditYAMLRejects pins that "a38 config" refuses a file with a
// duplicate key or an alias bomb, and that it is fast.
func TestEditYAMLRejects(t *testing.T) {
	// T22 (part): a file that does not load is not changed (D55).
	tests := []struct {
		name string
		src  string
	}{
		{"duplicate top-level key", commented + "version: 1\n"},
		{"duplicate key in a vault", strings.Replace(commented, "    environment: dev\n", "    environment: dev\n    environment: prod\n", 1)},
		{"alias bomb at the alias limit", aliasLimit()},
		{"null key", commented + "~: 1\n"},
		{"merge key as a section value", strings.Replace(commented, "grant:\n  lifetime: 4h # long enough\n", "grant: <<\n", 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			_, err := AddVault([]byte(tt.src), "datenbank-dev", EnvTest, "privat")
			if d := time.Since(start); d > parseLimit {
				t.Errorf("AddVault took %v", d)
			}
			if err == nil {
				t.Fatal("AddVault changed a file that does not load")
			}
		})
	}
}

// TestInspectYAML pins how Inspect reads keys from unusual YAML.
func TestInspectYAML(t *testing.T) {
	// T22 (part): Inspect does not expand an alias bomb and reports
	// duplicate keys as today.
	tests := []struct {
		name    string
		src     string
		wantErr bool
		present []string
	}{
		{"alias bomb", minimal + "a0: &a0 [x, x, x, x, x, x, x, x, x]\n" + topBomb(8), false, []string{"version", "a8"}},
		{"duplicate key", minimal + "grant:\n  lifetime: 4h\n  lifetime: 30m\n", true, nil},
		{"merge key", minimal + "grant:\n  <<: {lifetime: 30m}\n", false, []string{"grant.<<"}},
		{"alias bomb at the alias limit", aliasLimit(), true, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			in, err := Inspect([]byte(tt.src))
			if d := time.Since(start); d > parseLimit {
				t.Errorf("Inspect took %v", d)
			}
			if (err != nil) != tt.wantErr {
				t.Fatalf("Inspect error = %v, want error %v", err, tt.wantErr)
			}
			for _, k := range tt.present {
				if !in.Present[k] {
					t.Errorf("Present[%q] = false, keys = %v", k, in.Present)
				}
			}
		})
	}
}

// TestParseYAMLFindingsOnOwnLines pins that each finding of the YAML
// decoder stands on its own line, as the doc comment of Parse says.
func TestParseYAMLFindingsOnOwnLines(t *testing.T) {
	// T22 (part): the error message names each finding (D49).
	setHome(t)
	_, err := Parse([]byte(minimal + "foo: 1\nbar: 2\nvaults: 5\n"))
	if err == nil {
		t.Fatal("Parse accepted the configuration")
	}
	lines := strings.Split(err.Error(), "\n")
	for _, want := range []string{"line 2: field foo not found", "line 3: field bar not found", "line 4: cannot"} {
		found := false
		for _, l := range lines {
			if strings.HasPrefix(strings.TrimSpace(l), want) {
				found = true
			}
		}
		if !found {
			t.Errorf("no line starts with %q in %q", want, err)
		}
	}
}

// TestInspectFindingsOnOwnLines pins that Inspect also puts each finding
// of the decoder on its own line.
func TestInspectFindingsOnOwnLines(t *testing.T) {
	// T22 (part): the error message names each finding (D49).
	_, err := Inspect([]byte(minimal + "vaults: 5\nprojects: 5\n"))
	if err == nil {
		t.Fatal("Inspect accepted the file")
	}
	lines := strings.Split(err.Error(), "\n")
	for _, want := range []string{"line 2: cannot", "line 3: cannot"} {
		found := false
		for _, l := range lines {
			if strings.HasPrefix(strings.TrimSpace(l), want) {
				found = true
			}
		}
		if !found {
			t.Errorf("no line starts with %q in %q", want, err)
		}
	}
}
