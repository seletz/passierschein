// Package queue makes sure that the daemon shows at most one approval
// request at a time, and that a request without a decision ends after the
// wait time with the outcome timeout (D30).
//
// A [Queue] wraps a [approval.UI]. Requests wait in the order of their
// calls. The wait time starts when the request is shown, not when it
// enters the queue.
package queue

import (
	"context"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/audit"
	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/device"
)

// Queue is a [approval.UI] that serialises the requests to the UI behind
// it.
type Queue struct {
	ui      approval.UI
	clock   clock.Clock
	timeout time.Duration
	// slots is a semaphore with one place. A channel gives a fair order
	// and lets a waiting caller leave when its context ends.
	slots chan struct{}
	// devices is nil without the approval on a device.
	devices Devices
}

// Devices shows a request on the devices of the human, beside the UI on the
// Mac. [device.Desk] implements it.
type Devices interface {
	// Allowed reports whether a device may approve the request (D115).
	Allowed(req approval.Request) bool
	// Open gives the request to the devices until the deadline. It returns
	// nil if no device gets it.
	Open(req approval.Request, deadline time.Time) *device.Ticket
}

// SetDevices adds the devices. Call it before the first request.
func (q *Queue) SetDevices(d Devices) { q.devices = d }

// New returns a Queue. A zero timeout means [approval.DefaultTimeout]. A
// nil clock means the system clock.
func New(ui approval.UI, clk clock.Clock, timeout time.Duration) *Queue {
	if timeout <= 0 {
		timeout = approval.DefaultTimeout
	}
	// The approval app accepts 1 to 3600 seconds only. A value outside the
	// range would end each request with ui_failed, so the queue clamps it.
	timeout = min(max(timeout, approval.MinTimeoutSeconds*time.Second), approval.MaxTimeoutSeconds*time.Second)
	if clk == nil {
		clk = clock.System{}
	}
	return &Queue{ui: ui, clock: clk, timeout: timeout, slots: make(chan struct{}, 1)}
}

// Timeout returns the wait time.
func (q *Queue) Timeout() time.Duration { return q.timeout }

// Approve waits for its turn and then shows the request. It sets
// TimeoutSeconds of the request to the wait time. If the UI gives no
// decision in time, Approve cancels the context of the UI and returns the
// outcome timeout. If ctx ends first, Approve returns its error.
//
// With devices, the Mac and each allowed device show the same request. The
// first valid decision counts; the other views end (D114). A failure of the
// UI on the Mac ends the request, also if a device could still decide.
//
// The queue frees its place only after the UI call returned. A UI must
// therefore end its call when its context ends.
func (q *Queue) Approve(ctx context.Context, req approval.Request) (approval.Decision, error) {
	select {
	case q.slots <- struct{}{}:
	case <-ctx.Done():
		return approval.Decision{}, ctx.Err()
	}
	defer func() { <-q.slots }()

	timeout := q.timeout
	if q.devices != nil && q.devices.Allowed(req) {
		timeout = approval.DeviceTimeout
	}
	start := q.clock.Now()
	deadline := start.Add(timeout)
	timer := q.clock.NewTimer(timeout)
	defer timer.Stop()
	req.TimeoutSeconds = int(timeout / time.Second)

	var ticket *device.Ticket
	var onDevice <-chan device.Decided // nil: no device gets the request
	if q.devices != nil {
		if ticket = q.devices.Open(req, deadline); ticket != nil {
			onDevice = ticket.Decided()
			// Nothing stays open, also after a panic or the end of ctx.
			defer ticket.Close(device.ErrExpired)
		}
	}
	// close takes the request away from the devices. It returns the
	// decision of a device that came first.
	closeTicket := func(reason error) (approval.Decision, bool) {
		if ticket == nil || ticket.Close(reason) {
			return approval.Decision{}, false
		}
		return deviceDecision(<-onDevice), true
	}

	uiCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		d   approval.Decision
		err error
	}
	done := make(chan result, 1)
	go func() {
		d, err := q.ui.Approve(uiCtx, req)
		done <- result{d, err}
	}()

	select {
	case r := <-done:
		late := clock.Passed(q.clock.Now(), deadline)
		reason := device.ErrDecided
		if late || r.err != nil || r.d.Outcome == approval.OutcomeTimeout {
			reason = device.ErrExpired
		}
		if d, ok := closeTicket(reason); ok {
			return d, nil
		}
		if late && r.err == nil {
			// The Mac slept over the deadline: the timer is late, the
			// decision too (D113).
			return timedOut(req, timeout), nil
		}
		r.d.Device = nil
		if q.devices != nil && (r.d.Outcome == approval.OutcomeApproved || r.d.Outcome == approval.OutcomeDenied) {
			r.d.Device = &audit.Device{DecidedVia: audit.DecidedMac}
			if ticket != nil {
				r.d.Device.NoticeSentAt = ticket.NoticeSentAt()
			}
		}
		return r.d, r.err
	case d := <-onDevice:
		cancel() // closes the popup, also while Touch ID waits
		<-done
		return deviceDecision(d), nil
	case <-timer.C():
		d, ok := closeTicket(device.ErrExpired)
		cancel()
		<-done
		if ok {
			return d, nil
		}
		return timedOut(req, timeout), nil
	case <-ctx.Done():
		_, _ = closeTicket(device.ErrExpired)
		cancel()
		<-done
		return approval.Decision{}, ctx.Err()
	}
}

// deviceDecision returns the decision with the facts for the audit log.
func deviceDecision(d device.Decided) approval.Decision {
	d.Decision.Device = &d.Device
	return d.Decision
}

func timedOut(req approval.Request, timeout time.Duration) approval.Decision {
	return approval.Decision{
		Version:               approval.Version,
		Type:                  approval.TypeDecision,
		RequestID:             req.RequestID,
		Outcome:               approval.OutcomeTimeout,
		ApprovedCredentialIDs: []string{},
		ElapsedMS:             timeout.Milliseconds(),
	}
}

// Notify passes the notice to the UI at once. A notice does not wait in
// the queue: a fault must reach the human also while a request is open.
func (q *Queue) Notify(ctx context.Context, n approval.Notice) error {
	return q.ui.Notify(ctx, n)
}
