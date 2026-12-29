package forge

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubAsker struct {
	by    string
	calls int
	say   func() (json.RawMessage, error)
}

func (s *stubAsker) goesBy() string { return s.by }

func (s *stubAsker) ask(context.Context, []byte) (json.RawMessage, error) {
	s.calls++
	return s.say()
}

func anything(json.RawMessage) error { return nil }

func TestJudge_AnAnswerIsKeptUntilSomethingChanges(t *testing.T) {
	model := &stubAsker{by: "a", say: func() (json.RawMessage, error) { return json.RawMessage(`"one"`), nil }}
	j := &judge{items: testItems(t), model: model, places: make(chan struct{}, 1)}
	ask := func(text string) answer {
		res, err := j.assess(t.Context(), "item", text, anything)
		require.NoError(t, err)
		return res
	}
	assert.JSONEq(t, `"one"`, string(ask("text").JSON))
	ask("text")
	assert.Equal(t, 1, model.calls)
	ask("other text")
	assert.Equal(t, 2, model.calls)
	model.by = "b"
	ask("other text")
	assert.Equal(t, 3, model.calls)

	model.say = func() (json.RawMessage, error) { return nil, errors.New("down") }
	model.by = "c"
	got := ask("other text")
	assert.True(t, got.Same)
	require.Error(t, got.Failed)
	assert.JSONEq(t, `"one"`, string(got.JSON))
	got = ask("new text")
	assert.False(t, got.Same)
	assert.JSONEq(t, `"one"`, string(got.JSON))
}

func TestJudge_OneThatIsDownIsNotAskedForTheWholeCheck(t *testing.T) {
	model := &stubAsker{say: func() (json.RawMessage, error) { return nil, errors.New("down") }}
	j := &judge{items: testItems(t), model: model, places: make(chan struct{}, 1)}
	for range judgeGivesUp + 3 {
		got, err := j.assess(t.Context(), "item", "text", anything)
		require.NoError(t, err)
		require.Error(t, got.Failed)
		assert.Nil(t, got.JSON)
	}
	assert.Equal(t, judgeGivesUp, model.calls)
}

func TestJudge_AnAnswerThatCannotBeUsedIsNotKept(t *testing.T) {
	model := &stubAsker{say: func() (json.RawMessage, error) { return json.RawMessage(`"merge"`), nil }}
	j := &judge{items: testItems(t), model: model, places: make(chan struct{}, 1)}
	for range judgeGivesUp + 1 {
		got, err := j.assess(t.Context(), "item", "text", func(json.RawMessage) error { return errors.New("no") })
		require.NoError(t, err)
		require.Error(t, got.Failed)
	}
	assert.Equal(t, judgeGivesUp+1, model.calls)
	stopped, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := j.assess(stopped, "item", "text", anything)
	require.ErrorIs(t, err, context.Canceled)
}

func TestFilled(t *testing.T) {
	got, err := filled("for {{.Login}}", struct{ Login string }{"me"})
	require.NoError(t, err)
	assert.Equal(t, "for me", got)
	for _, text := range []string{"{{.Name}}", "{{"} {
		_, err = filled(text, struct{ Login string }{"me"})
		require.Error(t, err)
	}
}
