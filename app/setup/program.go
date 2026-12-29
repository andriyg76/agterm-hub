package setup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

//go:generate moq -out mocks/runner.go -pkg mocks -skip-ensure -fmt goimports . Runner

const (
	configVariable = "CLAUDE_CONFIG_DIR"
	runLimit       = 30 * time.Second
)

// Command is one start of a program.
type Command struct {
	Program   string   `json:"program"`
	Args      []string `json:"args"`
	ConfigDir string   `json:"configDir"` // of Claude Code, empty for the one it takes by itself
}

// String is the command as one would type it.
func (c Command) String() string {
	words := make([]string, 0, len(c.Args)+2)
	if c.ConfigDir != "" {
		words = append(words, configVariable+"="+quote(c.ConfigDir))
	}
	words = append(words, quote(c.Program))
	for _, arg := range c.Args {
		words = append(words, quote(arg))
	}
	return strings.Join(words, " ")
}

// Runner runs a program to its end and gives what it wrote to stdout, also beside an error. One that ends with another
// code than 0 is an error. The program gets configDir as CLAUDE_CONFIG_DIR and with an empty one no such variable,
// whatever this process has.
type Runner interface {
	Run(ctx context.Context, configDir, program string, args []string) ([]byte, error)
}

// Programs runs the programs of this Mac.
type Programs struct{}

// Run starts the program without input and waits for its end, 30 seconds at most.
func (Programs) Run(ctx context.Context, configDir, program string, args []string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, runLimit)
	defer cancel()
	run := exec.CommandContext(ctx, program, args...) //nolint:gosec // found by its fixed name or a setting of the user
	run.WaitDelay = time.Second
	// Claude Code keeps its login elsewhere once the variable is set, even to the folder it takes by itself
	run.Env = slices.DeleteFunc(os.Environ(), func(v string) bool { return strings.HasPrefix(v, configVariable+"=") })
	if configDir != "" {
		run.Env = append(run.Env, configVariable+"="+configDir)
	}
	var out, errs bytes.Buffer
	run.Stdout, run.Stderr = &out, &errs
	err := run.Run()
	if ctx.Err() != nil {
		return out.Bytes(), fmt.Errorf("run %s: %w", filepath.Base(program), ctx.Err())
	}
	if err != nil {
		if said := lastLine(errs.String()); said != "" {
			err = errors.New(said)
		}
		return out.Bytes(), fmt.Errorf("run %s: %w", filepath.Base(program), err)
	}
	return out.Bytes(), nil
}

// Program is the path of the running program that stays right over an upgrade: Homebrew runs it from a folder with the
// version in its name, which the next upgrade deletes, and keeps a link beside it.
func Program(executable string) string {
	for _, store := range []string{"/Cellar/", "/Caskroom/"} {
		prefix, _, ok := strings.Cut(executable, store)
		if !ok {
			continue
		}
		link := filepath.Join(prefix, "bin", filepath.Base(executable))
		here, err := filepath.EvalSymlinks(executable)
		if err != nil {
			continue
		}
		if there, err := filepath.EvalSymlinks(link); err == nil && there == here {
			return link
		}
	}
	return executable
}

// plain is a word no shell reads anything into.
var plain = regexp.MustCompile(`^[\w@%+=:,./-]+$`)

// quote makes one word of a shell command of any text.
func quote(s string) string {
	if plain.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func lastLine(s string) string {
	s = strings.TrimSpace(s)
	return strings.TrimSpace(s[strings.LastIndex(s, "\n")+1:])
}
