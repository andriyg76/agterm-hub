package review

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func TestContextOf_IsTheStartOfItsPart(t *testing.T) {
	long := strings.Repeat("word ", 200)
	tests := []struct {
		name, source string
		lines        *Lines
		want         string
	}{
		{"one part", "# A\n\nfirst\n\n## B\n\nsecond\n\nthird\n\ndetails", &Lines{9, 9}, "second\n\nthird"},
		{"after a rule", "first\n\n---\n\nsecond", &Lines{5, 5}, "second"},
		{"after a rule of stars", "first\n\n* * *\n\nsecond", &Lines{5, 5}, "second"},
		{"no heading", "first\nsecond", &Lines{2, 2}, "first\nsecond"},
		{"the question itself", "first\n\n**What now?**", &Lines{3, 3}, "first"},
		{"only the question", "# A\n\nWhat now?", &Lines{3, 3}, ""},
		{"a comment in code", "# A\n\n```\n# b\n```\n\nsecond", &Lines{7, 7}, "```\n# b\n```\n\nsecond"},
		{"long before it", long + "\n\nsecond", &Lines{3, 3}, "second"},
		{"for the whole file", "first", nil, ""},
		{"a heading", "# A\n\nfirst\n\n## B\n\nsecond\n\n## C\n\nthird", &Lines{5, 5}, "second"},
		{"a part with its heading", "# A\n\nfirst\n\n## B\n\nsecond\n\nthird", &Lines{5, 7}, "second"},
		{"a heading over much text", "## B\n\nsecond\n\n" + long, &Lines{1, 1}, "second"},
		{"code in code", "````\n```\n# b\n```\n# c\n````\n\nsecond", &Lines{8, 8}, "````\n```\n# b\n```\n# c\n````\n\nsecond"},
		{"code within a line", "```a``` b\n\n# B\n\nsecond", &Lines{5, 5}, "second"},
		{"the other fence", "~~~\n```\n~~~\n\n# B\n\nsecond", &Lines{7, 7}, "second"},
		{"an indented row is no end of the code", "```\n    ```\n# b\n```\nsecond", &Lines{5, 5}, "```\n    ```\n# b\n```\nsecond"},
		{"lines past the end", "first", &Lines{7, 9}, "first"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, contextOf(tt.source, tt.lines))
		})
	}
}

func TestContextOf_CutsBetweenWords(t *testing.T) {
	cut := contextOf(strings.Repeat("wörd ", 200), &Lines{1, 1})
	assert.LessOrEqual(t, utf8.RuneCountInString(cut), contextMax+1)
	assert.Greater(t, utf8.RuneCountInString(cut), contextMax-10)
	assert.True(t, strings.HasSuffix(cut, "wörd\u2026"), cut)

	cut = contextOf("See below:\n"+strings.Repeat("/a/b\n", 200), &Lines{1, 201})
	assert.Greater(t, utf8.RuneCountInString(cut), contextMax-10)

	assert.Equal(t, contextMax+1, utf8.RuneCountInString(contextOf(strings.Repeat("ä", 2*contextMax), &Lines{1, 1})))
}
