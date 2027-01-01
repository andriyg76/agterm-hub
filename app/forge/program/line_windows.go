package program

import "github.com/umputun/agterm-hub/app/config"

// withLine runs args after a command line of the settings, started as a program without a shell: cmd.exe would read
// the quotes of the arguments in its own way.
func withLine(line string, args []string) []string {
	return append(config.Command(line), args...)
}
