package hub

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReach_StartsAServerAndTakesTheOldOneAway(t *testing.T) {
	r := newRig(t)
	ended := make(chan error, 3)
	starts := 0
	start := func() error {
		starts++
		go func() { ended <- Run(context.WithoutCancel(t.Context()), r.Params) }()
		return nil
	}
	reach := func() error { return Reach(t.Context(), r.Folder, r.Version, start) }

	r.Version = "one"
	require.NoError(t, reach())
	require.NoError(t, reach())
	assert.Equal(t, 1, starts)
	r.open("")
	old := r.page()

	r.Version = "two"
	code, _ := get(t, strings.Replace(old, "/?", "/api/update?begun=1&", 1))
	require.Equal(t, http.StatusOK, code)
	require.NoError(t, reach())
	assert.Equal(t, 1, starts, "the user is in the middle of something")
	get(t, strings.Replace(old, "/?", "/api/update?", 1))
	require.NoError(t, reach())
	assert.Equal(t, 2, starts)
	require.NoError(t, <-ended)
	require.Eventually(t, func() bool { pages := r.hub().Overlays; return len(pages) == 1 && pages[0].Source != old }, patience, reachStep)

	require.NoError(t, Stop(t.Context(), r.Folder))
	require.NoError(t, <-ended)
	require.NoError(t, Stop(t.Context(), r.Folder), "there is none")
	require.EqualError(t, Reach(t.Context(), r.Folder, "two", func() error { return errors.New("no program") }), "no program")
}

func TestReach_WaitsForAServerThatEndsAndStartsTheNext(t *testing.T) {
	r := newRig(t)
	require.NoError(t, os.MkdirAll(r.Folder, 0o700))
	unlock, err := lock(r.path(lockFile))
	require.NoError(t, err)
	time.AfterFunc(5*reachStep, unlock)
	ended := make(chan error, 1)
	require.NoError(t, Reach(t.Context(), r.Folder, r.Version, func() error {
		assert.False(t, Held(r.Folder), "it would find the lock taken and give up")
		go func() { ended <- Run(context.WithoutCancel(t.Context()), r.Params) }()
		return nil
	}))
	require.NoError(t, Stop(t.Context(), r.Folder))
	require.NoError(t, <-ended)
}

func TestRun_TakesALockThatIsOnlyLookedAt(t *testing.T) {
	r := newRig(t)
	require.NoError(t, os.MkdirAll(r.Folder, 0o700))
	unlock, err := lock(r.path(lockFile))
	require.NoError(t, err)
	time.AfterFunc(2*reachStep, unlock)
	require.NoError(t, r.serve()())
}

func TestReach_GivesUpWithItsCaller(t *testing.T) {
	folder, err := os.MkdirTemp("", "hub")
	require.NoError(t, err)
	defer func() { _ = os.RemoveAll(folder) }()
	silent, err := net.Listen("unix", Socket(folder))
	require.NoError(t, err)
	defer silent.Close()
	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(5*reachStep, cancel)
	require.ErrorIs(t, Reach(ctx, folder, "one", func() error { t.Error("started for nobody"); return nil }), context.Canceled)
}

func TestStop_WaitsForAServerThatNobodyReachesAnyMore(t *testing.T) {
	// it said that there was none while the last one still wrote
	r := newRig(t)
	require.NoError(t, os.MkdirAll(r.Folder, 0o700))
	unlock, err := lock(r.path(lockFile))
	require.NoError(t, err)
	time.AfterFunc(5*reachStep, unlock)
	require.NoError(t, Stop(t.Context(), r.Folder))
	assert.False(t, Held(r.Folder))
}
