//go:build !windows

package setup

// programWord is the program as a word of a shell command.
func programWord(path string) string { return quote(path) }

// hookCommand is the shell line of a hook, with no arguments apart. It stays silent in every Claude session once the
// program was deleted without its setup being removed, and leaves no shell beside a hook that waits for days.
func hookCommand(program, hook string) (string, []string) {
	hub := quote(program)
	return "[ -x " + hub + " ] || exit 0; exec " + hub + " hook " + hook, nil
}
