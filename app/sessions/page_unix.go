//go:build !windows

package sessions

import "github.com/umputun/agterm-hub/app/agterm"

// pagePane is where the page opens, and how agterm names it once hidden: over the left pane, so that a second agent
// stays in sight beside it.
var pagePane = struct{ pane, hidden string }{agterm.Left, agterm.Left}
