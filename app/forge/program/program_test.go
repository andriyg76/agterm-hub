package program

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/config"
)

func TestExec_Run(t *testing.T) {
	run := func(limit time.Duration, input string, args ...string) (string, error) {
		out, err := Exec{}.Run(t.Context(), Command{Args: args, Dir: t.TempDir(), Input: []byte(input), Limit: limit})
		return string(out), err
	}
	out, err := run(time.Minute, "hello", "cat")
	require.NoError(t, err)
	assert.Equal(t, "hello", out)

	_, err = run(time.Minute, "", "sh", "-c", "echo part; echo why >&2; exit 4")
	exit, ok := errors.AsType[*ExitError](err)
	require.True(t, ok)
	assert.Equal(t, ExitError{Code: 4, Output: []byte("part\n"), Errors: "why\n"}, *exit)
	assert.Equal(t, "ended with 4: why", Tail(err))

	_, err = run(time.Minute, "", "no-such-program-here")
	require.ErrorIs(t, err, exec.ErrNotFound)
	_, err = run(time.Millisecond, "", "sleep", "30")
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestExec_AModelStaysOnTheAccountOfItsCommand(t *testing.T) {
	home := t.TempDir()
	for name, value := range map[string]string{"HOME": home, "ANTHROPIC_BASE_URL": "x", "CLAUDE_CONFIG_DIR": "y", "OTHER": "z"} {
		t.Setenv(name, value)
	}
	// only these three are printed, since a failed test would show the keys of whoever runs it
	const show = `printf '%s %s %s' "${ANTHROPIC_BASE_URL-none}" "${CLAUDE_CONFIG_DIR-none}" "$OTHER"`
	for name, tt := range map[string]struct {
		model config.Account
		want  string
	}{
		"no model":         {config.Account{}, "x y z"},
		"no folder":        {config.Account{Line: "sh"}, "none none z"},
		"the usual folder": {config.Account{Line: "sh", Folder: filepath.Join(home, ".claude")}, "none none z"},
		"its own folder":   {config.Account{Line: "sh", Folder: "/srv/own"}, "none /srv/own z"},
		"its own variable": {config.Account{Line: "OTHER='a b' sh", Folder: "/srv/own"}, "none /srv/own a b"},
	} {
		t.Run(name, func(t *testing.T) {
			args := []string{"-c", show}
			if tt.model.Line == "" {
				args = append([]string{"sh"}, args...)
			}
			out, err := Exec{}.Run(t.Context(), Command{Args: args, Model: tt.model, Limit: time.Minute})
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(out))
		})
	}
}

func TestExec_AModelRunsInANewEmptyFolder(t *testing.T) {
	run := func(dir, line string, args ...string) (string, error) {
		out, err := Exec{}.Run(t.Context(), Command{Args: args, Model: config.Account{Line: line}, Dir: dir, Input: []byte("input"), Limit: time.Minute})
		return string(out), err
	}
	out, err := run("", `sh -c 'pwd; ls -A; cat; printf " [%s]" "$@"' it`, "$HOME `id`", "", "it's")
	require.NoError(t, err)
	folder, said, _ := strings.Cut(out, "\n")
	assert.Equal(t, "input [$HOME `id`] [] [it's]", said)
	assert.NoDirExists(t, folder)
	other, err := run("", "pwd")
	require.NoError(t, err)
	assert.NotEqual(t, folder+"\n", other)

	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	out, err = run(dir, "pwd -P")
	require.NoError(t, err)
	assert.Equal(t, dir+"\n", out)
	assert.DirExists(t, dir)

	_, err = run("", "no-such-program-here")
	require.Error(t, err)
	assert.Contains(t, Tail(err), "not found")
}

func TestExec_AStoppedModelLeavesNoProcessBehind(t *testing.T) {
	pid := filepath.Join(t.TempDir(), "pid")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ended := make(chan error, 1)
	go func() {
		_, err := Exec{}.Run(ctx, Command{Args: []string{"-c", `sleep 30 & echo $! > "$0"; wait`, pid},
			Model: config.Account{Line: "A=1 sh"}, Limit: time.Minute})
		ended <- err
	}()
	var number int
	require.Eventually(t, func() bool {
		text, err := os.ReadFile(pid)
		if err != nil {
			return false
		}
		number, err = strconv.Atoi(strings.TrimSpace(string(text)))
		return err == nil
	}, 20*time.Second, 5*time.Millisecond)
	cancel()
	require.ErrorIs(t, <-ended, context.Canceled)
	require.Eventually(t, func() bool { return errors.Is(syscall.Kill(number, 0), syscall.ESRCH) }, 20*time.Second, 5*time.Millisecond)
}
