package doctor

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/seletz/passierschein/internal/config"
	"github.com/seletz/passierschein/internal/policy"
)

// environmentCheck shows the delivery ways, the grant lifetime and the
// binding of each environment (D66). The values are the effective terms
// ([policy.Effective]): the configuration file with the fixed rules. A
// value of the file that a fixed rule changes is named. Each line is OK:
// the configuration check has rejected a wrong value before.
//
// The values come from the configuration file, not from the daemon. The
// daemon reads the file only at its start. A first line says that.
type environmentCheck struct{}

func (environmentCheck) Name() string { return "environment" }

func (c environmentCheck) Run(_ context.Context, st *State) []Result {
	if st.Config == nil {
		return []Result{note(c.Name(), "not shown: the configuration file does not load")}
	}
	out := []Result{note(c.Name(), "the values of the configuration file with the fixed rules; the daemon reads the file only at its start, so restart it (a38 serve) after a change")}
	for _, e := range config.Environments() {
		file := st.Config.Policy(e)
		eff := policy.Effective(st.Config, e)
		lifetime := eff.GrantLifetime.String()
		if eff.GrantLifetime == 0 {
			lifetime += " (each command needs an approval)"
		}
		out = append(out, ok(c.Name(), "%s: delivery %s; grant lifetime %s; binding %s%s",
			e, config.FormatDelivery(eff.Delivery), lifetime, eff.Binding, fileDiff(e, file, eff)))
	}
	return out
}

// fileDiff names the values of the file that a fixed rule changes, or
// returns "".
func fileDiff(env config.Environment, file, eff config.EnvironmentPolicy) string {
	var parts []string
	if !slices.Equal(file.Delivery, eff.Delivery) {
		parts = append(parts, "delivery "+config.FormatDelivery(file.Delivery))
	}
	if file.GrantLifetime != eff.GrantLifetime {
		parts = append(parts, "grant lifetime "+file.GrantLifetime.String())
	}
	if file.Binding != eff.Binding {
		parts = append(parts, "binding "+string(file.Binding))
	}
	if len(parts) == 0 {
		return ""
	}
	rule := "fixed rule of the lifetime 0, D76"
	if env == config.EnvProd {
		rule = "fixed rule of prod, D63"
	}
	return fmt.Sprintf("; the file sets %s (%s)", strings.Join(parts, " and "), rule)
}
