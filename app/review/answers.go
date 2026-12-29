package review

import (
	"cmp"
	"fmt"
	"slices"
)

// Answers is what goes to agterm with `review.answer` and `review.submit`. agterm refuses it once anybody did
// something on the review since that revision.
type Answers struct {
	Revision int64             `json:"revision"`
	Cards    map[string]Answer `json:"cards"` // by the id of the card
}

// Save is what to put on the review before it is opened or put aside: the answers given on its card, nil when there is
// nothing to send. Answers from before something else was done there are left out. A nil map is a press with no card.
func (o Open) Save(given map[string]Answer, seen string) (*Answers, error) {
	if given == nil {
		return nil, nil //nolint:nilnil // nothing to send is no error
	}
	if o.Text == nil {
		return nil, ErrUnreadable
	}
	if o.Seen() != seen {
		return nil, nil //nolint:nilnil // nothing to send is no error
	}
	cards, err := o.changed(given)
	if err != nil || len(cards) == 0 {
		return nil, err
	}
	return &Answers{Revision: o.revision, Cards: cards}, nil
}

// Decide is what submits the review with the answers of its card. seen is the revision the card showed.
func (o Open) Decide(given map[string]Answer, seen string) (Answers, error) {
	if o.Decisions() == nil {
		return Answers{}, ErrOnItsPage
	}
	if o.Seen() != seen {
		return Answers{}, ErrAnswersChanged
	}
	return o.Submit(given)
}

// Approve is what submits a draft from its card. seen is the revision the card showed, the summary as for Preview.
func (o Open) Approve(seen string, summary *string) (Answers, error) {
	if !o.approvable(summary) {
		return Answers{}, ErrOnItsPage
	}
	if o.Seen() != seen {
		return Answers{}, ErrChanged
	}
	return o.Submit(nil)
}

// Submit is what submits the review as it was read, with these answers and what is on it already.
func (o Open) Submit(given map[string]Answer) (Answers, error) {
	if o.Text == nil {
		return Answers{}, ErrOnItsPage
	}
	cards, err := o.changed(given)
	if err != nil {
		return Answers{}, err
	}
	for _, q := range o.Text.questions {
		answer, ok := cards[q.ID]
		if !ok {
			answer = o.replies[q.ID].Answer
		}
		if !answer.given() {
			return Answers{}, ErrUnanswered
		}
	}
	return Answers{Revision: o.revision, Cards: cards}, nil
}

// changed is the answers that differ from what is on the review. A question that got none has the one on it taken back.
func (o Open) changed(given map[string]Answer) (map[string]Answer, error) {
	res := map[string]Answer{}
	for _, q := range o.Text.questions {
		old, now := o.replies[q.ID].Answer, given[q.ID]
		place := func(label string) int {
			return slices.IndexFunc(q.Options, func(o Option) bool { return o.Label == label })
		}
		for _, label := range now.Picks {
			if place(label) < 0 {
				return nil, fmt.Errorf("the question %s has no answer %q", q.ID, label)
			}
		}
		now.Picks = append([]string{}, now.Picks...)
		slices.SortStableFunc(now.Picks, func(a, b string) int { return cmp.Compare(place(a), place(b)) })
		if !now.same(old) && (now.given() || old.given()) {
			res[q.ID] = now
		}
	}
	return res, nil
}
