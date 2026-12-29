package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStore_AnswersFromMemoryUntilTheRecordChanges(t *testing.T) {
	e := newEnv(t)
	assert.NotNil(t, e.lines())
	entry := e.typed("fix it")
	require.Len(t, e.lines(), 1)

	_, err := e.write.Exec("UPDATE log SET text = 'behind its back'")
	require.NoError(t, err)
	assert.Equal(t, "fix it", e.lines()[0].Text)

	_, err = e.SettleEntry(e.ctx(), "W1", entry)
	require.NoError(t, err)
	got := e.lines()[0]
	assert.Equal(t, [2]string{"behind its back", StateSettled}, [2]string{got.Text, got.State})
}

func TestStore_NoCallerChangesAKeptAnswer(t *testing.T) {
	e := newEnv(t)
	task := e.assigned("S1")
	e.save(textFor(task.ID, 0, "half"))
	e.do(e.KeepFacts(e.ctx(), Facts{Result: 7, Task: task.ID, Data: "{}"}))
	for range 2 {
		lines, drafts, mail := e.lines(), e.drafts(), e.mail()
		current, _, err := e.Lists(e.ctx(), "W1")
		require.NoError(t, err)
		facts, err := e.Facts(e.ctx(), task.ID)
		require.NoError(t, err)
		got := e.task(task.ID)
		assert.Equal(t, "fix it", lines[0].Text)
		assert.Equal(t, "1:1", *got.Assignment)
		assert.Equal(t, "1:1", *current[0].Assignment)
		assert.Equal(t, task.ID, *mail[0].Task)
		assert.Equal(t, "half", drafts[len(drafts)-1].Text)
		assert.Len(t, facts, 1)

		lines[0].Text, *got.Assignment, *current[0].Assignment, *mail[0].Task, drafts[len(drafts)-1].Text = "x", "x", "x", 99, "x"
		delete(facts, 7)
	}
}
