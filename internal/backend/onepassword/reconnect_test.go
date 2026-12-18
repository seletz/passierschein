package onepassword

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/backend"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/token"
)

// Messages of the SDK core v0.4.1, recorded offline with a synthetic token
// and a fake transport (issue 198). The core appends its stack trace; the
// names of its functions contain words such as "authenticate".
const (
	sdkTrace = " (recovered by wazero)\nwasm stack trace:\n" +
		"\textism:host/env.http_request(i64,i64) i64\n" +
		"\top_extism_core.wasm._ZN86_$LT$op_sdk_b5_client..UnauthenticatedSession$u20$as$u20$op_sdk_b5_client..Session$GT$7request(i32,i32,i32)\n" +
		"\top_extism_core.wasm._ZN16op_sdk_b5_client9auth_flow20authenticate_session(i32,i32,i32)\n"
	sdkNoNetwork = `Post "https://beispiel.1password.com/api/v3/auth/start?": dial tcp: lookup beispiel.1password.com: no such host` + sdkTrace
	sdkCutOff    = `Post "https://beispiel.1password.com/api/v3/auth/start?": read tcp: connection reset by peer` + sdkTrace
	// sdkDead is the answer of a client whose session refresh was cut off:
	// it waits for a lock that nobody releases.
	sdkDead = "wasm error: unreachable\nwasm stack trace:\n" +
		"\top_extism_core.wasm._ZN3std3sys4sync7condvar10no_threads7Condvar4wait(i32,i32)\n" +
		"\top_extism_core.wasm._ZN7parking6Parker4park(i32)\n" +
		"\top_extism_core.wasm.invoke() i32\n"
	sdkBadSession = "when decrypting request body: Aes(GcmFailedToDecrypt)"
	sdkRejected   = "error initializing client: authentication error: you are not authenticated"
)

func TestClassifyIgnoresStackTrace(t *testing.T) {
	// T61: the class comes from the message of the SDK, not from the
	// function names in the stack trace of the core. A missing network is
	// never "the token is rejected".
	tests := []struct {
		name, msg, class string
		code             protocol.Code
	}{
		{"no network", "error initializing client: " + sdkNoNetwork, classNetwork, protocol.CodeBackendUnavailable},
		{"connection cut off", sdkCutOff, classNetwork, protocol.CodeBackendUnavailable},
		{"time limit inside the core", `Post "https://beispiel.1password.com/api/v3/auth/start?": context deadline exceeded` + sdkTrace, classTimeout, protocol.CodeBackendUnavailable},
		{"dead client", sdkDead, classCore, protocol.CodeBackendUnavailable},
		{"trap inside the sign-in", "wasm error: unreachable" + sdkTrace, classCore, protocol.CodeBackendUnavailable},
		{"broken session", sdkBadSession, classUnknown, protocol.CodeBackendUnavailable},
		{"rejected token", sdkRejected, classAuth, protocol.CodeBackendLocked},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := classify("list vaults", errors.New(tt.msg))
			if e.Class != tt.class || backend.Code(e) != tt.code {
				t.Errorf("classify = %s/%s, want %s/%s", e.Class, backend.Code(e), tt.class, tt.code)
			}
			for _, word := range []string{"wasm._ZN", "beispiel.1password.com", "http_request"} {
				if strings.Contains(e.Error()+e.hint, word) {
					t.Errorf("the error repeats the text of the SDK: %v", e)
				}
			}
		})
	}
}

// clients gives a new fake client at each connect and records them.
type clients struct {
	mu    sync.Mutex
	newOf func() *fakeAPI
	made  []*fakeAPI
	err   error // connect fails with err
}

func (c *clients) connect(context.Context, token.Token, string) (api, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	a := c.newOf()
	c.made = append(c.made, a)
	if c.err != nil {
		return nil, c.err
	}
	return a, nil
}

func (c *clients) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.made)
}

func (c *clients) last() *fakeAPI {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.made[len(c.made)-1]
}

func (c *clients) fail(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.err = err
}

