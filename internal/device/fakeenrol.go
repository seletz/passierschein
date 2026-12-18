package device

import (
	"context"
	"os"
	"path/filepath"

	"github.com/seletz/passierschein/internal/approval"
	"github.com/seletz/passierschein/internal/token"
)

// FakeEnrolFile is the file in which [FakeEnrolUI] shows the QR code.
const FakeEnrolFile = "enrolment.json"

// FakeEnrolUI enrols a device without a human and without Touch ID, for
// tests with the fake backend (D109). It writes the text of the QR code to a
// file with the mode 0600 and removes the file with the end of the window.
// It has no auth key: the test joins its node itself.
type FakeEnrolUI struct{ Dir string }

var skipped = approval.AuthResult{Policy: "skipped", OK: true}

// Open opens the window.
func (FakeEnrolUI) Open(context.Context) (Opening, error) { return Opening{Auth: skipped}, nil }

// Show writes the file and waits for the end of the window.
func (f FakeEnrolUI) Show(ctx context.Context, qr token.Token) error {
	if err := os.MkdirAll(f.Dir, 0o700); err != nil {
		return err
	}
	path := filepath.Join(f.Dir, FakeEnrolFile)
	_ = os.Remove(path)
	defer func() { _ = os.Remove(path) }()
	if err := os.WriteFile(path, []byte(qr.Reveal()+"\n"), 0o600); err != nil {
		return err
	}
	<-ctx.Done()
	return nil
}

// Confirm accepts the device.
func (FakeEnrolUI) Confirm(_ context.Context, c Candidate) (Naming, error) {
	return Naming{Name: "test-" + c.Fingerprint[:8], Auth: skipped}, nil
}
