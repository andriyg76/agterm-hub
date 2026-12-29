package review

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewText_RefusesAnotherShape(t *testing.T) {
	for name, reply := range map[string]string{
		"no content":              `{"kind":"document","path":"a.md"}`,
		"no kind":                 `{"content":"x"}`,
		"a card without an id":    `{"kind":"document","content":"x","cards":[{"kind":"question"}]}`,
		"an option with no label": `{"kind":"document","content":"x","cards":[{"id":"A1","kind":"question","options":[{}]}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewText(decoded(t, reply))
			assert.Error(t, err)
		})
	}
}

func TestNewText_WordsOfEveryKind(t *testing.T) {
	tests := []struct{ name, kind, content, words, size string }{
		{"a document", "document", "# A\r\n\r\nb\r\n", "# A\n\nb\n", "3 words"},
		{"a page", "html", "<style>p{}</style><h1>A &amp; B</h1><script>x()</script>", "A & B", "3 words"},
		{"a diff", "diff", "diff --git a/a.py b/a.py\n@@ -1,2 +1,2 @@\n+x\n y\n-z\n", "M a.py\n+x\n-z", "1 changed file, +1 \u22121"},
		{"a picture as data", "document", "![x](data:image/png;base64,AAAA)seen", "seen", "1 word"},
		{"nothing", "document", "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewText(Shown{Kind: tt.kind, Path: "a.md", Content: &tt.content, Cards: []Card{{ID: "A1", Kind: "remark", Text: "why"}}})
			require.NoError(t, err)
			assert.Equal(t, tt.words, got.Words)
			assert.Equal(t, tt.size, got.size)
			assert.Equal(t, []string{"why"}, got.Pinned)
		})
	}
}

func TestNewText_SizeOfADraftIsThatOfTheChangeItShips(t *testing.T) {
	card := "**Size and time**\n\n- code: +107 -19 in 3 files\n- **tests**: +46 in 1 file\n- docs: +2 -0 in 1 file\n- other: +0 -0 in 0 files\n- total: +155 -19 in 5 files"
	tests := []struct {
		name  string
		cards []string
		want  string
	}{
		{"code and tests", []string{"Sizes differ", card}, "code +107 \u221219, tests +46"},
		{"docs alone", []string{"Size. Code: +0 -0. Docs: +3 -1 in 1 file. **Total:** +3 -1 in 1 file."}, "+3 \u22121"},
		{"a card without numbers", []string{"Size: small"}, "5 words"},
		{"a card about something else", []string{"The code: +1 -1"}, "5 words"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := document()
			for _, text := range tt.cards {
				s.Cards = append(s.Cards, Card{ID: "A", Kind: "remark", Text: text})
			}
			got, err := NewText(s)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.size)
		})
	}
}
