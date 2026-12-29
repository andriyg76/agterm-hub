package hub

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	log "github.com/go-pkgz/lgr"

	"github.com/umputun/agterm-hub/app/setup"
	"github.com/umputun/agterm-hub/app/store"
)

//go:generate moq -out mocks/setup.go -pkg mocks -skip-ensure -fmt goimports . Setup

// Setup puts the hub into Claude Code and agterm.
type Setup interface {
	Done() bool
	Plan(ctx context.Context) ([]setup.Change, error)
	Apply(ctx context.Context, plan []setup.Change) error
	Doctor(ctx context.Context) []setup.Check
}

const (
	bySetup     = "Run `agterm-hub setup`" // how a check begins that setup itself takes care of
	serverCheck = "Server"
)

var (
	// what a check says for a terminal
	forPage = strings.NewReplacer("Install Claude Code, then run `agterm-hub setup`.", "Install it as https://code.claude.com/docs/en/setup says.",
		", then run `agterm-hub setup`", "")
	// the plugin has a new version each second until it is written
	pluginVersion = regexp.MustCompile(`\b1\.0\.\d{9,}\b`)
)

// setupPlan is what the page shows before a setup.
type setupPlan struct {
	Missing []setup.Check `json:"missing"` // the hub does not work without
	Notes   []setup.Check `json:"notes"`   // a part of it does not
	Changes []setupChange `json:"changes"`
	Left    []setupChange `json:"left"`  // what stays as it is although setup would change it
	Taken   string        `json:"taken"` // why there has to be another key
	Hash    string        `json:"plan"`

	changes []setup.Change
}

type setupChange struct {
	About string      `json:"about"`
	Parts []setupPart `json:"parts"`
}

type setupPart struct {
	What string `json:"what"`
	Text string `json:"text"`
}

// ready tells whether a supervisor can start.
func (s *Server) ready(ctx context.Context) bool {
	cut, err := s.store.Marked(ctx, store.MarkSetup)
	if err != nil {
		log.Printf("[WARN] look whether setup got through: %v", err)
	}
	return !cut && s.Setup("", "").Done()
}

func (w *window) SetupPlan(ctx context.Context, key string) (any, error) {
	return planned(ctx, w.server.Setup(key, w.hub.Socket), w.server.Home)
}

// RunSetup makes the plan anew, since a request must not say what is written or run.
func (w *window) RunSetup(_ context.Context, key, hash string) error {
	s := w.server
	if !s.setting.TryLock() {
		return store.RefusedError("Setup is at work already")
	}
	defer s.setting.Unlock()
	// a page that is closed meanwhile must not cut it off
	ctx := s.life
	if s.ready(ctx) {
		return store.RefusedError("The hub is set up already")
	}
	with := s.Setup(key, w.hub.Socket)
	plan, err := planned(ctx, with, s.Home)
	switch {
	case err != nil:
		return err
	case plan.Hash != hash:
		return store.RefusedError("Something changed on this Mac since you looked. Look at it again")
	case len(plan.Missing) > 0:
		return store.RefusedError("Something is still missing")
	case plan.Taken != "":
		return store.RefusedError(plan.Taken)
	}
	if err = s.store.SetMark(ctx, store.MarkSetup, true); err != nil {
		return err //nolint:wrapcheck // the record says what it did
	}
	if err = with.Apply(ctx, plan.changes); err != nil {
		log.Printf("[WARN] setup: %v", err)
		return store.RefusedError(err.Error())
	}
	if !with.Done() {
		return store.RefusedError("Claude Code did not get the plugin of the hub, which does not work without it")
	}
	if err = s.store.SetMark(ctx, store.MarkSetup, false); err != nil {
		return err //nolint:wrapcheck // the record says what it did
	}
	log.Printf("[INFO] setup is done")
	for _, one := range s.all() {
		one.Show(one.life)
	}
	return nil
}

// planned is the plan and what is missing for it. In a command a path stays whole, since ~ says nothing between quotes.
func planned(ctx context.Context, with Setup, home string) (setupPlan, error) {
	short := strings.NewReplacer(home+string(filepath.Separator), "~/")
	res := setupPlan{Missing: []setup.Check{}, Notes: []setup.Check{}, Changes: []setupChange{}, Left: []setupChange{}}
	var checks []setup.Check
	var looking sync.WaitGroup
	looking.Go(func() { checks = with.Doctor(ctx) })
	changes, err := with.Plan(ctx)
	looking.Wait()
	_, taken := errors.AsType[*setup.KeyTakenError](err)
	_, wrong := errors.AsType[*setup.KeyError](err)
	if taken || wrong {
		res.Taken = err.Error()
	} else if err != nil {
		return setupPlan{}, fmt.Errorf("look what setup would change: %w", err)
	}
	for _, c := range checks {
		if c.State == setup.OK || c.Name == serverCheck || strings.HasPrefix(c.Do, bySetup) {
			continue
		}
		c.Name, c.Found, c.Do = short.Replace(c.Name), short.Replace(c.Found), forPage.Replace(c.Do)
		if c.State == setup.Fail {
			res.Missing = append(res.Missing, c)
		} else {
			res.Notes = append(res.Notes, c)
		}
	}
	res.sort(changes, short)
	data, err := json.Marshal(changes)
	if err != nil {
		return setupPlan{}, fmt.Errorf("compare what setup would change: %w", err)
	}
	sum := sha256.Sum256(pluginVersion.ReplaceAll(data, nil))
	res.Hash, res.changes = hex.EncodeToString(sum[:]), changes
	return res, nil
}

// sort puts what is one step for the user together, such as the files of the plugin.
func (p *setupPlan) sort(changes []setup.Change, short *strings.Replacer) {
	var before setup.Change
	for _, c := range changes {
		part := setupPart{What: c.String(), Text: c.Text}
		if c.Kind != setup.Start {
			part.What = short.Replace(part.What)
		}
		same := c.About == before.About || c.Kind == setup.Start && before.Kind == setup.SetLine && c.Path == before.Path
		to := &p.Changes
		if c.Kind == setup.Leave {
			to, part, same = &p.Left, setupPart{What: short.Replace(c.Path)}, false
		}
		if same {
			last := &(*to)[len(*to)-1]
			last.Parts = append(last.Parts, part)
		} else {
			*to = append(*to, setupChange{About: c.About, Parts: []setupPart{part}})
		}
		before = c
	}
}
