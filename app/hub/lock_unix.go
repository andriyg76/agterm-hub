//go:build unix

package hub

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"syscall"

	"golang.org/x/sys/unix"
)

// handedLock names the open file of the lock that the last version left to this one
const handedLock = "AGTERM_HUB_LOCK"

func take(path string) (*Lock, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600) //nolint:gosec // the program's own folder
	if err != nil {
		return nil, fmt.Errorf("open the lock of the server: %w", err)
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			err = ErrRunning
		}
		return nil, errors.Join(err, f.Close())
	}
	return &Lock{f}, nil
}

// unlock does nothing: closing the file releases its flock at once.
func unlock(*os.File) {}

// handed is the lock of the last version, nil when there is none.
func handed(path string) *Lock {
	fd, err := strconv.Atoi(os.Getenv(handedLock))
	_ = os.Unsetenv(handedLock)
	if err != nil || fd <= int(os.Stderr.Fd()) {
		return nil
	}
	var own, there syscall.Stat_t
	if syscall.Fstat(fd, &own) != nil || syscall.Stat(path, &there) != nil || own.Dev != there.Dev || own.Ino != there.Ino {
		return nil
	}
	// a lock that is held already is taken again, while an open file without it says nothing
	if syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return nil
	}
	syscall.CloseOnExec(fd)
	return &Lock{os.NewFile(uintptr(fd), path)}
}

// HandOver has another program go on in this process, which keeps the lock. It returns only when that failed.
func (l *Lock) HandOver(program string, args, env []string) error {
	// a child that starts right now would keep the lock too
	syscall.ForkLock.Lock()
	defer syscall.ForkLock.Unlock()
	if _, err := unix.FcntlInt(l.file.Fd(), unix.F_SETFD, 0); err != nil {
		return fmt.Errorf("keep the lock: %w", err)
	}
	defer syscall.CloseOnExec(int(l.file.Fd()))
	err := syscall.Exec(program, append([]string{program}, args...), append(env, handedLock+"="+strconv.Itoa(int(l.file.Fd())))) //nolint:gosec // the path of this program
	return fmt.Errorf("start %s: %w", program, err)
}
