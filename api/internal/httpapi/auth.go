package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/shopfront/api/internal/service"
)

func mountAuth(r chi.Router, auth *service.Auth) {
	r.Post("/auth/login", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Email string `json:"email"`
		}
		if err := decode(req, &body); err != nil {
			writeError(w, err)
			return
		}
		session, err := auth.Login(body.Email)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, session)
	})
}