// testClock is a clock that the test moves.
type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *testClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

const testRetry = 30 * time.Second

// reconnectWorld builds the backend with one account (Backend) or with two
// (Accounts), so that each test covers both paths. clients are those of
// the account of devVault.
func reconnectWorld(t *testing.T, accounts bool) (backend.Backend, *clients, *testClock, *bytes.Buffer) {
	t.Helper()
	cl := &clients{newOf: newFakeAPI}
	clock := &testClock{t: time.Date(2026, 12, 18, 8, 0, 0, 0, time.UTC)}
	logs := &bytes.Buffer{}
	log := slog.New(slog.NewTextHandler(logs, nil))
	var be backend.Backend
	var err error
	if accounts {
		other := &clients{newOf: newFirmaAPI}
		be, err = newAccounts(AccountsOptions{
			Accounts: []Account{
				{Name: "privat", Vaults: []string{devVault}, Token: testToken(t)},
				{Name: "firma", Vaults: []string{firmaVault}, Token: token.New("ops_beispiel-firma-0815")},
			},
			Logger: log, CallTimeout: 2 * time.Second, RetryAfter: testRetry, Now: clock.now,
		}, func(account string) connectFunc {
			if account == "firma" {
				return other.connect
			}
			return cl.connect
		})
		t.Cleanup(func() {
			if n := other.count(); n > 1 {
				t.Errorf("the other account connected %d times, want at most 1", n)
			}
		})
	} else {
		be, err = newBackend(Options{Vaults: []string{devVault}, Token: testToken(t), Logger: log,
			CallTimeout: 2 * time.Second, RetryAfter: testRetry, Now: clock.now}, cl.connect)
	}
	if err != nil {
		t.Fatal(err)
	}
	return be, cl, clock, logs
}

// bothPaths runs a test with Backend and with Accounts.
func bothPaths(t *testing.T, f func(t *testing.T, accounts bool)) {
	t.Helper()
	for _, accounts := range []bool{false, true} {
		t.Run(fmt.Sprintf("accounts=%v", accounts), func(t *testing.T) { f(t, accounts) })
	}
}

var dbRef = ref(devVault, "datenbank-dev", "password")

func mustResolve(t *testing.T, be backend.Backend) {
	t.Helper()
	if _, err := be.Resolve(context.Background(), dbRef); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
}

func TestReconnectAfterLoss(t *testing.T) {
	// T61: a call fails with an error that can come from a dead client;
	// the next call builds a new client and succeeds, with no restart.
	losses := []struct {
		name string
		err  error
		code protocol.Code
	}{
		{"no network", errors.New(sdkNoNetwork), protocol.CodeBackendUnavailable},
		{"connection cut off", errors.New(sdkCutOff), protocol.CodeBackendUnavailable},
		{"time limit", context.DeadlineExceeded, protocol.CodeBackendUnavailable},
		{"dead client", errors.New(sdkDead), protocol.CodeBackendUnavailable},
		{"broken session", errors.New(sdkBadSession), protocol.CodeBackendUnavailable},
		{"session ended", errors.New("bad credentials, please retry: failed to authenticate"), protocol.CodeBackendLocked},
	}
	for _, loss := range losses {
		t.Run(loss.name, func(t *testing.T) {
			bothPaths(t, func(t *testing.T, accounts bool) {
				be, cl, clock, logs := reconnectWorld(t, accounts)
				ctx := context.Background()
				mustResolve(t, be)
				clock.advance(8 * time.Hour)
				dead := cl.last()
				dead.setErr("get", loss.err)
				dead.setErr("items", loss.err)
				dead.setErr("vaults", loss.err)
				if _, err := be.Read(ctx, dbRef); backend.Code(err) != loss.code {
					t.Fatalf("Read during the loss = %v, want %s", err, loss.code)
				}
				// The pinned IDs stay: Read works without a new Resolve.
				v, err := be.Read(ctx, dbRef)
				if err != nil || v.Reveal() != markerValue {
					t.Fatalf("Read after the loss = %v, want the value", err)
				}
				if n := cl.count(); n != 2 {
					t.Errorf("clients = %d, want 2", n)
				}
				noLeak(t, logs.String())
				if strings.Contains(logs.String(), "wasm._ZN") || strings.Contains(logs.String(), "beispiel.1password.com") {
					t.Errorf("the log repeats the text of the SDK: %s", logs)
				}
			})
		})
	}
}

