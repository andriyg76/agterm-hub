package hub

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

func take(path string) (*Lock, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600) //nolint:gosec // the program's own folder
	if err != nil {
		return nil, fmt.Errorf("open the lock of the server: %w", err)
	}
	const flags = windows.LOCKFILE_EXCLUSIVE_LOCK | windows.LOCKFILE_FAIL_IMMEDIATELY
	if err = windows.LockFileEx(windows.Handle(f.Fd()), flags, 0, 1, 0, &windows.Overlapped{}); err != nil {
		if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			err = ErrRunning
		}
		return nil, errors.Join(err, f.Close())
	}
	return &Lock{f}, nil
}

// unlock releases the byte that take locked: Windows frees it at the close of the handle only some time after.
func unlock(f *os.File) {
	_ = windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, &windows.Overlapped{})
}

// handed is always nil: Windows has no exec that keeps the process, so no lock is ever handed over.
func handed(string) *Lock { return nil }

// HandOver fails on Windows, which cannot replace the program of a running process.
func (*Lock) HandOver(program string, _, _ []string) error {
	return fmt.Errorf("start %s: %w", program, errors.ErrUnsupported)
}
