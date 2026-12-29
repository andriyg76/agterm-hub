package agterm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm/agtermtest"
)

func TestClient_EventsSinceACursor(t *testing.T) {
	app := agtermtest.Start(t)
	id := app.AddSession(agtermtest.Session{Workspace: "dev", Name: "app"})
	c, ctx, window := New(app.Socket()), t.Context(), app.Window()
	start, err := c.Events(ctx, Cursor{})
	require.NoError(t, err)
	assert.Empty(t, start.Items)

	require.NoError(t, c.SetStatus(ctx, Status{Window: window, Session: id, Status: StatusBlocked}))
	require.NoError(t, c.RenameSession(ctx, window, id, "fix"))
	require.NoError(t, c.CloseSession(ctx, window, id))
	got, err := c.Events(ctx, start.Cursor, "status", "session.closed")
	require.NoError(t, err)
	assert.False(t, got.Lost)
	require.Len(t, got.Items, 2)
	first := got.Items[0]
	assert.Equal(t, []string{"status", window, id}, []string{first.Kind, first.Window, first.Session})
	assert.Equal(t, Payload{Name: "app", Status: "blocked", Previous: "idle", Pane: "left"}, first.Payload)
	assert.NotEmpty(t, first.Workspace)
	assert.Positive(t, first.At)
	assert.Equal(t, "session.closed", got.Items[1].Kind)

	again, err := c.Events(ctx, got.Cursor)
	require.NoError(t, err)
	assert.Empty(t, again.Items)
}

func TestClient_EventsAfterARestartOfAgterm(t *testing.T) {
	app := agtermtest.Start(t)
	c, ctx := New(app.Socket()), t.Context()
	start, err := c.Events(ctx, Cursor{})
	require.NoError(t, err)
	app.Quit()
	require.NoError(t, app.Listen(app.Socket()))
	got, err := c.Events(ctx, start.Cursor)
	require.NoError(t, err)
	assert.True(t, got.Lost)
	assert.NotEqual(t, start.Run, got.Run)
	got, err = c.Events(ctx, got.Cursor)
	require.NoError(t, err)
	assert.False(t, got.Lost)

	_, err = c.Events(ctx, got.Cursor, "stauts")
	require.EqualError(t, err, "invalid event kind: stauts")
	c, _ = replying(t, `{"ok":true,"result":{}}`)
	_, err = c.Events(ctx, Cursor{})
	require.EqualError(t, err, "agterm gave a broken answer")
}
