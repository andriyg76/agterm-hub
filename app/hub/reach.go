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
	reachStep = 50 * time.Millisecond
)

// Reach makes sure that a server of this version answers for a state folder. It has one of another version end, and
// calls start, which must not wait for the new one.
func Reach(ctx context.Context, folder, own string, start func() error) error {
	ctx, cancel := context.WithTimeout(ctx, 2*startTime)
	defer cancel()
	there, err := ctl.Run(ctx, Socket(folder), ctl.Request{Name: version})
	switch {
	case err == nil && there == own:
		return nil
	case err == nil:
		if err = Stop(ctx, folder); err != nil {
			return err
		}
	case !errors.Is(err, ctl.ErrNoServer):
		return fmt.Errorf("reach the server: %w", err)
	}
	if err = start(); err != nil {
		return err
	}
	return until(ctx, "the server did not start", func() bool {
		_, err := ctl.Run(ctx, Socket(folder), ctl.Request{Name: version})
		return err == nil
	})
}

// Stop ends the server of a state folder and waits until it has. With none there is nothing to do.
func Stop(ctx context.Context, folder string) error {
	_, err := ctl.Run(ctx, Socket(folder), ctl.Request{Name: stop})
	if errors.Is(err, ctl.ErrNoServer) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("end the server: %w", err)
	}
	return until(ctx, "the server did not end", func() bool {
		unlock, err := lock(Params{Folder: folder}.path(lockFile))
		if err != nil {
			return false
		}
		unlock()
		return true
	})
}

func until(ctx context.Context, failed string, done func() bool) error {
	ctx, cancel := context.WithTimeout(ctx, startTime)
	defer cancel()
	for !done() {
		select {
		case <-ctx.Done():
			return errors.New(failed)
		case <-time.After(reachStep):
		}
	}
	return nil
}
