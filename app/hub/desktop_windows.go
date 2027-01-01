package hub

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	// the dialog of Windows Forms over a shown, see-through form of its own that stays on top: a background process may
	// not take the front, and over a form that was never shown the dialog stays out of sight. A canceled one prints
	// nothing
	choose = `[Console]::OutputEncoding = [Text.Encoding]::UTF8
Add-Type -AssemblyName System.Windows.Forms
$d = New-Object System.Windows.Forms.FolderBrowserDialog
$d.Description = 'Pick a git project, or a folder that has some in it.'
$top = New-Object System.Windows.Forms.Form -Property @{TopMost = $true; ShowInTaskbar = $false; Opacity = 0; StartPosition = 'CenterScreen'; Width = 1; Height = 1}
$top.Show(); $top.Activate()
if ($d.ShowDialog($top) -eq 'OK') { [Console]::Out.Write($d.SelectedPath) }
$top.Close()`
	// closed is never printed: picked takes no output as a canceled dialog
	closed = "\x00"
)

// PickFolder has the user pick a folder in the dialog of Windows, "" when it was canceled. The dialog closes with the
// context.
func PickFolder(ctx context.Context) (string, error) {
	return picked(exec.CommandContext(ctx, powershell(), "-NoProfile", "-NonInteractive", "-STA", "-Command", choose)) //nolint:gosec // a fixed script
}

// reveal shows a file in Explorer.
func reveal(ctx context.Context, path string) error {
	explorer := filepath.Join(os.Getenv("SystemRoot"), "explorer.exe")
	// explorer ends with 1 also when it did show the file
	err := exec.CommandContext(ctx, explorer, "/select,"+path).Run() //nolint:gosec // it only selects the file
	if _, ended := errors.AsType[*exec.ExitError](err); err != nil && !ended {
		return fmt.Errorf("show it in Explorer: %w", err)
	}
	return nil
}

func powershell() string {
	return filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
}
