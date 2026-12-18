// Command uiwelten is throwaway code of the spike for issue 183: variants
// of a38 tui and a38 doctor for worlds (tailnets) and their VMs. It shows
// static screens with invented data. It is not production code.
//
// Usage: go run . --screen 1a   (screens: 1a 1b 1b-detail 1c 2a 2a-confirm
// 2b 2c 3a 3a-remove 3b 3b-remove 4a 4b). Press q to quit.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
)

func main() {
	screen := flag.String("screen", "1a", "screen to show")
	flag.Parse()
	switch *screen {
	case "4a":
		doctorCompact(os.Stdout)
		return
	case "4b":
		doctorBlock(os.Stdout)
		return
	}
	var opts []tea.ProgramOption
	if os.Getenv("NO_COLOR") != "" {
		opts = append(opts, tea.WithColorProfile(colorprofile.Ascii))
	}
	if _, err := tea.NewProgram(newModel(*screen), opts...).Run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "uiwelten: %v\n", err)
		os.Exit(1)
	}
}
