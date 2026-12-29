package hub

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/config"
	"github.com/umputun/agterm-hub/app/words"
)

func TestPreferences_ATextWithAnErrorIsNotTaken(t *testing.T) {
	cfg, err := config.Load(t.TempDir())
	require.NoError(t, err)
	p := preferences{cfg, words.New(cfg, "/bin/agterm-hub")}
	for name, text := range map[string]string{
		"texts/report.md": "{{.Nobody}}", "texts/judge-github.md": "{{.User}}", "texts/judge-gitlab.md": "{{", "texts/judge-jev.yaml": "questions: {}",
	} {
		require.Error(t, p.SetText(name, &text), name)
		assert.NoFileExists(t, filepath.Join(cfg.Dir(), filepath.FromSlash(name)))
	}
	assert.Empty(t, p.Problems())
	for _, text := range cfg.Texts() {
		builtin, err := cfg.Builtin(text.Name)
		require.NoError(t, err)
		require.NoError(t, p.SetText(text.Name, &builtin), text.Name)
	}
	assert.Empty(t, p.Problems())

	require.NoError(t, os.WriteFile(filepath.Join(cfg.Dir(), "texts", "judge-gitlab.md"), []byte("{{"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(cfg.Dir(), "texts", "chat.md"), []byte("{{.Nobody}}"), 0o600))
	assert.Len(t, p.Problems(), 2)
}
