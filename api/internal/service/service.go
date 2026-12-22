// Package service holds the business rules. Handlers call it; it calls the store.
package service

import "github.com/shopfront/api/internal/store"

// IDs hands out new identifiers.
type IDs interface {
	NextID(prefix string) string
}

type Services struct {
	Catalog  *Catalog
	Cart     *CartService
	Orders   *Orders
	Accounts *Accounts
	Devices  *Devices
	Auth     *Auth
}

// Backend is what the services need from persistence.
type Backend interface {
	store.Store
	IDs
}

func New(db Backend) *Services {
	catalog := &Catalog{db: db}
	cart := &CartService{db: db, ids: db, catalog: catalog}
	return &Services{
		Catalog:  catalog,
		Cart:     cart,
		Orders:   &Orders{db: db, ids: db, cart: cart, catalog: catalog},
		Accounts: &Accounts{db: db},
		Devices:  &Devices{db: db},
		Auth:     &Auth{db: db, ids: db, sessions: map[string]string{}},
	}
}
