// Command server runs the Shopfront API.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/shopfront/api/internal/httpapi"
	"github.com/shopfront/api/internal/service"
	"github.com/shopfront/api/internal/store"
)

func main() {
	db := store.NewMemory()
	store.Seed(db)
	services := service.New(db)

	addr := ":8080"
	if v := os.Getenv("ADDR"); v != "" {
		addr = v
	}
	log.Printf("shopfront api listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, httpapi.NewRouter(services)))
}
