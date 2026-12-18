// Command sdk-sitzung shows what a client of the 1Password SDK does after
// its connection is lost (issue 198). It is throwaway code. It opens no
// socket and reads no token: a fake transport plays the server.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	sdk "github.com/1password/onepassword-sdk-go"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "two" {
		twoClients()
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "accounts" {
		accounts(os.Args[2])
		return
	}
	if len(os.Args) == 3 {
		scenario(os.Args[1], os.Args[2] == "new")
		return
	}
	// The core of the SDK is global in a process, so each scenario has its
	// own process. They run side by side.
	fmt.Printf("%-10s %-12s %-34s %s\n", "LOSS", "THEN", "ERROR OF THE LOST CALL", "NEXT CALL")
	var results []chan string
	slots := make(chan struct{}, 4)
	for _, fault := range []string{"none", faultRequest, faultRefresh, faultHang, faultKeysets} {
		for _, client := range []string{"same", "new"} {
			res := make(chan string, 1)
			results = append(results, res)
			go func() {
				slots <- struct{}{}
				defer func() { <-slots }()
				out, err := exec.Command(os.Args[0], fault, client).CombinedOutput() // #nosec G204 G702 -- the program starts itself
				line, _, _ := strings.Cut(string(out), "\n")
				if err != nil {
					line = fmt.Sprintf("%s %s: %v: %s", fault, client, err, line)
				}
				res <- line
			}()
		}
	}
	for _, res := range results {
		fmt.Println(<-res)
	}
}

func scenario(fault string, newClient bool) {
	srv := &server{}
	http.DefaultTransport = srv
	http.DefaultClient = &http.Client{Transport: srv}
	c := connect()
	lost, then := "-", "same client"
	if fault != "none" {
		srv.fault = fault
		lost = verdict(list(c, time.Second))
	}
	srv.fault = faultNone
	if newClient {
		c, then = connect(), "new client"
	}
	fmt.Printf("%-10s %-12s %-34s %s\n", fault, then, lost, verdict(list(c, 5*time.Second)))
}

// twoClients measures if a hanging call of one client delays a call of
// another client. The limit of the hanging call is 3 s; the other call
// starts 0.5 s later.
func twoClients() {
	srv := &server{}
	http.DefaultTransport = srv
	http.DefaultClient = &http.Client{Transport: srv}
	// The keyset of the fake account is missing, so a client serves only
	// one complete call. The control has its own client.
	control := connect()
	alone := time.Now()
	_ = list(control, 10*time.Second)
	fmt.Printf("other client alone: %.1f s\n", time.Since(alone).Seconds())
	hanging, other := connect(), connect()
	srv.hangNext.Store(true)
	done := make(chan struct{})
	go func() { _ = list(hanging, 3*time.Second); close(done) }()
	time.Sleep(500 * time.Millisecond)
	start := time.Now()
	err := list(other, 10*time.Second)
	fmt.Printf("other client beside a hanging call: %.1f s, %s\n", time.Since(start).Seconds(), verdict(err))
	<-done
}

func connect() *sdk.Client {
	c, err := sdk.NewClient(context.Background(), sdk.WithServiceAccountToken(syntheticToken()), sdk.WithIntegrationInfo("a38", "spike"))
	if err != nil {
		panic(err)
	}
	return c
}

func list(c *sdk.Client, limit time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	_, err := c.Vaults().List(ctx)
	return err
}

// verdict names the answer. The fake account has no keyset, so a working
// client gets as far as the keysets and stops there.
func verdict(err error) string {
	switch msg := fmt.Sprint(err); {
	case strings.Contains(msg, "get_vaults_unlock_keys") && strings.Contains(msg, "unreachable"):
		return "works (reaches the keysets)"
	case strings.Contains(msg, "parking"):
		return "DEAD (waits for a lock for ever)"
	case strings.Contains(msg, "no such host"):
		return "no such host"
	case strings.Contains(msg, "deadline exceeded"):
		return "deadline exceeded"
	default:
		first, _, _ := strings.Cut(msg, "\n")
		return first
	}
}
