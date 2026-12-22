// Package httpapi is the delivery layer: routing, request decoding and responses.
package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/shopfront/api/internal/service"
)

// NewRouter serves the public API under /api/v1. Each area registers its own
// routes on the versioned router it is handed.
func NewRouter(s *service.Services) http.Handler {
	r := chi.NewRouter()

	v1 := chi.NewRouter()
	mountAuth(v1, s.Auth)
	v1.Group(func(authed chi.Router) {
		authed.Use(requireUser(s.Auth))
		mountCatalog(authed, s.Catalog)
		mountCart(authed, s.Cart)
		mountOrders(authed, s.Orders)
		mountAccount(authed, s.Accounts, s.Devices)
		mountAdmin(authed, s.Catalog, s.Orders)
		mountWishlist(authed)
	})
	r.Mount("/api/v1", v1)
	return r
}
