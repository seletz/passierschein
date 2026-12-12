// Command sizeprobe links tsnet with Listen and WhoIs so that the binary
// size and the dependency list can be measured. It never joins a tailnet:
// it exits before Up unless -run is given, and the spike never gives it.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"tailscale.com/tsnet"
)

func main() {
	run := flag.Bool("run", false, "start the node (never used in the spike)")
	flag.Parse()
	s := &tsnet.Server{Hostname: "a38", AdvertiseTags: []string{"tag:a38"}, Ephemeral: true}
	if !*run {
		fmt.Println("sizeprobe: not started")
		return
	}
	defer s.Close()
	ln, err := s.Listen("tcp", ":8438")
	if err != nil {
		os.Exit(1)
	}
	lc, _ := s.LocalClient()
	c, _ := ln.Accept()
	_, _ = lc.WhoIs(context.Background(), c.RemoteAddr().String())
}
