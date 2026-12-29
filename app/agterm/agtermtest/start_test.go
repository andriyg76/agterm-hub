package agtermtest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

type failing struct {
	said     string
	cleanups []func()
}

func (f *failing) Helper()           {}
func (f *failing) Cleanup(do func()) { f.cleanups = append(f.cleanups, do) }
func (f *failing) Fatalf(format string, args ...any) {
	f.said += fmt.Sprintf(format, args...)
}

func TestStart_SaysWhyItCannotListen(t *testing.T) {
	var f failing
	path := filepath.Join(t.TempDir(), "s")
	Start(&f, func(a *App) { assert.NoError(t, a.Listen(path)) })
	assert.Equal(t, "it listens already", f.said)
	for _, do := range f.cleanups {
		do()
	}
}

func TestStart_LeavesNothingBehind(t *testing.T) {
	var f failing
	app := Start(&f)
	assert.FileExists(t, app.Socket())
	for _, do := range f.cleanups {
		do()
	}
	_, err := os.Stat(filepath.Dir(app.Socket()))
	assert.ErrorIs(t, err, os.ErrNotExist)
}
