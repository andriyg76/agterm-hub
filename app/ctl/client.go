package ctl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"syscall"
	"time"

	"github.com/umputun/agterm-hub/app/store"
)

const dialTime = time.Second

// ErrNoServer is a socket nobody answers at.
var ErrNoServer = errors.New("agterm-hub does not run")

// Run has the server at a socket run a command, and gives what it prints. It waits as long as the context lets it. The
// error is a store.RefusedError when the server says why it did not.
func Run(ctx context.Context, socket string, r Request) (string, error) {
	conn, err := (&net.Dialer{Timeout: dialTime}).DialContext(ctx, "unix", socket)
	switch {
	case errors.Is(err, os.ErrNotExist), errors.Is(err, syscall.ECONNREFUSED):
		return "", fmt.Errorf("%w: %w", ErrNoServer, err)
	case err != nil:
		// such as a sandbox that lets nothing out
		return "", fmt.Errorf("cannot reach agterm-hub: %w", err)
	}
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { _ = conn.Close() })()
	data, err := encode(message{Command: &r})
	if err != nil {
		return "", fmt.Errorf("encode the command: %w", err)
	}
	_ = conn.SetWriteDeadline(time.Now().Add(requestTime))
	if _, err = conn.Write(data); err != nil {
		return "", fmt.Errorf("send the command: %w", err)
	}
	var res reply
	if err = json.NewDecoder(conn).Decode(&res); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		// it can have been done all the same
		return "", fmt.Errorf("agterm-hub gave no answer to %s: %w", r.Name, err)
	}
	switch {
	case res.Away:
		return "", ErrNoServer
	case res.Refused:
		return "", store.RefusedError(res.Error)
	case res.Error != "":
		return "", errors.New(res.Error)
	}
	return res.Text, nil
}
