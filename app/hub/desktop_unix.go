//go:build !windows

package hub

import (
	"context"
	"fmt"
	"os/exec"
)

const (
	// osascript is no app, so its dialog would open behind the others
	toFront = `tell me to activate`
	choose  = `POSIX path of (choose folder with prompt "Pick a git project, or a folder that has some in it.")`
	// closed is the error of AppleScript for a dialog that was canceled, in every language
	closed = "(-128)"
)

// PickFolder has the user pick a folder in the Mac's own dialog, "" when it was canceled. The dialog closes with the
// context.
func PickFolder(ctx context.Context) (string, error) {
	return picked(exec.CommandContext(ctx, "/usr/bin/osascript", "-e", toFront, "-e", choose))
}

// reveal shows a file in Finder.
func reveal(ctx context.Context, path string) error {
	if err := exec.CommandContext(ctx, "/usr/bin/open", "-R", path).Run(); err != nil { //nolint:gosec // -R runs nothing of it
		return fmt.Errorf("show it in Finder: %w", err)
	}
	return nil
}
