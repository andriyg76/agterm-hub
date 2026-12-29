package hub

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/umputun/agterm-hub/app/ctl"
)

const (
	startTime = 20 * time.Second // for a server to start, or to end
	sayTime   = 3 * time.Second
	reachStep = 50 * time.Millisecond
)

// Reach makes sure that a server answers for a state folder. It has one of another version end, unless something is on
// its way there, and calls start, which must not wait for the new one.
func Reach(ctx context.Context, folder, own string, start func() error) error {
	ctx, cancel := context.WithTimeout(ctx, 2*startTime)
	defer cancel()
	started := false
	for patience := time.Now().Add(startTime); ctx.Err() == nil && time.Now().Before(patience); pause(ctx) {
		there, err := say(ctx, folder, version)
		switch {
		case ctx.Err() != nil:
		case err == nil && there == own:
			return nil
		case err == nil:
			// one from before that question does not know it
			if at, e := say(ctx, folder, busy); e == nil && at == "true" {
				return nil
			}
			if err = Stop(ctx, folder); err != nil {
				return err
			}
			started, patience = false, time.Now().Add(startTime)
		case !started && !Held(folder):
			if err = start(); err != nil {
				return err
			}
			started, patience = true, time.Now().Add(startTime)
		}
	}
	return late(ctx, "the server did not start")
}

// Stop ends the server of a state folder and waits until it has. With none there is nothing to do.
func Stop(ctx context.Context, folder string) error {
	for patience := time.Now().Add(startTime); ctx.Err() == nil && time.Now().Before(patience); pause(ctx) {
		if !Held(folder) {
			return nil
		}
		// one that starts takes it later, and one that is ending already gives no answer
		_, _ = say(ctx, folder, stop)
	}
	return late(ctx, "the server did not end")
}

func late(ctx context.Context, why string) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%s: %w", why, ctx.Err())
	}
	return errors.New(why)
}

// say gives a server that hangs only some time to answer.
func say(ctx context.Context, folder, command string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, sayTime)
	defer cancel()
	return ctl.Run(ctx, Socket(folder), ctl.Request{Name: command}) //nolint:wrapcheck // only looked at
}

// Held tells whether a server has a state folder, also one that does not answer yet or any more.
func Held(folder string) bool {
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
