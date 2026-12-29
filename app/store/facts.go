package store

import (
	"context"
	"maps"
)

// Facts is how the work up to one result went, for the page alone.
type Facts struct {
	Result int64  `db:"result"`
	Task   int64  `db:"task"`
	Data   string `db:"data"` // JSON
}

// WithoutFacts is each task of the window whose result KeepFacts was not called for, newest first. It has to be filed or
// told as done, and one that moved is left out.
func (s *Store) WithoutFacts(ctx context.Context, window string) ([]Task, error) {
	res, err := recall(ctx, s, keyOf("without facts", window), func(c *conn) []Task {
		res := []Task{}
		c.all(&res, `SELECT * FROM tasks WHERE window = ? AND result > 0 AND stage != ?
			AND NOT EXISTS (SELECT 1 FROM facts WHERE result = tasks.result)
			AND (archived > 0 OR EXISTS (SELECT 1 FROM log WHERE task = tasks.id AND kind = ? AND id > tasks.result))
			ORDER BY id DESC`, window, StageMoved, KindDone)
		return res
	})
	return clones(res, Task.clone), err
}

// KeepFacts writes the facts of each result once. One whose task is gone is left out.
func (s *Store) KeepFacts(ctx context.Context, facts ...Facts) error {
	return s.tx(ctx, "keep the facts of a task", func(c *conn) error {
		for _, f := range facts {
			c.exec("INSERT OR IGNORE INTO facts (result, task, data) SELECT ?, id, ? FROM tasks WHERE id = ?", f.Result, f.Data, f.Task)
		}
		return nil
	})
}

// WithFacts is each result that has facts.
func (s *Store) WithFacts(ctx context.Context) (map[int64]bool, error) {
	res, err := recall(ctx, s, keyOf("with facts"), func(c *conn) map[int64]bool {
		ids, res := []int64{}, map[int64]bool{}
		c.all(&ids, "SELECT result FROM facts")
		for _, id := range ids {
			res[id] = true
		}
		return res
	})
	return maps.Clone(res), err
}

// Facts is what KeepFacts wrote about a task, as JSON by result.
func (s *Store) Facts(ctx context.Context, task int64) (map[int64]string, error) {
	res, err := recall(ctx, s, keyOf("facts", task), func(c *conn) map[int64]string {
		rows, res := []Facts{}, map[int64]string{}
		c.all(&rows, "SELECT * FROM facts WHERE task = ?", task)
		for _, f := range rows {
			res[f.Result] = f.Data
		}
		return res
	})
	return maps.Clone(res), err
}
