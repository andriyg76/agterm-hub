package images

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPathsIn(t *testing.T) {
	tests := []struct {
		text string
		want []string
	}{
		{"see /tmp/a.png.", []string{"/tmp/a.png"}},
		{"/tmp/a.png", []string{"/tmp/a.png"}},
		{"[the bar](/tmp/a.png) and `/tmp/b.JPG`", []string{"/tmp/a.png", "/tmp/b.JPG"}},
		{"**/tmp/b.jpeg**, /tmp/a.png:", []string{"/tmp/b.jpeg", "/tmp/a.png"}},
		{"\u201c/tmp/a.png\u201d", []string{"/tmp/a.png"}},
		{"[/tmp/a.png]/tmp/b.png", []string{"/tmp/a.png"}},
		{"/tmp/a.png.b.png", []string{"/tmp/a.png.b.png"}},
		{"/tmp/a.png-b.png-c", []string{}},
		{"host:/tmp/a.png", []string{}},
		{"./tmp/a.png", []string{}},
		{"https://e.test/tmp/a.png", []string{}},
		{"/tmp/a.png.bak", []string{}},
		{"/tmp/a.png/x", []string{}},
		{"/tmp/a.pngx /tmp/a.png\u00e9 /tmp/a.png_1", []string{}},
		{"tmp/a.png", []string{}},
		{"/tmp/a\u00a0b.png", []string{}},
		{"", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			assert.Equal(t, tt.want, pathsIn(tt.text))
		})
	}
}
