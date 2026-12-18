package device

import (
	"encoding/json"
	"errors"
	"io"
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
//
// Handler calls refused for each message that it does not accept. A node can
// send messages in a loop: the caller limits its log.
func Handler(d *Desk, identify Identify, refused func(n Node, reason error)) http.Handler {
	if refused == nil {
		refused = func(Node, error) {}
	}
	// listed serves a call for a confirmed device only.
	listed := http.NewServeMux()
	listed.HandleFunc("POST /v1/challenge", func(w http.ResponseWriter, r *http.Request) {
		c, err := d.Challenge(node(r).ID)
		answer(w, r, refused, c, err)
	})
	listed.HandleFunc("POST /v1/pending", func(w http.ResponseWriter, r *http.Request) {
		var in Signed
		if err := read(w, r, &in); err != nil {
			fail(w, r, refused, err)
			return
		}
		s, err := d.Pending(node(r).ID, in)
		if errors.Is(err, ErrNothing) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		answer(w, r, refused, s, err)
	})
	listed.HandleFunc("POST /v1/requests/{id}/decision", func(w http.ResponseWriter, r *http.Request) {
		var in Signed
		if err := read(w, r, &in); err != nil {
			fail(w, r, refused, err)
			return
		}
		res, err := d.Decide(node(r).ID, r.PathValue("id"), in)
		answer(w, r, refused, res, err)
	})
	listed.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusNotFound, errorBody{codeNotFound})
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, ok := identify(r)
		if !ok {
			reject(w)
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
			refused(n, ErrRejected)
			reject(w)
		default:
			var in EnrolRequest
			if err := read(w, r, &in); err != nil {
				// Also here the node does not learn of the window.
				refused(n, err)
				reject(w)
				return
			}
			s, err := d.Enrol(n, in)
			answer(w, r, refused, s, err)
		}
	})
}

// reject is the one answer for each rejection. It ends the connection.
func reject(w http.ResponseWriter) {
	w.Header().Set("Connection", "close")
	write(w, http.StatusForbidden, errorBody{codeRejected})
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
func answer(w http.ResponseWriter, r *http.Request, refused func(Node, error), v any, err error) {
	if err != nil {
		fail(w, r, refused, err)
		return
	}
	write(w, http.StatusOK, v)
}

// fail writes the code of an error. Only refused gets the reason.
func fail(w http.ResponseWriter, r *http.Request, refused func(Node, error), err error) {
	refused(node(r), err)
	status, code := codeOf(err)
	if status == http.StatusForbidden {
		reject(w)
		return
	}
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
