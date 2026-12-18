// Command relay is the node a38-freigabe of the prototype: it joins one
// tailnet with tsnet and forwards port 80 to the stub on the loopback
// interface. The tests use only the invented tailnet of control_test.go.
//
// Build it with -tags ts_omit_logtail, so that it sends no logs.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"time"

	"tailscale.com/tsnet"
	"tailscale.com/types/logger"
)

func main() {
	control := flag.String("control", "", "URL of the control server (required)")
	dir := flag.String("dir", "", "directory for the state of the node (required)")
	stub := flag.String("stub", "127.0.0.1:8765", "address of the stub")
	out := flag.String("url-file", "", "write the URL of the node to this file")
	flag.Parse()
	if err := run(*control, *dir, *stub, *out); err != nil {
		fmt.Fprintln(os.Stderr, "relay:", err)
		os.Exit(1)
	}
}

func run(control, dir, stub, out string) error {
	if control == "" || dir == "" {
		return fmt.Errorf("-control and -dir are required")
	}
	// The key to join comes from TS_AUTHKEY and is never printed.
	s := &tsnet.Server{Dir: dir, ControlURL: control, Hostname: "a38-freigabe", AuthKey: os.Getenv("TS_AUTHKEY"),
		Logf: logger.Discard, UserLogf: logger.Discard}
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	st, err := s.Up(ctx)
	if err != nil {
		return err
	}
	ln, err := s.Listen("tcp", ":80")
	if err != nil {
		return err
	}
	url := "http://" + st.TailscaleIPs[0].String()
	fmt.Println("node a38-freigabe:", url)
	if out != "" {
		if err := os.WriteFile(out, []byte(url), 0o600); err != nil {
			return err
		}
	}
	for {
		c, err := ln.Accept()
		if err != nil {
			return err
		}
		go forward(c, stub)
	}
}

func forward(c net.Conn, stub string) {
	defer c.Close()
	up, err := net.Dial("tcp", stub)
	if err != nil {
		return
	}
	defer up.Close()
	go func() {
		_, _ = io.Copy(up, c)
		_ = up.(*net.TCPConn).CloseWrite()
	}()
	_, _ = io.Copy(c, up)
}
