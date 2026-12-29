package agtermtest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func write(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	return path
}

func reviewOf(res map[string]any) map[string]any { return res["review"].(map[string]any) }

func opening(t *testing.T, open map[string]any) string {
	t.Helper()
	line, err := json.Marshal(map[string]any{"review": map[string]any{"open": open}})
	require.NoError(t, err)
	return string(line)
}

func TestReview_AgentOpensOne(t *testing.T) {
	app := Start(t)
	id := app.AddSession(Session{})
	doc := write(t, "plan.md", "# plan\n")
	cards := write(t, "cards.json", `[{"text":"Merge it?","kind":"question","lines":"4-6","options":[{"label":"Yes","recommended":true}]},
		{"text":"a detail","kind":"remark","lines":"2"},{"text":"And this?","lines":null}]`)
	r := reviewOf(done(t, app, "review.open", id, opening(t, map[string]any{"file": doc, "cards": cards, "title": "the plan", "tag": "draft"})))
	assert.Equal(t, []any{"the plan", "draft", "open", "document"}, []any{r["title"], r["tag"], r["state"], r["kind"]})
	card := r["cards"].([]any)[0].(map[string]any)
	assert.Equal(t, map[string]any{"lines": map[string]any{"first": 4.0, "last": 6.0}}, card["anchor"])
	assert.NotContains(t, r, "content")

	for name, open := range map[string]map[string]any{
		"overlay already open":                 {"file": doc},
		"no such file":                         {"file": doc + "x"},
		"cards must be a non-empty JSON array": {"file": doc, "cards": write(t, "c1.json", `[]`)},
		`lines must be "N", "N-M" or null`:     {"file": doc, "cards": write(t, "c2.json", `[{"text":"a","lines":"x"}]`)},
		`unknown argument "line"`:              {"file": doc, "cards": write(t, "c3.json", `[{"text":"a","line":"1"}]`)},
		"read the cards":                       {"file": doc, "cards": doc + "x"},
	} {
		_, refused := send(t, app, "review.open", id, opening(t, open))
		assert.Contains(t, refused, "review.open: ")
		assert.Contains(t, refused, name)
	}
	_, refused := send(t, app, "review.open", id, `{}`)
	assert.Equal(t, "review.open requires a file", refused)
	_, refused = send(t, app, "review.open", other, opening(t, map[string]any{"file": doc}))
	assert.Equal(t, "no such session: "+other, refused)
}

func TestReview_AnswersAndNotes(t *testing.T) {
	app := Start(t)
	app.AddReview(Review{ID: "V1", Session: app.AddSession(Session{}), Cards: []Card{
		{Text: "Merge it?", Options: []Option{{Label: "Yes"}, {Label: "No"}}},
		{Text: "What?", Multi: true, Options: []Option{{Label: "Docs"}, {Label: "Tests"}}}}})
	answer := func(revision, cards string) string {
		return `{"review":{"id":"V1","answers":{"revision":` + revision + `,"cards":{` + cards + `}}}}`
	}
	for cards, want := range map[string]string{
		`"A9":{"text":"a"}`:                   "no card A9",
		`"A1":{"picks":["Maybe"]}`:            "A1 does not take that answer",
		`"A1":{"picks":["Yes","No"]}`:         "A1 does not take that answer",
		`"A1":{"picks":["Yes"],"text":"but"}`: "A1 does not take that answer",
		`"A1":{"none":true}`:                  "A1 does not take that answer",
		`"A2":{"none":true,"picks":["Docs"]}`: "A2 does not take that answer",
		``:                                    "review.answer requires a card and an answer",
	} {
		_, refused := send(t, app, "review.answer", "", answer("0", cards))
		assert.Equal(t, want, refused)
	}
	r := reviewOf(done(t, app, "review.answer", "", answer("0", `"A1":{"text":"later"},"A2":{"picks":["Docs"],"text":"and more"}`)))
	assert.InDelta(t, 2, r["revision"], 0)
	r = reviewOf(done(t, app, "review.answer", "", answer("2", `"A1":{"text":"later"}`)))
	assert.InDelta(t, 2, r["revision"], 0, "nothing changed")
	r = reviewOf(done(t, app, "review.answer", "", answer("2", `"A1":{}`)))
	assert.NotContains(t, r["draft"].(map[string]any)["replies"], "A1")
	_, refused := send(t, app, "review.submit", "", answer("0", ``))
	assert.Equal(t, "review.submit: the review changed meanwhile", refused)

	done(t, app, "review.note", "", `{"review":{"id":"V1","anchor":{"lines":{"first":4,"last":4}},"text":"typo"}}`)
	done(t, app, "review.note", "", `{"review":{"id":"V1","anchor":{"lines":{"first":4,"last":4}},"text":""}}`)
	r = reviewOf(done(t, app, "review.note", "", `{"review":{"id":"V1","anchor":{"lines":{"first":5,"last":6}},"text":"typo"}}`))
	assert.InDelta(t, 6, r["revision"], 0)
	_, refused = send(t, app, "review.submit", "", `{"review":{"id":"V1"}}`)
	assert.Equal(t, "review.submit: A1 not answered: answer it, or leave a file note saying why not", refused)
	done(t, app, "review.note", "", `{"review":{"id":"V1","anchor":{},"text":"not now"}}`)
	r = reviewOf(done(t, app, "review.submit", "", `{"review":{"id":"V1"}}`))
	got := r["answer"].(map[string]any)
	assert.Equal(t, []any{map[string]any{"lines": "5-6", "text": "typo"}, map[string]any{"lines": nil, "text": "not now"}}, got["notes"])
	assert.Equal(t, true, got["replies"].([]any)[0].(map[string]any)["deferred"])
	assert.Equal(t, r, reviewOf(done(t, app, "review.result", "", `{"review":{"id":"v1"}}`)))

	for cmd, want := range map[string]string{
		"review.show":   "review.show: an ended review keeps no text",
		"review.submit": "review.submit: the review was already submitted",
		"review.later":  "review.later: the review was already submitted",
		"review.note":   "review.note requires a place and a text",
	} {
		_, refused = send(t, app, cmd, "", `{"review":{"id":"V1","content":true}}`)
		assert.Equal(t, want, refused)
	}
	_, refused = send(t, app, "review.answer", "", answer("0", `"A1":{}`))
	assert.Equal(t, "the review was already submitted", refused)
	_, refused = send(t, app, "review.note", "", `{"review":{"id":"V1","anchor":{},"text":"a"}}`)
	assert.Equal(t, "the review was already submitted", refused)
	for _, cmd := range []string{"review.show", "review.note", "review.answer", "review.submit", "review.move", "review.later"} {
		_, refused = send(t, app, cmd, "", `{"review":{"id":"V2"}}`)
		assert.Equal(t, cmd+": no such review: V2", refused)
	}
}

