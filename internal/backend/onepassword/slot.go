package onepassword

import "context"

// slotAPI lets one call of a client into the SDK at a time (G62).
//
// The clients of the SDK share one core, and the core runs one call after
// the other. A call waits for the core with a lock that does not obey its
// context. If an account hangs, each further call of the account would wait
// there, before the calls of the other accounts. So further calls wait
// here: an other account waits for one hanging call and not for all of
// them. A call whose context ends here does not reach the SDK.
//
// This costs no speed, because the core never runs two calls of a client at
// the same time. The slot belongs to the client and not to the account, so
// that a call that never ends cannot block the next client (D94).
type slotAPI struct {
	api  api
	slot chan struct{} // capacity 1
}

func newSlotAPI(a api) *slotAPI {
	return &slotAPI{api: a, slot: make(chan struct{}, 1)}
}

// inSlot runs f when the slot is free. It returns the error of ctx if ctx
// ends first.
func inSlot[T any](ctx context.Context, s *slotAPI, f func() (T, error)) (T, error) {
	var zero T
	select {
	case s.slot <- struct{}{}:
	case <-ctx.Done():
		return zero, ctx.Err()
	}
	defer func() { <-s.slot }()
	// Both cases can be ready at the same time.
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	return f()
}

func (s *slotAPI) ListVaults(ctx context.Context) ([]vaultInfo, error) {
	return inSlot(ctx, s, func() ([]vaultInfo, error) { return s.api.ListVaults(ctx) })
}

func (s *slotAPI) ListItems(ctx context.Context, vaultID string) ([]itemInfo, error) {
	return inSlot(ctx, s, func() ([]itemInfo, error) { return s.api.ListItems(ctx, vaultID) })
}

func (s *slotAPI) GetItem(ctx context.Context, vaultID, itemID string) (itemData, error) {
	return inSlot(ctx, s, func() (itemData, error) { return s.api.GetItem(ctx, vaultID, itemID) })
}
