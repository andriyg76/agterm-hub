package store

import "context"

// Mark is something that is so or not, for all windows.
type Mark string

// all marks
const (
	MarkAutopilot Mark = "autopilot"     // the user confirmed what autopilot does
	MarkSetup     Mark = "setup cut off" // a setup from the page began and did not get through
)

// Marked tells whether a mark is set.
func (s *Store) Marked(ctx context.Context, m Mark) (bool, error) {
	return recall(ctx, s, keyOf("mark", m), func(c *conn) bool { return c.has("SELECT 1 FROM marks WHERE name = ?", m) })
}

// SetMark sets a mark or takes it away.
func (s *Store) SetMark(ctx context.Context, m Mark, on bool) error {
	return s.tx(ctx, "keep the mark "+string(m), func(c *conn) error {
		if on {
			c.exec("INSERT OR IGNORE INTO marks (name) VALUES (?)", m)
			return nil
		}
		c.exec("DELETE FROM marks WHERE name = ?", m)
		return nil
	})
}
