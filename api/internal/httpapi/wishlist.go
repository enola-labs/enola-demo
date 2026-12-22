package httpapi

import (
	"net/http"
	"sync"

	"github.com/go-chi/chi/v5"

	"github.com/shopfront/api/internal/domain"
)

// wishlistHandler keeps each user's wishlist in memory, like the rest of the demo.
type wishlistHandler struct {
	mu    sync.Mutex
	lists map[string][]domain.Product
}

func mountWishlist(r chi.Router) {
	h := &wishlistHandler{lists: map[string][]domain.Product{}}
	r.Get("/wishlist", h.get)
}

func (h *wishlistHandler) get(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	list := h.lists[userID(r)]
	h.mu.Unlock()
	if list == nil {
		list = []domain.Product{}
	}
	writeJSON(w, http.StatusOK, list)
}
