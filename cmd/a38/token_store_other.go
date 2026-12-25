//go:build !darwin

package main

import (
	"fmt"

	"github.com/seletz/passierschein/internal/device"
	"github.com/seletz/passierschein/internal/token"
)

// systemKeyStore fails: a real backend is part of the macOS build only.
func systemKeyStore() (device.KeyStore, error) {
	return nil, fmt.Errorf("the keychain is %w", token.ErrUnavailable)
}

// systemTokenStore fails: the keychain and the 1Password backend are part
// of the macOS build only (D42, D53). The linux build does not import the
// package keychain.
func systemTokenStore(string) (token.Store, error) {
	return nil, fmt.Errorf("the keychain is %w; the 1Password backend and its token are part of the macOS build only", token.ErrUnavailable)
}
