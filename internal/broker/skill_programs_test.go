package broker

import (
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/skill"
)

// T41 (part): the skill names each program without a statement (D63), so
// that the text and the list of the broker stay equal.
func TestSkillNamesProgramsWithoutStatement(t *testing.T) {
	for program := range programsWithoutStatement {
		if !strings.Contains(skill.Text(), "`"+program+"`") {
			t.Errorf("the skill does not name the program %q", program)
		}
	}
}
