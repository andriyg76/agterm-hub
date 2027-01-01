package setup

import (
	"errors"
	"os"
)

// writable is whether files can be made in the folder dir. Windows has no access call that heeds its ACLs, so it
// makes one.
func writable(dir string) bool {
	f, err := os.CreateTemp(dir, ".writable-*")
	if err != nil {
		return false
	}
	return errors.Join(f.Close(), os.Remove(f.Name())) == nil
}

// shared is false: Windows keeps who may get in in ACLs, and the mode bits Go reports say nothing of them.
func shared(os.FileInfo) bool { return false }
