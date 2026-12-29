package setup

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBindable(t *testing.T) {
	for _, key := range []string{DefaultKey, "f5", "ctrl+a>h", "Ctrl + A > H", "ctrl++", "alt+space", "cmd+,"} {
		require.NoError(t, bindable(key), key)
	}
	for _, key := range []string{"h", "esc", "cmd+esc", "cmd", "cmd+a+b", "hyper+a", "cmd+x|f5", "cmd+'", `cmd+\`, "ctrl+tab", "ctrl+a>shift+ctrl+tab",
		"", "cmd+a>", "f21", "left"} {
		var wrong *KeyError
		require.ErrorAs(t, bindable(key), &wrong, key)
		assert.NotEmpty(t, wrong.Why)
		assert.Contains(t, wrong.Error(), "cannot be used")
	}
}

func TestClash(t *testing.T) {
	tests := []struct {
		one, other string
		want       bool
	}{
		{"cmd+shift+h", "shift+command+H", true},
		{"ctrl+a>h", "ctrl+a", true},
		{"ctrl+a", "ctrl+a>h", true},
		{"ctrl+a>h", "ctrl+a>g", false},
		{"cmd+h", "cmd+shift+h", false},
		{"cmd+h", "", false},
		{"opt+a", "alt+a", true},
	}
	for _, tt := range tests {
		t.Run(tt.one+" and "+tt.other, func(t *testing.T) { assert.Equal(t, tt.want, clash(tt.one, tt.other)) })
	}
}

func TestKeymap_TakerNamesWhatHasTheKey(t *testing.T) {
	d := newDesk(t)
	keys, err := d.keymap(t.Context(), "/bin/agtermctl")
	require.NoError(t, err)
	file := lineFile{lines: []string{"# global-hotkey f8", "global-hotkey ctrl+opt+space", ""}}
	tests := []struct{ key, want string }{
		{"cmd+l", "“toggle split”"},
		{"cmd+l>h", "“toggle split”"},
		{"ctrl+space", "“toggle split”"},
		{"ctrl+a>g", "your command “Lazygit”"},
		{"shift+cmd+y", "your command “Lazygit”"},
		{"f9|cmd+h", "“Hide agterm” in the menu"},
		{"ctrl+alt+space", "the key for agterm’s quick terminal"},
		{"f8", ""},
		{"ctrl+a>h", ""},
		{DefaultKey, ""},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) { assert.Equal(t, tt.want, keys.taker(tt.key, file)) })
	}
	assert.Equal(t, "the key f5 is taken by “x”, so pick another one", (&KeyTakenError{Key: "f5", By: "“x”"}).Error())
}
