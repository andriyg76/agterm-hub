package store

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// exact has the minutes a session says taken as they are.
func (e *env) exact() {
	e.t.Helper()
	for i := range scaledFrom {
		_, err := e.write.Exec("INSERT INTO works (result, net, ratio) VALUES (?, 600, 1)", -1-i)
		require.NoError(e.t, err)
	}
}

func (e *env) stageAt(now float64, by Caller, stage string, minutes int) Pace {
	e.t.Helper()
	var res Task
	e.at(now, func() { res = e.reportBy(by, Report{Kind: KindStage, Text: "on it", Context: stage, Minutes: minutes}) })
	pace, _ := res.Bar()
	return pace
}

func (e *env) resultAt(now float64, by Caller) {
	e.t.Helper()
	e.at(now, func() { e.reportBy(by, Report{Kind: KindResult, Text: "done"}) })
}

// works is the pieces of work kept since exact, each with its seconds and how far off its minutes were.
func (e *env) works() []string {
	e.t.Helper()
	res := []string{}
	require.NoError(e.t, e.write.Select(&res, "SELECT printf('%.0f %.3f', net, ratio) FROM works WHERE result > 0 ORDER BY result"))
	return res
}

func TestTask_ABarGoesForwardBetweenReportsAndIsNeverFull(t *testing.T) {
	e := newEnv(t)
	task := e.assigned("S1")
	now, stood := 1000.0, 0.0
	stage := func(name string, minutes int) func() {
		return func() { e.reportBy(caller, Report{Kind: KindStage, Text: "on it", Context: name, Minutes: minutes}) }
	}
	hold := func(held bool) func() {
		return func() {
			_, err := e.Hold(e.ctx(), task.ID, held)
			require.NoError(t, err)
		}
	}
	for i, step := range []struct {
		wait float64
		do   func()
		back bool
	}{
		{0, stage(StageImplementing, 20), false},
		{900, stage(StageImplementing, 60), true},
		{60, stage(StageReviewing, 1), false},
		{3600, stage(StageReviewing, 240), true},
		{0, hold(true), false},
		{7200, hold(false), false},
		{600, func() { e.steps(1, 5, "read", "write") }, false},
		{30, hold(true), false},
		{0, stage(StageReviewing, 90), false},
		{1200, stage(StageFinalizing, 0), false},
		{86400, stage(StageFinalizing, 9999), true},
		{60, stage(StageFinalizing, 1), false},
		{600, stage(StageFinalizing, 0), false},
	} {
		for range 10 {
			now += step.wait / 10
			if pace, ok := e.task(task.ID).Bar(); ok {
				assert.GreaterOrEqual(t, pace.share(now), stood)
				stood = pace.share(now)
			}
		}
		e.at(now, step.do)
		pace, _ := e.task(task.ID).Bar()
		at := pace.share(now)
		assert.Equal(t, step.back, at < stood-.001, "step %d", i)
		assert.Less(t, at, stood+.001, "step %d", i)
		stood = at
	}
	assert.Greater(t, stood, 46./48)
	assert.LessOrEqual(t, stood, 47./48)
}

func TestTask_ABarMovesByTheMinutesLeftAndANewNumberChangesItsSpeed(t *testing.T) {
	e := newEnv(t)
	e.exact()
	e.assigned("S1")
	pace := e.stageAt(1000, caller, StageImplementing, 10)
	for minute, want := range map[float64]float64{0: 0, 5: .44, 10: .88, 11: .94, 20: .98} {
		assert.InDelta(t, want, pace.share(1000+60*minute), .005)
	}
	pace = e.stageAt(1300, caller, StageImplementing, 11)
	for minute, want := range map[float64]float64{0: .44, 5.5: .68, 11: .93} {
		assert.InDelta(t, want, pace.share(1300+60*minute), .005)
	}
}

func TestTask_AChangedCorrectionAloneTakesNoBarBack(t *testing.T) {
	e := newEnv(t)
	e.assigned("S1")
	e.stageAt(1000, caller, StageImplementing, 20)
	e.exact()
	pace := e.stageAt(1720, caller, StageImplementing, 20)
	assert.InDelta(t, 1000, pace.Began, 0)
	assert.InDelta(t, .88, pace.share(1720), .005)
}

