package device

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"github.com/seletz/passierschein/internal/clock"
	"github.com/seletz/passierschein/internal/protocol"
	"github.com/seletz/passierschein/internal/session"
	"github.com/seletz/passierschein/internal/token"
)

// NoticeDelay is the time without a decision after which the daemon sends
// the notice on an unlocked Mac (D112). The value is not measured.
const NoticeDelay = 20 * time.Second

// maxNoticeName is the maximum length of the name in a notice, in characters
// (D135).
const maxNoticeName = 64

// Notice is everything that a notice says (D111). It leaves the tailnet and is
// readable on the lock screen (RI30): it has no field for another fact of the
// request.
type Notice struct {
	// Waiting is the number of the requests that wait, with the open one.
	Waiting int
	// Name is the world of a request from a VM, else the project (D135).
	Name string
	// Expires is the deadline of the request.
	Expires time.Time
}

// Notifier sends a notice to one device.
type Notifier interface {
	Notify(ctx context.Context, to token.Token, n Notice) error
}

// noticeName returns the one name that a notice gives away (D135, assumption).
// Both names come from the daemon, never from the agent.
func noticeName(f session.Facts) string {
	name := f.World
	if f.Origin == session.OriginLocal {
		name = f.Project
	}
	clean := make([]rune, 0, maxNoticeName)
	for _, r := range name {
		if len(clean) == maxNoticeName {
			break
		}
		if !protocol.IsControl(r) {
			clean = append(clean, r)
		}
	}
	return string(clean)
}

// pushToken is the form of a device token.
var pushToken = regexp.MustCompile(`^[0-9a-fA-F]{8,400}$`)

// notify sends at most one notice to each device for the ticket (D112): at
// once on a locked Mac, else after [NoticeDelay]. The end of the ticket
// stops it. A failure changes nothing for the request (D110).
func (d *Desk) notify(t *Ticket) {
	if d.locked == nil || !d.locked() {
		timer := d.clock.NewTimer(NoticeDelay)
		defer timer.Stop()
		select {
		case <-timer.C():
		case <-t.ended:
			return
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-t.ended:
			cancel()
		case <-ctx.Done():
		}
	}()

	type target struct {
		name, fingerprint string
		token             token.Token
	}
	var targets []target
	d.mu.Lock()
	if t.state == nil && !clock.Passed(d.clock.Now(), t.deadline) {
		for _, c := range d.devices {
			fp := DeviceFingerprint(c.Key, c.PlainKey)
			if p := d.pushTokens[fp]; p != "" {
				targets = append(targets, target{c.Name, fp, token.New(p)})
			}
		}
	}
	d.mu.Unlock()

	// The request itself waits too, whatever the count says.
	n := Notice{Waiting: 1, Name: noticeName(t.req.Verified), Expires: t.deadline}
	if d.waiting != nil {
		n.Waiting = max(1, d.waiting())
	}
	var wg sync.WaitGroup
	for _, g := range targets {
		wg.Go(func() {
			if err := d.notifier.Notify(ctx, g.token, n); err != nil {
				if ctx.Err() == nil {
					d.log.Warn("the notice for a device was not sent", "device", g.name, "reason", err)
				}
				return
			}
			d.mu.Lock()
			defer d.mu.Unlock()
			t.noticed[g.fingerprint] = d.clock.Now().UnixNano()
		})
	}
	wg.Wait()
}

// NoticeSentAt returns the time of the first notice in Unix nanoseconds, or
// 0 without one (D119).
func (t *Ticket) NoticeSentAt() int64 {
	t.desk.mu.Lock()
	defer t.desk.mu.Unlock()
	var first int64
	for _, at := range t.noticed {
		if first == 0 || at < first {
			first = at
		}
	}
	return first
}

// setPushToken stores or, with an empty text, deletes the token of a device.
// The caller holds the lock. Without its token a device gets no notice, but
// it can still decide (UC21): a failure is no error of the caller.
func (d *Desk) setPushToken(fingerprint, text string) {
	if text != "" && !pushToken.MatchString(text) {
		d.log.Warn("the device sent a device token that is not valid; it gets no notice")
		text = ""
	}
	if d.pushTokens[fingerprint] == text {
		return
	}
	delete(d.pushTokens, fingerprint)
	if text != "" {
		d.pushTokens[fingerprint] = text
	}
	if d.pushTokenPath == "" {
		return
	}
	if err := SavePushTokens(d.pushTokenPath, d.pushTokens); err != nil {
		d.log.Error("cannot write the device tokens", "reason", err)
	}
}

// loadPushTokens reads the tokens of the listed devices. A file that cannot
// be read costs the notices only, not the approval.
func (d *Desk) loadPushTokens() {
	d.pushTokens = map[string]string{}
	if d.pushTokenPath == "" {
		return
	}
	b, err := os.ReadFile(d.pushTokenPath)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	var stored map[string]string
	if err != nil || json.Unmarshal(b, &stored) != nil {
		// No detail: an error of the JSON can hold a part of the file.
		d.log.Warn("cannot read the device tokens; no device gets a notice", "path", d.pushTokenPath)
		return
	}
	for _, c := range d.devices {
		fp := DeviceFingerprint(c.Key, c.PlainKey)
		if p := stored[fp]; pushToken.MatchString(p) {
			d.pushTokens[fp] = p
		}
	}
}

// SavePushTokens writes the device tokens by fingerprint to a file with the
// mode 0600. They are state of the daemon, not configuration (G68).
func SavePushTokens(path string, tokens map[string]string) error {
	b, err := json.Marshal(tokens)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// CreateTemp gives the mode 0600.
	f, err := os.CreateTemp(dir, ".push-tokens-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(b)
	if err := errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
