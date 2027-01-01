//go:build unix

package proc

import (
	"context"
	"os/exec"
	"syscall"
)

// Shell runs a command line of the user's settings.
func Shell(ctx context.Context, line string) *exec.Cmd {
	return exec.CommandContext(ctx, "/bin/sh", "-c", line) //nolint:gosec // the user's own setting
}

// Group starts run as a process group of its own, and its cancel ends the whole group: a script can have started
// others, which end with it only as one group. run is made by exec.CommandContext.
func Group(run *exec.Cmd) {
	run.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	run.Cancel = func() error { return syscall.Kill(-run.Process.Pid, syscall.SIGKILL) }
}

// Session is Group in a session of its own, without the terminal of this process, which an interactive shell would
// otherwise take.
func Session(run *exec.Cmd) {
	Detach(run)
	run.Cancel = func() error { return syscall.Kill(-run.Process.Pid, syscall.SIGKILL) }
}

// Detach starts run in a session of its own, which outlives this process and its terminal.
func Detach(run *exec.Cmd) { run.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
