package device

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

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
		{"nothing is built yet", deviceNode, "POST", "/v1/challenge", "", false, 503, codeUnavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := Handler(d, func(*http.Request) (Node, bool) { return Node{ID: tt.node}, !tt.refused },
				func(n Node, reason error) { fmt.Fprintln(&logs, n.ID, reason) })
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

// T75 (steps 2 and 3), T71 (step 4), D108: a node without the code cannot
// tell an open window from a closed one, and cannot close it. A listed device
// enrols no device, also with the right code.
func TestHandlerHidesWindow(t *testing.T) {
	listed := newDevice(t, deviceNode)
	h := newHarness(t, func(o *Options) { o.Devices = []config.Device{listed.entry("geraet-a")} })
	call := func(node, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		Handler(h.desk, func(*http.Request) (Node, bool) { return Node{ID: node}, true }, nil).
			ServeHTTP(w, httptest.NewRequest("POST", "/v1/enrol", strings.NewReader(body)))
		return w
	}
	message := func(d *softDevice, code string) string {
		b, err := json.Marshal(d.request(t, code))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	own := newDevice(t, "nEigen1CNTRL")
	bodies := []string{"", "{", "{}", `{"x":1}`, strings.Repeat("A", maxBody+1), message(own, "AAAAAAAAAAAAAAAAAAAAAAAAAA")}
	closed := map[string]*httptest.ResponseRecorder{}
	for _, b := range bodies {
		closed[b] = call("nFremd1CNTRL", b)
	}
	done := h.enrol()
	code := recv(t, h.ui.qr).Code
	for _, b := range bodies {
		got, want := call("nFremd1CNTRL", b), closed[b]
		if got.Code != http.StatusForbidden || got.Code != want.Code || got.Body.String() != want.Body.String() || !reflect.DeepEqual(got.Header(), want.Header()) {
			t.Errorf("%.20q: open window %d %s %v, closed window %d %s %v", b, got.Code, got.Body, got.Header(), want.Code, want.Body, want.Header())
		}
	}
	if w := call(deviceNode, message(newDevice(t, deviceNode), code)); w.Code != http.StatusForbidden {
		t.Errorf("a listed device enrols: %d %s", w.Code, w.Body)
	}
	if !h.desk.EnrolOpen() {
		t.Fatal("the window is closed")
	}
	if w := call("nEigen1CNTRL", message(own, code)); w.Code != http.StatusOK {
		t.Errorf("the device of the owner: %d %s", w.Code, w.Body)
	}
	if res := recv(t, done); res.err != nil {
		t.Errorf("RunEnrolment() = %v", res.err)
	}
}
