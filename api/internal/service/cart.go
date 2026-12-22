package service

import (
	"github.com/shopfront/api/internal/domain"
	"github.com/shopfront/api/internal/store"
)

type CartService struct {
	db      store.Store
	ids     IDs
	catalog *Catalog
}

func (s *CartService) Get(userID string) (domain.Cart, error) {
	return s.db.Cart(userID)
}

func (s *CartService) Add(userID, productID string, quantity int) (domain.Cart, error) {
	if quantity <= 0 {
		return domain.Cart{}, domain.ErrInvalid
	}
	if _, err := s.catalog.Get(productID); err != nil {
		return domain.Cart{}, err
	}
	cart, err := s.db.Cart(userID)
	if err != nil {
		return domain.Cart{}, err
	}
	cart.Items = append(cart.Items, domain.CartItem{ID: s.ids.NextID("ci"), ProductID: productID, Quantity: quantity})
	return cart, s.db.SaveCart(cart)
}

func (s *CartService) Remove(userID, itemID string) (domain.Cart, error) {
	cart, err := s.db.Cart(userID)
	if err != nil {
		return domain.Cart{}, err
	}
	kept := cart.Items[:0]
	for _, it := range cart.Items {
		if it.ID != itemID {
			kept = append(kept, it)
		}
	}
	cart.Items = kept
	return cart, s.db.SaveCart(cart)
}

func (s *CartService) Clear(userID string) error {
	return s.db.SaveCart(domain.Cart{UserID: userID})
}
