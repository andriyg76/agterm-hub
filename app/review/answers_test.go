package review

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func twoAsks() Shown {
	return document(question("A1", false, Option{Label: "Yes"}, Option{Label: "No"}), question("A2", true, Option{Label: "a", Checked: true}, Option{Label: "b"}))
}

func bothGiven() map[string]Answer {
	return map[string]Answer{"A1": {Picks: []string{"Yes"}}, "A2": {Picks: []string{"a"}}}
}

func TestOpen_DecideSendsWhatIsNewAlone(t *testing.T) {
	s := twoAsks()
	s.Revision, s.Draft.Notes = 1, []Note{{Text: "why?"}}
	got := read(t, Listed{}, s)

	_, err := got.Decide(map[string]Answer{"A2": {Picks: []string{"a"}}}, "1")
	require.ErrorIs(t, err, ErrUnanswered)
	_, err = got.Decide(bothGiven(), "0")
	require.ErrorIs(t, err, ErrAnswersChanged)

	answers, err := got.Decide(bothGiven(), "1")
	require.NoError(t, err)
	assert.JSONEq(t, `{"revision":1,"cards":{"A1":{"picks":["Yes"],"text":"","none":false}}}`, asJSON(t, answers))
}

func TestOpen_DecideTakesEveryKindOfAnswer(t *testing.T) {
	got := read(t, Listed{}, document(question("A1", false, yesNo()...), question("A2", false), Card{ID: "A3", Kind: "remark"},
		question("A4", true, Option{Label: "a"}, Option{Label: "b"}), question("A5", true, Option{Label: "c"})))
	given := func() map[string]Answer {
		return map[string]Answer{"A1": {Picks: []string{"No"}}, "A2": {Text: "two\nlines"}, "A4": {Picks: []string{"b", "a"}, Text: "both"}, "A5": {None: true, Text: "too small"}}
	}
	answers, err := got.Decide(given(), "0")
	require.NoError(t, err)
	assert.JSONEq(t, `{"revision":0,"cards":{"A1":{"picks":["No"],"text":"","none":false},"A2":{"picks":[],"text":"two\nlines","none":false},
		"A4":{"picks":["a","b"],"text":"both","none":false},"A5":{"picks":[],"text":"too small","none":true}}}`, asJSON(t, answers))

	spaces := given()
	spaces["A2"] = Answer{Text: " "}
	_, err = got.Decide(spaces, "0")
	require.ErrorIs(t, err, ErrUnanswered)

	unknown := given()
	unknown["A1"] = Answer{Picks: []string{"Maybe"}}
	_, err = got.Decide(unknown, "0")
	assert.EqualError(t, err, `the question A1 has no answer "Maybe"`)
}

func TestOpen_SubmitCountsWhatIsThereAlready(t *testing.T) {
	s := document(question("A1", false, yesNo()...))
	s.Revision = 2
	s.Draft.Replies["A1"] = Reply{Picks: []string{"No"}}
	got := read(t, Listed{}, s)
	answers, err := got.Submit(map[string]Answer{"A1": {Picks: []string{"No"}}})
	require.NoError(t, err)
	assert.Equal(t, Answers{Revision: 2, Cards: map[string]Answer{}}, answers)
	_, err = got.Submit(map[string]Answer{"A1": {}})
	assert.ErrorIs(t, err, ErrUnanswered)
}

func TestOpen_SaveKeepsWhatWasPickedOnTheCard(t *testing.T) {
	picked := map[string]Answer{"A1": {Picks: []string{"Yes"}}, "A2": {None: true}}
	tests := []struct {
		name  string
		given map[string]Answer
		seen  string
		want  *Answers
	}{
		{"with picks", picked, "0", &Answers{Cards: map[string]Answer{"A1": {Picks: []string{"Yes"}}, "A2": {Picks: []string{}, None: true}}}},
		{"a tick taken back", map[string]Answer{"A2": {}}, "0", &Answers{Cards: map[string]Answer{"A2": {Picks: []string{}}}}},
		{"with nothing new", map[string]Answer{"A2": {Picks: []string{"a"}}}, "0", nil},
		{"with older ones", picked, "9", nil},
		{"from the menu", nil, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := read(t, Listed{}, twoAsks()).Save(tt.given, tt.seen)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
	_, err := read(t, Listed{}, twoAsks()).Save(map[string]Answer{"A1": {Picks: []string{"Maybe"}}}, "0")
	assert.Error(t, err)
}

func TestOpen_SaveIsRefusedWhenItCannotBeRead(t *testing.T) {
	_, err := Listed{}.Unread().Save(map[string]Answer{}, "0")
	require.ErrorIs(t, err, ErrUnreadable)
	got, err := Listed{}.Unread().Save(nil, "")
	require.NoError(t, err)
	assert.Nil(t, got)
}
