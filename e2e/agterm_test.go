//go:build e2e

package e2e

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/umputun/agterm-hub/app/agterm/agtermtest"
)

// agterm is the stand-in with the short names of sessions that the tests use, such as S1.
type agterm struct{ *agtermtest.App }

// idOf is the id of a session by its short name. agterm closes only one that is named by a true id.
func idOf(name string) string {
	if name == "" || uuid.Validate(name) == nil {
		return name
	}
	hex := fmt.Sprintf("%-32X", name)
	res := []byte(hex[:8] + "-" + hex[8:12] + "-" + hex[12:16] + "-" + hex[16:20] + "-" + hex[20:32])
	for i, c := range res {
		if c == ' ' {
			res[i] = '0'
		}
	}
	return string(res)
}

// AddSession adds a session to the window.
func (a agterm) AddSession(s agtermtest.Session) {
	s.ID, s.Parent = idOf(s.ID), idOf(s.Parent)
	a.App.AddSession(s)
}

// Session is one by its name, false when it is closed.
func (a agterm) Session(name string) (agtermtest.Session, bool) { return a.App.Session(idOf(name)) }

// ChangeSession changes one by its name.
func (a agterm) ChangeSession(name string, change func(*agtermtest.Session)) {
	a.App.ChangeSession(idOf(name), change)
}

// Select selects one by its name, as a click of the user does.
func (a agterm) Select(name string) { a.App.Select(idOf(name)) }

// Close closes one by its name, as the user does.
func (a agterm) Close(name string) { a.App.Close(idOf(name)) }
