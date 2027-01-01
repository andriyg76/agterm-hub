package setup

import (
	"errors"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// programWord is the program as a word that Git Bash, cmd and PowerShell all run as it is, so that Claude Code may run
// the hooks with any of them: forward slashes, and the short name of a path with a space, since PowerShell runs a
// quoted path only after &.
func programWord(path string) string {
	if strings.ContainsRune(path, ' ') {
		if short, err := shortName(path); err == nil {
			path = short
		}
	}
	return filepath.ToSlash(path)
}

// hookCommand is the program of a hook and its arguments, which Claude Code starts with no shell: Git Bash need not be
// there, and PowerShell would cost a second for each hook.
func hookCommand(program, hook string) (string, []string) { return program, []string{"hook", hook} }

func shortName(path string) (string, error) {
	long, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", err //nolint:wrapcheck // the caller keeps the long name
	}
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n, err := windows.GetShortPathName(long, &buf[0], windows.MAX_LONG_PATH)
	if err != nil {
		return "", err //nolint:wrapcheck // the caller keeps the long name
	}
	if n == 0 || int(n) > len(buf) {
		return "", errors.New("no short name")
	}
	return windows.UTF16ToString(buf[:n]), nil
}