func TestReconnectKeepsClient(t *testing.T) {
	// T61: an answer of 1Password or a fault of a38 says nothing against
	// the client; a new sign-in cannot help and costs requests.
	for name, err := range map[string]error{
		"not found":   errors.New("item not found"),
		"rate limit":  errRateLimit,
		"input":       errors.New("invalid user input: something new"),
		"integration": errors.New("invalid user input: integration version was too long"),
	} {
		t.Run(name, func(t *testing.T) {
			bothPaths(t, func(t *testing.T, accounts bool) {
				be, cl, clock, _ := reconnectWorld(t, accounts)
				mustResolve(t, be)
				for range 3 {
					clock.advance(time.Hour)
					cl.last().setErr("get", err)
					if _, err := be.Read(context.Background(), dbRef); err == nil {
						t.Fatal("Read gave no error")
					}
				}
				if n := cl.count(); n != 1 {
					t.Errorf("clients = %d, want 1", n)
				}
			})
		})
	}
}

func TestReconnectRejectedToken(t *testing.T) {
	// T61: a rejected token stays locked and causes no loop of sign-ins:
	// at most one new client for each retry interval, and no call to the
	// client that was rejected.
	bothPaths(t, func(t *testing.T, accounts bool) {
		be, cl, clock, _ := reconnectWorld(t, accounts)
		mustResolve(t, be)
		clock.advance(time.Hour)
		old := cl.last()
		old.setErr("get", errors.New(sdkRejected))
		cl.fail(errors.New(sdkRejected))
		before := len(old.callList())
		// 100 calls in 100 seconds.
		for i := range 100 {
			if _, err := be.Read(context.Background(), dbRef); backend.Code(err) != protocol.CodeBackendLocked {
				t.Fatalf("call %d: %v, want backend_locked", i, err)
			}
			clock.advance(time.Second)
		}
		if n := cl.count() - 1; n > 4 {
			t.Errorf("sign-ins in 100 s = %d, want at most 4", n)
		}
		if n := len(old.callList()) - before; n != 1 {
			t.Errorf("calls to the rejected client = %d, want 1", n)
		}
	})
}

func TestReconnectLimit(t *testing.T) {
	// T61: the retry interval limits the new clients also if each client
	// fails. Inside the interval a client that only lost a request stays
	// in use, because it can recover; a dead client does not.
	tests := []struct {
		name string
		err  error
		// recovers: the old client works again inside the interval.
		recovers bool
	}{
		{"lost request", errors.New(sdkNoNetwork), true},
		{"dead client", errors.New(sdkDead), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bothPaths(t, func(t *testing.T, accounts bool) {
				be, cl, clock, _ := reconnectWorld(t, accounts)
				ctx := context.Background()
				mustResolve(t, be)
				clock.advance(5 * time.Second)
				cl.last().setErr("get", tt.err)
				for range 10 {
					if _, err := be.Read(ctx, dbRef); backend.Code(err) != protocol.CodeBackendUnavailable {
						t.Fatalf("Read = %v, want backend_unavailable", err)
					}
				}
				if n := cl.count(); n != 1 {
					t.Errorf("clients inside the interval = %d, want 1", n)
				}
				cl.last().setErr("get", nil)
				if _, err := be.Read(ctx, dbRef); (err == nil) != tt.recovers {
					t.Errorf("Read inside the interval = %v, want success %v", err, tt.recovers)
				}
				clock.advance(testRetry)
				if _, err := be.Read(ctx, dbRef); err != nil {
					t.Errorf("Read after the interval = %v", err)
				}
			})
		})
	}
}

