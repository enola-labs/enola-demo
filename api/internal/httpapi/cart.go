package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/shopfront/api/internal/service"
)

type cartHandler struct {
	cart *service.CartService
}

func mountCart(r chi.Router, cart *service.CartService) {
	h := cartHandler{cart: cart}
	r.Route("/cart", func(r chi.Router) {
		r.Get("/", h.get)
		r.Post("/items", h.add)
		r.Delete("/items/{itemID}", h.remove)
	})
}

func (h cartHandler) get(w http.ResponseWriter, r *http.Request) {
	cart, err := h.cart.Get(userID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

func (h cartHandler) add(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ProductID string `json:"productId"`
		Quantity  int    `json:"quantity"`
	}
	if err := decode(r, &body); err != nil {
		writeError(w, err)
		return
	}
	cart, err := h.cart.Add(userID(r), body.ProductID, body.Quantity)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

func (h cartHandler) remove(w http.ResponseWriter, r *http.Request) {
	cart, err := h.cart.Remove(userID(r), chi.URLParam(r, "itemID"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cart)
}
