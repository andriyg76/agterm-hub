package review

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCommand_RefusedSaysWhatWasNotDone(t *testing.T) {
	for command, want := range map[Command]string{
		CommandAnswer: "Your answers were not saved: the review changed meanwhile",
		CommandSubmit: "Not submitted: the review changed meanwhile",
		CommandMove:   "The review cannot open here: the review changed meanwhile",
		CommandLater:  "Not put aside: the review changed meanwhile",
	} {
		assert.EqualError(t, command.Refused("the review changed meanwhile"), want)
	}
}

func TestUnconfirmed_SaysWhatIsTrueByNow(t *testing.T) {
	tests := []struct {
		state    string
		approval bool
		want     string
	}{
		{StateOpen, false, "agterm did not confirm this. The review is still open, look at it before you press again"},
		{StateOpen, true, "agterm did not confirm this. The review is still open, look at it before you press again"},
		{StateSubmitted, false, "agterm did not confirm this, and the review was submitted when asked again"},
		{StateSubmitted, true, "agterm did not confirm this, and the review was submitted when asked again. Whether the approval arrived is not certain"},
		{"", false, "agterm did not confirm this, and the review was not found when asked again"},
	}
	for _, tt := range tests {
		assert.EqualError(t, Unconfirmed(tt.state, tt.approval), tt.want)
	}
}
