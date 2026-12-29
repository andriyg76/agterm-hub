// Package program starts the programs that forges are read with, and tells how one failed.
package program

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Command is one start of a program.
type Command struct {
	Args  []string // the program first
	Dir   string
	Input []byte
	Limit time.Duration
	Own   bool // a model, which must not get the variables that would send it to another account
}

// ExitError is a program that ended with another code than 0.
type ExitError struct {
	Code   int
	Output []byte // what it printed all the same
	Errors string
}

func (e *ExitError) Error() string { return fmt.Sprintf("ended with %d", e.Code) }

// Exec runs the programs of this Mac.
type Exec struct{}

// Run starts the program and waits for its end, for its limit at most.
func (Exec) Run(ctx context.Context, cmd Command) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, cmd.Limit)
	defer cancel()
	run := exec.CommandContext(ctx, cmd.Args[0], cmd.Args[1:]...) //nolint:gosec // the programs are fixed or a setting of the user
	run.Dir, run.Stdin = cmd.Dir, bytes.NewReader(cmd.Input)
	// one that left a child behind would hold its output open for ever
	run.WaitDelay = time.Second
	if cmd.Own {
		run.Env = ownAccount(os.Environ())
	}
	var out, errs bytes.Buffer
	run.Stdout, run.Stderr = &out, &errs
	err := run.Run()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("run %s: %w", cmd.Args[0], ctx.Err())
	}
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return nil, &ExitError{Code: exit.ExitCode(), Output: out.Bytes(), Errors: errs.String()}
	}
	if err != nil {
		return nil, fmt.Errorf("run %s: %w", cmd.Args[0], err)
	}
	return out.Bytes(), nil
}

// ownAccount leaves out the variables that would send a headless Claude to another account than the user's own.
func ownAccount(env []string) []string {
	res := make([]string, 0, len(env))
	for _, one := range env {
		if name, _, _ := strings.Cut(one, "="); !strings.HasPrefix(name, "ANTHROPIC_") && name != "CLAUDE_CONFIG_DIR" {
			res = append(res, one)
		}
	}
	return res
}

// Tail is the end of what a program said about a failure, for the log.
func Tail(err error) string {
	exit, ok := errors.AsType[*ExitError](err)
	if !ok {
		return err.Error()
	}
	said := []rune(strings.TrimSpace(exit.Errors))
	return fmt.Sprintf("%v: %s", exit, string(said[max(0, len(said)-300):]))
}
