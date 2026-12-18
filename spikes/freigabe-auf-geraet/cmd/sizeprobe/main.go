// Command sizeprobe links the spike daemon with go-webauthn for the size
// measurement. It never starts a listener.
package main

import (
	"fmt"
	"os"
	"time"

	freigabespike "example.invalid/freigabespike"
)

func main() {
	d, err := freigabespike.NewDaemon(freigabespike.Config{RPID: "a38-freigabe.tailnet-beispiel.ts.net", Origin: "https://a38-freigabe.tailnet-beispiel.ts.net", ChallengeTTL: time.Minute}, time.Now)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	_ = freigabespike.Handler(d, nil)
	if len(os.Args) > 1 {
		_, err = d.FinishApproval(os.Args[1], []byte(os.Args[1]), "x")
		fmt.Println(err)
	}
}
