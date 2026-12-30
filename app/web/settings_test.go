package web

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/config"
	"github.com/umputun/agterm-hub/app/web/mocks"
)

type noProblems struct{ *config.Origins }

func (noProblems) Problems() map[string]string { return map[string]string{} }

func withSettings(t *testing.T) (*Server, *config.Config) {
	t.Helper()
	s := newServer(t, &mocks.WindowMock{})
	return s, s.prefs.(noProblems).Config
}

func TestSettings_AreShownChangedAndTakenBack(t *testing.T) {
	s, cfg := withSettings(t)
	w := ask(s, http.MethodPost, "/api/setting", `{"name":"file-minutes","value":"7"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, 7, cfg.Settings().FileMinutes)

	require.NoError(t, os.WriteFile(filepath.Join(cfg.Dir(), config.File), []byte("file-minutes = 8\n"), 0o600))
	w = ask(s, http.MethodGet, "/api/settings", "")
	require.Equal(t, http.StatusOK, w.Code)
	var got preferences
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, cfg.Dir(), got.Folder)
	for _, o := range got.Options {
		if o.Name == "file-minutes" {
			assert.Equal(t, "8", o.Value, "changed in an editor meanwhile")
			assert.True(t, o.Own)
		}
	}

	w = ask(s, http.MethodPost, "/api/setting", `{"name":"file-minutes","value":null}`)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 5, cfg.Settings().FileMinutes)
}

func TestSettings_SayWhatIsWrong(t *testing.T) {
	s, cfg := withSettings(t)
	for body, want := range map[string]string{
		`{"name":"file-minutes","value":"soon"}`: "“Completed tasks move after” has to be a number from 1 to 1440",
		`{"name":"file-hours","value":"1"}`:      "there is no setting",
	} {
		w := ask(s, http.MethodPost, "/api/setting", body)
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), want)
	}
	assert.NoFileExists(t, filepath.Join(cfg.Dir(), config.File))

	require.NoError(t, os.MkdirAll(cfg.Dir(), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(cfg.Dir(), config.File), []byte("file-minutes = soon\n"), 0o600))
	w := ask(s, http.MethodGet, "/api/settings", "")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Completed tasks move after")
}

func TestSettings_ATextOfTheUserAndBack(t *testing.T) {
	s, cfg := withSettings(t)
	const name = "texts/read-all.md"
	w := ask(s, http.MethodPost, "/api/settings-text", `{"name":"`+name+`","value":"mine"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var got textOf
	w = ask(s, http.MethodGet, "/api/settings-text?name="+name, "")
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, "mine", got.Text)
	assert.NotEqual(t, "mine", got.Builtin)

	w = ask(s, http.MethodPost, "/api/settings-text", `{"name":"`+name+`","value":null}`)
	require.Equal(t, http.StatusOK, w.Code)
	assert.NoFileExists(t, filepath.Join(cfg.Dir(), filepath.FromSlash(name)))

	w = ask(s, http.MethodGet, "/api/settings-text?name=../config", "")
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
