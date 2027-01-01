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

// Group starts run as a process group of its own, and its cancel ends run with all it started. run is made by
// exec.CommandContext.
func Group(run *exec.Cmd) {
	run.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
	run.Cancel = func() error { return killTree(run) }
}

// Session is Group without the console of this process.
func Session(run *exec.Cmd) {
	Group(run)
	run.SysProcAttr.CreationFlags |= windows.DETACHED_PROCESS
}

// Detach starts run without the console of this process, so that it outlives it.
func Detach(run *exec.Cmd) {
	run.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS}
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
