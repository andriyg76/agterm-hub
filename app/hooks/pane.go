package hooks

import (
	"slices"

	"github.com/umputun/agterm-hub/app/transcript"
)

// what the supervisor's own hooks say of it
const (
	statusActive    = "active"
	statusBlocked   = "blocked"
	statusCompleted = "completed"
	statusIdle      = "idle"
)

// startSeconds is how long after its hook a turn can be missing in the log, where Claude writes the prompt some seconds
// later.
const startSeconds = 30

// pane is the Claude in one pane. What has a name in JSON outlives the server.
type pane struct {
	ID           string            `json:"id"`
	Window       string            `json:"window"`
	Session      string            `json:"session"`
	Slot         string            `json:"slot"`
	Conversation string            `json:"conversation"`
	Log          string            `json:"log"`
	Since        float64           `json:"since"`  // when the conversation was first seen here
	Busy         float64           `json:"busy"`   // when the turn began that was not seen to end, else 0
	Turned       float64           `json:"turned"` // when a turn last began or ended
	Status       string            `json:"status"`
	Blocks       string            `json:"blocks,omitempty"` // the subagent whose prompt blocks it
	Asked        *transcript.Asked `json:"asked,omitempty"`
	Commands     []recorded        `json:"commands,omitempty"` // newest first

	cut    float64 // Busy of the turn that was last found to be cut off
	waiter *waiter
	held   *held
	hands  chan struct{} // full while a hook of this pane shows mail
}

// late is whether something about a turn is older than what is known. After the clock was set back nothing is.
func (p *pane) late(at, now float64) bool { return at < p.Turned && p.Turned <= now }

func (p *pane) turn(busy, at float64) { p.Busy, p.Turned = busy, at }

// follows takes the conversation and the log of an event, and tells whether the event is of the present one. The waiter
// of a cleared conversation asks again after a restart of the server and still names the old one.
func (p *pane) follows(e Event, in payload, now float64) bool {
	if in.Conversation == "" {
		return false
	}
	if in.Conversation != p.Conversation {
		if e.At < p.Since && p.Since <= now {
			return false
		}
		p.letGo()
		p.Conversation, p.Log, p.Since, p.Busy, p.Asked, p.Commands = in.Conversation, "", e.At, 0, nil, nil
	}
	p.Window, p.Session, p.Slot = e.Window, e.Session, e.Slot
	if in.Log != "" && (in.Agent == "" || p.Log == "") {
		p.Log = in.Log
	}
	return true
}

// own is what an event of the Claude itself changes.
func (p *pane) own(e Event, in payload, now float64) {
	over := e.Hook == ToolDone || e.Hook == ToolFailed
	if over && in.Tool == toolAsk || e.Hook == Interrupt {
		p.answered(e.At)
	}
	if e.Hook == Interrupt {
		// the turn stays marked as one that runs: only a text of the user may start work after he stopped it
		p.Status, p.Blocks = statusIdle, ""
	}
	turn := e.change(in)
	if turn == nothing || p.late(e.At, now) {
		return
	}
	p.Blocks = ""
	if turn == runs {
		if p.Busy == 0 {
			p.turn(e.At, e.At)
		}
		p.Status = statusActive
		return
	}
	p.answered(e.At)
	p.Commands = slices.DeleteFunc(p.Commands, func(c recorded) bool { return c.Agent == "" && c.At < e.At })
	if turn == begins {
		p.turn(e.At, e.At)
		p.Status = statusActive
		return
	}
	p.turn(0, e.At)
	p.Status = ended(e, in)
}

// ended is the status after a turn. A session whose subagents still work gets their reports in turns to come.
func ended(e Event, in payload) string {
	switch {
	case e.Hook == SessionStart || in.Event == "SessionStart":
		return statusIdle
	case len(in.Background) > 0:
		return statusActive
	}
	return statusCompleted
}

// agents is what an event of a subagent changes. Its work must not hide what the session itself waits with.
func (p *pane) agents(e Event, in payload) {
	if e.Hook != ToolDone && e.Hook != ToolFailed {
		return
	}
	if p.Status == "" || p.Status == statusIdle || p.Status == statusBlocked && p.Blocks == in.Agent {
		p.Status, p.Blocks = statusActive, ""
	}
}

// answered ends the question that was open before a time.
func (p *pane) answered(at float64) {
	if p.held != nil && p.held.At < at {
		p.letGo()
	}
	if p.Asked != nil && p.Asked.At < at {
		p.Asked = nil
	}
}

// letGo has the hook that holds a question end without an answer.
func (p *pane) letGo() {
	if p.held != nil {
		close(p.held.over)
		p.held = nil
	}
}

// news wakes the waiter to look for mail again.
func (p *pane) news() {
	if p.waiter == nil {
		return
	}
	select {
	case p.waiter.news <- struct{}{}:
	default:
	}
}

// Log is the transcript of the Claude in a pane, "" for none.
func (b *Broker) Log(paneID string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if p := b.panes[paneID]; p != nil {
		return p.Log
	}
	return ""
}

// Listens is whether something waits to wake the Claude in a pane.
func (b *Broker) Listens(paneID string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	p := b.panes[paneID]
	return p != nil && p.waiter != nil
}

// Takes is whether something will read the mail of a pane: its waiter, or the turn t of its log that runs, or one that
// just began and is not in the log yet.
func (b *Broker) Takes(paneID string, t transcript.Turn) bool {
	if t.State == transcript.Running {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	p := b.panes[paneID]
	if p == nil {
		return false
	}
	if p.Busy == 0 {
		return p.waiter != nil
	}
	// Esc leaves the mark of the turn it ended
	return t.Ended < p.Busy && b.now() < p.Busy+startSeconds
}

// CutOff is whether only the mark of a turn that was cut off, by Esc or an error, holds back a text the user typed after
// that. Claude Code runs no hook at such an end.
func (b *Broker) CutOff(paneID string, t transcript.Turn, typed float64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	p := b.panes[paneID]
	// a newer mark is that of a turn the user starts there right now
	if p == nil || p.waiter == nil || t.State != transcript.Stopped || p.Busy == 0 || p.Busy >= t.Ended || t.Ended >= typed {
		return false
	}
	p.cut = p.Busy
	return true
}

// Deliver says that there is mail in the record for a pane. With wake it goes also to a session whose turn CutOff found
// to be cut off, but not to one where another turn began since.
func (b *Broker) Deliver(paneID string, wake bool) {
	b.mu.Lock()
	p := b.panes[paneID]
	if p == nil {
		b.mu.Unlock()
		return
	}
	if wake && p.cut != 0 && p.Busy == p.cut {
		p.turn(0, b.now())
	}
	p.news()
	b.mu.Unlock()
	b.save()
}

// Status is what the Claude in the left pane of a session does by its own hooks: active, blocked, completed or idle, ""
// when that is not known.
func (b *Broker) Status(session string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, p := range b.panes {
		if p.Session == session && p.Slot == left {
			return p.Status
		}
	}
	return ""
}

// of is the pane a conversation runs in, nil for none.
func (b *Broker) of(conversation string) *pane {
	if conversation == "" {
		return nil
	}
	for _, p := range b.panes {
		if p.Conversation == conversation {
			return p
		}
	}
	return nil
}
