package screen_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/screen"
	"github.com/umputun/agterm-hub/app/screen/internal/screens"
)

func TestDriver_Typing(t *testing.T) {
	survey, box := screens.Get("agy_survey"), screens.Get("agy_box")
	const folded = "⏺ [Pasted text #1 +3 lines]\n───────────\n❯ "
	for _, tt := range []struct {
		name   string
		agent  screen.Agent
		screen string
		caret  int
		want   bool
	}{
		{"an empty box", screen.Claude, folded + "\n───────────\n", 2, false},
		{"a folded paste", screen.Claude, folded + "[Pasted text #2 +3 lines]\n───────────\n", 2, true},
		{"a folded paste in a second row", screen.Codex, folded + "look at\n  [Pasted text #2 +3 lines]\n───────────\n", 2, true},
		{"no box", screen.Codex, "", 2, false},
		{"a text", screen.Claude, folded + "yes\n───────────\n", 5, true},
		{"the survey of agy", screen.Agy, survey, 58, false},
		{"a status line over two rows", screen.Agy, swap(t, survey, " 153k", "\n153k"), 58, false},
		{"a text that quotes the survey", screen.Agy, swap(t, box, "bug\n", "bug\n  [1] Good  [2] Fine  [3] Bad  [0] Skip\n"), 58, true},
		{"the survey with another agent", screen.Codex, survey, 58, true},
	} {
		inBubble(t, tt.name, func(t *testing.T, f *fake) {
			f.shows(tt.screen, tt.caret)
			got, err := f.Typing(t.Context(), leftPane, tt.agent)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
	inBubble(t, "a view scrolled up to a survey, over a text", func(t *testing.T, f *fake) {
		f.shows(survey, 58)
		f.term.TailFunc = func(context.Context, screen.Pane, int) (string, error) { return box, nil }
		got, err := f.Typing(t.Context(), leftPane, screen.Agy)
		require.NoError(t, err)
		assert.True(t, got)
	})
	inBubble(t, "not readable", func(t *testing.T, f *fake) {
		f.textErr = errAway
		_, err := f.Typing(t.Context(), leftPane, screen.Claude)
		require.ErrorIs(t, err, errAway)
	})
}
