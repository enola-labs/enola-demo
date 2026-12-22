package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/shopfront/api/internal/domain"
	"github.com/shopfront/api/internal/service"
)

// mountAdmin serves the back-office pages of the web app.
func mountAdmin(r chi.Router, catalog *service.Catalog, orders *service.Orders) {
	r.Route("/admin", func(r chi.Router) {
		r.Get("/orders", func(w http.ResponseWriter, req *http.Request) {
			all, err := orders.All()
			if err != nil {
				writeError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, all)
		})
		r.Post("/products", func(w http.ResponseWriter, req *http.Request) {
			var p domain.Product
			if err := decode(req, &p); err != nil {
				writeError(w, err)
				return
			}
			if err := catalog.Create(p); err != nil {
				writeError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, p)
		})
	})
}
