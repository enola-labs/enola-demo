package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/shopfront/api/internal/domain"
	"github.com/shopfront/api/internal/service"
)

func mountAccount(r chi.Router, accounts *service.Accounts, devices *service.Devices) {
	r.Get("/account", func(w http.ResponseWriter, req *http.Request) {
		acct, err := accounts.Get(userID(req))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, acct)
	})
	r.Put("/account", func(w http.ResponseWriter, req *http.Request) {
		var body domain.Account
		if err := decode(req, &body); err != nil {
			writeError(w, err)
			return
		}
		acct, err := accounts.Update(userID(req), body)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, acct)
	})
	r.Post("/devices", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Token    string `json:"token"`
			Platform string `json:"platform"`
		}
		if err := decode(req, &body); err != nil {
			writeError(w, err)
			return
		}
		if err := devices.Register(userID(req), body.Token, body.Platform); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
