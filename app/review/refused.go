package review

import (
	"cmp"

	"github.com/umputun/agterm-hub/app/store"
)

// why a press on a card did nothing, in words for the user
const (
	ErrGone           = store.RefusedError("This review is not open in its session any more")
	ErrHere           = store.RefusedError("This review is open here, answer it there")
	ErrAnotherHere    = store.RefusedError("Another review is still open here, finish it or press Later there first")
	ErrUnreadable     = store.RefusedError("The review cannot be read right now, so your answers were not saved")
	ErrOnItsPage      = store.RefusedError("This review can only be answered on its page")
	ErrAnswersChanged = store.RefusedError("Your answers changed on the page meanwhile, look at them here once more")
	ErrChanged        = store.RefusedError("The review changed meanwhile, look at it once more")
	ErrUnanswered     = store.RefusedError("Not every decision has an answer")
)

// why a draft counts as not approved
const (
	ErrNotApproved = store.RefusedError("This review was not approved in the hub")
	ErrUncertain   = store.RefusedError("Nobody can tell whether the approval of this review arrived, so it counts as none")
)

// Command is what the hub does to a review.
type Command string

// the commands of agterm behind `review.`
const (
	CommandAnswer Command = "answer"
	CommandSubmit Command = "submit"
	CommandMove   Command = "move"
	CommandLater  Command = "later"
)

// Refused is what the user reads when agterm did not do it, with agterm's reason.
func (c Command) Refused(why string) store.RefusedError {
	failed := map[Command]string{
		CommandAnswer: "Your answers were not saved",
		CommandSubmit: "Not submitted",
		CommandMove:   "The review cannot open here",
		CommandLater:  "Not put aside",
	}[c]
	return store.RefusedError(failed + ": " + why)
}

// Unconfirmed is what the user reads when nobody knows whether agterm did it. state is that of the review when it was
// asked for again, "" when it could not be read. Such a command is never sent again.
func Unconfirmed(state string, approval bool) store.RefusedError {
	if state == StateOpen {
		return store.RefusedError("agterm did not confirm this. The review is still open, look at it before you press again")
	}
	text := "agterm did not confirm this, and the review was " + cmp.Or(state, "not found") + " when asked again"
	if approval {
		text += ". Whether the approval arrived is not certain"
	}
	return store.RefusedError(text)
}
