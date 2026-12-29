// Package program starts the programs that forges are read with and the headless models, and tells how one failed.
package program

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/umputun/agterm-hub/app/config"
)

const (
	accountPrefix  = "ANTHROPIC_" // variables of another login than that of an account
	configVariable = "CLAUDE_CONFIG_DIR"
)

// Command is one start of a program or of a headless model.
type Command struct {
	Args []string // the program first; for a model only what follows its command
	// Model is the command of the settings that starts a model, with the config folder for a Claude. It runs on that
	// account alone, whatever the variables of this program say.
	Model config.Account
	Dir   string // a model without one gets a new, empty folder: it lists all files of the folder it starts in
	Input []byte
	Limit time.Duration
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
func (e Exec) Run(ctx context.Context, cmd Command) ([]byte, error) {
	if cmd.Model.Line == "" {
		return e.run(ctx, cmd, nil)
	}
	if cmd.Dir == "" {
		dir, err := os.MkdirTemp("", "agterm-hub-model-")
		if err != nil {
			return nil, fmt.Errorf("make a folder for a model: %w", err)
		}
		defer func() { _ = os.RemoveAll(dir) }()
		cmd.Dir = dir
	}
	// the command is a line for a shell, with quotes and variables. What follows it is never read by the shell
	cmd.Args = append([]string{"/bin/sh", "-c", cmd.Model.Line + ` "$@"`, "sh"}, cmd.Args...)
	home, _ := os.UserHomeDir()
	return e.run(ctx, cmd, ownAccount(os.Environ(), cmd.Model.Folder, home))
}

// run gives the program this environment, nil for that of this program.
func (Exec) run(ctx context.Context, cmd Command, env []string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, cmd.Limit)
	defer cancel()
	run := exec.CommandContext(ctx, cmd.Args[0], cmd.Args[1:]...) //nolint:gosec // the programs are fixed or a setting of the user
	run.Dir, run.Stdin, run.Env = cmd.Dir, bytes.NewReader(cmd.Input), env
	// a script can have started others, which end with it only as one group
	run.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	run.Cancel = func() error { return syscall.Kill(-run.Process.Pid, syscall.SIGKILL) }
	// one that left a child behind would hold its output open for ever
	run.WaitDelay = time.Second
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

// ownAccount leaves out the variables that would send a headless Claude to another account than that of the folder.
func ownAccount(env []string, folder, home string) []string {
	res := slices.DeleteFunc(slices.Clone(env), func(one string) bool {
		return strings.HasPrefix(one, accountPrefix) || strings.HasPrefix(one, configVariable+"=")
	})
	// Claude Code keeps its login elsewhere once the variable is set, even to the folder it takes by itself
	if folder == "" || folder == filepath.Join(home, ".claude") {
		return res
	}
	return append(res, configVariable+"="+folder)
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
