// Package hooks knows the running Claudes from what their hooks report. It hands them their mail and holds their
// questions for the page. It has both ends: Broker is in the server, and Run is the hook process that Claude Code starts.
package hooks

import (
	"encoding/json"
	"errors"
)

// what the hooks of the plugin are called
const (
	SessionStart = "session-start"
	Prompt       = "prompt"
	Wait         = "wait"      // lives until there is mail for an idle session, and wakes it
	Tool         = "tool"      // before a tool call
	ToolDone     = "tool-done" // brings mail to a session at work
	ToolFailed   = "tool-failed"
	Permission   = "permission"
	Interrupt    = "interrupt"
	Stop         = "stop"
	SessionEnd   = "session-end"
)

const (
	toolAsk  = "AskUserQuestion"
	toolBash = "Bash"

	left      = "left"    // the pane of a session that the hub mails to
	compact   = "compact" // the source of a session start in the middle of a turn
	wakesCode = 2         // the exit code of a waiter that starts a turn with what it wrote to stderr
)

// Event is one call of a hook. Its process can be older or newer than the server, so what is missing in it is empty and
// what is unknown is left out.
type Event struct {
	Hook    string          `json:"hook"`
	Window  string          `json:"window"`
	Session string          `json:"session"`
	PaneID  string          `json:"pane"`
	Slot    string          `json:"slot"` // left or right
	At      float64         `json:"at"`   // when the hook began, also when it asks again
	Payload json.RawMessage `json:"payload"`
}

// Reply is what the hook process prints and exits with. The empty one says nothing to Claude Code.
type Reply struct {
	Stdout string `json:"stdout,omitempty"`
	Stderr string `json:"stderr,omitempty"`
	Code   int    `json:"code,omitempty"`
}

// ack is what a hook process sends once Claude Code has the text of its reply.
type ack struct {
	Got bool `json:"got"`
}

// payload is the part of what Claude Code gives a hook that is used here.
type payload struct {
	Event        string          `json:"hook_event_name"`
	Conversation string          `json:"session_id"`
	Log          string          `json:"transcript_path"`
	Agent        string          `json:"agent_id"` // of a subagent, "" for the Claude of the session itself
	Source       string          `json:"source"`   // of a session start
	Reason       string          `json:"reason"`   // of a session end
	Folder       string          `json:"cwd"`
	Tool         string          `json:"tool_name"`
	Call         string          `json:"tool_use_id"`
	Input        json.RawMessage `json:"tool_input"`
	// what still runs in the session as a turn ends
	Background []json.RawMessage `json:"background_tasks"`
}

// read tells whether data is an object at all. A field of another type than here is as one that is missing.
func read(data []byte) (payload, bool) {
	var res payload
	err := json.Unmarshal(data, &res)
	if _, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		return res, true
	}
	return res, err == nil
}

// command is that of a shell call, "" for any other.
func (p payload) command() string {
	var in struct {
		Command string `json:"command"`
	}
	if p.Tool != toolBash || json.Unmarshal(p.Input, &in) != nil {
		return ""
	}
	return in.Command
}

// change is what an event says about the turn of its session.
type change int

const (
	nothing change = iota
	begins
	runs // it began before
	ends
)

// change goes by the event of Claude Code for a waiter, which starts with several of them.
func (e Event) change(in payload) change {
	hook := e.Hook
	if hook == Wait {
		hook = map[string]string{"SessionStart": SessionStart, "UserPromptSubmit": Prompt, "Stop": Stop}[in.Event]
	}
	switch hook {
	case Prompt:
		return begins
	case Tool, ToolDone, ToolFailed, Permission:
		return runs
	case Stop:
		return ends
	case SessionStart:
		if in.Source != compact {
			return ends
		}
	}
	return nothing
}
