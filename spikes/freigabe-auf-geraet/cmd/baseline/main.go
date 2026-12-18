// Command baseline is the reference binary: net/http, crypto/ecdsa,
// encoding/json, html/template.
package main

import (
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
)

func main() {
	mux := http.NewServeMux()
	t := template.Must(template.New("x").Parse("{{.}}"))
	b, _ := json.Marshal(os.Args)
	var k *ecdsa.PublicKey
	if len(os.Args) > 3 {
		fmt.Println(ecdsa.VerifyASN1(k, b, b))
	}
	_ = t.Execute(os.Stdout, len(b))
	_ = mux
}
