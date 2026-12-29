package board

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	log "github.com/go-pkgz/lgr"

	"github.com/umputun/agterm-hub/app/screen"
	"github.com/umputun/agterm-hub/app/store"
	"github.com/umputun/agterm-hub/app/transcript"
)

const (
	errAnswering = store.RefusedError("An answer is on its way there already")
	errNoKey     = store.RefusedError("The session shows something else now, so no key was sent")
	errNotClosed = store.RefusedError("The session shows something else now, so nothing was closed")
	closedLook   = 200 * time.Millisecond // between two looks at whether a turn ended
)

// beginAnswer keeps every other answer from a task, and the task from being stopped or removed, before the user knows how
// this one went. endAnswer ends it.
func (w *Window) beginAnswer(task int64) error {
	w.small.Lock()
	defer w.small.Unlock()
	if w.answered[task] > 0 {
		return errAnswering
	}
	w.answered[task]++
	return nil
}

func (w *Window) endAnswer(task int64) {
	w.small.Lock()
	defer w.small.Unlock()
	delete(w.answered, task)
}

// deliverNow has the user's newest message to a task looked for at once. What fails is tried again by the next rounds.
func (w *Window) deliverNow(ctx context.Context, task int64, l *look) {
	mail, err := w.Store.Undelivered(ctx, w.id)
	if err != nil {
		log.Printf("[DEBUG] a message waits for the next round: %v", err)
		return
	}
	for _, m := range mail {
		if m.Task == nil || *m.Task != task || m.Kind == store.MailNotice || m.Kind == store.MailTell {
			continue
		}
		if err := w.deliverOne(ctx, m, l); err != nil {
			log.Printf("[DEBUG] a message waits for the next round: %v", err)
		}
	}
}

// promptOf is what a row asks, as the page answers it. A long command and the commands that wait come along.
func (w *Window) promptOf(ctx context.Context, t store.Task, l *look, slot string) (screen.Prompt, screen.Look, error) {
	s := l.sessions[t.Session]
	if s == nil || slot == "" {
		return screen.Prompt{}, screen.Look{}, nil
	}
	path := w.Hooks.Log(s.PaneID(slot))
	if slot == left && t.Conversation != "" && stem(path) != t.Conversation {
		return screen.Prompt{}, screen.Look{}, nil
	}
	if t.Conversation == "" {
		path = ""
	}
	at := w.lookAt(t, s, slot, path)
	at.Commands = w.Hooks.Commands(stem(path))
	res, err := w.Dialogs.Read(ctx, at)
	if err != nil {
		return screen.Prompt{}, at, fmt.Errorf("read what it asks: %w", err)
	}
	return res, at, nil
}

// asksNow is where a task's row says that it asks, looked at anew.
func (w *Window) asksNow(ctx context.Context, task int64) (t store.Task, at screen.Look, key string, err error) {
	w.busy.Lock()
	defer w.busy.Unlock()
	if err = w.refresh(ctx); err != nil {
		return t, at, "", err
	}
	if t, err = w.task(ctx, task); err != nil {
		return t, at, "", err
	}
	slot := ""
	for _, r := range w.rows {
		if r.ID == task {
			slot = r.Dialog
		}
	}
	p, at, err := w.promptOf(ctx, t, w.last.Load().look, slot)
	return t, at, p.Key(), err
}

// Answer types an answer into the dialog of a task's Claude. The key names the very dialog it is for.
func (w *Window) Answer(ctx context.Context, req Answer) (string, error) {
	if err := w.beginAnswer(req.Task); err != nil {
		return "", err
	}
	defer w.endAnswer(req.Task)
	t, err := w.task(ctx, req.Task)
	if err != nil {
		return "", err
	}
	l, err := w.read(ctx)
	if err != nil {
		return "", err
	}
	s, ok := w.live(t, l)
	if !ok {
		return "", errEnded
	}
	at := w.lookAt(t, s.Session, left, s.log)
	at.Commands = w.Hooks.Commands(t.Conversation)
	// typing an answer and seeing it taken lasts seconds, and holds up no round
	var res screen.Result
	if req.Choice != nil {
		res, err = w.Dialogs.Permit(ctx, at, req.Key, *req.Choice)
	} else {
		picks := make([]screen.Pick, len(req.Picks))
		for i, p := range req.Picks {
			picks[i] = screen.Pick(p)
		}
		res, err = w.Dialogs.Answer(ctx, at, req.Key, picks)
	}
	if err != nil {
		return "", err //nolint:wrapcheck // words for the user
	}
	w.Wake()
	return string(res), nil
}

// Press answers a prompt of a task's session with one of its options, only while its screen is the one the user saw.
func (w *Window) Press(ctx context.Context, task int64, key string, choice int) (string, error) {
	if err := w.beginAnswer(task); err != nil {
		return "", err
	}
	defer w.endAnswer(task)
	_, at, now, err := w.asksNow(ctx, task)
	if err != nil {
		return "", err
	}
	if now == "" || now != key {
		return "", errNoKey
	}
	res, err := w.Dialogs.Press(ctx, at, key, choice)
	if err != nil {
		return "", err //nolint:wrapcheck // words for the user
	}
	w.Wake()
	return string(res), nil
}

// CloseCard takes the card of a question away, which stays as a line the user answers in the usual box. A prompt gets an
// Esc in its session.
func (w *Window) CloseCard(ctx context.Context, req Close) error {
	// also with autopilot off, since the switch can be turned on before the user has answered
	late, err := w.pilot.choose(ctx, req.Task, false)
	if err != nil {
		return err
	}
	if late {
		return store.RefusedError(pilotLate)
	}
	if req.Need > 0 {
		return w.write(ctx, func() error {
			t, err := w.task(ctx, req.Task)
			if err != nil {
				return err
			}
			return w.Store.CloseCard(ctx, t.ID, req.Need)
		})
	}
	if err := w.beginAnswer(req.Task); err != nil {
		return err
	}
	defer w.endAnswer(req.Task)
	return w.closePrompt(ctx, req)
}

func (w *Window) closePrompt(ctx context.Context, req Close) error {
	t, at, now, err := w.asksNow(ctx, req.Task)
	if err != nil {
		return err
	}
	if now == "" || now != req.Key {
		return errNotClosed
	}
	line := ""
	for _, r := range w.last.Load().rows {
		if r.ID == t.ID {
			line = r.Line
		}
	}
	ended, err := w.Dialogs.Close(ctx, at, req.Key)
	if err != nil {
		return err //nolint:wrapcheck // words for the user
	}
	return w.write(ctx, func() error {
		if !ended {
			// a prompt that Esc only refuses lets the turn go on, and nothing is left to answer
			return nil
		}
		turn, err := w.turn(at.Log, false)
		if err != nil {
			return err
		}
		if err := w.keepSaid(ctx, t, &Row{Now: wordsNow(t, turn)}); err != nil {
			return err
		}
		return w.Store.AskAgain(ctx, t, closedPrompt(turn, line), turn.Ended)
	})
}

// closedPrompt is what a closed prompt asked. What a screen says can be a stranger's words, which are no markdown.
func closedPrompt(turn transcript.Turn, line string) string {
	if len(turn.Unanswered) > 0 {
		return closedText(turn.Unanswered)
	}
	return "**Closed without an answer:**\n\n    " + strings.ReplaceAll(line, "\n", "\n    ")
}

// NotDone tells whether an answer was refused after something may have been typed.
func NotDone(err error) bool {
	var refused *screen.RefusedError
	return errors.As(err, &refused) && refused.Final()
}
