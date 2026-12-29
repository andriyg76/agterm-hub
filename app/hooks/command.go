package hooks

import (
	"cmp"
	"crypto/rand"
	"slices"

	"github.com/umputun/agterm-hub/app/screen"
	"github.com/umputun/agterm-hub/app/transcript"
)

const (
	commandsMax = 8         // of one pane
	textMax     = 128 << 10 // of a command or a question that is kept, in bytes
	keepSeconds = 24 * 60 * 60
)

// recorded is a shell command as its session asked for a permission to run it. The dialog on the screen cuts a long one.
type recorded struct {
	screen.Command
	Agent string // the subagent that asked, "" for the Claude of the session
}

// asks keeps what an event says that a dialog is about to ask, and whom that blocks.
func (p *pane) asks(e Event, in payload, now float64) {
	if e.Hook == Tool && in.Tool == toolAsk && in.Agent == "" && in.Call != "" && len(in.Input) <= textMax {
		p.Asked = &transcript.Asked{ID: in.Call, At: e.At, Input: in.Input}
	}
	if e.Hook != Permission {
		return
	}
	p.Status, p.Blocks = statusBlocked, in.Agent
	text := in.command()
	if text == "" || len(text) > textMax {
		return
	}
	p.Commands = slices.DeleteFunc(p.Commands, func(c recorded) bool { return c.At < now-keepSeconds })
	p.Commands = slices.Insert(p.Commands, 0, recorded{ID: rand.Text(), Agent: in.Agent, Text: text, Folder: in.Folder, At: e.At})
	slices.SortStableFunc(p.Commands, func(x, y recorded) int { return cmp.Compare(y.At, x.At) })
	p.Commands = p.Commands[:min(len(p.Commands), commandsMax)]
}

// done forgets the command that ran, of several alike the one asked for first.
func (p *pane) done(e Event, in payload) {
	if e.Hook != ToolDone && e.Hook != ToolFailed || in.Tool != toolBash {
		return
	}
	text := in.command()
	for i, c := range slices.Backward(p.Commands) {
		if c.Agent == in.Agent && c.Text == text {
			p.Commands = slices.Delete(p.Commands, i, i+1)
			return
		}
	}
}

// Commands are the shell commands that the Claude of a conversation and its subagents asked a permission for and that
// are not known to be over, newest first. No hook tells of one that was refused, so a dialog that is not on the screen
// says that those before it are over too.
func (b *Broker) Commands(conversation string) []screen.Command {
	b.mu.Lock()
	defer b.mu.Unlock()
	res := []screen.Command{}
	if p := b.of(conversation); p != nil {
		for _, c := range p.Commands {
			res = append(res, c.Command)
		}
	}
	return res
}