func TestReview_MovesOnlyWhereItCan(t *testing.T) {
	app := Start(t)
	home, free := app.AddSession(Session{}), app.AddSession(Session{})
	app.AddReview(Review{ID: "V1", Session: home})
	const at = `{"review":{"id":"V1"}}`
	work := app.AddWindow(Window{Name: "work"})
	for want, s := range map[string]Session{
		"overlay already open":                                     {Overlays: []Overlay{{Kind: "url"}}},
		"the session is not in the window of the review":           {Window: work},
		"a session of another host cannot show a review kept here": {RemoteHost: "example.com"},
		"a page companion shows only its own page":                 {Content: "page"},
	} {
		_, refused := send(t, app, "review.move", app.AddSession(s), at)
		assert.Equal(t, "review.move: "+want, refused)
	}
	_, refused := send(t, app, "review.move", other, at)
	assert.Equal(t, "review.move: no such session: "+other, refused)
	_, refused = send(t, app, "review.move", "", at)
	assert.Equal(t, "review.move requires a session", refused)

	done(t, app, "session.overlay.hide", home, `{}`)
	assert.Equal(t, true, nodeOf(t, app, home)["reviews"].([]any)[0].(map[string]any)["hidden"])
	done(t, app, "review.move", home, at)
	assert.NotContains(t, nodeOf(t, app, home)["reviews"].([]any)[0], "hidden")
	assert.Equal(t, free, reviewOf(done(t, app, "review.move", free, at))["shownOver"])
	_, refused = send(t, app, "review.move", app.AddSession(Session{}), at)
	assert.Equal(t, "review.move: the review is over another session: move it back to its own one first", refused)

	app.ChangeSession(home, func(s *Session) { s.Overlays = []Overlay{{ID: "P1", Kind: "url"}} })
	r := reviewOf(done(t, app, "review.later", "", at))
	assert.NotContains(t, r, "shownOver")
	assert.Equal(t, true, nodeOf(t, app, home)["reviews"].([]any)[0].(map[string]any)["waiting"])
	done(t, app, "session.overlay.close", home, `{}`)
	assert.NotContains(t, nodeOf(t, app, home)["reviews"].([]any)[0], "waiting")
	done(t, app, "review.cancel", "", at)
	_, refused = send(t, app, "review.move", free, at)
	assert.Equal(t, "review.move: the review was already "+reviewCancelled, refused)
}

func TestReview_KeepsTheNewestThatEnded(t *testing.T) {
	app := New()
	id := app.AddSession(Session{})
	first := app.AddReview(Review{Session: id})
	app.EndReview(first, false)
	for range keptReviews {
		app.EndReview(app.AddReview(Review{Session: id}), false)
	}
	_, there := app.Review(first)
	assert.False(t, there)
	assert.Len(t, app.reviews, keptReviews)
}
