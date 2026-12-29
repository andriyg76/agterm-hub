package hub

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"time"

	log "github.com/go-pkgz/lgr"

	"github.com/umputun/agterm-hub/app/config"
	"github.com/umputun/agterm-hub/app/updates"
)

const (
	calmLooks  = 5               // looks in a row that have to find the program, or the pages, as they were
	againLooks = 60              // until a program that did not say its version is asked again
	handTime   = time.Minute     // for what began in the very moment of a takeover, such as a session that is being opened
	begunTime  = 2 * time.Minute // a page that was closed says no more that nothing is begun there
)

// ErrNewer says that a newer release is where this program was, and that nothing is on its way. The caller starts it.
var ErrNewer = errors.New("a newer version takes over")

// gate is open while requests that change something can come in.
type gate struct {
	sync.RWMutex
	passed atomic.Int64
	inside atomic.Int64

	mu    sync.Mutex
	begun map[string]time.Time // by page, when it last said that the user is in the middle of something there
}

// enter lets a request in, which then has to call leave. It does not once a newer version takes over.
func (g *gate) enter() bool {
	if !g.TryRLock() {
		return false
	}
	g.passed.Add(1)
	g.inside.Add(1)
	return true
}

func (g *gate) leave() {
	g.passed.Add(1)
	// before the lock, or the one who gets that would still count this one
	g.inside.Add(-1)
	g.RUnlock()
}

// says takes down whether the user has begun something that only the page knows, such as an answer in a card.
func (g *gate) says(page string, begun bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if begun {
		g.begun[page] = time.Now()
	} else {
		delete(g.begun, page)
	}
}

func (g *gate) atPage() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, at := range g.begun {
		if time.Since(at) < begunTime {
			return true
		}
	}
	return false
}

// successor looks at the program on disk for a newer release than the one that runs.
type successor struct {
	Params
	known os.FileInfo // what needs no more looks: a program that is no newer release, such as the running one
	seen  os.FileInfo // another one
	calm  int         // looks since it changed
	again int         // looks until it is asked for its version once more

	passed int64 // the requests until the last look, and the looks since one came
	quiet  int

	version atomic.Pointer[string] // of the newer one, nil without one
}

func sameFile(a, b os.FileInfo) bool {
	return a != nil && b != nil && os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

// look tells whether a newer release is there. It costs one stat while the program stays as it is.
func (s *successor) look(ctx context.Context) bool {
	if updates.Release(s.Version) == "" {
		return false
	}
	now, err := os.Stat(s.Program)
	if err != nil || sameFile(now, s.known) {
		// Homebrew takes the old one away before it puts the new one there
		s.seen = nil
		s.version.Store(nil)
		return false
	}
	if !sameFile(now, s.seen) {
		s.seen, s.calm, s.again = now, 0, 0
		s.version.Store(nil)
		return false
	}
	s.calm++
	s.again--
	if s.version.Load() != nil {
		return true
	}
	// a release is blocked by macOS until Homebrew has marked it as wanted, which comes after the file
	if s.calm < calmLooks || s.again > 0 {
		return false
	}
	version, err := updates.Says(ctx, s.Run, s.Program)
	switch {
	case err != nil:
		log.Printf("[WARN] %v", err)
		s.again = againLooks
		return false
	case !updates.Newer(version, s.Version):
		log.Printf("[INFO] the program at %s is now %s, which does not take over by itself", s.Program, version)
		s.known = now
		return false
	}
	log.Printf("[INFO] %s is there and takes over once nothing is on its way", version)
	s.version.Store(&version)
	return true
}

// rested tells whether no request came in for some looks.
func (s *successor) rested(passed int64) bool {
	s.quiet++
	if passed != s.passed {
		s.passed, s.quiet = passed, 0
	}
	return s.quiet >= calmLooks
}

// handsOver tells whether a newer version can take over now. From then on no request comes in any more.
func (s *Server) handsOver(ctx context.Context) bool {
	rested := s.next.rested(s.gate.passed.Load())
	// Homebrew has the new one in place before macOS lets it run
	if s.updates.Installing() {
		return false
	}
	if !s.next.look(ctx) || !rested || !s.shuts() {
		return false
	}
	// the look can take a while. One that is told to end leaves no other behind
	if s.gate.passed.Load() != s.next.passed || ctx.Err() != nil {
		s.gate.Unlock()
		return false
	}
	return true
}

// shuts lets no more requests in, unless the end of the server would cut something off.
func (s *Server) shuts() bool {
	if s.stays() || !s.gate.TryLock() {
		return false
	}
	// a request that came in since can have begun something
	if s.stays() {
		s.gate.Unlock()
		return false
	}
	return true
}

// stays tells whether the end of the server would cut something off, or leave none: settings with an error, with which
// this one goes on as they were, would keep the next one from starting.
func (s *Server) stays() bool {
	if s.gate.inside.Load() > 0 || s.updates.Installing() || s.renewing.Load() || s.telling.Load() > 0 || s.gate.atPage() {
		return true
	}
	for _, w := range s.all() {
		if w.AtWork() {
			return true
		}
	}
	_, err := config.Load(s.Config.Dir())
	return err != nil
}
