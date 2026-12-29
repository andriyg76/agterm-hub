package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpen_FilesAreForTheOwnerAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "with space?", "hub.db")
	s, err := Open(t.Context(), path, "mac")
	require.NoError(t, err)
	defer s.Close()

	dir, err := os.Stat(filepath.Dir(path))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), dir.Mode().Perm())
	for _, name := range []string{path, path + "-wal", path + "-shm"} {
		info, err := os.Stat(name)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), name)
	}
}

func TestOpen_KeepsWhatIsThereAndRefusesANewerRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hub.db")
	s, err := Open(t.Context(), path, "mac")
	require.NoError(t, err)
	_, err = s.write.Exec("INSERT INTO autopilot VALUES ('W1')")
	require.NoError(t, err)
	require.NoError(t, s.Close())

	s, err = Open(t.Context(), path, "mac")
	require.NoError(t, err)
	var n int
	require.NoError(t, s.read.Get(&n, "SELECT count(*) FROM autopilot"))
	assert.Equal(t, 1, n)
	_, err = s.write.Exec("PRAGMA user_version=99")
	require.NoError(t, err)
	require.NoError(t, s.Close())

	_, err = Open(t.Context(), path, "mac")
	require.ErrorIs(t, err, ErrNewer)
}

func TestOpenReadOnly_NeverWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hub.db")
	_, err := OpenReadOnly(t.Context(), path)
	require.Error(t, err)
	assert.NoFileExists(t, path)

	s, err := Open(t.Context(), path, "mac")
	require.NoError(t, err)
	defer s.Close()
	ro, err := OpenReadOnly(t.Context(), path)
	require.NoError(t, err)
	defer ro.Close()
	_, err = ro.read.Exec("INSERT INTO autopilot VALUES ('W1')")
	require.Error(t, err)
}

func TestEntry_Choices(t *testing.T) {
	need := Entry{Kind: KindNeed, Text: "Which one?", Context: `["this","that"]`}
	assert.Equal(t, []string{"this", "that"}, need.Choices())
	assert.Equal(t, "Which one?\n- this\n- that", need.WithChoices())
	assert.Equal(t, []string{}, Entry{Kind: KindStage, Context: `["x"]`}.Choices())
	assert.Equal(t, []string{}, Entry{Kind: KindNeed}.Choices())
}
