//go:build !windows

package program

// withLine runs args after a command line of the settings. The line is one for a shell, with quotes and variables; what
// follows it is never read by the shell.
func withLine(line string, args []string) []string {
	return append([]string{"/bin/sh", "-c", line + ` "$@"`, "sh"}, args...)
}
