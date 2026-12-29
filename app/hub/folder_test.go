package hub

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPicked(t *testing.T) {
	for _, tt := range []struct{ name, script, want, failed string }{
		{"a folder", "echo '/Users/me/my dev/'", "/Users/me/my dev/", ""},
		{"canceled", "echo '29:71: execution error: User canceled. (-128)' >&2; exit 1", "", ""},
		{"an error", "echo 'execution error: no user here. (-1713)' >&2; exit 1", "", "open the dialog"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := picked(exec.CommandContext(t.Context(), "/bin/sh", "-c", tt.script)) //nolint:gosec // the scripts of this test
			assert.Equal(t, tt.want, got)
			if tt.failed != "" {
				require.ErrorContains(t, err, tt.failed)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestServer_OnlyOneDialogForAFolderIsOpen(t *testing.T) {
	r := newRig(t)
	folder := filepath.Join(r.Home, "dev", "app")
	require.NoError(t, os.MkdirAll(filepath.Join(folder, ".git"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(folder, ".git", "HEAD"), []byte("ref"), 0o600))
	opened, picks := make(chan struct{}), make(chan string)
	r.Pick = func(context.Context) (string, error) { opened <- struct{}{}; return <-picks, nil }
	r.serve()
	at := strings.Replace(r.open(""), "/?", "/api/pick-folder?", 1)
	first := make(chan string, 1)
	go func() {
		_, body, err := request(t.Context(), http.MethodPost, at, `{"path":"/etc"}`)
		if err != nil {
			body = err.Error()
		}
		first <- body
	}()
	<-opened
	code, body := post(t, at, "{}")
	assert.Equal(t, http.StatusConflict, code)
	assert.Contains(t, body, "open already")
	picks <- folder
	assert.JSONEq(t, `{"folder":"~/dev/app"}`, <-first)

	go func() { <-opened; picks <- folder }()
	code, _ = post(t, at, "{}")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, []string{"~/dev/app"}, r.Config.Settings().ProjectFolders)
}
