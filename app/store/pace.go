package store

import (
	"context"
	"encoding/json"
	"math"
	"slices"
)

// typical is the minutes of work left when a stage begins, for a session that gives no number.
var typical = map[string]float64{StageAnalyzing: 27, StagePlanning: 49, StageImplementing: 25, StageReviewing: 18, StageFinalizing: 3}

const (
	// guessed is the net minutes work takes for each minute its session said were left, until enough work was recorded.
	guessed = .6
	// scaledBy and scaledFrom are how many of the last pieces of work correct the minutes, and how many it takes for that.
	scaledBy, scaledFrom = 30, 10
	// shortest is the seconds under which work, such as an answer, says nothing about the minutes of its session.
	shortest = 300
)

// Pace is what moves the bar of a task. The bar goes on from where it stands, and a report only changes its speed.
type Pace struct {
	Began   float64      `json:"began"`   // when the bar of this work started or last went back: only a new one paints a lower bar
	At      float64      `json:"at"`      // how full it was at the last report, 0 to 1
	Left    float64      `json:"left"`    // the seconds of work left given then
	Spent   float64      `json:"spent"`   // those worked since, without the ones from Since on
	Since   float64      `json:"since"`   // 0 while the clock is held
	Typical string       `json:"typical"` // the stage whose usual minutes stand in for a number, "" once the session gave one
	Worked  float64      `json:"worked"`  // the seconds of work before the report
	Guesses [][2]float64 `json:"guesses"` // each number of minutes of the session after the seconds worked before it
}

// Bar is the pace of a task, false for one whose bar has not started.
func (t Task) Bar() (Pace, bool) {
	var res Pace
	if t.Pace == "" || json.Unmarshal([]byte(t.Pace), &res) != nil || res.Left <= 0 {
		return Pace{}, false
	}
	return res, true
}

// Ran is the seconds of work since the last report.
func (p Pace) Ran(now float64) float64 {
	if p.Since == 0 {
		return p.Spent
	}
	return p.Spent + max(0, now-p.Since)
}

// Guess is the last number of minutes left that the session gave and was taken, 0 for none.
func (p Pace) Guess() float64 {
	if len(p.Guesses) == 0 {
		return 0
	}
	return p.Guesses[len(p.Guesses)-1][1]
}

// share is how full the bar is. The page has the same rule.
func (p Pace) share(now float64) float64 {
	const full = 47. / 48 // the last of the 48 parts waits for the result
	part := p.Ran(now) / p.Left
	if part < 1 {
		return p.At + (full-p.At)*.9*part
	}
	// it leaves room for a guess that was too short
	return p.At + (full-p.At)*(1-.1*math.Exp(-9*(part-1)))
}

// doubted says that a new number of minutes left is too small to be true after the last one: a session can send the
// steps left in its place. The last stage is short whatever was said before it.
func (t Task) doubted(stage string, minutes int, now float64) bool {
	if stage == "" {
		stage = t.Stage
	}
	pace, _ := t.Bar()
	last, said := pace.Guess(), float64(minutes)
	return minutes != 0 && stage != StageFinalizing && last >= 60 && 4*said < last && last-said > 2*pace.Ran(now)/60
}

// paced is the task's pace after a report of a stage, "" for steps alone, with the minutes of work left, 0 for none
// given. scale corrects them. The bar goes back only when more is left than before and it stands far over the share of
// the work done by that number.
func (t Task) paced(stage string, minutes int, scale, now float64) string {
	before, has := t.Bar()
	if t.doubted(stage, minutes, now) {
		minutes = 0
	}
	usual := ""
	if minutes == 0 {
		usual = firstOf(stage, t.Stage, StageAnalyzing)
		if typical[usual] == 0 || has && (stage == "" || before.Typical == "" || before.Typical == stage) {
			return t.Pace
		}
	}
	res := Pace{Began: now, Left: 60 * typical[usual], Since: now, Typical: usual, Guesses: slices.Clip(before.Guesses)}
	if minutes != 0 {
		res.Left = 60 * float64(minutes) * scale
	}
	if has {
		res.Began, res.At, res.Worked = before.Began, before.share(now), before.Worked+before.Ran(now)
	}
	if minutes != 0 {
		done := res.Worked / (res.Worked + res.Left)
		// by the minutes as they were said, since the correction of them changes too
		more := res.Left > before.Left
		if len(before.Guesses) > 0 {
			more = float64(minutes) > before.Guess()
		}
		if more && res.At > max(1.5*done, done+.15) {
			res.Began, res.At = now, done
		}
		res.Guesses = append(res.Guesses, [2]float64{res.Worked, float64(minutes)})
	}
	if res.Guesses == nil {
		res.Guesses = [][2]float64{}
	}
	return jsonOf(res)
}

// Hold stops the clock of a task's bar or has it go on, and returns the Pace of the task after it.
func (s *Store) Hold(ctx context.Context, task int64, held bool) (string, error) {
	var res string
	err := s.tx(ctx, "hold the bar of a task", func(c *conn) error {
		t, _ := c.task(task)
		pace, ok := t.Bar()
		if res = t.Pace; !ok || held != (pace.Since != 0) {
			return nil
		}
		now := c.now()
		pace.Spent = pace.Ran(now)
		pace.Since = now
		if held {
			pace.Since = 0
		}
		res = jsonOf(pace)
		c.exec("UPDATE tasks SET pace = ? WHERE id = ?", res, task)
		return nil
	})
	return res, err
}

// keepWork records how long the work up to a result took and how far off its session's minutes were.
func (c *conn) keepWork(t Task, result int64, end float64) {
	pace, ok := t.Bar()
	if !ok {
		return
	}
	net, ratios := pace.Worked+pace.Ran(end), []float64{}
	for _, guess := range pace.Guesses {
		// a turn can have ended before the last report, whose number then has no work after it
		if at, minutes := guess[0], guess[1]; at < net {
			ratios = append(ratios, (net-at)/60/minutes)
		}
	}
	if len(ratios) > 0 && net >= shortest {
		c.exec("INSERT INTO works (result, net, ratio) VALUES (?, ?, ?)", result, net, median(ratios))
	}
}

// scale is what the minutes a session says are left are multiplied by: a median of the last pieces of work, since a few
// of them can hold hours the Mac slept.
func (c *conn) scale() float64 {
	ratios := []float64{}
	c.all(&ratios, "SELECT ratio FROM works ORDER BY result DESC LIMIT ?", scaledBy)
	if len(ratios) < scaledFrom {
		return guessed
	}
	return median(ratios)
}

func median(of []float64) float64 {
	slices.Sort(of)
	n := len(of)
	if n%2 == 1 {
		return of[n/2]
	}
	return (of[n/2-1] + of[n/2]) / 2
}

func firstOf(words ...string) string {
	for _, w := range words {
		if w != "" {
			return w
		}
	}
	return ""
}
