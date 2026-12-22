package service

import (
	"time"

	"github.com/shopfront/api/internal/domain"
	"github.com/shopfront/api/internal/store"
)

type Orders struct {
	db      store.Store
	ids     IDs
	cart    *CartService
	catalog *Catalog
}

// Place turns the user's cart into an order and empties the cart.
func (o *Orders) Place(userID string) (domain.Order, error) {
	cart, err := o.cart.Get(userID)
	if err != nil {
		return domain.Order{}, err
	}
	if len(cart.Items) == 0 {
		return domain.Order{}, domain.ErrInvalid
	}
	var total int64
	for _, it := range cart.Items {
		p, err := o.catalog.Get(it.ProductID)
		if err != nil {
			return domain.Order{}, err
		}
		total += p.PriceCents * int64(it.Quantity)
	}
	order := domain.Order{
		ID:         o.ids.NextID("o"),
		UserID:     userID,
		Items:      cart.Items,
		TotalCents: total,
		Status:     domain.OrderPlaced,
		PlacedAt:   time.Now().UTC(),
	}
	if err := o.db.SaveOrder(order); err != nil {
		return domain.Order{}, err
	}
	return order, o.cart.Clear(userID)
}

func (o *Orders) ForUser(userID string) ([]domain.Order, error) {
	return o.db.Orders(userID)
}

func (o *Orders) Get(userID, id string) (domain.Order, error) {
	order, err := o.db.Order(id)
	if err != nil {
		return domain.Order{}, err
	}
	if order.UserID != userID {
		return domain.Order{}, domain.ErrNotFound
	}
	return order, nil
}

func (o *Orders) All() ([]domain.Order, error) {
	return o.db.AllOrders()
}
