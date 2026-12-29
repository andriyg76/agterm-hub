package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStore_AMarkHoldsUntilItIsTakenAway(t *testing.T) {
	e := newEnv(t)
	for _, on := range []bool{false, true, true, false} {
		e.do(e.SetMark(e.ctx(), MarkAutopilot, on))
		got, err := e.Marked(e.ctx(), MarkAutopilot)
		require.NoError(t, err)
		assert.Equal(t, on, got)
		other, err := e.Marked(e.ctx(), "other")
		require.NoError(t, err)
		assert.False(t, other)
	}
}
