//go:build !windows

package main

import "path/filepath"

// usual is added to the PATH for a shell that does not say its own.
const usual = "/opt/homebrew/bin:/usr/local/bin"

// stateOf is the folder of the hub's record, socket and log.
func stateOf(home string, _ func(string) string) string {
	return filepath.Join(home, "Library", "Application Support", "agterm-hub")
}

// agtermSocket is the control socket agterm serves when nothing names one.
func agtermSocket(home string, _ func(string) string) string {
	return filepath.Join(home, "Library", "Application Support", "agterm", "agterm.sock")
}
