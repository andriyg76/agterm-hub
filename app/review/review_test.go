package review

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const shownReply = `{"id":"R1","state":"open","kind":"document","title":"Plan","path":"/tmp/app/plan.md","revision":3,
"cards":[{"id":"A1","kind":"question","text":"Keep the flag?","anchor":{"lines":{"first":3,"last":3}},"multi":false,
"options":[{"label":"Yes","description":"nothing breaks","recommended":true,"checked":false},{"label":"No","description":"","recommended":false,"checked":false}]}],
"draft":{"revision":3,"notes":[{"anchor":{"lines":{"first":1,"last":1}},"text":"say why"}],
"replies":{"A1":{"picks":["Yes"],"text":"","none":false,"seeded":false}}},"pictures":false,"content":"# Plan\n\nThe flag is old.\n"}`

func decoded(t *testing.T, reply string) Shown {
	t.Helper()
	var res Shown
	require.NoError(t, json.Unmarshal([]byte(reply), &res))
	return res
}

func yesNo() []Option {
	return []Option{{Label: "Yes", Description: "it merges", Recommended: true}, {Label: "No"}}
}

func question(id string, multi bool, options ...Option) Card {
	return Card{ID: id, Kind: "question", Text: "Merge it?", Anchor: Anchor{Lines: &Lines{First: 3, Last: 3}}, Multi: multi, Options: options}
}

func document(cards ...Card) Shown {
	content := "# Doc\n\nThe fix works.\n"
	replies := map[string]Reply{}
	for _, c := range cards {
		picks := []string{}
		for _, o := range c.Options {
			if o.Checked {
				picks = append(picks, o.Label)
			}
		}
		if len(picks) > 0 {
			replies[c.ID] = Reply{Picks: picks, Seeded: true}
		}
	}
	return Shown{ID: "R1", State: StateOpen, Kind: "document", Path: "/tmp/a.md", Cards: cards, Content: &content, Draft: &Work{Notes: []Note{}, Replies: replies}}
}

func read(t *testing.T, l Listed, s Shown) Open {
	t.Helper()
	text, err := NewText(s)
	require.NoError(t, err)
	res, open := l.Read(s, text)
	require.True(t, open)
	return res
}

func TestNext_LeavesThosePutAsideForTheEnd(t *testing.T) {
	_, found := Next(nil)
	assert.False(t, found)

	tests := []struct {
		name string
		in   []Listed
		want string
	}{
		{"the first of two that wait", []Listed{{ID: "R1"}, {ID: "R2"}}, "R1"},
		{"one put aside comes after one that waits", []Listed{{ID: "R1", Later: 5}, {ID: "R2"}}, "R2"},
		{"of those put aside the oldest", []Listed{{ID: "R1", Later: 7}, {ID: "R2", Later: 5}}, "R2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := Next(tt.in)
			assert.True(t, found)
			assert.Equal(t, tt.want, got.ID)
		})
	}
}

func TestListed_WhatItsRowSays(t *testing.T) {
	assert.Equal(t, "A page to review", Listed{}.Line())
	assert.Equal(t, "Decision: PR 70", Listed{Title: "Decision: PR 70"}.Line())
	assert.True(t, Listed{Later: 5}.Aside())
	assert.False(t, Listed{}.Aside())
	assert.True(t, Listed{Tag: "draft"}.Draft())
	assert.False(t, Listed{Tag: "plan"}.Draft())
}

func TestListed_ReadTakesTheReplyOfAgterm(t *testing.T) {
	got := read(t, Listed{ID: "R1"}, decoded(t, shownReply))
	assert.Equal(t, 1, got.Noted)
	assert.Equal(t, 2, got.Did)
	assert.True(t, got.Touched)
	assert.Equal(t, "3", got.Seen())
	assert.Equal(t, []string{"Yes"}, got.Decisions().Asks[0].Picks)
	assert.Equal(t, "The flag is old.", got.Decisions().Asks[0].About)
}

func TestListed_ReadCountsWhatTheUserDid(t *testing.T) {
	card := question("A1", true, Option{Label: "a", Checked: true}, Option{Label: "b"})
	tests := []struct {
		name    string
		change  func(*Shown)
		did     int
		touched bool
	}{
		{"a tick that came with it", func(*Shown) {}, 0, false},
		{"a tick taken off", func(s *Shown) { s.Revision, s.Draft.Replies = 1, map[string]Reply{} }, 0, true},
		{"a note not on disk yet", func(s *Shown) { s.Unsaved = true }, 0, true},
		{"an empty reply", func(s *Shown) { s.Revision, s.Draft.Replies["A1"] = 1, Reply{Text: " "} }, 0, true},
		{"none of them", func(s *Shown) { s.Revision, s.Draft.Replies["A1"] = 1, Reply{None: true} }, 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shown := document(card)
			tt.change(&shown)
			got := read(t, Listed{}, shown)
			assert.Equal(t, tt.did, got.Did)
			assert.Equal(t, tt.touched, got.Touched)
		})
	}
}

func TestListed_ReadLeavesOutOneThatEnded(t *testing.T) {
	_, open := Listed{ID: "R1"}.Read(Shown{ID: "R1", State: StateSubmitted}, nil)
	assert.False(t, open)
}

func TestListed_OneThatCannotBeReadCanOnlyBeOpened(t *testing.T) {
	text, err := NewText(document())
	require.NoError(t, err)
	there := Listed{ID: "R1", Title: "Decision", Tag: DraftTag, Notes: 2}
	tests := []struct {
		name string
		now  Shown
		text *Text
	}{
		{"no text", document(), nil},
		{"no state", Shown{}, text},
		{"nothing but a state", decoded(t, `{"state":"open"}`), text},
		{"no notes", decoded(t, `{"state":"open","draft":{"replies":{}}}`), text},
		{"no replies", decoded(t, `{"state":"open","draft":{"notes":[]}}`), text},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, open := there.Read(tt.now, tt.text)
			assert.True(t, open)
			assert.Equal(t, there.Unread(), got)
			assert.Equal(t, 2, got.Did)
			assert.Empty(t, got.Seen())
			assert.Nil(t, got.Decisions())
			assert.Nil(t, got.Preview(new("It works.")))
			_, err := got.Submit(nil)
			require.ErrorIs(t, err, ErrOnItsPage)
			_, err = got.Approve("", new("It works."))
			assert.ErrorIs(t, err, ErrOnItsPage)
		})
	}
}
