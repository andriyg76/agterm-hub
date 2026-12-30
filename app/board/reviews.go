package board

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	log "github.com/go-pkgz/lgr"

	"github.com/umputun/agterm-hub/app/agterm"
	"github.com/umputun/agterm-hub/app/review"
	"github.com/umputun/agterm-hub/app/store"
)

// listed is the open reviews of a session and its panes as the tree has them, hidden, put aside or shown over another
// session too.
func listed(s *agterm.Session) []review.Listed {
	if s == nil {
		return nil
	}
	res := make([]review.Listed, len(s.Reviews))
	for i, r := range s.Reviews {
		res[i] = review.Listed{ID: r.ID, Title: r.Title, Tag: r.Tag, Pane: r.Pane, Later: r.Later, Notes: r.Notes, ShownOver: r.ShownOver}
	}
	return res
}

// firstReview is the next review of a session with what is on it, nil for none. Those that ended since the tree was read
// are taken off the session.
func (w *Window) firstReview(ctx context.Context, s *agterm.Session) *review.Open {
	for {
		next, ok := review.Next(listed(s))
		if !ok {
			return nil
		}
		if open, there := w.readReview(ctx, next); there {
			return &open
		}
		var rest []agterm.OpenReview
		for _, r := range s.Reviews {
			if r.ID != next.ID {
				rest = append(rest, r)
			}
		}
		s.Reviews = rest
	}
}

// readReview is a review with what is on it, false for one that ended since. One that cannot be read can only be opened.
func (w *Window) readReview(ctx context.Context, l review.Listed) (review.Open, bool) {
	now, err := w.shown(ctx, l.ID, false)
	if err != nil {
		return l.Unread(), true
	}
	if _, ok := w.texts[l.ID]; !ok && now.State == review.StateOpen {
		all, err := w.shown(ctx, l.ID, true)
		if err != nil {
			return l.Unread(), true
		}
		text, err := review.NewText(all)
		if err != nil {
			return l.Unread(), true
		}
		w.texts[l.ID] = text
	}
	return l.Read(now, w.texts[l.ID])
}

// shown is a review as agterm keeps it, in the shape its rules know.
func (w *Window) shown(ctx context.Context, id string, content bool) (review.Shown, error) {
	r, err := w.Agterm.Review(ctx, id, content)
	if err != nil {
		return review.Shown{}, fmt.Errorf("read a review: %w", err)
	}
	var res review.Shown
	if err := recast(r, &res); err != nil {
		return review.Shown{}, err
	}
	if !content {
		res.Content = nil
	}
	return res, nil
}

// recast copies what two types say in the same JSON.
func recast(from, to any) error {
	data, err := json.Marshal(from)
	if err != nil {
		return fmt.Errorf("read what agterm said: %w", err)
	}
	if err := json.Unmarshal(data, to); err != nil {
		return fmt.Errorf("read what agterm said: %w", err)
	}
	return nil
}

// reviewRow has a row say that a review waits.
func (w *Window) reviewRow(r *Row, o review.Open) {
	r.State, r.Need, r.Review, r.Line = rowNeeds, 0, o.ID, o.Line()
	r.Aside, r.Notes = o.Aside(), o.Did
	var summary *string
	if r.Decisions = o.Decisions(); r.Decisions == nil {
		summary = w.summaryOf(o)
	}
	r.Preview = o.Preview(summary)
}

// summaryOf says what a review is about, nil while that is written and for one that cannot be read.
func (w *Window) summaryOf(o review.Open) *string {
	if o.Text == nil {
		return nil
	}
	// a draft can be approved by its summary alone, which then has to know its end
	return w.Summaries.Review(o.ID, o.Title, o.Text.Words, o.Text.Pinned, o.Draft())
}

// waiting is the review a task waits with, false once that is no longer the one the user was shown.
func (w *Window) waiting(t store.Task, id string, l *look) (review.Listed, bool) {
	if _, ok := w.live(t, l); !ok {
		return review.Listed{}, false
	}
	for _, r := range listed(l.sessions[t.Session]) {
		if r.ID == id {
			return r, true
		}
	}
	return review.Listed{}, false
}

// OpenReview shows the review a task waits for over the hub, with the answers given on its card.
func (w *Window) OpenReview(ctx context.Context, req OnReview) error {
	return w.onReview(ctx, func() error {
		t, l, err := w.taskNow(ctx, req.Task)
		if err != nil {
			return err
		}
		if over := l.tree.ReviewOver(w.Hub.Session); over != "" && over != req.Review {
			return review.ErrAnotherHere
		}
		found, ok := w.waiting(t, req.Review, l)
		if !ok {
			return review.ErrGone
		}
		if found.Aside() {
			// agterm forgets that once it opens here, and autopilot would take the review as the user closes it
			if _, err := w.pilot.choose(ctx, t.ID, false); err != nil {
				return err
			}
		}
		open, ok := w.readReview(ctx, found)
		if !ok {
			return review.ErrGone
		}
		if err := w.saveAnswers(ctx, open, req); err != nil {
			return err
		}
		if err := w.Center.CloseView(ctx, *l.sessions[w.Hub.Session]); err != nil {
			return fmt.Errorf("close what lies over the page: %w", err)
		}
		return w.act(ctx, open, review.CommandMove, "", func(ctx context.Context) (agterm.Review, error) {
			return w.Agterm.MoveReview(ctx, open.ID, w.Hub.Session)
		})
	})
}

