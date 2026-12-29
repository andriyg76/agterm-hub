package setup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetup_SkillOfTheUserStays(t *testing.T) {
	tests := []struct {
		name string
		put  func(d *desk, path string)
	}{
		{"another skill", func(d *desk, path string) { d.put(path, "mine") }},
		{"a link", func(d *desk, path string) {
			d.put(filepath.Join(d.Home, "own.md"), "mine "+skillMarker)
			require.NoError(d.t, os.MkdirAll(filepath.Dir(path), 0o750))
			require.NoError(d.t, os.Symlink(filepath.Join(d.Home, "own.md"), path))
		}},
		{"its folder is a link", func(d *desk, path string) {
			require.NoError(d.t, os.MkdirAll(filepath.Dir(filepath.Dir(path)), 0o750))
			require.NoError(d.t, os.Symlink(filepath.Join(d.Home, "nowhere"), filepath.Dir(path)))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := newDesk(t)
			path := filepath.Join(d.Home, ".gemini", "config", "skills", name, skillFile)
			tt.put(d, path)
			before := d.all()
			plan, err := d.Plan(t.Context())
			require.NoError(t, err)
			assert.Contains(t, kinds(plan), "leave SKILL.md")
			require.NoError(t, d.Apply(t.Context(), plan))
			require.NoError(t, d.Remove(t.Context()))
			require.NoError(t, os.Remove(d.Folder))
			assert.Equal(t, before, d.all())
		})
	}
}
