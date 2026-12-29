package setup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLineFile_PutsALineInAndTakesItOut(t *testing.T) {
	line := "new " + marker
	tests := []struct{ name, text, want string }{
		{"empty", "", line + "\n"},
		{"ends with a line break", "a\n", "a\n" + line + "\n"},
		{"ends without one", "a", "a\n" + line},
		{"windows line ends", "a\r\nb\r\n", "a\r\nb\r\n" + line + "\n"},
		{"blank lines at the end", "a\n\n", "a\n\n" + line + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "f")
			require.NoError(t, os.WriteFile(path, []byte(tt.text), 0o600))
			f, err := readLines(path)
			require.NoError(t, err)
			_, there := f.own()
			assert.False(t, there)
			require.Equal(t, tt.want, f.with(line))

			require.NoError(t, writeFile(path, f.with(line), 0o644, 0o755))
			f, err = readLines(path)
			require.NoError(t, err)
			own, there := f.own()
			assert.True(t, there)
			assert.Equal(t, line, own)
			assert.Equal(t, tt.text, f.without())
		})
	}
}

func TestLineFile_ReplacesItsLineWhereItStands(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f")
	require.NoError(t, os.WriteFile(path, []byte("a\nold "+marker+"\nb\nold "+marker+"\n"), 0o600))
	f, err := readLines(path)
	require.NoError(t, err)
	assert.Equal(t, "a\nnew\nb\n", f.with("new"))
}

func TestReadLines_RefusesWhatItDoesNotUnderstand(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link")
	require.NoError(t, os.Symlink(filepath.Join(dir, "nowhere"), link))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "binary"), []byte{'a', 0, 'b'}, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "latin"), []byte{'a', 0xe9}, 0o600))
	for _, path := range []string{link, filepath.Join(dir, "binary"), filepath.Join(dir, "latin"), dir} {
		_, err := readLines(path)
		require.Error(t, err, path)
	}
	f, err := readLines(filepath.Join(dir, "none"))
	require.NoError(t, err)
	assert.False(t, f.there)
}

func TestWriteFile_KeepsLinkAndMode(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "own", "keymap.conf"), filepath.Join(dir, "keymap.conf")
	require.NoError(t, os.Mkdir(filepath.Dir(target), 0o750))
	require.NoError(t, os.WriteFile(target, []byte("a"), 0o400))
	require.NoError(t, os.Symlink(target, link))

	require.NoError(t, writeFile(link, "b", 0o600, 0o700))
	info, err := os.Lstat(link)
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink)
	info, err = os.Stat(target)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o400), info.Mode().Perm())
	entries, err := os.ReadDir(filepath.Dir(target))
	require.NoError(t, err)
	assert.Len(t, entries, 1)

	require.NoError(t, os.Remove(target))
	require.Error(t, writeFile(link, "b", 0o600, 0o700))
	require.Error(t, writeFile(filepath.Join(link, "x"), "b", 0o600, 0o700))
}
