package hub

import (
	"context"
	"errors"
	"testing"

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
	require.NoError(t, reach())
	assert.Equal(t, 2, starts)
	require.NoError(t, <-ended)
	require.Eventually(t, func() bool { pages := r.hub().Overlays; return len(pages) == 1 && pages[0].Source != old }, patience, reachStep)

	require.NoError(t, Stop(t.Context(), r.Folder))
	require.NoError(t, <-ended)
	require.NoError(t, Stop(t.Context(), r.Folder), "there is none")
	require.EqualError(t, Reach(t.Context(), r.Folder, "two", func() error { return errors.New("no program") }), "no program")
}