func TestReconnectWithoutNetworkKeepsOldClient(t *testing.T) {
	// T61: the Mac wakes up, and the network needs some seconds. The new
	// sign-in fails; the old client stays in use until the next attempt,
	// so a38 works as soon as the network works.
	bothPaths(t, func(t *testing.T, accounts bool) {
		be, cl, clock, _ := reconnectWorld(t, accounts)
		ctx := context.Background()
		mustResolve(t, be)
		old := cl.last()
		clock.advance(8 * time.Hour)
		old.setErr("get", errors.New(sdkNoNetwork))
		cl.fail(errors.New(sdkNoNetwork))
		for range 3 {
			if _, err := be.Read(ctx, dbRef); backend.Code(err) != protocol.CodeBackendUnavailable {
				t.Fatalf("Read = %v, want backend_unavailable", err)
			}
		}
		old.setErr("get", nil)
		clock.advance(3 * time.Second)
		if _, err := be.Read(ctx, dbRef); err != nil {
			t.Errorf("Read with the network back = %v", err)
		}
		if n := cl.count(); n != 2 {
			t.Errorf("sign-ins = %d, want 2", n)
		}
	})
}

func TestReconnectAfterCanceledRequest(t *testing.T) {
	// T61: the end of a request cuts off the call in the core, also in the
	// middle of a sign-in. The client can be dead after that, so the next
	// call uses a new one. The caller gets the error of its context.
	bothPaths(t, func(t *testing.T, accounts bool) {
		be, cl, clock, _ := reconnectWorld(t, accounts)
		mustResolve(t, be)
		clock.advance(time.Hour)
		old := cl.last()
		old.mu.Lock()
		old.block = true
		old.mu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		if _, err := be.Read(ctx, dbRef); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Read = %v, want the error of the context", err)
		}
		if _, err := be.Read(context.Background(), dbRef); err != nil {
			t.Errorf("next Read = %v", err)
		}
		if n := cl.count(); n != 2 {
			t.Errorf("clients = %d, want 2", n)
		}
	})
}

func TestReconnectOnceForConcurrentCalls(t *testing.T) {
	// T61: many calls lose the same client; one new client serves all. A
	// late error of the old client does not drop the new one.
	bothPaths(t, func(t *testing.T, accounts bool) {
		be, cl, clock, _ := reconnectWorld(t, accounts)
		mustResolve(t, be)
		clock.advance(time.Hour)
		cl.last().setErr("get", errors.New(sdkDead))
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				_, _ = be.Read(context.Background(), dbRef)
				if _, err := be.Read(context.Background(), dbRef); err != nil {
					t.Errorf("second Read = %v", err)
				}
			})
		}
		wg.Wait()
		if n := cl.count(); n != 2 {
			t.Errorf("clients = %d, want 2", n)
		}
	})
}

func TestAccountStateDuringLossAndAfter(t *testing.T) {
	// T61: the state of each account is right during the loss and after
	// the recovery. A lost network is unreachable, not locked, and the
	// other account stays ok.
	be, cl, clock, _ := reconnectWorld(t, true)
	accounts := be.(*Accounts)
	ctx := context.Background()
	check := func(when string, want protocol.Code) {
		t.Helper()
		states := accounts.Check(ctx, time.Second)
		if got := backend.Code(states[0].Err); got != want {
			t.Errorf("%s: privat = %v, want %q", when, states[0].Err, want)
		}
		if states[1].Err != nil {
			t.Errorf("%s: firma = %v, want ok", when, states[1].Err)
		}
	}
	check("before", "")
	clock.advance(time.Hour)
	cl.last().setErr("vaults", errors.New(sdkNoNetwork))
	cl.fail(errors.New(sdkNoNetwork))
	check("loss", protocol.CodeBackendUnavailable)
	check("loss, new sign-in fails", protocol.CodeBackendUnavailable)
	cl.fail(nil)
	clock.advance(testRetry)
	check("after", "")
}
