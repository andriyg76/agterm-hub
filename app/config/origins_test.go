package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const stage = "texts/parts/stage.md"

func newOrigins(t *testing.T) *Origins {
	t.Helper()
	c, err := Load(filepath.Join(t.TempDir(), "config"))
	require.NoError(t, err)
	return c.Origins(filepath.Join(t.TempDir(), "built-in"))
}

func (o *Origins) put(t *testing.T, path, text string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
}

func TestOrigins_ATextOfTheUserTellsWhenTheBuiltInOneChanged(t *testing.T) {
	own := "mine"
	for name, write := range map[string]func(o *Origins) error{
		"saved":           func(o *Origins) error { return o.SetText(stage, &own) },
		"written by hand": func(o *Origins) error { o.put(t, filepath.Join(o.Dir(), stage), own); return o.Look() },
	} {
		t.Run(name, func(t *testing.T) {
			o := newOrigins(t)
			require.NoError(t, write(o))
			assert.Empty(t, o.Drifts())

			now, err := o.Builtin(stage)
			require.NoError(t, err)
			o.put(t, o.path(stage), "gone\n"+now)
			at := time.Unix(1_800_000_000, 0)
			require.NoError(t, os.Chtimes(o.path(stage), at, at))
			require.NoError(t, o.Look())
			got := o.Drifts()
			require.Len(t, got, 1)
			assert.InDelta(t, 1_800_000_000, got[stage].Since, 0)
			assert.Contains(t, got[stage].Diff, "- gone")
			text, err := o.Text(stage)
			require.NoError(t, err)
			assert.Equal(t, own, text, "it stays in force")

			require.NoError(t, o.SetText(stage, &own))
			assert.Empty(t, o.Drifts(), "the user has kept it")
		})
	}
}

// a refused text took the difference to the one in force along
func TestOrigins_ATextThatIsRefusedLeavesTheOldOrigin(t *testing.T) {
	const summary = "texts/summary-review.md"
	o, own, empty := newOrigins(t), "mine", ""
	require.NoError(t, o.SetText(summary, &own))
	o.put(t, o.path(summary), "gone")
	require.Error(t, o.SetText(summary, &empty))
	assert.Len(t, o.Drifts(), 1)
}

func TestOrigins_GoWithTheirText(t *testing.T) {
	own := "mine"
	o := newOrigins(t)
	require.NoError(t, o.SetText(stage, &own))
	assert.True(t, o.Known(stage))
	require.NoError(t, o.SetText(stage, nil))
	assert.False(t, o.Known(stage))

	require.NoError(t, o.SetText(stage, &own))
	require.NoError(t, os.Remove(filepath.Join(o.Dir(), stage)))
	require.NoError(t, o.Look())
	assert.False(t, o.Known(stage))
	require.Error(t, o.SetText("texts/none.md", &own))
}

func TestOrigins_ATextThatIsTheBuiltInOneHasNothingToTell(t *testing.T) {
	o := newOrigins(t)
	now, err := o.Builtin(stage)
	require.NoError(t, err)
	o.put(t, filepath.Join(o.Dir(), stage), now)
	o.put(t, o.path(stage), "old")
	assert.Empty(t, o.Drifts())
	require.NoError(t, o.Look())
	kept, err := os.ReadFile(o.path(stage))
	require.NoError(t, err)
	assert.Equal(t, now, string(kept), "it counts from the present one")
}

func TestDiff(t *testing.T) {
	tests := []struct{ name, old, now, want string }{
		{"a line in the middle", "a\nb\nc\nd\n", "a\nb\nX\nd\n", "  b\n- c\n+ X\n  d"},
		{"two places", "a\nb\nc\nd\ne\nf\ng", "A\nb\nc\nd\ne\nf\nG", "- a\n+ A\n  b\n  …\n  f\n- g\n+ G"},
		{"from nothing", "", "a", "- \n+ a"},
		{"at the end", "a\nb", "a\nb\nc", "  b\n+ c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, diff(tt.old, tt.now)) })
	}
}
