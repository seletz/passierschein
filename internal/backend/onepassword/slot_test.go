package onepassword

import (
	"context"
	"errors"
	"log/slog"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/token"
)

// coreAPI is a client of a fake SDK whose clients share one core, as in the
// SDK v0.4.1: the core runs one call after the other, in the order of their
// arrival, and the wait for the core does not obey the context.
type coreAPI struct {
	*fakeAPI
	core chan struct{} // capacity 1; blocked senders wait in order
	in   atomic.Int32  // calls of this client that are in the SDK
	most atomic.Int32  // the highest value of in
}

func (a *coreAPI) ListVaults(ctx context.Context) ([]vaultInfo, error) {
	n := a.in.Add(1)
	defer a.in.Add(-1)
	for m := a.most.Load(); n > m && !a.most.CompareAndSwap(m, n); m = a.most.Load() {
	}
	a.core <- struct{}{}
	defer func() { <-a.core }()
	return a.fakeAPI.ListVaults(ctx)
}

// waitFor waits until ok is true.
func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); !ok(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("timeout: %s", what)
		}
	}
}

func TestHangingAccountDoesNotQueueInSharedCore(t *testing.T) {
	// T66: the accounts share one core of the SDK (G62). Three calls of one
	// account hang. A healthy account waits only for the call that is in
	// the core, not for the calls that wait behind it.
	core := make(chan struct{}, 1)
	hang := &coreAPI{core: core, fakeAPI: newFirmaAPI()}
	hang.block = true
	good := &coreAPI{core: core, fakeAPI: newFakeAPI()}
	be, err := newAccounts(AccountsOptions{
		Accounts: []Account{
			{Name: "firma", Vaults: []string{firmaVault}, Token: token.New("ops_beispiel-firma-0815")},
			{Name: "privat", Vaults: []string{devVault}, Token: testToken(t)},
		},
		Logger: slog.New(slog.DiscardHandler), CallTimeout: 20 * time.Second,
	}, func(account string) connectFunc {
		return func(context.Context, token.Token, string) (api, error) {
			if account == "firma" {
				return hang, nil
			}
			return good, nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	firma, privat := be.byName["firma"].backend, be.byName["privat"].backend

	ask := func(ctx context.Context) chan error {
		done := make(chan error, 1)
		go func() { _, err := firma.Vaults(ctx); done <- err }()
		return done
	}
	first, endFirst := context.WithCancel(context.Background())
	defer endFirst()
	rest, endRest := context.WithCancel(context.Background())
	defer endRest()
	firstDone := ask(first)
	waitFor(t, "the first call is in the core", func() bool { return len(hang.callList()) == 1 })
	second, third := ask(rest), ask(rest)
	time.Sleep(50 * time.Millisecond) // both calls wait now

	type answer struct {
		vaults []string
		err    error
	}
	healthy := make(chan answer, 1)
	go func() {
		vs, err := privat.Vaults(context.Background())
		healthy <- answer{vs, err}
	}()
	waitFor(t, "the healthy account waits for the core", func() bool { return good.in.Load() == 1 })
	endFirst()
	if err := <-firstDone; !errors.Is(err, context.Canceled) {
		t.Errorf("first call = %v, want the error of its context", err)
	}
	select {
	case got := <-healthy:
		if got.err != nil || !reflect.DeepEqual(got.vaults, []string{devVault}) {
			t.Errorf("healthy account = %v, %v", got.vaults, got.err)
		}
	case <-time.After(2 * time.Second):
		t.Error("the healthy account waits for the other calls of the hanging account")
	}
	endRest()
	for _, done := range []chan error{second, third} {
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("waiting call = %v, want the error of its context", err)
		}
	}
	if n := hang.most.Load(); n != 1 {
		t.Errorf("calls of the hanging account in the SDK at the same time = %d, want 1", n)
	}
}

func TestWaitingCallEndsOutsideTheSDK(t *testing.T) {
	// T66: a call whose time ends while it waits for an earlier call of its
	// client does not reach the SDK.
	fake := newFakeAPI()
	fake.block = true
	a := newSlotAPI(fake)
	first, endFirst := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := a.ListVaults(first); done <- err }()
	waitFor(t, "the first call is in the SDK", func() bool { return len(fake.callList()) == 1 })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, err := a.ListItems(ctx, "v-dev"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("ListItems = %v, want the error of the context", err)
	}
	if _, err := a.GetItem(ctx, "v-dev", "i-db"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("GetItem = %v, want the error of the context", err)
	}
	if calls := fake.callList(); len(calls) != 1 {
		t.Errorf("calls in the SDK = %v, want only the first", calls)
	}
	endFirst()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("first call = %v, want the error of its context", err)
	}
	fake.mu.Lock()
	fake.block = false
	fake.mu.Unlock()
	if _, err := a.ListVaults(context.Background()); err != nil {
		t.Errorf("ListVaults after the end of the first call = %v", err)
	}
}

func TestNextCallAfterFailureComesLater(t *testing.T) {
	// T66: the lock of the SDK is not in order of arrival. After a failed
	// call the next call of the same client enters the SDK a moment later,
	// so that a waiting account gets the core first. The caller of the
	// failed call does not wait for that.
	fake := newFakeAPI()
	fake.setErr("vaults", errors.New(sdkNoNetwork))
	a := newSlotAPI(fake)
	start := time.Now()
	if _, err := a.ListVaults(context.Background()); err == nil {
		t.Fatal("ListVaults gave no error")
	}
	if len(a.slot) != 1 {
		t.Error("the slot is free at once after a failed call")
	}
	if _, err := a.ListItems(context.Background(), "v-dev"); err != nil {
		t.Fatalf("ListItems = %v", err)
	}
	if d := time.Since(start); d < handover {
		t.Errorf("the next call came after %s, want at least %s", d, handover)
	}
	// A call after a success does not wait.
	if len(a.slot) != 0 {
		t.Error("the slot is not free after a call without error")
	}
}
