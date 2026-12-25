package geraeteapp

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// maxBody limits a message of the device.
const maxBody = 64 << 10

// Handler serves the three calls of the app. It has no admin call: the
// confirmation of a device does not go over the network (D44).
//
// The stub does not know who calls. In the product the node in the tailnet
// names the caller with WhoIs. onEnrol and onDecision are hooks for the log.
func (b *Broker) Handler(onEnrol func(fp, name string), onDecision func(Request, error)) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/enrol", func(w http.ResponseWriter, r *http.Request) {
		var in EnrolRequest
		if !read(w, r, &in) {
			return
		}
		s, err := b.Enrol(in)
		if err != nil {
			fail(w, err)
			return
		}
		onEnrol(Fingerprint(in.Key), in.Name)
		reply(w, s)
	})
	mux.HandleFunc("POST /v1/devices/{fp}/pending", func(w http.ResponseWriter, r *http.Request) {
		var in Signed
		if !read(w, r, &in) {
			return
		}
		s, err := b.Pending(r.PathValue("fp"), in)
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
	mux.HandleFunc("POST /v1/devices/{fp}/requests/{id}/decision", func(w http.ResponseWriter, r *http.Request) {
		var in Signed
		if !read(w, r, &in) {
			return
		}
		done, err := b.Decide(r.PathValue("id"), r.PathValue("fp"), in)
		onDecision(done, err)
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, map[string]any{"decision": done.Decision, "credentials": len(done.Scope), "lifetime_seconds": done.Lifetime})
	})
	return mux
}

func read(w http.ResponseWriter, r *http.Request, v any) bool {
	p, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err == nil {
		err = strictJSON(p, v)
	}
	if err != nil {
		fail(w, ErrFormat)
		return false
	}
	return true
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	code := http.StatusConflict
	switch {
	case errors.Is(err, ErrUnknownDevice), errors.Is(err, ErrSignature), errors.Is(err, ErrRejectOnly), errors.Is(err, ErrProof), errors.Is(err, ErrNoWindow):
		code = http.StatusForbidden
	case errors.Is(err, ErrFormat), errors.Is(err, ErrDeviceKey):
		code = http.StatusBadRequest
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}