func TestTask_ABarThatRanOnUsualMinutesGoesBackToo(t *testing.T) {
	e := newEnv(t)
	e.assigned("S1")
	e.stageAt(1000, caller, StageAnalyzing, 0)
	pace := e.stageAt(1000+27*60, caller, StageImplementing, 300)
	assert.InDelta(t, 1000+27*60, pace.Began, 0)
	assert.InDelta(t, .13, pace.At, .005)
}

func TestTask_ABarGoesBackOnlyWhenMoreIsLeftAndItIsFarTooFull(t *testing.T) {
	tests := []struct {
		first, after, second int
		want                 float64
		back                 bool
	}{
		{2, 2, 300, .01, true},
		{10, 9, 21, .3, true},
		{10, 5, 11, .44, false},
		{10, 10, 9, .88, false},
		{60, 5, 200, .07, false},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d after %d", tt.second, tt.first), func(t *testing.T) {
			e := newEnv(t)
			e.exact()
			e.assigned("S1")
			e.stageAt(1000, caller, StagePlanning, tt.first)
			now := 1000 + 60*float64(tt.after)
			pace := e.stageAt(now, caller, StageImplementing, tt.second)
			assert.InDelta(t, tt.want, pace.share(now), .006)
			assert.Equal(t, tt.back, pace.Began == now)
		})
	}
}

func TestTask_ANumberTooSmallToBeTrueLeavesTheBarAsItWas(t *testing.T) {
	e := newEnv(t)
	e.assigned("S1")
	kept := e.stageAt(1000, caller, StageImplementing, 300)
	for now, minutes := range map[float64]int{2700: 74, 2701: 4, 6000: 3} {
		assert.Equal(t, kept, e.stageAt(now, caller, StageImplementing, minutes))
		e.at(now, func() {
			pace, _ := e.steps(1, minutes, "one", "two").Bar()
			assert.Equal(t, kept, pace)
		})
	}
}

func TestTask_ASmallNumberThatCanBeTrueIsTaken(t *testing.T) {
	tests := []struct {
		name                 string
		last, after, minutes int
		stage                string
	}{
		{"a quarter", 60, 1, 15, StageImplementing},
		{"much work since", 100, 45, 10, StageImplementing},
		{"a small last number", 59, 1, 2, StageImplementing},
		{"the last stage", 300, 1, 3, StageFinalizing},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			e.assigned("S1")
			e.stageAt(1000, caller, StageImplementing, tt.last)
			pace := e.stageAt(1000+60*float64(tt.after), caller, tt.stage, tt.minutes)
			assert.InDelta(t, tt.minutes, pace.Guess(), 0)
			assert.InDelta(t, 60*tt.after, pace.Worked, .001)
		})
	}
}

func TestStore_AHeldBarStaysWhereItIs(t *testing.T) {
	e := newEnv(t)
	e.exact()
	task := e.assigned("S1")
	e.stageAt(1000, caller, StageImplementing, 10)
	for _, step := range []struct {
		at   float64
		held bool
		want float64
	}{{1300, true, .45}, {5000, true, .45}, {9000, false, .45}, {9060, false, .54}} {
		e.at(step.at, func() {
			got, err := e.Hold(e.ctx(), task.ID, step.held)
			require.NoError(t, err)
			assert.Equal(t, e.task(task.ID).Pace, got)
		})
		pace, _ := e.task(task.ID).Bar()
		assert.InDelta(t, step.want*47/48, pace.share(step.at), .0001)
	}
	for _, id := range []int64{e.assigned("S2").ID, 999} {
		got, err := e.Hold(e.ctx(), id, true)
		require.NoError(t, err)
		assert.Empty(t, got)
	}
}

func TestStore_AReportWithoutMinutesTakesTheTypicalOnesUntilOneHasThem(t *testing.T) {
	e := newEnv(t)
	task := e.assigned("S1")
	stage := func(name string, minutes int) func() {
		return func() { e.reportBy(caller, Report{Kind: KindStage, Text: "on it", Context: name, Minutes: minutes}) }
	}
	plan := func(minutes int) func() { return func() { e.steps(0, minutes, "read") } }
	for i, step := range []struct {
		do      func()
		left    float64
		typical string
	}{
		{stage(StageWaiting, 0), 0, ""},
		{plan(0), 0, ""},
		{stage(StageAnalyzing, 0), 27, StageAnalyzing},
		{plan(0), 27, StageAnalyzing},
		{stage(StageImplementing, 0), 25, StageImplementing},
		{stage(StageWaiting, 0), 25, StageImplementing},
		{stage(StageImplementing, 0), 25, StageImplementing},
		{plan(40), 24, ""},
		{plan(0), 24, ""},
		{stage(StageReviewing, 0), 24, ""},
		{stage(StageReviewing, 20), 12, ""},
	} {
		step.do()
		pace, _ := e.task(task.ID).Bar()
		assert.InDelta(t, step.left*60, pace.Left, .001, "step %d", i)
		assert.Equal(t, step.typical, pace.Typical, "step %d", i)
	}
}

