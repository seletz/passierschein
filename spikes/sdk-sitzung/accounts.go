package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "unsafe" // for go:linkname

	sdk "github.com/1password/onepassword-sdk-go"
)

// sdkCore is the private variable of the SDK that holds the core of the
// process. Only this spike touches it, to measure "one core per account".
// The product must not do this.
//
//go:linkname sdkCore github.com/1password/onepassword-sdk-go/internal.core
var sdkCore *struct{}

// hosts plays one server for each account; the host names the account.
type hosts struct {
	mu       sync.Mutex
	servers  map[string]*server
	requests map[string]int // all requests of a host
	signIns  map[string]int // requests to /auth/start of a host
}

func newHosts() *hosts {
	h := &hosts{servers: map[string]*server{}, requests: map[string]int{}, signIns: map[string]int{}}
	http.DefaultTransport = h
	http.DefaultClient = &http.Client{Transport: h}
	return h
}

func (h *hosts) of(account string) *server {
	h.mu.Lock()
	defer h.mu.Unlock()
	host := account + ".1password.com"
	if h.servers[host] == nil {
		h.servers[host] = &server{}
	}
	return h.servers[host]
}

func (h *hosts) RoundTrip(req *http.Request) (*http.Response, error) {
	account, _, _ := strings.Cut(req.URL.Host, ".")
	s := h.of(account)
	h.mu.Lock()
	h.requests[account]++
	if strings.HasSuffix(req.URL.Path, "/auth/start") {
		h.signIns[account]++
	}
	h.mu.Unlock()
	return s.RoundTrip(req)
}

func (h *hosts) count(account string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return fmt.Sprintf("%d sign-ins, %d requests", h.signIns[account], h.requests[account])
}

func client(ctx context.Context, account string) (*sdk.Client, error) {
	return sdk.NewClient(ctx, sdk.WithServiceAccountToken(syntheticTokenFor(account+".1password.com")), sdk.WithIntegrationInfo("a38", "spike"))
}

func mustClient(account string) *sdk.Client {
	c, err := client(context.Background(), account)
	if err != nil {
		panic(err)
	}
	return c
}

func ms(d time.Duration) string { return fmt.Sprintf("%d ms", d.Milliseconds()) }

// rss returns the resident memory of a process in MiB.
func rss(pid int) int {
	out, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(pid)).Output() // #nosec G204 -- fixed command
	if err != nil {
		panic(err)
	}
	kib, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return kib / 1024
}

func settledRSS() int {
	runtime.GC()
	debug.FreeOSMemory()
	return rss(os.Getpid())
}

// beside measures the healthy account beside a hanging one.
func beside(h *hosts, hanging, healthy *sdk.Client, hangLimit, healthyLimit time.Duration) {
	h.of("konto-a").hangNext.Store(true)
	done := make(chan struct{})
	go func() { _ = list(hanging, hangLimit); close(done) }()
	time.Sleep(500 * time.Millisecond)
	start := time.Now()
	err := list(healthy, healthyLimit)
	fmt.Printf("healthy account beside a hanging one (limit %s): %s, %s\n", hangLimit, ms(time.Since(start)), verdict(err))
	<-done
	fmt.Printf("konto-b: %s\n", h.count("konto-b"))
}

