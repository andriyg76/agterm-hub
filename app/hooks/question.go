package hooks

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/umputun/agterm-hub/app/transcript"
)

// ErrNotHeld is an answer to a question that no hook holds any more: it was answered in its session, or that ended.
var ErrNotHeld = errors.New("the question is not open here any more")

// Held is a question dialog that can be answered from here while it stays usable in its terminal.
type Held struct {
	ID    string // stays as it is for as long as the question is held
	Call  string // the id of its call as in Asked and the log, "" until a hook told of it
	Input json.RawMessage
	At    float64
}

type held struct {
	Held
	answer chan picked   // has room for the one answer
	over   chan struct{} // closed when the question ends without an answer from here
	left   chan struct{} // closed when its hook ended without taking one
}

// picked is an answer on its way, and what says whether the session got it.
type picked struct {
	decision string
	got      chan bool
}

// Asked is the question the Claude of a conversation is about to ask, nil for none. It is here before its dialog is
// drawn, and also when no hook holds it.
func (b *Broker) Asked(conversation string) *transcript.Asked {
	b.mu.Lock()
	defer b.mu.Unlock()
	p := b.of(conversation)
	if p == nil || p.Asked == nil {
		return nil
	}
	return new(*p.Asked)
}

// Held is the question of a conversation that a hook holds.
func (b *Broker) Held(conversation string) (Held, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	p := b.of(conversation)
	if p == nil || p.held == nil {
		return Held{}, false
	}
	return p.held.Held, true
}

// Drop lets go of a held question that is known to be over by other means, such as the log.
func (b *Broker) Drop(id string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if p := b.holding(id); p != nil {
		p.letGo()
	}
}

// Answer answers a held question, with the text for each of its questions by their words. Several picks are one text
// with ", " between them. It returns once the session has the answer, and with ErrNotHeld when it will not get it.
func (b *Broker) Answer(id string, answers map[string]string) error {
	b.mu.Lock()
	p := b.holding(id)
	if p == nil {
		b.mu.Unlock()
		return ErrNotHeld
	}
	h := p.held
	decision, err := h.decision(answers)
	if err != nil {
		b.mu.Unlock()
		return err
	}
	// an answer goes out once
	p.held = nil
	b.mu.Unlock()

	a := picked{decision: decision, got: make(chan bool, 1)}
	h.answer <- a
	select {
	case got := <-a.got:
		if got {
			return nil
		}
	case <-h.left:
	}
	return ErrNotHeld
}

func (b *Broker) holding(id string) *pane {
	for _, p := range b.panes {
		if p.held != nil && p.held.ID == id {
			return p
		}
	}
	return nil
}

// hold keeps the hook of a question dialog until there is an answer from here or the question is over. No hook tells of
// an answer in the terminal, only the next event of the session does.
func (b *Broker) hold(ctx context.Context, e Event, in payload) (reply Reply, settle func(got bool)) {
	h := &held{Input: in.Input, At: e.At, answer: make(chan picked, 1), over: make(chan struct{}), left: make(chan struct{})}
	if len(in.Input) > textMax || len(h.questions()) == 0 {
		return Reply{}, nil
	}
	b.mu.Lock()
	p := b.panes[e.PaneID]
	now := b.now()
	// it can be over already, or a newer one is held
	if p == nil || p.Conversation != in.Conversation || before(e.At, p.Over, now) || p.held != nil && before(e.At, p.held.At, now) {
		b.mu.Unlock()
		return Reply{}, nil
	}
	p.letGo()
	p.held = h
	p.named()
	h.ID = cmp.Or(h.Call, rand.Text())
	b.mu.Unlock()

	select {
	case a := <-h.answer:
		return Reply{Stdout: a.decision}, func(got bool) { a.got <- got }
	case <-h.over:
	case <-ctx.Done():
	}
	b.mu.Lock()
	if p.held == h {
		p.held = nil
	}
	b.mu.Unlock()
	close(h.left)
	return Reply{}, nil
}

// named gives a held question the id of its call, which only the hook before its dialog knows. That one can come last,
// when an answer is on its way already, so the question keeps its own id.
func (p *pane) named() {
	if p.held != nil && p.Asked != nil && p.Asked.At <= p.held.At && slices.Equal(questionsOf(p.Asked.Input), p.held.questions()) {
		p.held.Call = p.Asked.ID
	}
}

func (h Held) questions() []string { return questionsOf(h.Input) }

// questionsOf are the words of each question of a call.
func questionsOf(input json.RawMessage) []string {
	var in struct {
		Questions []struct {
			Question string `json:"question"`
		} `json:"questions"`
	}
	if json.Unmarshal(input, &in) != nil {
		return nil
	}
	res := make([]string, 0, len(in.Questions))
	for _, q := range in.Questions {
		res = append(res, q.Question)
	}
	return res
}

// decision is what the hook prints for an answer: the input of the call as it was, with the answers in it.
func (h Held) decision(answers map[string]string) (string, error) {
	asked := h.questions()
	for _, q := range asked {
		if answers[q] == "" {
			return "", fmt.Errorf("no answer to %q", q)
		}
	}
	for q := range answers {
		if !slices.Contains(asked, q) {
			return "", fmt.Errorf("%q was not asked", q)
		}
	}
	input := map[string]json.RawMessage{}
	if err := json.Unmarshal(h.Input, &input); err != nil {
		return "", fmt.Errorf("read the question: %w", err)
	}
	data, err := json.Marshal(answers)
	if err != nil {
		return "", fmt.Errorf("write the answers: %w", err)
	}
	input["answers"] = data
	return output("PermissionRequest", map[string]any{"decision": map[string]any{"behavior": "allow", "updatedInput": input}})
}

// output is the JSON a hook prints for one event of Claude Code.
func output(event string, fields map[string]any) (string, error) {
	fields["hookEventName"] = event
	data, err := json.Marshal(map[string]any{"hookSpecificOutput": fields})
	if err != nil {
		return "", fmt.Errorf("write the output of a hook: %w", err)
	}
	return string(data), nil
}
