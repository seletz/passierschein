package device

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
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
