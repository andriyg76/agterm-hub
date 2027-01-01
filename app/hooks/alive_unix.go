//go:build unix

package hooks

import (
	"io"
	"os"

	"golang.org/x/sys/unix"
)

// open is whether something still reads what is written to w, true for anything but a file.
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
		// macOS tells of the hangup only when it is asked about something
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLOUT}} //nolint:gosec // a descriptor is a small number
		n, failed := unix.Poll(fds, 0)
		res = failed != nil || n == 0 || fds[0].Revents&(unix.POLLHUP|unix.POLLERR) == 0
	})
	return err == nil && res
}
