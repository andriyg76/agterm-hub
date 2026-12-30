//go:build e2e

package e2e

import (
	"fmt"
	"sync"

	"github.com/umputun/agterm-hub/app/store"
)

// ran is a completed task that is filed already, by what its session did when.
type ran struct {
	title, project string
	parts          []spent
}

// spent is a stage in hours before now.
type spent struct {
	from, to float64
	stage    string
}

// calm leaves the list empty, with these tasks of the day.
func (h *hub) calm(tasks ...ran) (ids []int64) {
	h.t.Helper()
	now := store.Now() // one for all, or a task would begin after its first stage
	at := func(hours float64) float64 { return now - hours*3600 }
	for n, one := range tasks {
		session := fmt.Sprintf("S%d", n+1)
		id := h.work(session, one.title, one.project)
		c := h.claude(session)
		for _, part := range one.parts {
			c.run("stage", part.stage, part.stage)
			h.sql("UPDATE log SET created = ? WHERE id = (SELECT max(id) FROM log WHERE task = ?)", at(part.from), id)
		}
		c.run("finish", fmt.Sprintf("done %d", n+1))
		first, last := at(one.parts[0].from), at(one.parts[len(one.parts)-1].to)
		h.sql("UPDATE log SET created = ? WHERE task = ? AND kind IN ('result', 'done')", last, id)
		h.sql("UPDATE tasks SET created = ?1, reported = ?2, archived = ?2, idle = 0, idle_since = ?2 WHERE id = ?3", first, last, id)
		h.app.Close(session)
		ids = append(ids, id)
	}
	h.round()
	return ids
}

// midday is the zone of the server and of the pages without one of their own. It was three in the afternoon there as the
// tests began, so that the last hours are all of one day.
var midday = sync.OnceValue(func() string { return zoneAt(15) })
