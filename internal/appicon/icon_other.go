//go:build !darwin

package appicon

import "errors"

// PNG: app icons are only read on macOS.
func PNG(string, int) ([]byte, error) { return nil, errors.New("no icons on this system") }
