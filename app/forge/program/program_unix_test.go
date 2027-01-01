//go:build unix

package program

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/umputun/agterm-hub/app/config"
)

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
