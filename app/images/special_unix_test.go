//go:build unix

package images

import (
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

// special makes files in root that are no regular ones and gives their names without .png.
func special(t *testing.T, root string) []string {
	require.NoError(t, syscall.Mkfifo(filepath.Join(root, "pipe.png"), 0o600))
	return []string{"pipe"}
}