// PutAside is Later without the review itself: it waits on, with what the user did on it and picked on its card, and asks
// for nothing.
func (w *Window) PutAside(ctx context.Context, req OnReview) error {
	return w.onReview(ctx, func() error {
		open, err := w.toAnswer(ctx, req)
		if err != nil {
			return err
		}
		if err := w.saveAnswers(ctx, open, req); err != nil {
			return err
		}
		return w.act(ctx, open, review.CommandLater, "", func(ctx context.Context) (agterm.Review, error) { return w.Agterm.PutReviewAside(ctx, open.ID) })
	})
}

// Decide submits a review with the answers given on its card and what is on it already.
func (w *Window) Decide(ctx context.Context, req OnReview) error {
	return w.onReview(ctx, func() error {
		open, err := w.toAnswer(ctx, req)
		if err != nil {
			return err
		}
		answers, err := open.Decide(req.given(), req.Seen)
		if err != nil {
			return err //nolint:wrapcheck // words for the user
		}
		return w.submit(ctx, open, answers, "")
	})
}

// Approve submits a draft from its card.
func (w *Window) Approve(ctx context.Context, req OnReview) error {
	return w.onReview(ctx, func() error {
		open, err := w.toAnswer(ctx, req)
		if err != nil {
			return err
		}
		answers, err := open.Approve(req.Seen, w.summaryOf(open))
		if err != nil {
			return err //nolint:wrapcheck // words for the user
		}
		return w.submit(ctx, open, answers, store.AuthorUser)
	})
}

// onReview does something to a review and makes the rows again, also after a refusal: the user reads why beside what is
// true of the review by then.
func (w *Window) onReview(ctx context.Context, what func() error) error {
	w.busy.Lock()
	defer w.busy.Unlock()
	err := what()
	w.again(ctx)
	return err
}

func (r OnReview) given() map[string]review.Answer {
	if r.Answers == nil {
		return nil
	}
	res := make(map[string]review.Answer, len(r.Answers))
	for id, a := range r.Answers {
		res[id] = review.Answer(a)
	}
	return res
}

// toAnswer is the review with what is on it, refused while it is open here.
func (w *Window) toAnswer(ctx context.Context, req OnReview) (review.Open, error) {
	t, l, err := w.taskNow(ctx, req.Task)
	if err != nil {
		return review.Open{}, err
	}
	found, ok := w.waiting(t, req.Review, l)
	if !ok {
		return review.Open{}, review.ErrGone
	}
	if l.tree.ReviewOver(w.Hub.Session) == req.Review {
		return review.Open{}, review.ErrHere
	}
	open, ok := w.readReview(ctx, found)
	if !ok {
		return review.Open{}, review.ErrGone
	}
	return open, nil
}

func (w *Window) saveAnswers(ctx context.Context, open review.Open, req OnReview) error {
	answers, err := open.Save(req.given(), req.Seen)
	if err != nil || answers == nil {
		return err //nolint:wrapcheck // words for the user
	}
	return w.act(ctx, open, review.CommandAnswer, "", func(ctx context.Context) (agterm.Review, error) {
		var to agterm.Answers
		if err := recast(answers, &to); err != nil {
			return agterm.Review{}, err
		}
		return w.Agterm.AnswerReview(ctx, open.ID, to)
	})
}

// submit submits a review. by is who approves a draft with it, "" for a review that approves nothing.
func (w *Window) submit(ctx context.Context, open review.Open, answers review.Answers, by string) error {
	var to agterm.Answers
	if err := recast(answers, &to); err != nil {
		return err
	}
	return w.act(ctx, open, review.CommandSubmit, by, func(ctx context.Context) (agterm.Review, error) { return w.Agterm.SubmitReview(ctx, open.ID, to) })
}

// act does something to a review once. What agterm refused, or what nobody knows of, is never tried again.
func (w *Window) act(ctx context.Context, open review.Open, what review.Command, by string, do func(ctx context.Context) (agterm.Review, error)) error {
	if by != "" {
		// before the submit, or the script that posts the draft would find nothing after a crash
		if err := w.Store.AskApproval(ctx, open.ID, by); err != nil {
			return fmt.Errorf("record the approval: %w", err)
		}
	}
	// a page that goes away does not leave it half done
	ctx = context.WithoutCancel(ctx)
	after, err := do(ctx)
	if err == nil {
		if by == "" {
			return nil
		}
		if after.State != review.StateSubmitted {
			return w.stored(w.Store.LoseApproval(ctx, open.ID))
		}
		return w.stored(w.Store.EndApproval(ctx, open.ID, after.Revision))
	}
	if refused, ok := errors.AsType[*agterm.RefusedError](err); ok {
		if by != "" {
			if err = w.Store.DropApproval(ctx, open.ID); err != nil {
				return fmt.Errorf("drop the approval: %w", err)
			}
		}
		return what.Refused(refused.Text)
	}
	if by != "" {
		// before the review is read again, since what that says can be the work of another submit
		if err = w.Store.LoseApproval(ctx, open.ID); err != nil {
			return fmt.Errorf("record the approval: %w", err)
		}
	}
	log.Printf("[WARN] review %s was not confirmed: %v", what, err)
	now, err := w.shown(ctx, open.ID, false)
	if err != nil {
		return review.Unconfirmed("", by != "")
	}
	return review.Unconfirmed(now.State, by != "")
}

// taskNow is a task and the sessions as they are now.
func (w *Window) taskNow(ctx context.Context, id int64) (store.Task, *look, error) {
	t, err := w.task(ctx, id)
	if err != nil {
		return t, nil, err
	}
	l, err := w.read(ctx)
	if err != nil {
		return t, nil, err
	}
	if l.sessions[w.Hub.Session] == nil {
		return t, nil, errNoHub
	}
	return t, l, nil
}