func TestStore_AResultRecordsTheNetTimeAndHowFarOffTheMinutesWere(t *testing.T) {
	e := newEnv(t)
	task := e.assigned("S1")
	hold := func(held bool) {
		_, err := e.Hold(e.ctx(), task.ID, held)
		require.NoError(t, err)
	}
	e.stageAt(1000, caller, StageImplementing, 20)
	e.at(1300, func() { hold(true) })
	e.at(9000, func() { hold(false) })
	e.at(9100, func() { e.steps(1, 10, "read", "write") })
	e.stageAt(9100, caller, StageReviewing, 0)
	e.stageAt(9200, caller, StageReviewing, 5)
	e.at(9395, func() { e.steps(2, 1, "read", "write") })
	e.resultAt(9400, caller)
	assert.Equal(t, []string{"700 0.583"}, e.works())
}

func TestStore_WhatCameAfterTheEndOfATurnIsNoWork(t *testing.T) {
	for _, first := range []int{10, 0} {
		t.Run(fmt.Sprintf("%d minutes", first), func(t *testing.T) {
			e := newEnv(t)
			task := e.assigned("S1")
			e.stageAt(1000, caller, StageImplementing, first)
			e.stageAt(1600, caller, StageFinalizing, 1)
			e.at(1500, func() { e.do(e.EndTurn(e.ctx(), Turn{Task: task.ID, Reply: "done", Ended: 1500})) })
			e.at(9000, func() {
				e.do(e.SettleTurn(e.ctx(), "W1", e.turn(task.ID).ID, Report{Kind: KindResult, Text: "done"}))
			})
			want := []string{}
			if first != 0 {
				want = append(want, "600 1.000")
			}
			assert.Equal(t, want, e.works())
		})
	}
}

func TestStore_OnlyFinishedWorkOfSomeLengthWithANumberIsRecorded(t *testing.T) {
	tests := []struct {
		name    string
		minutes int
		seconds float64
		context string
	}{{"too short", 10, 299, ""}, {"no number", 0, 900, ""}, {"moved", 10, 900, StageMoved}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			e.assigned("S1")
			e.stageAt(1000, caller, StageImplementing, tt.minutes)
			e.at(1000+tt.seconds, func() { e.report(KindResult, "done", tt.context) })
			assert.Empty(t, e.works())
		})
	}
}

func TestStore_TheMinutesAreCorrectedByTheLastPiecesOfWork(t *testing.T) {
	e := newEnv(t)
	for i, step := range []struct {
		count int
		ratio float64
		want  float64
	}{{9, .5, guessed}, {1, 90, .5}, {20, 2, 2}, {30, .8, .8}} {
		for range step.count {
			_, err := e.write.Exec("INSERT INTO works (net, ratio) VALUES (600, ?)", step.ratio)
			require.NoError(t, err)
		}
		by := Caller{Window: "W1", Session: fmt.Sprint("S", i), Pane: "P1", Conversation: "C1"}
		e.assigned(by.Session)
		assert.InDelta(t, 600*step.want, e.stageAt(1000, by, StageImplementing, 10).Left, .001)
	}
}

func TestStore_NewWorkAfterAResultStartsItsBarOver(t *testing.T) {
	e := newEnv(t)
	task := e.assigned("S1")
	e.stageAt(1000, caller, StageImplementing, 10)
	pace := e.stageAt(1300, caller, StageImplementing, 10)
	assert.InDelta(t, 1000, pace.Began, 0)
	assert.Positive(t, pace.At)
	e.resultAt(1400, caller)
	assert.Empty(t, e.task(task.ID).Pace)
	pace = e.stageAt(2000, caller, StageImplementing, 10)
	assert.InDelta(t, 2000, pace.Began, 0)
	assert.Zero(t, pace.At)
	e.restart(task.ID)
	assert.Empty(t, e.task(task.ID).Pace)
}
