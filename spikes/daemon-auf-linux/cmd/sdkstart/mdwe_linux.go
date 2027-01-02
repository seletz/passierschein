package main

import (
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

// denyWriteExecute sets the kernel flag that systemd sets for
// MemoryDenyWriteExecute=yes.
func denyWriteExecute() error {
	return unix.Prctl(unix.PR_SET_MDWE, unix.PR_MDWE_REFUSE_EXEC_GAIN, 0, 0, 0)
}

func peakMemory() string {
	b, _ := os.ReadFile("/proc/self/status")
	for line := range strings.Lines(string(b)) {
		if v, ok := strings.CutPrefix(line, "VmHWM:"); ok {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}
