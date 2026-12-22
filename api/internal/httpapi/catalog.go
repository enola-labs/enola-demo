package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/shopfront/api/internal/service"
)

type catalogHandler struct {
	catalog *service.Catalog
}

func mountCatalog(r chi.Router, catalog *service.Catalog) {
	h := catalogHandler{catalog: catalog}
	r.Get("/products", h.list)
	r.Get("/products/{productID}", h.get)
	r.Get("/products/{productID}/recommendations", h.recommendations)
	r.Get("/promotions", h.promotions)
}

func (h catalogHandler) list(w http.ResponseWriter, r *http.Request) {
	products, err := h.catalog.List()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, products)
}

func (h catalogHandler) get(w http.ResponseWriter, r *http.Request) {
	p, err := h.catalog.Get(chi.URLParam(r, "productID"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h catalogHandler) recommendations(w http.ResponseWriter, r *http.Request) {
	products, err := h.catalog.Recommendations(chi.URLParam(r, "productID"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, products)
}

func (h catalogHandler) promotions(w http.ResponseWriter, r *http.Request) {
	promos, err := h.catalog.Promotions()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, promos)
}
