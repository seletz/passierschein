package freigabespike

import (
	"embed"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"net/http"
)

// WhoIs stands for the WhoIs lookup of the tsnet node of the approval page.
// It returns the device name from the enrolled device list or an error.
type WhoIs func(r *http.Request) (string, error)

//go:embed static/freigabe.js
var static embed.FS

// maxBody is the size limit of one request body.
const maxBody = 16 << 10

// Handler serves the device page and its API. It is a separate listener
// from the agent protocol (D44). It never serves an admin command.
func Handler(d *Daemon, whois WhoIs) http.Handler {
	mux := http.NewServeMux()
	device := func(w http.ResponseWriter, r *http.Request) (string, bool) {
		dev, err := whois(r)
		if err != nil {
			http.Error(w, "peer not allowed", http.StatusForbidden)
			return "", false
		}
		return dev, true
	}
	mux.Handle("GET /static/", http.FileServerFS(static))
	mux.HandleFunc("GET /freigabe/{id}", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := device(w, r); !ok {
			return
		}
		v, err := d.ShowView(r.PathValue("id"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; connect-src 'self'; style-src 'self'; frame-ancestors 'none'")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = pageTmpl.Execute(w, struct {
			View
			Hash string
		}{v, v.Hash()})
	})
	mux.HandleFunc("POST /api/freigabe/{id}/begin", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := device(w, r); !ok {
			return
		}
		var in struct {
			Decision string   `json:"decision"`
			Scope    []string `json:"scope"`
			ViewHash string   `json:"view_hash"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, maxBody)).Decode(&in); err != nil {
			http.Error(w, "invalid_request", http.StatusBadRequest)
			return
		}
		opts, b, err := d.BeginApproval(r.PathValue("id"), in.Decision, in.Scope, in.ViewHash)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		_ = json.NewEncoder(w).Encode(struct {
			Options any     `json:"options"`
			Binding Binding `json:"binding"`
		}{opts, b})
	})
	mux.HandleFunc("POST /api/freigabe/{id}/finish", func(w http.ResponseWriter, r *http.Request) {
		dev, ok := device(w, r)
		if !ok {
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
		if err != nil {
			http.Error(w, "invalid_request", http.StatusBadRequest)
			return
		}
		dec, err := d.FinishApproval(r.PathValue("id"), body, dev)
		if err != nil {
			status := http.StatusForbidden
			if errors.Is(err, ErrUnknownRequest) {
				status = http.StatusNotFound
			}
			http.Error(w, "rejected", status)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"decision": dec})
	})
	return mux
}

// pageTmpl is the device page. The script (not part of the spike tests)
// would call begin, navigator.credentials.get and finish.
var pageTmpl = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="de"><head><meta charset="utf-8"><title>Freigabe {{.RequestID}}</title></head>
<body data-request="{{.RequestID}}" data-view-hash="{{.Hash}}">
<h1>Freigabeanfrage</h1>
<section id="geprueft"><h2>Geprüft vom Daemon</h2>
<dl><dt>Welt</dt><dd>{{.Facts.World}}</dd><dt>VM</dt><dd>{{.Facts.VMName}}</dd>
<dt>Projekt</dt><dd>{{.Facts.Project}}</dd><dt>Umgebung</dt><dd>{{.Facts.Env}}</dd></dl>
<ul>{{range .Facts.Refs}}<li><label><input type="checkbox" name="ref" value="{{.}}"> {{.}}</label></li>{{end}}</ul>
</section>
<section id="angaben"><h2>Angaben des Agents (nicht geprüft)</h2>
<p>Sitzung: {{.Claims.SessionName}}</p><p>Grund: {{.Claims.Reason}}</p></section>
<p>Fingerabdruck der Anzeige: <code>{{.Hash}}</code></p>
<button type="button" id="ablehnen">Ablehnen</button>
<button type="button" id="freigeben" disabled>Freigeben</button>
<script src="/static/freigabe.js"></script>
</body></html>
`))
