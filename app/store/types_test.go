package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEntry_Choices(t *testing.T) {
	need := Entry{Kind: KindNeed, Text: "Which one?", Context: `["this","that"]`}
	assert.Equal(t, []string{"this", "that"}, need.Choices())
	assert.Equal(t, "Which one?\n- this\n- that", need.WithChoices())
	assert.Equal(t, []string{}, Entry{Kind: KindStage, Context: `["x"]`}.Choices())
	assert.Equal(t, []string{}, Entry{Kind: KindNeed}.Choices())
}

func TestEntry_About(t *testing.T) {
	assert.Equal(t, About{ID: "7", Asked: "Which one?"}, Entry{Kind: KindPilot, Context: `{"id":"7","asked":"Which one?"}`}.About())
	assert.Empty(t, Entry{Kind: KindNeed, Context: `{"id":"7"}`}.About())
}

func TestIsStage(t *testing.T) {
	assert.True(t, IsStage(StageReviewing))
	assert.False(t, IsStage(StageWaiting))
}
