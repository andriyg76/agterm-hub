package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (e *env) restAt(now float64, task int64, rests bool) (idle, since float64) {
	e.t.Helper()
	e.at(now, func() {
		var err error
		idle, since, err = e.Rest(e.ctx(), task, rests)
		require.NoError(e.t, err)
	})
	return idle, since
}

func (e *env) pauses(tasks ...int64) map[int64][]Pause {
	e.t.Helper()
	res, err := e.Pauses(e.ctx(), tasks...)
	require.NoError(e.t, err)
	return res
}

func TestStore_TheTimeThatDoesNotCountAddsUpAndStaysOutOfWhatATaskTook(t *testing.T) {
	e := newEnv(t)
	var task Task
	e.at(1000, func() { task = e.assigned("S1") })
	for _, step := range []struct {
		at          float64
		rests       bool
		idle, since float64
	}{{1100, true, 0, 1100}, {1300, true, 0, 1100}, {1400, false, 300, 0}, {1500, false, 300, 0}, {1600, true, 300, 1600}, {1700, false, 400, 0}} {
		idle, since := e.restAt(step.at, task.ID, step.rests)
		assert.Equal(t, [2]float64{step.idle, step.since}, [2]float64{idle, since})
		now := e.task(task.ID)
		assert.Equal(t, [2]float64{step.idle, step.since}, [2]float64{now.Idle, now.IdleSince})
	}
	idle, since := e.restAt(1700, 999, true)
	assert.Equal(t, [2]float64{}, [2]float64{idle, since})

	e.at(1800, func() { e.report(KindNeed, "Which one?", "") })
	assert.InDelta(t, 1800, e.task(task.ID).IdleSince, 0)
	e.do(e.Answered(e.ctx(), task.ID, e.task(task.ID).Need))
	e.restAt(1900, task.ID, false)
	for _, step := range [][2]float64{{2100, 3000}, {3500, 4000}} {
		e.resultAt(step[0], caller)
		assert.InDelta(t, step[0], e.task(task.ID).IdleSince, 0)
		e.do(e.KeepDone(e.ctx(), task.ID, e.task(task.ID).Result))
		e.restAt(step[1], task.ID, false)
	}
	took := make([]string, 0, 2)
	for _, l := range e.lines(Filter{Kinds: []string{KindDone}}) {
		took = append(took, l.Reason)
	}
	assert.Equal(t, []string{"600", "1100"}, took)
}

func TestStore_EachPauseOfATaskIsKeptOnceItEnded(t *testing.T) {
	e := newEnv(t)
	task, other := e.assigned("S1"), e.assigned("S2")
	assert.Equal(t, map[int64][]Pause{}, e.pauses())
	e.at(1000, func() { e.report(KindNeed, "Which one?", "") })
	e.stageAt(1100, caller, StageImplementing, 0)
	assert.InDelta(t, 1000, e.task(task.ID).IdleSince, 0, "the question still waits")
	assert.Empty(t, e.pauses(task.ID, other.ID))

	e.at(1300, func() { e.do(e.AnsweredHere(e.ctx(), caller, e.task(task.ID).Need)) })
	e.restAt(2000, task.ID, true)
	e.restAt(2100, task.ID, false)
	e.restAt(2200, task.ID, false)
	e.resultAt(3000, caller)
	e.stageAt(3500, caller, StageImplementing, 0)
	e.stageAt(3600, caller, StageImplementing, 0)
	want := []Pause{{Since: 1000, Until: 1300}, {Since: 2000, Until: 2100}, {Since: 3000, Until: 3500}}
	assert.Equal(t, map[int64][]Pause{task.ID: want}, e.pauses(task.ID, other.ID))
	assert.InDelta(t, 900, e.task(task.ID).Idle, 0)
}
