// Command demo serves the app of the spike with invented data on
// 127.0.0.1 for browser_check.py. It sends no push message.
package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	appspike "example.invalid/appspike"
)

func main() {
	b, err := appspike.NewBroker(time.Now)
	if err != nil {
		log.Fatal(err)
	}
	v := appspike.View{RequestID: "req-1",
		Facts: appspike.Facts{World: "welt-a", VMName: "vm-beispiel", Project: "beispielprojekt", Env: "dev",
			Refs: []string{"beispiel.app.k8s-dev/datenbank-dev/password", "beispiel.app.k8s-dev/datenbank-dev/username"}},
		Claims:   appspike.Claims{SessionName: "beispiel-agent", Reason: "Migration testen"},
		Deadline: time.Now().Add(2 * time.Minute).Unix()}
	a := &appspike.App{WhoIs: func(*http.Request) (string, error) { return "geraet-beispiel", nil },
		VAPIDPublic: b.PublicKey(), Allowed: []string{".push.apple.com"}, Waiting: func() []appspike.View { return []appspike.View{v} }}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("http://%s\n", ln.Addr())
	log.Fatal(http.Serve(ln, a.Handler()))
}
