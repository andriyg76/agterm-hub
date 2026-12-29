package agterm

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
)

const eventLimit = 1000

// Cursor is a place in the events of agterm. The zero one is the present end.
type Cursor struct {
	Run  string `json:"run"` // another one with each start of agterm
	Next uint64 `json:"next"`
}

// Events are what happened since a cursor, with the one to go on from.
type Events struct {
	Cursor
	Items []Event `json:"items"`
	Lost  bool    `json:"-"` // some are gone, so only the tree tells what is true now
}

// Event is something that happened in agterm. A program that starts or ends in a pane and what is on a screen are none.
type Event struct {
	Seq       uint64  `json:"seq"`
	At        float64 `json:"ts"`
	Kind      string  `json:"kind"`
	Window    string  `json:"window"`
	Workspace string  `json:"workspace"`
	Session   string  `json:"session"`
	Payload   Payload `json:"payload"`
}

// Payload is what an event says, each kind with some of it.
type Payload struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	Previous string `json:"previous"` // the status or the selected session before
	Pane     string `json:"pane"`
	PaneID   string `json:"paneID"`
	Parent   string `json:"parent"`
	Review   string `json:"review"`
	Revision int64  `json:"revision"`
	Outcome  string `json:"outcome"`
	By       string `json:"by"`
}

// Events reads what happened since a cursor, only events of these kinds when some are named. agterm tells nothing by
// itself, so this has to be asked again and again.
func (c *Client) Events(ctx context.Context, since Cursor, kinds ...string) (Events, error) {
	const cmd = "events.read"
	a := args{Kinds: kinds, Limit: eventLimit}
	if since.Run != "" {
		a.Run, a.After = since.Run, strconv.FormatUint(since.Next, 10)
	}
	raw, err := c.call(ctx, request{Cmd: cmd, Args: a})
	var res struct {
		Events *Events `json:"events"`
	}
	// a place that is gone comes with the new one to go on from
	if refusal := (*RefusedError)(nil); errors.As(err, &refusal) && json.Unmarshal(raw, &res) == nil && res.Events != nil {
		res.Events.Lost = true
		return *res.Events, nil
	}
	res, err = decode[struct {
		Events *Events `json:"events"`
	}](cmd, raw, err)
	if err != nil {
		return Events{}, err
	}
	if res.Events == nil {
		return Events{}, &UnknownError{Cmd: cmd, Err: errBroken}
	}
	return *res.Events, nil
}
