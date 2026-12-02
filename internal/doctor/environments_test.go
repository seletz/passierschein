package doctor

import (
	"context"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/config"
)

func TestEnvironmentCheck(t *testing.T) {
	// T37 (display of D66, G50): a38 doctor shows the delivery ways, the
	// grant lifetime and the binding of each environment.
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
			"test: delivery exec; grant lifetime 0s (each command needs an approval); binding program",
			"prod: delivery exec; grant lifetime 0s (each command needs an approval); binding command",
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
			if len(res) != 3 {
				t.Fatalf("results = %+v, want 3", res)
			}
			for i, w := range tt.want {
				if !res[i].OK || res[i].Note || res[i].Check != "environment" || res[i].Detail != w {
					t.Errorf("result %d = %+v, want detail %q", i, res[i], w)
				}
			}
		})
	}
	if res := (environmentCheck{}).Run(context.Background(), &State{}); res != nil {
		t.Errorf("without configuration: %+v", res)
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
