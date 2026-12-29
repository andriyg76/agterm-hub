package board

import (
	"context"

	"github.com/umputun/agterm-hub/app/screen"
	"github.com/umputun/agterm-hub/app/transcript"
)

// Turns reads the turns of the panes for the driver of their dialogs.
type Turns struct {
	Logs  Logs
	Hooks Hooks
}

// Turn is what the Claude in a pane does or did last, an empty one while no log of it is known.
func (t Turns) Turn(_ context.Context, p screen.Pane) (screen.Turn, error) {
	path := t.Hooks.Log(p.ID)
	if path == "" {
		return screen.Turn{}, nil
	}
	turn, err := t.Logs.Turn(path, transcript.Look{Asked: t.Hooks.Asked(stem(path))})
	if err != nil {
		return screen.Turn{}, err //nolint:wrapcheck // the driver says what it read
	}
	return screenTurn(path, turn), nil
}
