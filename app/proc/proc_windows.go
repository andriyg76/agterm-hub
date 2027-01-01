package proc

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

// killTime bounds taskkill: the caller's WaitDelay starts only after cancel returns.
const killTime = 5 * time.Second

// Shell runs a command line of the user's settings under cmd.exe, as agterm-win runs the lines of its hooks: /d skips
// AutoRun, and /s with the outer quotes hands the line over as it is.
func Shell(ctx context.Context, line string) *exec.Cmd {
	shell := os.Getenv("ComSpec")
	if shell == "" {
		shell = filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	}
	run := exec.CommandContext(ctx, shell) //nolint:gosec // cmd.exe, the line is the user's own setting
	run.SysProcAttr = &syscall.SysProcAttr{CmdLine: `"` + shell + `" /d /s /c "` + line + `"`}
	return run
}

// Group starts run as a process group of its own, and its cancel ends run with all it started. run is made by
// exec.CommandContext.
func Group(run *exec.Cmd) {
	attrs(run).CreationFlags |= windows.CREATE_NEW_PROCESS_GROUP
	run.Cancel = func() error { return killTree(run) }
}

// attrs keeps a command line that Shell set.
func attrs(run *exec.Cmd) *syscall.SysProcAttr {
	if run.SysProcAttr == nil {
		run.SysProcAttr = &syscall.SysProcAttr{}
	}
	return run.SysProcAttr
}

// Session is Group without the console of this process.
func Session(run *exec.Cmd) {
	Group(run)
	run.SysProcAttr.CreationFlags |= windows.CREATE_NO_WINDOW
}

// Detach starts run without the console of this process, so that it outlives it. It gets a console of its own that is
// never shown: with none at all, each console program it starts, such as git or PowerShell, would open a window.
func Detach(run *exec.Cmd) {
	attrs(run).CreationFlags |= windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW
}

// killTree ends run and its descendants, which Windows knows by their parent only. The handle exec holds on run
// keeps its pid from being reused until then.
func killTree(run *exec.Cmd) error {
	ctx, cancel := context.WithTimeout(context.Background(), killTime)
	defer cancel()
	taskkill := filepath.Join(os.Getenv("SystemRoot"), "System32", "taskkill.exe")
	if exec.CommandContext(ctx, taskkill, "/T", "/F", "/PID", strconv.Itoa(run.Process.Pid)).Run() != nil { //nolint:gosec // a pid
		if err := run.Process.Kill(); err != nil {
			return fmt.Errorf("kill %d: %w", run.Process.Pid, err)
		}
	}
	return nil
}
