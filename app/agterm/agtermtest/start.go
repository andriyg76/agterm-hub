package agtermtest

import (
	"os"
	"path/filepath"
)

// TB is what Start needs of a test.
type TB interface {
	Helper()
	Cleanup(func())
	Fatalf(format string, args ...any)
}

// Start gives a test a stand-in that listens until the test ends. Options change it before it listens.
func Start(t TB, options ...func(*App)) *App {
	t.Helper()
	// the folder of a test can be too long for the path of a socket
	dir, err := os.MkdirTemp("", "agt")
	if err != nil {
		t.Fatalf("make a folder for the socket: %v", err)
	}
	a := New()
	for _, option := range options {
		option(a)
	}
	t.Cleanup(func() {
		a.Quit()
		_ = os.RemoveAll(dir)
	})
	if err := a.Listen(filepath.Join(dir, "s")); err != nil {
		t.Fatalf("%v", err)
	}
	return a
}
