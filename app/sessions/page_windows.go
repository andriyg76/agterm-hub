package sessions

import "github.com/umputun/agterm-hub/app/agterm"

// pagePane is where the page opens, and how agterm names it once hidden: over the whole session, since agterm-win
// opens no page over one pane.
var pagePane = struct{ pane, hidden string }{agterm.Whole, wholeHidden}
