package config

import (
	"errors"
	"sync"
)

// ErrNoFile means that the daemon runs without a configuration file that it
// can change.
var ErrNoFile = errors.New("the daemon has no configuration file")

// File is the configuration file of a running daemon. The daemon writes the
// admitted VMs and the devices into it (D91). It refuses each change if
// another program changed the file since the daemon read it. All methods are
// safe for concurrent use.
type File struct {
	path string

	mu   sync.Mutex
	data []byte // as the daemon read it or wrote it last
}

// NewFile returns the file with the content data, as the daemon read it. An
// empty path allows no change.
func NewFile(path string, data []byte) *File { return &File{path: path, data: data} }

// Change applies one edit to the file and returns the new configuration. If
// it returns an error, the file is as before.
func (f *File) Change(edit func(data []byte) (Edit, error)) (*Config, error) {
	if f == nil || f.path == "" {
		return nil, ErrNoFile
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	e, err := edit(f.data)
	if err != nil {
		return nil, &EditError{err}
	}
	cfg, err := Parse(e.Data)
	if err != nil {
		return nil, err
	}
	if err := Replace(f.path, f.data, e.Data); err != nil {
		return nil, err
	}
	f.data = e.Data
	return cfg, nil
}

// EditError means that the configuration does not accept the change itself,
// for example a name that is in the list already.
type EditError struct{ err error }

func (e *EditError) Error() string { return e.err.Error() }

// Unwrap returns the cause.
func (e *EditError) Unwrap() error { return e.err }

// AddDevice writes a confirmed device into the list (D108).
func (f *File) AddDevice(d Device) error {
	_, err := f.Change(func(data []byte) (Edit, error) { return AddDevice(data, d) })
	return err
}

// RemoveDevice removes a device from the list (D120).
func (f *File) RemoveDevice(name string) error {
	_, err := f.Change(func(data []byte) (Edit, error) { return RemoveDevice(data, name) })
	return err
}
