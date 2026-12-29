package web

import (
	"context"

	"github.com/go-pkgz/routegroup"
)

func (s *Server) startRoutes(r *routegroup.Bundle) {
	r.HandleFunc("POST /pick-folder", post(s, func(ctx context.Context, win Window, _ noArgs) (any, error) {
		folder, err := win.PickFolder(ctx)
		return map[string]string{"folder": folder}, err //nolint:wrapcheck // for the user
	}))
}
