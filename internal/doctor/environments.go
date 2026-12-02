package doctor

import (
	"context"

	"github.com/seletz/passierschein/internal/config"
)

// environmentCheck shows the delivery ways, the grant lifetime and the
// binding of each environment (D66). It reads the loaded configuration
// only. Each line is OK: the configuration check has rejected a wrong
// value before.
type environmentCheck struct{}

func (environmentCheck) Name() string { return "environment" }

func (c environmentCheck) Run(_ context.Context, st *State) []Result {
	if st.Config == nil {
		return nil
	}
	out := make([]Result, 0, len(config.Environments()))
	for _, e := range config.Environments() {
		p := st.Config.Policy(e)
		out = append(out, ok(c.Name(), "%s: delivery %s; grant lifetime %s; binding %s",
			e, config.FormatDelivery(p.Delivery), lifetimeText(p.GrantLifetime.String(), p.GrantLifetime == 0), p.Binding))
	}
	return out
}

// lifetimeText adds the meaning of the lifetime 0 (D63, D76).
func lifetimeText(s string, once bool) string {
	if once {
		return s + " (each command needs an approval)"
	}
	return s
}
