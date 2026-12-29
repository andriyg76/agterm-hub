package agtermtest

import (
	"slices"
	"strconv"

	"github.com/google/uuid"
)

const keptEvents = 4096

type event struct {
	Seq       uint64  `json:"seq"`
	TS        float64 `json:"ts"`
	Kind      string  `json:"kind"`
	Window    string  `json:"window,omitempty"`
	Workspace string  `json:"workspace,omitempty"`
	Session   string  `json:"session,omitempty"`
	Payload   out     `json:"payload"`
}

var eventKinds = []string{"status", "notify", "session.created", "session.closed", "session.selected", "tree.changed",
	"pane.split", "pane.scratch", "pane.focused", "remote.opened", "remote.closed", "app.launched", "message",
	"opener.run", "progress", "review.opened", "review.changed", "review.later", "review.ended"}

func (a *App) emit(kind string, s *Session, payload out) {
	a.seq++
	e := event{Seq: a.seq, TS: now(), Kind: kind, Payload: out{}}
	for name, value := range payload {
		e.Payload.put(name, value)
	}
	if s != nil {
		e.Window, e.Session = s.Window, s.ID
		e.Payload["name"] = s.Name
		for _, ws := range must(a.window(s.Window)).Workspaces {
			if ws.Name == s.Workspace {
				e.Workspace = ws.ID
			}
		}
	}
	a.events = append(a.events, e)
	a.events = a.events[max(0, len(a.events)-keptEvents):]
}

func (a *App) eventsRead(_ *call, in struct {
	Run   *string  `json:"run"`
	After *string  `json:"after"`
	Kinds []string `json:"kinds"`
	Limit *int     `json:"limit"`
}) (out, error) {
	end := out{"events": out{"run": a.run, "next": a.seq, "items": []event{}}}
	limit := 100
	if in.Limit != nil {
		limit = *in.Limit
	}
	if limit < 1 || limit > 1000 {
		return nil, refuse("event limit must be between 1 and 1000")
	}
	for _, kind := range in.Kinds {
		if !slices.Contains(eventKinds, kind) {
			return nil, refuse("invalid event kind: %s", kind)
		}
	}
	if (in.Run == nil) != (in.After == nil) {
		return nil, refuse("events.read requires --run and --after together")
	}
	if in.Run == nil {
		return end, nil
	}
	after, err := strconv.ParseUint(*in.After, 10, 64)
	switch {
	case uuid.Validate(*in.Run) != nil:
		return nil, refuse("invalid event run id")
	case err != nil:
		return nil, refuse("invalid event cursor")
	case *in.Run != a.run:
		return end, refuse("event run changed")
	case after > a.seq:
		return end, refuse("event cursor is ahead of the current sequence")
	case a.seq-after > uint64(len(a.events)):
		return end, refuse("event cursor expired")
	}
	items, next := []event{}, a.seq
	for _, e := range a.events {
		if e.Seq <= after || len(in.Kinds) > 0 && !slices.Contains(in.Kinds, e.Kind) {
			continue
		}
		items = append(items, e)
		if len(items) == limit {
			next = e.Seq
			break
		}
	}
	return out{"events": out{"run": a.run, "next": next, "items": items}}, nil
}
