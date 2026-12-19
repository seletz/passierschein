// Command teststub is the daemon for the UI tests of the device app. The
// checks of a decision are in the package daemon; this program adds scenarios that a test starts over
// HTTP. Issue 223 replaces the stub by the daemon.
//
// It listens on the loopback interface only and serves invented data.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	stub "example.invalid/deviceapp/teststub/daemon"
)

// event is one line of the log of a scenario. The stub, not the app, has
// the last word about a decision.
type event struct {
	Event    string   `json:"event"`
	Request  string   `json:"request,omitempty"`
	Decision string   `json:"decision,omitempty"`
	Scope    []string `json:"scope,omitempty"`
	Lifetime int64    `json:"lifetime_seconds,omitempty"`
	Reason   string   `json:"reason,omitempty"`
}

// scenario is one daemon with its requests on its own port.
type scenario struct {
	mu       sync.Mutex
	handler  http.Handler
	server   *http.Server
	events   []event
	requests []stub.Request
	ttl      time.Duration
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8790", "loopback address for the tests")
	flag.Parse()
	if err := run(*addr); err != nil {
		fmt.Fprintln(os.Stderr, "teststub:", err)
		os.Exit(1)
	}
}

func run(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("%s is not a loopback address", addr)
	}
	srv := &http.Server{Addr: addr, Handler: newControl(), ReadHeaderTimeout: 5 * time.Second}
	return srv.ListenAndServe()
}

