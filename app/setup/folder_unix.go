//go:build unix

package setup

import (
	"os"

	"golang.org/x/sys/unix"
)

// writable is whether files can be made in the folder dir.
func writable(dir string) bool { return unix.Access(dir, unix.W_OK|unix.X_OK) == nil }

// shared is whether other users can get into a folder of this mode.
func shared(info os.FileInfo) bool { return info.Mode().Perm()&0o077 != 0 }
