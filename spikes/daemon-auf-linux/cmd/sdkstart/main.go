// Command sdkstart starts the real core of the 1Password SDK on Linux and
// signs in against a fake server in the same process (issue 204). It is
// throwaway code. It opens no socket and reads no token: the token is
// synthetic. server.go and prime.go are copies from spikes/sdk-sitzung.
//
// "sdkstart" measures. "sdkstart -mdwe" first forbids memory that was
// writable to become executable, like MemoryDenyWriteExecute of systemd.
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	sdk "github.com/1password/onepassword-sdk-go"
)

func main() {
	mdwe := flag.Bool("mdwe", false, "forbid writable memory to become executable (prctl PR_SET_MDWE)")
	flag.Parse()
	if *mdwe {
		if err := denyWriteExecute(); err != nil {
			fmt.Println("PR_SET_MDWE:", err)
			os.Exit(1)
		}
	}
	srv := &server{}
	http.DefaultTransport = srv
	http.DefaultClient = &http.Client{Transport: srv}
	fmt.Printf("platform          %s/%s, mdwe=%v\n", runtime.GOOS, runtime.GOARCH, *mdwe)
	for _, name := range []string{"first client", "second client"} {
		start := time.Now()
		c, err := sdk.NewClient(context.Background(), sdk.WithServiceAccountToken(syntheticToken()), sdk.WithIntegrationInfo("a38", "spike"))
		if err != nil {
			fmt.Printf("%-17s %v\n", name, err)
			os.Exit(1)
		}
		built := time.Since(start)
		start = time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		_, err = c.Vaults().List(ctx)
		cancel()
		fmt.Printf("%-17s NewClient %.2f s, sign-in and list %.2f s: %s\n", name, built.Seconds(), time.Since(start).Seconds(), verdict(err))
	}
	fmt.Printf("peak memory       %s\n", peakMemory())
}

// verdict names the answer. The fake account has no keyset, so a working
// client gets as far as the keysets and stops there.
func verdict(err error) string {
	msg := fmt.Sprint(err)
	if strings.Contains(msg, "get_vaults_unlock_keys") && strings.Contains(msg, "unreachable") {
		return "works (reaches the keysets)"
	}
	first, _, _ := strings.Cut(msg, "\n")
	return first
}
