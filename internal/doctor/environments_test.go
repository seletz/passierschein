package doctor

import (
	"context"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/config"
)

func TestEnvironmentCheck(t *testing.T) {
	// T37 (display of D66, G50) and D76: a38 doctor shows the effective
	// delivery ways, grant lifetime and binding of each environment, marks
	// them as values of the configuration file and names a value of the
	// file that a fixed rule changes.
	tests := []struct {
		name string
		yaml string
		want []string
	}{
		{"defaults", "version: 1\n", []string{
			"dev: delivery mcp, exec; grant lifetime 4h0m0s; binding none",
			"test: delivery exec; grant lifetime 30m0s; binding program",
			"prod: delivery none (off); grant lifetime 0s (each command needs an approval); binding command",
		}},
		{"prod on, test once", "version: 1\nenvironments:\n  test:\n    grant_lifetime: 0s\n  prod:\n    delivery: [exec]\n", []string{
			"dev: delivery mcp, exec; grant lifetime 4h0m0s; binding none",
			"test: delivery exec; grant lifetime 0s (each command needs an approval); binding command; the file sets binding program (fixed rule of the lifetime 0, D76)",
			"prod: delivery exec; grant lifetime 0s (each command needs an approval); binding command",
		}},
		{"dev once", "version: 1\nenvironments:\n  dev:\n    grant_lifetime: 0s\n", []string{
			"dev: delivery exec; grant lifetime 0s (each command needs an approval); binding command; the file sets delivery mcp, exec and binding none (fixed rule of the lifetime 0, D76)",
		}},
		{"deprecated key", "version: 1\ngrant:\n  lifetime: 2h\n", []string{
			"dev: delivery mcp, exec; grant lifetime 2h0m0s; binding none",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.Parse([]byte(tt.yaml))
			if err != nil {
				t.Fatal(err)
			}
			res := environmentCheck{}.Run(context.Background(), &State{Config: cfg})
			if len(res) != 4 {
				t.Fatalf("results = %+v, want 4", res)
			}
			if !res[0].OK || !res[0].Note || !strings.Contains(res[0].Detail, "configuration file") || !strings.Contains(res[0].Detail, "only at its start") {
				t.Errorf("first line does not mark the file state: %+v", res[0])
			}
			for i, w := range tt.want {
				r := res[i+1]
				if !r.OK || r.Note || r.Check != "environment" || r.Detail != w {
					t.Errorf("result %d = %+v,\nwant detail %q", i+1, r, w)
				}
			}
		})
	}
}

func TestEnvironmentCheckWithoutConfiguration(t *testing.T) {
	// T37 (display of D66, G50): without a loaded configuration the check
	// says why it shows no values; the configuration check has the finding.
	res := environmentCheck{}.Run(context.Background(), &State{})
	if len(res) != 1 || !res[0].OK || !res[0].Note || !strings.Contains(res[0].Detail, "the configuration file does not load") {
		t.Errorf("results = %+v", res)
	}
}

func TestEnvironmentCheckInRun(t *testing.T) {
	// T37 (display of D66, G50): the lines follow the configuration check.
	cfg, err := config.Parse([]byte("version: 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	rep := Report{OK: true}
	st := &State{}
	for _, c := range Checks(fakeConfigEnv{cfg: cfg})[:2] {
		rep.Results = append(rep.Results, c.Run(context.Background(), st)...)
	}
	Render(&b, rep)
	if !strings.Contains(b.String(), "OK       environment        dev: delivery mcp, exec;") {
		t.Errorf("output:\n%s", b.String())
	}
}
