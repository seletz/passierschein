package daemon

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// maxBody limits a message of the device.
const maxBody = 64 << 10

// Handler serves the four calls of the app. It has no admin call: the
// confirmation of a device does not go over the network (D44).
//
// The protocol is in docs/reference/87-protokoll-des-geraets.md (issue 223).
// The daemon knows the caller by its node in the tailnet. The stub has at
// most one device and takes it as the caller. onEnrol and onDecision are
// hooks for the log.
func (b *Broker) Handler(onEnrol func(fp string), onDecision func(Request, error)) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/enrol", func(w http.ResponseWriter, r *http.Request) {
		var in EnrolRequest
		// A wrong format gets the same answer as a wrong code (gap G82).
		if !readOr(w, r, &in, ErrProof) {
			return
		}
		s, err := b.Enrol(in)
		if err != nil {
			fail(w, err)
			return
		}
		onEnrol(DeviceFingerprint(in.Key, in.PlainKey))
		reply(w, s)
	})
	mux.HandleFunc("POST /v1/challenge", func(w http.ResponseWriter, _ *http.Request) {
		c, err := b.Challenge(b.caller())
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, c)
	})
	mux.HandleFunc("POST /v1/pending", func(w http.ResponseWriter, r *http.Request) {
		var in Signed
		if !read(w, r, &in) {
			return
		}
		s, err := b.Pending(b.caller(), in)
		if errors.Is(err, ErrNothing) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, s)
	})
	mux.HandleFunc("POST /v1/requests/{id}/decision", func(w http.ResponseWriter, r *http.Request) {
		var in Signed
		if !read(w, r, &in) {
			return
		}
		done, err := b.Decide(r.PathValue("id"), b.caller(), in)
		onDecision(done, err)
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, map[string]any{"decision": done.Decision, "credentials": len(done.Scope), "lifetime_seconds": done.Lifetime})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { refuse(w, http.StatusNotFound, "not_found") })
	return mux
}

// caller returns the fingerprint of the one device, or "".
func (b *Broker) caller() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	for fp := range b.devices {
		return fp
	}
	return ""
}

func read(w http.ResponseWriter, r *http.Request, v any) bool { return readOr(w, r, v, ErrFormat) }

// readOr answers with the given error if the message has not the format.
func readOr(w http.ResponseWriter, r *http.Request, v any, wrong error) bool {
	p, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err == nil {
		err = strictJSON(p, v)
	}
	if err != nil {
		fail(w, wrong)
		return false
	}
	return true
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

// fail writes the code of an error. Each error without its own code is
// "rejected", so the answer does not tell the reason. A rejection ends the
// connection.
func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrFormat):
		refuse(w, http.StatusBadRequest, "invalid_request")
	case errors.Is(err, ErrDecided):
		refuse(w, http.StatusConflict, "decided")
	case errors.Is(err, ErrExpired):
		refuse(w, http.StatusConflict, "expired")
	default:
		w.Header().Set("Connection", "close")
		refuse(w, http.StatusForbidden, "rejected")
	}
}

func refuse(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
}
