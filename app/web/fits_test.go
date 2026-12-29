package web_test

import (
	"github.com/umputun/agterm-hub/app/board"
	"github.com/umputun/agterm-hub/app/web"
)

var _ web.Window = (*board.Window)(nil)
