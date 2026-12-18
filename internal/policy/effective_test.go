package policy

import (
	"strings"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/config"
)

func TestEffective(t *testing.T) {
	// T36, T37 (display of D66, G50) and D76: the effective terms of an
	// environment. The lifetime 0 removes the way mcp and gives the binding
	// command in each environment; prod has the lifetime 0.
	tests := []struct {
		name string
		yaml string
		env  config.Environment
		want config.EnvironmentPolicy
	}{
		{"dev default", "version: 1\n", config.EnvDev,
			config.EnvironmentPolicy{Delivery: []config.Delivery{config.DeliveryMCP, config.DeliveryExec}, GrantLifetime: 4 * time.Hour, Binding: config.BindingNone}},
		{"test default", "version: 1\n", config.EnvTest,
			config.EnvironmentPolicy{Delivery: []config.Delivery{config.DeliveryExec}, GrantLifetime: 30 * time.Minute, Binding: config.BindingProgram}},
		{"prod default", "version: 1\n", config.EnvProd,
			config.EnvironmentPolicy{Delivery: []config.Delivery{}, GrantLifetime: 0, Binding: config.BindingCommand}},
		{"dev lifetime 0", "version: 1\nenvironments:\n  dev:\n    grant_lifetime: 0s\n", config.EnvDev,
			config.EnvironmentPolicy{Delivery: []config.Delivery{config.DeliveryExec}, GrantLifetime: 0, Binding: config.BindingCommand}},
		{"dev lifetime 0 only mcp", "version: 1\nenvironments:\n  dev:\n    grant_lifetime: 0s\n    delivery: [mcp]\n", config.EnvDev,
			config.EnvironmentPolicy{Delivery: []config.Delivery{}, GrantLifetime: 0, Binding: config.BindingCommand}},
		{"test lifetime 0", "version: 1\nenvironments:\n  test:\n    grant_lifetime: 0s\n", config.EnvTest,
			config.EnvironmentPolicy{Delivery: []config.Delivery{config.DeliveryExec}, GrantLifetime: 0, Binding: config.BindingCommand}},
		{"prod on", "version: 1\nenvironments:\n  prod:\n    delivery: [exec]\n", config.EnvProd,
			config.EnvironmentPolicy{Delivery: []config.Delivery{config.DeliveryExec}, GrantLifetime: 0, Binding: config.BindingCommand}},
		{"unknown environment", "version: 1\n", config.Environment("staging"),
			config.EnvironmentPolicy{Delivery: []config.Delivery{}, GrantLifetime: 0, Binding: config.BindingCommand}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.Parse([]byte(tt.yaml))
			if err != nil {
				t.Fatal(err)
			}
			got := Effective(cfg, tt.env)
			if config.FormatDelivery(got.Delivery) != config.FormatDelivery(tt.want.Delivery) || got.GrantLifetime != tt.want.GrantLifetime || got.Binding != tt.want.Binding {
				t.Errorf("Effective = %+v, want %+v", got, tt.want)
			}
			// The rule of the ways is the same function: each way that
			// Effective names passes allowsAll, each other way does not.
			for _, way := range []config.Delivery{config.DeliveryMCP, config.DeliveryExec} {
				in := strings.Contains(config.FormatDelivery(got.Delivery), string(way))
				if allowsAll(cfg, []config.Environment{tt.env}, way) != in {
					t.Errorf("allowsAll(%s) = %v, Effective names it: %v", way, !in, in)
				}
			}
		})
	}
}
