// Command baseline links the standard library parts that a38 uses anyway
// (net/http, crypto/tls, encoding/json), as a reference for sizeprobe.
package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	if len(os.Args) > 5 {
		_ = http.ListenAndServe(":0", nil)
		_, _ = tls.Dial("tcp", os.Args[1], nil)
	}
	b, _ := json.Marshal(map[string]string{"baseline": "ok"})
	fmt.Println(string(b))
}
