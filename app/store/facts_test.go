package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (e *env) withoutFacts(window string) []int64 {
	e.t.Helper()
	found, err := e.WithoutFacts(e.ctx(), window)
	require.NoError(e.t, err)
	res := make([]int64, 0, len(found))
	for _, t := range found {
		res = append(res, t.ID)
	}
	return res
}

func TestStore_EachFinishedTaskGetsItsFactsOnce(t *testing.T) {
	e := newEnv(t)
	task := e.assigned("S1")
	first := e.report(KindResult, "done", "").Result
	assert.Empty(t, e.withoutFacts("W1"), "its companion is still open")

	e.do(e.KeepDone(e.ctx(), task.ID, first))
	assert.Equal(t, []int64{task.ID}, e.withoutFacts("W1"))
	assert.Empty(t, e.withoutFacts("W2"))

	e.do(e.KeepFacts(e.ctx(), Facts{Result: first, Task: task.ID, Data: `{"auto":1}`}, Facts{Result: 999, Task: 999, Data: "{}"}))
	e.do(e.KeepFacts(e.ctx(), Facts{Result: first, Task: task.ID, Data: `{"auto":2}`}))
	assert.Empty(t, e.withoutFacts("W1"))
	with, err := e.WithFacts(e.ctx())
	require.NoError(t, err)
	assert.Equal(t, map[int64]bool{first: true}, with)
	facts, err := e.Facts(e.ctx(), task.ID)
	require.NoError(t, err)
	assert.Equal(t, map[int64]string{first: `{"auto":1}`}, facts)

	e.report(KindStage, "one more thing", StageImplementing)
	assert.Empty(t, e.withoutFacts("W1"))
	e.report(KindResult, "done again", "")
	require.True(t, e.file(task.ID))
	assert.Equal(t, []int64{task.ID}, e.withoutFacts("W1"))
	e.do(e.ChangeTask(e.ctx(), task.ID, Change{Stage: new(StageMoved)}))
	assert.Empty(t, e.withoutFacts("W1"))
}
