package device

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/config"
)

const deviceNode = "nGeraet1CNTRL"

// T71 (steps 1 to 3), T77 (steps 1 to 3): a node that is not in the list
// gets one answer for each call, and a listed device reaches only the fetch
// and the decision. No answer names a request, a device or a node.
func TestHandlerRejects(t *testing.T) {
	d := newHarness(t, func(o *Options) { o.Devices = []config.Device{{Name: "geraet-beispiel", NodeID: deviceNode}} }).desk
	var logs bytes.Buffer
	for _, tt := range []struct {
		name, node, method, path, body string
		refused                        bool // WhoIs or the rules refuse the node
		status                         int
		code                           string
	}{
		{"foreign node fetches", "nFremd1CNTRL", "POST", "/v1/challenge", "", false, 403, codeRejected},
		{"foreign node asks for the request", "nFremd1CNTRL", "POST", "/v1/pending", "{}", false, 403, codeRejected},
		{"foreign node decides", "nFremd1CNTRL", "POST", "/v1/requests/req-1/decision", "{}", false, 403, codeRejected},
		{"foreign node enrols without a window", "nFremd1CNTRL", "POST", "/v1/enrol", "{}", false, 403, codeRejected},
		{"foreign node, unknown path", "nFremd1CNTRL", "GET", "/", "", false, 403, codeRejected},
		{"refused node", deviceNode, "POST", "/v1/challenge", "", true, 403, codeRejected},
		{"device enrols a device", deviceNode, "POST", "/v1/enrol", "{}", false, 403, codeRejected},
		{"device lists the grants", deviceNode, "POST", "/", `{"type":"grants_list","id":"a1"}`, false, 404, codeNotFound},
		{"device asks for credentials", deviceNode, "POST", "/v1/request_credentials", `{"type":"request_credentials"}`, false, 404, codeNotFound},
		{"device removes a device", deviceNode, "DELETE", "/v1/devices/x", "", false, 404, codeNotFound},
		{"wrong method", deviceNode, "GET", "/v1/pending", "", false, 404, codeNotFound},
		{"unknown field", deviceNode, "POST", "/v1/pending", `{"payload":"","signature":"","x":1}`, false, 400, codeInvalid},
		{"two objects", deviceNode, "POST", "/v1/pending", `{} {}`, false, 400, codeInvalid},
		{"too large", deviceNode, "POST", "/v1/pending", `{"payload":"` + strings.Repeat("A", maxBody) + `"}`, false, 400, codeInvalid},
		{"fetch without a signature", deviceNode, "POST", "/v1/pending", `{"payload":"","signature":""}`, false, 403, codeRejected},
		{"decision without a signature", deviceNode, "POST", "/v1/requests/req-1/decision", `{"payload":"","signature":""}`, false, 403, codeRejected},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := Handler(d, func(*http.Request) (Node, bool) { return Node{ID: tt.node}, !tt.refused },
				slog.New(slog.NewTextHandler(&logs, nil)))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if w.Code != tt.status || !strings.Contains(w.Body.String(), `"`+tt.code+`"`) {
				t.Errorf("answer = %d %s, want %d %s", w.Code, w.Body, tt.status, tt.code)
			}
			if strings.Contains(w.Body.String(), "geraet") || strings.Contains(w.Body.String(), "CNTRL") {
				t.Errorf("the answer holds a name: %s", w.Body)
			}
		})
	}
}

// UC22, UC23: the whole way of a decision over HTTP, with the codes for the
// human of the device.
func TestHandlerDecision(t *testing.T) {
	dev := newDevice(t, deviceNode)
	h := newDesk(t, dev)
	handler := Handler(h.desk, func(*http.Request) (Node, bool) { return dev.node, true }, nil)
	call := func(path string, in, out any) int {
		t.Helper()
		body, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("POST", path, bytes.NewReader(body)))
		if w.Code == http.StatusNoContent {
			return w.Code
		}
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
		return w.Code
	}
	pending := func(out *Signed) int {
		t.Helper()
		var c Challenge
		if code := call("/v1/challenge", nil, &c); code != http.StatusOK {
			t.Fatalf("challenge: %d", code)
		}
		return call("/v1/pending", sign(t, dev.plain, DomainFetch, Fetch{Version: 1, Device: DeviceFingerprint(dev.pub, dev.ppub), Challenge: c.Challenge}), out)
	}
	var s Signed
	if code := pending(&s); code != http.StatusNoContent {
		t.Errorf("without a request: %d", code)
	}
	for _, tt := range []struct {
		name   string
		before func(*Ticket)
		status int
		code   string
	}{
		{"in time", func(*Ticket) {}, http.StatusOK, ""},
		{"decided on the Mac", func(tk *Ticket) { tk.Close(ErrDecided) }, http.StatusConflict, codeDecided},
		{"expired", func(*Ticket) { h.clk.Advance(approval.DefaultTimeout) }, http.StatusConflict, codeExpired},
	} {
		tk := h.open(request("req-1"))
		if code := pending(&s); code != http.StatusOK {
			t.Fatalf("%s: pending: %d", tt.name, code)
		}
		var o Offer
		if err := strictJSON(s.Payload, &o); err != nil {
			t.Fatal(err)
		}
		tt.before(tk)
		no := Binding{Version: 1, RequestID: "req-1", ViewHash: ViewHash(s.Payload), Decision: Deny, Scope: []string{}, ExpiresAt: o.ExpiresAt, Nonce: o.Nonce, Device: o.Device}
		var answer struct {
			Result
			errorBody
		}
		status := call("/v1/requests/req-1/decision", sign(t, dev.plain, DomainReject, no), &answer)
		if status != tt.status || answer.Error != tt.code || (tt.code == "" && answer.Decision != Deny) {
			t.Errorf("%s: answer = %d %+v", tt.name, status, answer)
		}
	}
}
