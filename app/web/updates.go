package web

import (
	"context"
	"net/http"

	"github.com/go-pkgz/routegroup"

	"github.com/umputun/agterm-hub/app/store"
)

//go:generate moq -out mocks/updates.go -pkg mocks -skip-ensure -fmt goimports . Updates

const errNextVersion = store.RefusedError("agterm-hub starts its new version. Try again in a moment")

// Updates are the new versions of the hub.
type Updates interface {
	// Enter lets a request in that changes something. A new version does not take over until its leave was called, and is
	// taking over when it is not ok.
	Enter() (leave func(), ok bool)
	// News is what the page shows of a new version. Begun says that the user is in the middle of something that only this
	// page knows, which the new version waits for too. A window can have more than one page, on another device.
	News(page string, begun bool) any
	// Install has the new version installed, and does not wait for it.
	Install() error
	// Keep ends the note on the files the user has changed, until their built-in ones change again.
	Keep() error
}

// entered holds a new version back while a request does something.
func (s *Server) entered(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			next.ServeHTTP(w, r)
			return
		}
		leave, ok := s.updates.Enter()
		if !ok {
			s.refuse(w, r, errNextVersion)
			return
		}
		defer leave()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) updateRoutes(r *routegroup.Bundle) {
	r.HandleFunc("GET /update", get(s, func(_ context.Context, _ Window, r *http.Request) (any, error) {
		q := r.URL.Query()
		return s.updates.News(q.Get("page"), q.Get("begun") == "1"), nil
	}))
	act := func(do func() error) http.HandlerFunc {
		return post(s, func(context.Context, Window, struct{}) (any, error) {
			if err := do(); err != nil {
				return nil, err
			}
			return done{OK: true}, nil
		})
	}
	r.HandleFunc("POST /update", act(func() error { return s.updates.Install() }))
	r.HandleFunc("POST /update-keep", act(func() error { return s.updates.Keep() }))
}
