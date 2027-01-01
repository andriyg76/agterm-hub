package hooks

import (
	"errors"
	"io"
	"os"

	"golang.org/x/sys/windows"
)

// open is whether something still reads what is written to w, true for anything but a pipe. A write of no bytes to a
// pipe whose reader is gone fails, and to one that is read it writes nothing.
func open(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return true
	}
	raw, err := f.SyscallConn()
	if err != nil {
		return false
	}
	res := true
	err = raw.Control(func(fd uintptr) {
		h := windows.Handle(fd)
		if kind, _ := windows.GetFileType(h); kind != windows.FILE_TYPE_PIPE {
			return
		}
		var n uint32
		failed := windows.WriteFile(h, nil, &n, nil)
		res = !errors.Is(failed, windows.ERROR_NO_DATA) && !errors.Is(failed, windows.ERROR_BROKEN_PIPE)
	})
	return err == nil && res
}
