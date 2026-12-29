package store

import (
	"context"
	"slices"
)

// Pause is a time a task stood still, from its IdleSince to when its time ran on.
type Pause struct {
	Since float64 `db:"since"`
	Until float64 `db:"until"`
}

// Rest stops the time of a task or has it run again, and returns its Idle and IdleSince after it.
func (s *Store) Rest(ctx context.Context, task int64, rests bool) (idle, since float64, err error) {
	err = s.tx(ctx, "stop the time of a task", func(c *conn) error {
		t, ok := c.task(task)
		if ok && rests != (t.IdleSince != 0) {
			if rests {
				t.IdleSince = c.now()
			} else {
				c.wake(&t)
			}
			c.exec("UPDATE tasks SET idle = ?, idle_since = ? WHERE id = ?", t.Idle, t.IdleSince, t.ID)
		}
		idle, since = t.Idle, t.IdleSince
		return nil
	})
	return idle, since, err
}

// Pauses is when each of the tasks stood still, oldest first, without the pause it is in. A task that never did is left
// out.
func (s *Store) Pauses(ctx context.Context, tasks ...int64) (map[int64][]Pause, error) {
	kept, err := recall(ctx, s, keyOf("pauses", tasks), func(c *conn) map[int64][]Pause {
		rows, res := []struct {
			Task int64 `db:"task"`
			Pause
		}{}, map[int64][]Pause{}
		if len(tasks) > 0 {
			c.all(&rows, "SELECT * FROM pauses WHERE task IN (?) ORDER BY since", tasks)
		}
		for _, row := range rows {
			res[row.Task] = append(res[row.Task], row.Pause)
		}
		return res
	})
	res := make(map[int64][]Pause, len(kept))
	for task, pauses := range kept {
		res[task] = slices.Clone(pauses)
	}
	return res, err
}

// wake records the pause a task is in, if any, and has its time run. The caller saves the task.
func (c *conn) wake(t *Task) {
	if t.IdleSince == 0 {
		return
	}
	until := max(t.IdleSince, c.now())
	c.exec("INSERT INTO pauses (task, since, until) VALUES (?, ?, ?)", t.ID, t.IdleSince, until)
	t.Idle, t.IdleSince = t.Idle+until-t.IdleSince, 0
}
