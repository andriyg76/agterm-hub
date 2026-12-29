package web

import (
	"context"
	"net/http"

	"github.com/go-pkgz/routegroup"
)

type setupArgs struct {
	Key  string `json:"key"`
	Plan string `json:"plan"`
}

func (s *Server) startRoutes(r *routegroup.Bundle) {
	r.HandleFunc("GET /setup", get(s, func(ctx context.Context, win Window, r *http.Request) (any, error) {
		return win.SetupPlan(ctx, r.URL.Query().Get("key"))
	}))
	r.HandleFunc("POST /setup", post(s, func(ctx context.Context, win Window, a setupArgs) (any, error) {
		return nil, win.RunSetup(ctx, a.Key, a.Plan)
	}))
	r.HandleFunc("POST /pick-folder", post(s, func(ctx context.Context, win Window, _ noArgs) (any, error) {
		folder, err := win.PickFolder(ctx)
		return map[string]string{"folder": folder}, err //nolint:wrapcheck // for the user
	}))
}
