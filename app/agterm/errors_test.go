package agterm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRefused_CutsOnlyItsOwnCommand(t *testing.T) {
	for text, want := range map[string]string{
		"review.submit: the review changed meanwhile": "the review changed meanwhile",
		"the review changed meanwhile":                "the review changed meanwhile",
		"review.answer: no such review: V1":           "review.answer: no such review: V1",
	} {
		assert.Equal(t, want, refused("review.submit", text).Text)
	}
}

func TestErrors_KeepTheirCause(t *testing.T) {
	require.ErrorIs(t, &NotSentError{Cmd: "tree", Err: context.Canceled}, context.Canceled)
	require.ErrorIs(t, &UnknownError{Cmd: "tree", Err: context.Canceled}, context.Canceled)
	require.EqualError(t, &NotSentError{Cmd: "tree", Err: context.Canceled}, "cannot reach agterm: context canceled")
}