func accounts(mode string) {
	h := newHosts()
	const limit = 3 * time.Second
	switch mode {
	case "alone":
		start := time.Now()
		c := mustClient("konto-b")
		fmt.Printf("load the core and sign in: %s; konto-b: %s\n", ms(time.Since(start)), h.count("konto-b"))
		start = time.Now()
		c2 := mustClient("konto-a")
		fmt.Printf("sign in with a loaded core: %s\n", ms(time.Since(start)))
		start = time.Now()
		err := list(c, 10*time.Second)
		fmt.Printf("one call: %s, %s; konto-b: %s\n", ms(time.Since(start)), verdict(err), h.count("konto-b"))
		runtime.KeepAlive(c2)
	case "shared":
		a, b := mustClient("konto-a"), mustClient("konto-b")
		beside(h, a, b, limit, 10*time.Second)
	case "short":
		a, b := mustClient("konto-a"), mustClient("konto-b")
		beside(h, a, b, time.Second, 10*time.Second)
	case "own":
		a := mustClient("konto-a")
		sdkCore = nil
		b := mustClient("konto-b")
		beside(h, a, b, limit, 10*time.Second)
	case "parallel":
		// Public API only: both accounts sign in at the same time, as after
		// the start of the daemon.
		var a, b *sdk.Client
		var wg sync.WaitGroup
		wg.Go(func() { a = mustClient("konto-a") })
		wg.Go(func() { b = mustClient("konto-b") })
		wg.Wait()
		beside(h, a, b, limit, 10*time.Second)
		// The next client of konto-a (D94) goes to the core that the
		// variable holds, whichever that is.
		a2, b2 := mustClient("konto-a"), mustClient("konto-b")
		fmt.Print("after a reconnect of both: ")
		beside(h, a2, b2, limit, 10*time.Second)
	case "expired":
		// The limit of the healthy account ends while its call waits for
		// the core. The call enters the core too late and fails.
		a, b := mustClient("konto-a"), mustClient("konto-b")
		beside(h, a, b, limit, time.Second)
		err := list(b, 10*time.Second)
		fmt.Printf("next call of the healthy client: %s\n", verdict(err))
	case "queue", "slot", "handover":
		// Three requests for the hanging account, one second apart, each
		// with its own limit. How long does the healthy account wait? With
		// "slot" only one call of the hanging client is in the SDK; the
		// others wait outside. With "handover" the next call gets the slot
		// 10 ms later: the lock of the SDK is not in order of arrival, and
		// a call that arrives at once can overtake the healthy account.
		slot := make(chan struct{}, 1)
		a, b := mustClient("konto-a"), mustClient("konto-b")
		h.of("konto-a").hangAll.Store(true)
		var wg sync.WaitGroup
		for i := range 3 {
			wg.Go(func() {
				time.Sleep(time.Duration(i) * time.Second)
				end := time.Now().Add(limit)
				if mode != "queue" {
					select {
					case slot <- struct{}{}:
						defer func() {
							if mode == "handover" {
								time.Sleep(10 * time.Millisecond)
							}
							<-slot
						}()
					case <-time.After(limit):
						return
					}
				}
				_ = list(a, time.Until(end))
			})
		}
		time.Sleep(2500 * time.Millisecond)
		start := time.Now()
		err := list(b, 10*time.Second)
		fmt.Printf("healthy account behind three hanging calls (limit %s, one per second): %s, %s\n", limit, ms(time.Since(start)), verdict(err))
		wg.Wait()
	case "signin":
		// The sign-in itself hangs.
		b := mustClient("konto-b")
		h.of("konto-a").hangAll.Store(true)
		done := make(chan struct{})
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), limit)
			defer cancel()
			_, err := client(ctx, "konto-a")
			fmt.Printf("hanging sign-in: %v\n", verdict(err))
			close(done)
		}()
		time.Sleep(500 * time.Millisecond)
		start := time.Now()
		err := list(b, 10*time.Second)
		fmt.Printf("healthy account beside a hanging sign-in: %s, %s\n", ms(time.Since(start)), verdict(err))
		<-done
	case "memory":
		fmt.Printf("cores=0 rss=%d MiB\n", settledRSS())
		var keep []*sdk.Client
		for i := range 4 {
			sdkCore = nil
			start := time.Now()
			keep = append(keep, mustClient(fmt.Sprintf("konto-%d", i)))
			took := time.Since(start)
			fmt.Printf("cores=%d rss=%d MiB, load and sign in %s\n", i+1, settledRSS(), ms(took))
		}
		runtime.KeepAlive(keep)
	case "helper":
		helpers(h)
	case "child":
		child(h)
	default:
		fmt.Println("unknown mode", mode)
		os.Exit(2)
	}
}

// child is the helper process of one account: each line on stdin is one
// call; "hang" makes it hang.
func child(h *hosts) {
	c := mustClient("konto")
	fmt.Println("ready", settledRSS())
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		if in.Text() == "hang" {
			h.of("konto").hangNext.Store(true)
		}
		fmt.Println(verdict(list(c, 3*time.Second)))
	}
}

type helper struct {
	in  io.WriteCloser
	out *bufio.Scanner
	cmd *exec.Cmd
}

func startHelper() helper {
	cmd := exec.Command(os.Args[0], "accounts", "child") // #nosec G204 G702 -- the program starts itself
	in, err := cmd.StdinPipe()
	if err != nil {
		panic(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		panic(err)
	}
	if err := cmd.Start(); err != nil {
		panic(err)
	}
	return helper{in, bufio.NewScanner(out), cmd}
}

func (p helper) read() string {
	if !p.out.Scan() {
		panic(errors.Join(errors.New("the helper ended"), p.out.Err()))
	}
	return p.out.Text()
}

func helpers(*hosts) {
	fmt.Printf("parent without core: rss=%d MiB\n", settledRSS())
	start := time.Now()
	a := startHelper()
	b := startHelper()
	fmt.Printf("konto-a: %s MiB, ", a.read())
	fmt.Printf("konto-b: %s MiB, both ready after %s\n", b.read(), ms(time.Since(start)))
	_, _ = io.WriteString(a.in, "hang\n")
	time.Sleep(500 * time.Millisecond)
	start = time.Now()
	_, _ = io.WriteString(b.in, "call\n")
	fmt.Printf("healthy account beside a hanging one: %s, ", b.read())
	fmt.Println(ms(time.Since(start)))
	fmt.Printf("hanging account: %s\n", a.read())
	for _, p := range []helper{a, b} {
		_ = p.in.Close()
		_ = p.cmd.Wait()
	}
}
