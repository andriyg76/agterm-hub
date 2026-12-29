package agtermtest

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func nodeOf(t *testing.T, a *App, id string) map[string]any {
	t.Helper()
	tree := done(t, a, "tree", "", `{}`)["tree"].(map[string]any)
	for _, ws := range tree["workspaces"].([]any) {
		for _, s := range ws.(map[string]any)["sessions"].([]any) {
			if node := s.(map[string]any); node["id"] == id {
				return node
			}
		}
	}
	require.Fail(t, "no such session in the tree")
	return nil
}

func TestTree_LeavesOutWhatIsNotThere(t *testing.T) {
	app := Start(t)
	id := app.AddSession(Session{})
	node := nodeOf(t, app, id)
	for _, name := range []string{"parent", "context", "status", "htmlOverlays", "reviews", "ask", "hasSplit", "snoozedUntil",
		"splitForeground", "foreground", "presenters", "hud"} {
		assert.NotContains(t, node, name)
	}
	assert.Equal(t, "zsh", node["foregroundShell"])
	surface := node["surfaces"].([]any)[0].(map[string]any)
	assert.Equal(t, "surface:"+id+":left", surface["id"])
	assert.NotContains(t, surface, "pendingMessages")
}

func TestTree_NewPaneNeedsItsTime(t *testing.T) {
	app := Start(t, func(a *App) { a.Settle = 2 })
	id := done(t, app, "session.new", "", `{"noSelect":true}`)["id"].(string)
	_, refused := send(t, app, "session.type", id, `{"text":"go"}`)
	assert.Equal(t, "session not realized", refused)
	for _, there := range []bool{false, false, true} {
		node := nodeOf(t, app, id)
		assert.Equal(t, there, node["surfaces"].([]any)[0].(map[string]any)["paneID"] != nil)
		assert.Equal(t, there, node["foregroundShell"] != nil)
	}
}

func TestTree_OddSessions(t *testing.T) {
	app := Start(t)
	page := app.AddSession(Session{Content: "page", HUD: "answer here", Asks: "Q1"})
	node := nodeOf(t, app, page)
	assert.NotContains(t, node, "surfaces")
	assert.Equal(t, map[string]any{"message": "answer here"}, node["hud"])
	idler := app.AddSession(Session{Scratch: &Pane{}, ScratchShown: true})
	app.AddReview(Review{Session: idler})
	node = nodeOf(t, app, idler)
	assert.Equal(t, []any{"blocked", "idle"}, []any{node["status"], node["reportedStatus"]})
	assert.Equal(t, true, node["surfaces"].([]any)[1].(map[string]any)["active"])
}

func TestWindow_ByTheStartOfItsID(t *testing.T) {
	app := Start(t)
	app.ChangeWindow(app.Window(), func(w *Window) { w.ID = "AB01" })
	app.AddWindow(Window{ID: "AB02", Closed: true})
	done(t, app, "tree", "", `{"window":"ab01"}`)
	_, refused := send(t, app, "tree", "", `{"window":"AC"}`)
	assert.Equal(t, "no such window: AC", refused)
	_, refused = send(t, app, "window.select", "AC", `{}`)
	assert.Equal(t, "no such window: AC", refused)
	app.ChangeWindow("AB01", func(w *Window) { w.Closed = true })
	_, refused = send(t, app, "tree", "", `{}`)
	assert.Equal(t, "no open window", refused)
}
