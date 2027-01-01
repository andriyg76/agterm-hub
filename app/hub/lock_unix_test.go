//go:build unix

package hub

import (
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTake_ALockThatWasHandedOverIsTakenOnlyWhenItIsHeld(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, lockFile)
	open := func() string {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
		require.NoError(t, err)
		t.Cleanup(func() { _ = f.Close() })
		return strconv.Itoa(int(f.Fd()))
	}
	other, err := os.Create(filepath.Join(folder, "other"))
	require.NoError(t, err)
	defer other.Close()

	held, err := take(path)
	require.NoError(t, err)
	for name, fd := range map[string]string{"without the lock": open(), "another file": strconv.Itoa(int(other.Fd())),
		"closed": "900", "stdin": "0", "no number": "x", "none": ""} {
		t.Setenv(handedLock, fd)
		assert.Nil(t, handed(path), name)
		assert.Empty(t, os.Getenv(handedLock), "no child may see it")
	}
	same, err := syscall.Dup(int(held.file.Fd()))
	require.NoError(t, err)
	t.Setenv(handedLock, strconv.Itoa(same))
	got := handed(path)
	require.NotNil(t, got)
	held.Release()
	assert.True(t, Held(folder))
	got.Release()
	assert.False(t, Held(folder))
}
