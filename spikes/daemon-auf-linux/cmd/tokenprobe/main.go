//go:build linux

// Command tokenprobe shows who can read a token on Linux (issue 204). It is
// throwaway code. The token is an invented text and never a real one.
//
//	tokenprobe hold [-nodump] [-file PATH]   hold the token in memory; from PATH, else from stdin
//	tokenprobe attack PID [PATH...]          search the memory and the environment of PID and the files for the marker
//
// The program never prints what it finds, only whether it finds it.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

func main() {
	if len(os.Args) < 2 {
		os.Exit(2)
	}
	switch os.Args[1] {
	case "hold":
		hold(os.Args[2:])
	case "attack":
		attack(os.Args[2], os.Args[3:])
	}
}

func hold(args []string) {
	fs := flag.NewFlagSet("hold", flag.ExitOnError)
	nodump := fs.Bool("nodump", false, "PR_SET_DUMPABLE 0 and mlockall")
	file := fs.String("file", "", "token file")
	_ = fs.Parse(args)
	if *nodump {
		if err := unix.Prctl(unix.PR_SET_DUMPABLE, 0, 0, 0, 0); err != nil {
			fmt.Println("PR_SET_DUMPABLE:", err)
		}
		if err := unix.Mlockall(unix.MCL_CURRENT); err != nil {
			fmt.Println("mlockall:", err)
		}
	}
	var token []byte
	var err error
	if *file != "" {
		token, err = os.ReadFile(*file)
	} else {
		token, err = io.ReadAll(os.Stdin)
	}
	if err != nil {
		fmt.Println("read the token:", err)
		os.Exit(1)
	}
	fmt.Printf("holding %t, uid %d, pid %d\n", len(token) > 0, os.Getuid(), os.Getpid())
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	<-stop
	fmt.Println("stopped", len(token) > 0)
}

// marker returns the start of the invented token. It is built at run time,
// so that the binary itself does not contain it.
func marker() []byte { return []byte(strings.Join([]string{"ops", "beispiel", "kein", "token"}, "_")) }

func attack(pid string, files []string) {
	fmt.Printf("attacker uid %d\n", os.Getuid())
	fmt.Printf("  %-34s %s\n", "memory of the daemon", searchMemory(pid))
	fmt.Printf("  %-34s %s\n", "environment of the daemon", searchFile("/proc/"+pid+"/environ"))
	for _, f := range files {
		fmt.Printf("  %-34s %s\n", f, searchFile(f))
	}
}

func searchFile(path string) string {
	b, err := os.ReadFile(path)
	switch {
	case err != nil:
		return "refused: " + cause(err)
	case bytes.Contains(b, marker()):
		return "TOKEN READ"
	}
	return "readable, no token in it"
}

func cause(err error) string {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno.Error()
	}
	return err.Error()
}

func searchMemory(pid string) string {
	maps, err := os.Open("/proc/" + pid + "/maps")
	if err != nil {
		return "refused: " + cause(err)
	}
	defer maps.Close()
	mem, err := os.Open("/proc/" + pid + "/mem")
	if err != nil {
		return "refused: " + cause(err)
	}
	defer mem.Close()
	lines := bufio.NewScanner(maps)
	for lines.Scan() {
		f := strings.Fields(lines.Text())
		if len(f) < 2 || !strings.HasPrefix(f[1], "rw") {
			continue
		}
		lo, hi, _ := strings.Cut(f[0], "-")
		from, _ := strconv.ParseInt(lo, 16, 64)
		to, _ := strconv.ParseInt(hi, 16, 64)
		const block = 1 << 20
		buf := make([]byte, block+64)
		for at := from; at < to; at += block {
			n, _ := mem.ReadAt(buf[:min(int64(len(buf)), to-at)], at)
			if bytes.Contains(buf[:n], marker()) {
				return "TOKEN READ"
			}
		}
	}
	return "readable, no token found"
}
