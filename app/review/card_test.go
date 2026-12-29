package review

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func asJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	require.NoError(t, err)
	return string(data)
}

func TestOpen_DecisionsAreItsQuestions(t *testing.T) {
	which := Card{ID: "A3", Kind: "question", Text: "Which?", Multi: true, Options: []Option{{Label: "a", Checked: true}, {Label: "b"}}}
	got := read(t, Listed{ID: "R1"}, document(question("A1", false, yesNo()...), Card{ID: "A2", Kind: "remark", Text: "not sure"}, which))
	assert.JSONEq(t, `{"others":1,"notes":0,"saved":"0","begun":false,"asks":[
		{"id":"A1","text":"Merge it?","about":"The fix works.","multi":false,"picks":[],"own":"","none":false,
		 "options":[{"text":"Yes","note":"it merges","best":true},{"text":"No","note":"","best":false}]},
		{"id":"A3","text":"Which?","about":"","multi":true,"picks":["a"],"own":"","none":false,
		 "options":[{"text":"a","note":"","best":false},{"text":"b","note":"","best":false}]}]}`, asJSON(t, got.Decisions()))
	assert.JSONEq(t, `{"questions":2,"size":"5 words"}`, asJSON(t, got.Preview(nil)))
}

func TestOpen_DecisionsHaveWhatTheUserDid(t *testing.T) {
	s := document(question("A1", false, yesNo()...), question("A2", true, Option{Label: "a", Checked: true}, Option{Label: "b"}), question("A3", true))
	s.Revision = 4
	s.Draft.Notes = []Note{{Text: "wrong name"}, {Text: "why?"}}
	s.Draft.Replies["A1"] = Reply{Text: "later"}
	s.Draft.Replies["A3"] = Reply{None: true}
	open := read(t, Listed{}, s)
	got := open.Decisions()
	assert.Equal(t, "later", got.Asks[0].Own)
	assert.Equal(t, []string{"a"}, got.Asks[1].Picks)
	assert.True(t, got.Asks[2].None)
	assert.JSONEq(t, `[]`, asJSON(t, got.Asks[2].Options))
	assert.Equal(t, 2, got.Notes)
	assert.Equal(t, "4", got.Saved)
	assert.True(t, got.Begun)
	assert.Equal(t, 4, open.Did)
}

func TestOpen_OneTheCardCannotAnswerSaysWhatItIs(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Listed, *Shown)
		size   string
	}{
		{"a draft with a question", func(l *Listed, _ *Shown) { l.Tag = DraftTag }, "5 words"},
		{"pictures beside it", func(_ *Listed, s *Shown) { s.Pictures = true }, "5 words"},
		{"a picture in its text", func(_ *Listed, s *Shown) { s.Content = new("# A\n\n![x](a.png)\n") }, "3 words"},
		{"a picture by its name", func(_ *Listed, s *Shown) { s.Content = new("![x][a]\n\n[a]: a.png\n") }, "3 words"},
		{"plain text", func(_ *Listed, s *Shown) { s.Path = "/tmp/a.txt" }, "5 words"},
		{"a rendered page", func(_ *Listed, s *Shown) { s.Kind, s.Content = "html", new("<h1>Two looks</h1>") }, "2 words"},
		{"a diff", func(_ *Listed, s *Shown) { s.Kind, s.Content = "diff", new(patch) }, "3 changed files, +3 \u22121"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, s := Listed{}, document(question("A1", false))
			tt.change(&l, &s)
			got := read(t, l, s)
			assert.Nil(t, got.Decisions())
			want := &Preview{Questions: 1, Size: tt.size, Glance: &Glance{Saved: "0"}}
			assert.Equal(t, want, got.Preview(nil))
			_, err := got.Decide(nil, "0")
			assert.ErrorIs(t, err, ErrOnItsPage)
		})
	}
}

func TestOpen_PreviewTellsASummaryOnItsWayFromNone(t *testing.T) {
	got := read(t, Listed{}, document())
	assert.JSONEq(t, `{"questions":0,"size":"5 words","summary":null,"approve":false,"saved":"0"}`, asJSON(t, got.Preview(nil)))
	assert.JSONEq(t, `{"questions":0,"size":"5 words","summary":"","approve":false,"saved":"0"}`, asJSON(t, got.Preview(new(""))))
}

func TestOpen_ADraftCanBeApprovedOnceItIsSummedUp(t *testing.T) {
	tests := []struct {
		name    string
		tag     string
		change  func(*Shown)
		summary *string
		want    bool
	}{
		{"a draft", DraftTag, func(*Shown) {}, new("It works."), true},
		{"no summary yet", DraftTag, func(*Shown) {}, nil, false},
		{"no summary", DraftTag, func(*Shown) {}, new(""), false},
		{"a document", "", func(*Shown) {}, new("It works."), false},
		{"a note", DraftTag, func(s *Shown) { s.Draft.Notes = []Note{{Text: "no"}} }, new("It works."), false},
		{"a reply", DraftTag, func(s *Shown) { s.Draft.Replies["A1"] = Reply{Text: "no"} }, new("It works."), false},
		{"a question", DraftTag, func(s *Shown) { s.Cards[0].Kind = "question" }, new("It works."), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := document(Card{ID: "A1", Kind: "remark", Text: "why"})
			tt.change(&s)
			got := read(t, Listed{Tag: tt.tag}, s)
			assert.Equal(t, tt.want, got.Preview(tt.summary).Approve)
			answers, err := got.Approve("0", tt.summary)
			if !tt.want {
				require.ErrorIs(t, err, ErrOnItsPage)
				return
			}
			require.NoError(t, err)
			assert.JSONEq(t, `{"revision":0,"cards":{}}`, asJSON(t, answers))
			_, err = got.Approve("1", tt.summary)
			assert.ErrorIs(t, err, ErrChanged)
		})
	}
}
