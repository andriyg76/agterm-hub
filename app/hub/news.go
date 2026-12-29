package hub

import (
	"context"
	"time"

	log "github.com/go-pkgz/lgr"

	"github.com/umputun/agterm-hub/app/store"
	"github.com/umputun/agterm-hub/app/updates"
)

//go:generate moq -out mocks/installed.go -pkg mocks -skip-ensure -fmt goimports . Installed

const mineEvery = time.Minute // between two looks at the user's own files

// Installed is what setup put into the agents.
type Installed interface {
	// Renew brings it up to date with this program.
	Renew(ctx context.Context) error
	// Edited are the files the user has changed that this program has something newer for. They stay as they are.
	Edited() []string
	// Keep takes them off that list until there is something newer again.
	Keep() error
}

// mine are files of the user that a new version leaves as they are.
type mine struct {
	Edited []string `json:"edited"` // of the plugin and the skills
	Texts  []string `json:"texts"`  // whose built-in one has changed since
}

// renew brings what setup installed up to date after an update, and then looks at the files of the user now and then.
func (s *Server) renew(ctx context.Context) {
	s.renewing.Store(true)
	if s.Installed != nil {
		s.setting.Lock()
		err := s.Installed.Renew(ctx)
		s.setting.Unlock()
		if err != nil && ctx.Err() == nil {
			log.Printf("[WARN] renew the plugin and the skills: %v", err)
		}
	}
	s.renewing.Store(false)
	ticker := time.NewTicker(mineEvery)
	defer ticker.Stop()
	for {
		if err := s.origins.Look(); err != nil {
			log.Printf("[WARN] keep where the texts of the user come from: %v", err)
		}
		s.lookAtMine()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Server) lookAtMine() {
	s.looking.Lock()
	defer s.looking.Unlock()
	res := mine{Edited: []string{}, Texts: []string{}}
	if s.Installed != nil {
		res.Edited = append(res.Edited, s.Installed.Edited()...)
	}
	drifts := s.origins.Drifts()
	for _, t := range s.origins.Texts() {
		if _, ok := drifts[t.Name]; ok {
			res.Texts = append(res.Texts, t.Name)
		}
	}
	s.mine.Store(&res)
}

// news is what the page shows of a new version.
type news struct{ s *Server }

type newsOf struct {
	updates.State
	Next string `json:"next"` // the version that is on this Mac already and waits until nothing is on its way, "" for none
	mine
}

// Enter lets a request in unless a new version is taking over.
func (n news) Enter() (leave func(), ok bool) { return n.s.gate.leave, n.s.gate.enter() }

// News is what there is to say.
func (n news) News(page string, begun bool) any {
	n.s.gate.says(page, begun)
	res := newsOf{State: n.s.updates.State()}
	res.Edited, res.Texts = []string{}, []string{}
	if next := n.s.next.version.Load(); next != nil {
		res.Next = updates.Release(*next)
	}
	if m := n.s.mine.Load(); m != nil {
		res.mine = *m
	}
	return res
}

// Keep leaves the files of the user as they are and says no more of it.
func (n news) Keep() error {
	if n.s.Installed == nil {
		return nil
	}
	if !n.s.setting.TryLock() {
		return store.RefusedError("Setup is at work. Try again in a moment")
	}
	defer n.s.setting.Unlock()
	if err := n.s.Installed.Keep(); err != nil {
		return err //nolint:wrapcheck // for the user
	}
	n.s.lookAtMine()
	return nil
}

// Install has the new version installed.
func (n news) Install() error {
	return n.s.updates.Install() //nolint:wrapcheck // for the user
}
