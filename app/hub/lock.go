package hub

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	lockFile  = "server.lock"
	lockTries = 10
)

// ErrRunning says that another server has this state folder.
var ErrRunning = errors.New("agterm-hub runs already")

// Lock keeps every other server out of a state folder until it is released or the process ends.
type Lock struct{ file *os.File }

// Take gets the lock of a state folder, also the one that the last version left with HandOver. It is ErrRunning when
// another server has it.
func Take(ctx context.Context, folder string) (*Lock, error) {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, fmt.Errorf("make the state folder: %w", err)
	}
	path := filepath.Join(folder, lockFile)
	if l := handed(path); l != nil {
		return l, nil
	}
	l, err := take(path)
	for range lockTries {
		if !errors.Is(err, ErrRunning) {
			break
		}
		// who looks whether a server runs has the lock for a moment
		pause(ctx)
		l, err = take(path)
	}
	return l, err
}

// Release lets the next server in.
func (l *Lock) Release() {
	unlock(l.file)
	_ = l.file.Close()
}

// Held tells whether a server has a state folder, also one that does not answer yet or any more.
func Held(folder string) bool {
	l, err := take(filepath.Join(folder, lockFile))
	if err != nil {
		return errors.Is(err, ErrRunning)
	}
	l.Release()
	return false
}
