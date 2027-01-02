package appspike

import (
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"sync"
)

//go:embed static
var staticFS embed.FS

// CSP of the app. The page loads nothing from another origin.
const CSP = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; " +
	"connect-src 'self'; manifest-src 'self'; worker-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"

// App serves the embedded single-page app on the approval node. The
// approval itself (passkey) is measured in spikes/freigabe-auf-geraet.
type App struct {
	// WhoIs stands for WhoIs of the tsnet node with the device list.
	WhoIs func(*http.Request) (device string, err error)
	// VAPIDPublic is the applicationServerKey of the page.
	VAPIDPublic []byte
	// Allowed are the host suffixes of push services.
	Allowed []string
	// Waiting returns the open views.
	Waiting func() []View

	mu   sync.Mutex
	subs map[string]Subscription
}

// Subscription returns the stored subscription of a device.
func (a *App) Subscription(device string) (Subscription, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, ok := a.subs[device]
	return s, ok
}

// Handler returns the handler of the approval node.
func (a *App) Handler() http.Handler {
	root, _ := fs.Sub(staticFS, "static")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(root))
	mux.HandleFunc("GET /api/push/key", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"key": b64.EncodeToString(a.VAPIDPublic)})
	})
	mux.HandleFunc("GET /api/requests", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, a.Waiting())
	})
	mux.HandleFunc("POST /api/push/subscription", func(w http.ResponseWriter, r *http.Request) {
		var s Subscription
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&s); err != nil {
			http.Error(w, "invalid_request", http.StatusBadRequest)
			return
		}
		if _, err := CheckEndpoint(s.Endpoint, a.Allowed); err != nil {
			http.Error(w, "endpoint not allowed", http.StatusBadRequest)
			return
		}
		dev, _ := a.WhoIs(r)
		a.mu.Lock()
		if a.subs == nil {
			a.subs = map[string]Subscription{}
		}
		a.subs[dev] = s
		a.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", CSP)
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if _, err := a.WhoIs(r); err != nil {
			http.Error(w, "peer not allowed", http.StatusForbidden)
			return
		}
		// A page of another origin cannot post (CSRF).
		if r.Method == http.MethodPost && r.Header.Get("Sec-Fetch-Site") != "same-origin" {
			http.Error(w, "cross-site request", http.StatusForbidden)
			return
		}
		if r.URL.Path == "/manifest.webmanifest" {
			h.Set("Content-Type", "application/manifest+json")
		}
		mux.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
