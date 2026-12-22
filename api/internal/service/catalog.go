package service

import (
	"sort"

	"github.com/shopfront/api/internal/domain"
	"github.com/shopfront/api/internal/store"
)

type Catalog struct {
	db store.Store
}

func (c *Catalog) List() ([]domain.Product, error) {
	products, err := c.db.Products()
	if err != nil {
		return nil, err
	}
	sort.Slice(products, func(i, j int) bool { return products[i].ID < products[j].ID })
	return products, nil
}

func (c *Catalog) Get(id string) (domain.Product, error) {
	return c.db.Product(id)
}

func (c *Catalog) Create(p domain.Product) error {
	if p.ID == "" || p.Name == "" || p.PriceCents <= 0 {
		return domain.ErrInvalid
	}
	return c.db.SaveProduct(p)
}

func (c *Catalog) Promotions() ([]domain.Promotion, error) {
	return c.db.Promotions()
}

// Recommendations returns the products most worth showing next to the given one.
func (c *Catalog) Recommendations(productID string) ([]domain.Product, error) {
	all, err := c.List()
	if err != nil {
		return nil, err
	}
	out := make([]domain.Product, 0, len(all))
	for _, p := range all {
		if p.ID != productID && p.Stock > 0 {
			out = append(out, p)
		}
	}
	return out, nil
}
