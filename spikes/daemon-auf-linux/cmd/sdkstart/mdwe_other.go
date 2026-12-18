//go:build !linux

package main

import "errors"

func denyWriteExecute() error { return errors.New("linux only") }

func peakMemory() string { return "not measured" }
