package hooks

import "io"

// open is always true: Windows gives the writer of an anonymous pipe no way to ask whether its reader is gone without
// writing to it, so only the parent check of claude tells of a restart there.
func open(io.Writer) bool { return true }
