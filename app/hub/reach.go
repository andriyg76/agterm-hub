package hub

import (
	"context"
	"errors"
	"time"

	"github.com/umputun/agterm-hub/app/ctl"
)

const (
	startTime = 20 * time.Second // for a server to start, or to end
	reachStep = 50 * time.Millisecond
)

// Reach makes sure that a server of this version answers for a state folder. It has one of another version end, and
// calls start, which must not wait for the new one.
func Reach(ctx context.Context, folder, own string, start func() error) error {
	ctx, cancel := context.WithTimeout(ctx, 2*startTime)
	defer cancel()
	started := false
	for patience := time.Now().Add(startTime); time.Now().Before(patience); pause(ctx) {
		there, err := ctl.Run(ctx, Socket(folder), ctl.Request{Name: version})
		switch {
		case err == nil && there == own:
			return nil
		case err == nil:
			if err = Stop(ctx, folder); err != nil {
				return err
			}
			started, patience = false, time.Now().Add(startTime)
		case !started && !held(folder):
			if err = start(); err != nil {
				return err
			}
			started, patience = true, time.Now().Add(startTime)
		}
	}
	return errors.New("the server did not start")
}

// Stop ends the server of a state folder and waits until it has. With none there is nothing to do.
func Stop(ctx context.Context, folder string) error {
	// one that is ending already gives no answer
	if _, err := ctl.Run(ctx, Socket(folder), ctl.Request{Name: stop}); errors.Is(err, ctl.ErrNoServer) {
		return nil
	}
	for patience := time.Now().Add(startTime); time.Now().Before(patience); pause(ctx) {
		if !held(folder) {
			return nil
		}
	}
	return errors.New("the server did not end")
}

// held tells whether a server has a state folder, also one that does not answer yet or any more.
func held(folder string) bool {
	unlock, err := lock(Params{Folder: folder}.path(lockFile))
	if err != nil {
		return errors.Is(err, ErrRunning)
	}
	unlock()
	return false
}

func pause(ctx context.Context) {
	select {
	case <-ctx.Done():
	case <-time.After(reachStep):
	}
}
