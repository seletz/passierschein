package freigabespike

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
)

func TestDevicePageOverHTTP(t *testing.T) {
	d, c := newTestDaemon(t, testConfig())
	a := newSoftAuth(t, testRPID)
	enrol(t, d, a, true)
	d.AddRequest("req-1", facts(), claims(), c.now().Add(2*time.Minute))
	allowed := true
	srv := httptest.NewServer(Handler(d, func(*http.Request) (string, error) {
		if !allowed {
			return "", errors.New("node not in the device list")
		}
		return "geraet-beispiel", nil
	}))
	defer srv.Close()

	post := func(path string, body []byte) (int, []byte) {
		resp, err := http.Post(srv.URL+path, "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, b
	}

	// A peer outside the device list gets nothing.
	allowed = false
	resp, err := http.Get(srv.URL + "/freigabe/req-1")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("foreign peer: status %d", resp.StatusCode)
	}
	allowed = true

	resp, err = http.Get(srv.URL + "/freigabe/req-1")
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	for _, want := range []string{"Geprüft vom Daemon", "welt-a", "vm-beispiel", "Angaben des Agents (nicht geprüft)", "beispiel-agent", refPW} {
		if !bytes.Contains(page, []byte(want)) {
			t.Fatalf("page lacks %q", want)
		}
	}
	if bytes.Contains(page, []byte("fake-wert")) || bytes.Contains(page, []byte("checked>")) {
		t.Fatal("page holds a value or a preselected box")
	}
	if !strings.Contains(resp.Header.Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatal("no CSP")
	}
	t.Logf("measured: page %d bytes, CSP %q", len(page), resp.Header.Get("Content-Security-Policy"))

	v, _ := d.ShowView("req-1")
	c.add(2 * time.Second)
	in, _ := json.Marshal(map[string]any{"decision": "approve", "scope": []string{refPW}, "view_hash": v.Hash()})
	code, out := post("/api/freigabe/req-1/begin", in)
	if code != http.StatusOK {
		t.Fatalf("begin: %d %s", code, out)
	}
	var br struct {
		Options protocol.CredentialAssertion `json:"options"`
		Binding Binding                      `json:"binding"`
	}
	if err := json.Unmarshal(out, &br); err != nil {
		t.Fatal(err)
	}
	if br.Options.Response.RelyingPartyID != testRPID {
		t.Fatalf("rpId = %q", br.Options.Response.RelyingPartyID)
	}
	t.Logf("measured: begin response %d bytes", len(out))
	body := a.assert(br.Options.Response.Challenge, testOrigin)
	if code, out := post("/api/freigabe/req-1/finish", body); code != http.StatusOK || !bytes.Contains(out, []byte("approve")) {
		t.Fatalf("finish: %d %s", code, out)
	}
	if code, out := post("/api/freigabe/req-1/finish", body); code != http.StatusForbidden || bytes.Contains(out, []byte("challenge")) {
		t.Fatalf("replay over HTTP: %d %s", code, out)
	}
	resp, err = http.Get(srv.URL + "/static/freigabe.js")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("script: %d", resp.StatusCode)
	}
	if code, _ := post("/api/admin/grants", nil); code != http.StatusNotFound {
		t.Fatalf("admin path on the device listener: %d", code)
	}
}
