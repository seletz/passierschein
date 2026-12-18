//go:build !darwin && !linux

package main

import (
	"errors"
	"io"
	"os"
)

// isTerminal reports false: a38 supports only macOS and Linux.
func isTerminal(*os.File) bool { return false }

// readSecretLine fails: a38 supports only macOS and Linux.
func readSecretLine(*os.File, io.Writer, string, int) ([]byte, error) {
	return nil, errors.New("not available on this platform")
}
