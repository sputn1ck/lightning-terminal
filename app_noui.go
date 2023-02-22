//go:build no_ui
// +build no_ui

package terminal

import "embed"

const (
	serveUI = false
)

var (
	appBuildFS embed.FS
)

// readUIPassword is omitted because it is not needed when the UI is disabled.
func readUIPassword(config *Config) error {
	return nil
}

// checkPasswordStrength is omitted because it is not needed when the UI is
// disabled.
func checkPasswordStrength(password string) error {
	return nil
}
