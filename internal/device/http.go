package device

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

// maxBody is the maximum size of a message of a device.
const maxBody = 64 << 10

// The codes of an error answer. They name no request, no device and no
// node.
const (
	codeRejected    = "rejected"
	codeInvalid     = "invalid_request"
	codeNotFound    = "not_found"
	codeEnrolClosed = "enrolment_closed"
	codeUnavailable = "unavailable"
	codeDecided     = "decided"
	codeExpired     = "expired"
)

// Identify returns the node that sends the request. It returns false if the
// daemon does not accept the node at all.
type Identify func(*http.Request) (Node, bool)

// Handler serves the protocol of the device. It asks identify for the node
// of each request, so a removed device gets no further answer, also on an
// open connection (D120). It has no admin command (D44) and no message of
// the agent protocol (D85).
func Handler(d *Desk, identify Identify, log *slog.Logger) http.Handler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	// listed serves a call for a confirmed device only.
	listed := http.NewServeMux()
	listed.HandleFunc("POST /v1/challenge", func(w http.ResponseWriter, r *http.Request) {
		c, err := d.Challenge(node(r).ID)
		answer(w, r, log, c, err)
	})
	listed.HandleFunc("POST /v1/pending", func(w http.ResponseWriter, r *http.Request) {
		var in Signed
		if err := read(w, r, &in); err != nil {
			fail(w, r, log, err)
			return
		}
		s, err := d.Pending(node(r).ID, in)
		if errors.Is(err, ErrNothing) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		answer(w, r, log, s, err)
	})
	listed.HandleFunc("POST /v1/requests/{id}/decision", func(w http.ResponseWriter, r *http.Request) {
		var in Signed
		if err := read(w, r, &in); err != nil {
			fail(w, r, log, err)
			return
		}
		res, err := d.Decide(node(r).ID, r.PathValue("id"), in)
		answer(w, r, log, res, err)
	})
	listed.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusNotFound, errorBody{codeNotFound})
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, ok := identify(r)
		if !ok {
			write(w, http.StatusForbidden, errorBody{codeRejected})
			return
		}
		r = withNode(r, n)
		enrol := r.Method == http.MethodPost && r.URL.Path == "/v1/enrol"
		switch {
		case d.Listed(n.ID) && !enrol:
			listed.ServeHTTP(w, r)
		case d.Listed(n.ID) || !enrol || !d.EnrolOpen():
			// One answer for each case: an unknown node does not learn if a
			// window is open. A device never enrols another device (D108).
			log.Warn("request of a node on the approval rejected", "node_id", n.ID, "reason", ErrRejected)
			write(w, http.StatusForbidden, errorBody{codeRejected})
		default:
			var in EnrolRequest
			if err := read(w, r, &in); err != nil {
				fail(w, r, log, err)
				return
			}
			s, err := d.Enrol(n, in)
			answer(w, r, log, s, err)
		}
	})
}

// read decodes the body of a request.
func read(w http.ResponseWriter, r *http.Request, v any) error {
	p, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		return ErrFormat
	}
	return strictJSON(p, v)
}

type errorBody struct {
	Error string `json:"error"`
}

// answer writes the result of a call or its error.
func answer(w http.ResponseWriter, r *http.Request, log *slog.Logger, v any, err error) {
	if err != nil {
		fail(w, r, log, err)
		return
	}
	write(w, http.StatusOK, v)
}

// fail writes the code of an error. The log names the reason.
func fail(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	log.Warn("message of a device refused", "node_id", node(r).ID, "reason", err)
	status, code := codeOf(err)
	write(w, status, errorBody{code})
}

// codeOf returns the status and the code of an error. Each error without
// its own code is a rejection.
func codeOf(err error) (int, string) {
	switch {
	case errors.Is(err, ErrFormat):
		return http.StatusBadRequest, codeInvalid
	case errors.Is(err, ErrDecided):
		return http.StatusConflict, codeDecided
	case errors.Is(err, ErrExpired):
		return http.StatusConflict, codeExpired
	case errors.Is(err, ErrEnrolClosed):
		return http.StatusForbidden, codeEnrolClosed
	case errors.Is(err, ErrUnavailable):
		return http.StatusServiceUnavailable, codeUnavailable
	}
	return http.StatusForbidden, codeRejected
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
