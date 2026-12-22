package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/shopfront/api/internal/service"
)

type ordersHandler struct {
	orders *service.Orders
}

func mountOrders(r chi.Router, orders *service.Orders) {
	h := ordersHandler{orders: orders}
	r.Get("/orders", h.list)
	r.Post("/orders", h.place)
	r.Get("/orders/{orderID}", h.get)
}

func (h ordersHandler) list(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orders.ForUser(userID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

func (h ordersHandler) place(w http.ResponseWriter, r *http.Request) {
	order, err := h.orders.Place(userID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

func (h ordersHandler) get(w http.ResponseWriter, r *http.Request) {
	order, err := h.orders.Get(userID(r), chi.URLParam(r, "orderID"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}
