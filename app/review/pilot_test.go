package review

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const itself = "Decide it yourself."

func TestOpen_TakeIsWhatIsRecommended(t *testing.T) {
	ticks := []Option{{Label: "a", Checked: true}, {Label: "b"}, {Label: "c", Recommended: true}}
	tests := []struct {
		name   string
		shown  Shown
		choice string
		want   map[string]Answer
	}{
		{"one recommended, one not", document(question("A1", false, yesNo()...), question("A2", false, Option{Label: "a"}, Option{Label: "b"})), "Yes · " + Decides,
			map[string]Answer{"A1": {Picks: []string{"Yes"}}, "A2": {Picks: []string{}, Text: itself}}},
		{"recommended later in the list", document(question("A1", false, Option{Label: "a"}, Option{Label: "b", Recommended: true})), "b", map[string]Answer{"A1": {Picks: []string{"b"}}}},
		{"recommended by its words", document(question("A1", false, Option{Label: "a"}, Option{Label: "b (Recommended)"})), "b", map[string]Answer{"A1": {Picks: []string{"b (Recommended)"}}}},
		{"two marked where one can be picked", document(question("A1", false, ticks...)), "a", map[string]Answer{"A1": {Picks: []string{"a"}}}},
		{"ticked and recommended ones", document(question("A1", true, ticks...)), "a, c", map[string]Answer{"A1": {Picks: []string{"a", "c"}}}},
		{"none ticked", document(question("A1", true, Option{Label: "a"})), Decides, map[string]Answer{"A1": {Picks: []string{}, Text: itself}}},
		{"a merge", document(question("A1", false, Option{Label: "Approve and merge", Recommended: true}, Option{Label: "Hold"})), "Approve and merge",
			map[string]Answer{"A1": {Picks: []string{"Approve and merge"}}}},
		{"nothing to pick", document(), AsItIs, map[string]Answer{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			open := read(t, Listed{Tag: DraftTag, Pane: "right"}, tt.shown)
			got, ok := open.Take(itself)
			require.True(t, ok)
			assert.Equal(t, tt.choice, got.Choice)
			assert.Equal(t, tt.want, got.Answers)
			_, err := open.Submit(got.Answers)
			assert.NoError(t, err)
		})
	}
}

func TestOpen_TakeAnswersWhatTheCardCannotShow(t *testing.T) {
	for name, change := range map[string]func(*Shown){
		"a text":          func(s *Shown) { s.Path = "/tmp/a.txt" },
		"a picture":       func(s *Shown) { s.Content = new("![x](a.png)") },
		"a diff":          func(s *Shown) { s.Kind, s.Content = "diff", new(patch) },
		"a rendered page": func(s *Shown) { s.Kind, s.Content = "html", new("<p>x</p>") },
	} {
		t.Run(name, func(t *testing.T) {
			s := document(question("A1", false, yesNo()...))
			change(&s)
			open := read(t, Listed{}, s)
			assert.Nil(t, open.Decisions())
			got, ok := open.Take(itself)
			assert.True(t, ok)
			assert.Equal(t, "Yes", got.Choice)
		})
	}
}

func TestOpen_TakeLeavesWhatTheUserIsAt(t *testing.T) {
	tests := []struct {
		name   string
		listed Listed
		change func(*Shown)
	}{
		{"put aside", Listed{Later: 5}, func(*Shown) {}},
		{"over another session", Listed{ShownOver: "S9"}, func(*Shown) {}},
		{"a tick taken off", Listed{}, func(s *Shown) { s.Revision = 1 }},
		{"a note not on disk yet", Listed{}, func(s *Shown) { s.Unsaved = true }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := document(question("A1", false, yesNo()...))
			tt.change(&s)
			_, ok := read(t, tt.listed, s).Take(itself)
			assert.False(t, ok)
		})
	}
	_, ok := Listed{}.Unread().Take(itself)
	assert.False(t, ok)
}
