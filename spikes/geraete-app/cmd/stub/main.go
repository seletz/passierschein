// Command stub is the daemon part for the prototype of the device app. It
// listens on the loopback interface and serves invented requests. Only with
// -lan (test with a real device) it listens on another interface.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	spike "example.invalid/geraeteapp"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8765", "loopback address")
	url := flag.String("url", "", "address that the device uses; default: http://<addr>")
	names := flag.String("requests", "credentials,command", "samples, one after the other")
	ttl := flag.Duration("ttl", 2*time.Minute, "time until a request expires (D30)")
	delay := flag.Duration("delay", 0, "time between the confirmation of the device and each request")
	auto := flag.Bool("auto-confirm", false, "TEST ONLY: confirm each device without the owner")
	payload := flag.String("payload-file", "", "write the enrolment payload to this file (mode 0600)")
	lan := flag.Bool("lan", false, "permit an address that is not loopback; for the test with a real device")
	flag.Parse()
	if err := checkAddr(*addr, *lan); err != nil {
		fmt.Fprintln(os.Stderr, "stub:", err)
		os.Exit(2)
	}
	if err := run(*addr, *url, *names, *ttl, *delay, *auto, *payload); err != nil {
		fmt.Fprintln(os.Stderr, "stub:", err)
		os.Exit(1)
	}
}

func event(name string, fields map[string]any) {
	fields["event"] = name
	fields["time"] = time.Now().UTC().Format(time.RFC3339Nano)
	p, _ := json.Marshal(fields)
	fmt.Println(string(p))
}

func checkAddr(addr string, lan bool) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(host); !lan && (ip == nil || !ip.IsLoopback()) {
		return errors.New("the stub listens on a loopback address only (see -lan)")
	}
	return nil
}

func run(addr, url, names string, ttl, delay time.Duration, auto bool, payloadFile string) error {
	if url == "" {
		url = "http://" + addr
	}
	var queue []spike.Request
	for i, n := range strings.Split(names, ",") {
		r, ok := spike.Samples()[n]
		if !ok {
			return fmt.Errorf("unknown sample %q", n)
		}
		r.ID = fmt.Sprintf("%s-%d", r.ID, i+1)
		queue = append(queue, r)
	}
	b, err := spike.NewBroker(time.Now)
	if err != nil {
		return err
	}

	// One request at a time (D30): the next one starts after a decision or
	// after the deadline.
	ready, decided := make(chan struct{}, 1), make(chan string, 1)
	go func() {
		<-ready
		for _, r := range queue {
			time.Sleep(delay)
			b.AddRequest(r, ttl)
			event("request", map[string]any{"request": r.ID})
			deadline := time.After(ttl)
		wait:
			for {
				select {
				case id := <-decided:
					if id == r.ID {
						break wait
					}
				case <-deadline:
					event("timeout", map[string]any{"request": r.ID})
					break wait
				}
			}
		}
	}()
	confirm := func(fp string) {
		if err := b.ConfirmDevice(fp); err != nil {
			fmt.Fprintln(os.Stderr, "stub:", err)
			return
		}
		event("enrol_confirmed", map[string]any{"device": fp, "auto": auto})
		select {
		case ready <- struct{}{}:
		default:
		}
	}

	onEnrol := func(fp, name string) {
		event("enrol_registered", map[string]any{"device": fp})
		if auto {
			confirm(fp)
			return
		}
		fmt.Fprintf(os.Stderr, "\nThe device %q asks for access. Compare the fingerprint with the device:\n  %s\nType the complete fingerprint to confirm it: ", name, fp)
	}
	onDecision := func(r spike.Request, err error) {
		if err != nil {
			event("decision_refused", map[string]any{"reason": err.Error()})
			return
		}
		event("decision", map[string]any{"request": r.ID, "decision": r.Decision, "scope": r.Scope, "lifetime_seconds": r.Lifetime,
			"ms_request_to_fetch": r.Fetched.Sub(r.Created).Milliseconds(), "ms_fetch_to_decision": r.Decided.Sub(r.Fetched).Milliseconds()})
		decided <- r.ID
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	p, err := b.OpenEnrolment(url)
	if err != nil {
		return err
	}
	if payloadFile != "" {
		if err := os.WriteFile(payloadFile, []byte(p.String()), 0o600); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(os.Stderr, "Enter this line in the app within five minutes:\n%s\n", p)
	}
	event("listening", map[string]any{"addr": ln.Addr().String()})
	if !auto {
		go func() {
			in := bufio.NewScanner(os.Stdin)
			for in.Scan() {
				if fp := strings.TrimSpace(in.Text()); fp != "" {
					confirm(fp)
				}
			}
		}()
	}
	srv := &http.Server{Handler: b.Handler(onEnrol, onDecision), ReadHeaderTimeout: 5 * time.Second}
	return srv.Serve(ln)
}
