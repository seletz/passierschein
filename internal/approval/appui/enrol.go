package appui

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/token"
)

// errStopped: the human did not confirm a step of an enrolment.
var errStopped = errors.New("the human canceled the step or its time ended")

// Enrolment shows the enrolment of a device with the approval app (UC21). It
// implements [device.EnrolUI]. Each step is one start of the app with the same
// contract as a request: one message on its standard input, one answer and an
// exit code. The end of the context kills the app.
type Enrolment struct{ ui *UI }

var _ device.EnrolUI = Enrolment{}

// Enrolment returns the view for the enrolment of a device.
func (u *UI) Enrolment() Enrolment { return Enrolment{ui: u} }

// Open implements [device.EnrolUI].
func (e Enrolment) Open(ctx context.Context) (device.Opening, error) {
	a, err := e.ask(ctx, approval.EnrolmentRequest{Step: approval.StepOpen}, device.OpenTimeout)
	if err != nil {
		return device.Opening{}, err
	}
	if a.AuthKey == "" {
		return device.Opening{}, errors.New("appui: the answer has no auth key")
	}
	return device.Opening{AuthKey: token.New(a.AuthKey), Auth: *a.Auth}, nil
}

// Show implements [device.EnrolUI]. The app shows the QR code until ctx ends.
// It ends before only if the human cancels or the time is over.
func (e Enrolment) Show(ctx context.Context, qr token.Token) error {
	_, err := e.ask(ctx, approval.EnrolmentRequest{Step: approval.StepShow, QR: qr.Reveal()}, device.EnrolLifetime)
	if err == nil {
		err = errors.New("appui: the app confirmed the QR code, which asks nothing")
	}
	return err
}

// Confirm implements [device.EnrolUI].
func (e Enrolment) Confirm(ctx context.Context, c device.Candidate) (device.Naming, error) {
	a, err := e.ask(ctx, approval.EnrolmentRequest{
		Step: approval.StepConfirm, Fingerprint: c.Fingerprint, ClaimedName: c.ClaimedName, TakenNames: c.TakenNames,
	}, c.Left)
	if err != nil {
		return device.Naming{}, err
	}
	return device.Naming{Name: a.Name, Auth: *a.Auth}, nil
}

// ask runs one step. It returns an answer only if the human confirmed the step
// with a real authentication. No error holds the output of the app.
func (e Enrolment) ask(ctx context.Context, req approval.EnrolmentRequest, limit time.Duration) (approval.EnrolmentAnswer, error) {
	req.Version, req.Type, req.EnrolmentID = approval.Version, approval.TypeEnrolment, rand.Text()
	// The app closes the window itself at the end of the time.
	req.TimeoutSeconds = max(int(limit/time.Second), approval.MinTimeoutSeconds)
	if err := e.ui.prepare(ctx); err != nil {
		return approval.EnrolmentAnswer{}, err
	}
	in, err := json.Marshal(req)
	if err != nil {
		return approval.EnrolmentAnswer{}, errors.New("appui: cannot encode the step of the enrolment")
	}
	p, err := start(e.ui.path, in)
	if err != nil {
		return approval.EnrolmentAnswer{}, err
	}
	select {
	case err = <-p.done:
	case <-ctx.Done():
		p.killAndReap()
		return approval.EnrolmentAnswer{}, ctx.Err()
	}
	defer func() { clear(p.out.buf.Bytes()) }()
	var a approval.EnrolmentAnswer
	want, err := p.answer(err, &a)
	if err != nil {
		return approval.EnrolmentAnswer{}, err
	}
	if a.Outcome != want || a.Type != approval.TypeEnrolmentAnswer || a.Version != approval.Version || a.EnrolmentID != req.EnrolmentID {
		return approval.EnrolmentAnswer{}, errors.New("appui: the answer does not fit the step of the enrolment")
	}
	if want != approval.OutcomeApproved {
		return approval.EnrolmentAnswer{}, fmt.Errorf("appui: %w", errStopped)
	}
	if err := checkAuth(a.Auth); err != nil {
		return approval.EnrolmentAnswer{}, err
	}
	return a, nil
}
