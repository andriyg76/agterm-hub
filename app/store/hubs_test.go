package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStore_AWindowHasOneHub(t *testing.T) {
	e := newEnv(t)
	_, err := e.Hub(e.ctx(), "W1")
	require.ErrorIs(t, err, ErrNotFound)

	e.do(e.SaveHub(e.ctx(), Hub{Window: "W1", Socket: "/tmp/s", Session: "S1", Pane: "P1", Launcher: "claude-b"}))
	second := Hub{Window: "W1", Socket: "/tmp/s", Session: "S2", Pane: "P2", Launcher: "claude", URL: "http://127.0.0.1:1/k/"}
	e.do(e.SaveHub(e.ctx(), second))
	second.Machine = "mac"
	got, err := e.Hub(e.ctx(), "W1")
	require.NoError(t, err)
	assert.Equal(t, second, got)
	all, err := e.Hubs(e.ctx())
	require.NoError(t, err)
	assert.Equal(t, []Hub{second}, all)
}
