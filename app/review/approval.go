package review

import "github.com/umputun/agterm-hub/app/store"

// approvalSeconds is how long a submit can be on its way, which has 10 seconds. An older one is of a server that ended
// before agterm answered.
const approvalSeconds = 15

// Approval is who approved a draft on its card, and which revision of it, for the script that posts the draft.
type Approval struct {
	Review   string `json:"review"`
	Revision int64  `json:"revision"`
	By       string `json:"by"`
}

// Approved reads the record of a draft, nil for one without. pending is a submit still on its way, to be looked at again
// in a moment. Whatever else is true is an error and approves nothing.
func Approved(found *store.Approval, now float64) (res Approval, pending bool, err error) {
	if found == nil {
		return Approval{}, false, ErrNotApproved
	}
	if found.State == "approved" {
		return Approval{Review: found.Review, Revision: found.Revision, By: found.By}, false, nil
	}
	if found.State != "asked" || now-found.At > approvalSeconds {
		return Approval{}, false, ErrUncertain
	}
	return Approval{}, true, nil
}