// newControl serves the calls of the tests:
//
//	POST /scenarios/{name}        starts a scenario; returns its ID and the enrolment line
//	POST /running/{id}/forget     the daemon does not know the device any more
//	POST /running/{id}/stop       the daemon does not answer any more
//	GET  /running/{id}/log        the events
func newControl() http.Handler {
	var mu sync.Mutex
	running := map[string]*scenario{}
	find := func(w http.ResponseWriter, r *http.Request) *scenario {
		mu.Lock()
		defer mu.Unlock()
		s := running[r.PathValue("id")]
		if s == nil {
			http.NotFound(w, r)
		}
		return s
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("POST /scenarios/{name}", func(w http.ResponseWriter, r *http.Request) {
		s, line, err := start(r.PathValue("name"), r.URL.Query().Get("port"), r.URL.Query().Get("url"), r.URL.Query().Get("control"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		id := strconv.Itoa(len(running) + 1)
		running[id] = s
		mu.Unlock()
		writeJSON(w, map[string]string{"id": id, "line": line})
	})
	mux.HandleFunc("POST /running/{id}/forget", func(w http.ResponseWriter, r *http.Request) {
		if s := find(w, r); s != nil {
			// A new daemon has an empty list of devices.
			if _, err := s.reset(""); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}
	})
	mux.HandleFunc("POST /running/{id}/stop", func(w http.ResponseWriter, r *http.Request) {
		if s := find(w, r); s != nil {
			_ = s.server.Close()
		}
	})
	mux.HandleFunc("GET /running/{id}/log", func(w http.ResponseWriter, r *http.Request) {
		if s := find(w, r); s != nil {
			s.mu.Lock()
			defer s.mu.Unlock()
			writeJSON(w, append([]event{}, s.events...))
		}
	})
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// start opens a scenario on the port (default: a free one). With control the
// line also makes the app use its own node and the address url.
func start(name, port, url, control string) (*scenario, string, error) {
	// Longer than the two minutes of the daemon: on a slow runner a test of a
	// long card needs more. Only "short" tests the deadline.
	s := &scenario{ttl: 10 * time.Minute}
	dev := stub.Samples()["credentials"]
	switch name {
	case "credentials":
		s.requests = []stub.Request{dev}
	case "two":
		second := dev
		second.ID = "req-second"
		s.requests = []stub.Request{dev, second}
	case "short":
		// The time runs from the enrolment. A slow runner can need more than
		// ten seconds until the test sees the card.
		s.ttl = 30 * time.Second
		s.requests = []stub.Request{dev}
	case "command":
		s.requests = []stub.Request{longCommand()}
	case "deviation":
		s.requests = []stub.Request{stub.Samples()["deviation"]}
	case "prod":
		s.requests = []stub.Request{prodCommand()}
	case "idle":
	default:
		return nil, "", fmt.Errorf("unknown scenario %q", name)
	}
	if port == "" {
		port = "0"
	}
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", port))
	if err != nil {
		return nil, "", err
	}
	if url == "" {
		url = "http://" + ln.Addr().String()
	}
	payload, err := s.reset(url)
	if err != nil {
		return nil, "", err
	}
	line, err := json.Marshal(struct {
		stub.EnrolPayload
		ControlURL string `json:"control_url,omitempty"`
	}{payload, control})
	if err != nil {
		return nil, "", err
	}
	s.server = &http.Server{ReadTimeout: 10 * time.Second, IdleTimeout: time.Minute, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		h := s.handler
		s.mu.Unlock()
		h.ServeHTTP(w, r)
	})}
	go func() { _ = s.server.Serve(ln) }()
	return s, string(line), nil
}

// reset puts a new daemon with a new key behind the port.
func (s *scenario) reset(url string) (stub.EnrolPayload, error) {
	b, err := stub.NewBroker(time.Now)
	if err != nil {
		return stub.EnrolPayload{}, err
	}
	payload, err := b.OpenEnrolment(url)
	if err != nil {
		return stub.EnrolPayload{}, err
	}
	h := b.Handler(func(fp string) {
		// The test stands for the human at the Mac.
		if err := b.ConfirmDevice(fp); err != nil {
			s.log(event{Event: "confirm_failed", Reason: err.Error()})
			return
		}
		for _, r := range s.requests {
			b.AddRequest(r, s.ttl)
		}
		s.log(event{Event: "enrolled"})
	}, func(r stub.Request, err error) {
		if err != nil {
			s.log(event{Event: "refused", Reason: err.Error()})
			return
		}
		s.log(event{Event: "decision", Request: r.ID, Decision: r.Decision, Scope: r.Scope, Lifetime: r.Lifetime})
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handler = h
	return payload, nil
}

func (s *scenario) log(e event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, e)
}

// prodCommand follows the rules for prod (D136): only a command, exactly this
// one, and no lifetime to select.
func prodCommand() stub.Request {
	r := longCommand()
	r.ID = "req-prod"
	r.Facts.Environment = "prod"
	r.Facts.Lifetimes = nil
	for i := range r.Facts.Credentials {
		c := &r.Facts.Credentials[i]
		c.Vault, c.Title, c.Environment = "beispiel.app.k8s-prod", "datenbank-prod", "prod"
	}
	r.Facts.Command.Args[1] = "datenbank-prod.beispiel.internal"
	r.Facts.Command.Binding = "command"
	r.Claims.Task = "Count the open orders in prod"
	return r
}

// longCommand has long arguments, an argument with a line break and two
// variables.
func longCommand() stub.Request {
	r := stub.Samples()["command"]
	r.Facts.Credentials = []stub.Credential{
		{ID: "c1", Vault: "beispiel.app.k8s-test", Title: "datenbank-test", Field: "username", Environment: "test", Variables: []string{"PGUSER"}},
		{ID: "c2", Vault: "beispiel.app.k8s-test", Title: "datenbank-test", Field: "password", Environment: "test", Variables: []string{"PGPASSWORD", "DB_PASSWORD"}},
	}
	r.Facts.Command = &stub.Command{
		Program: "/usr/bin/psql",
		Args: []string{"-h", "datenbank-test.beispiel.internal", "--set=ON_ERROR_STOP=1", "-c",
			"select a.nummer, a.status, k.bezeichnung from auftrag a join kategorie k on k.id = a.kategorie_id\nwhere a.status = 'offen' and a.angelegt > now() - interval '30 days' order by a.angelegt desc limit 100"},
		Directory: "/home/beispiel/develop/beispielprojekt",
		Binding:   "program",
	}
	return r
}
