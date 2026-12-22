// Package store is the persistence layer. The in-memory implementation stands in
// for a database so the demo runs without one.
package store

import (
	"fmt"
	"sync"

	"github.com/shopfront/api/internal/domain"
)

type Store interface {
	Products() ([]domain.Product, error)
	Product(id string) (domain.Product, error)
	SaveProduct(p domain.Product) error

	Cart(userID string) (domain.Cart, error)
	SaveCart(c domain.Cart) error

	Orders(userID string) ([]domain.Order, error)
	AllOrders() ([]domain.Order, error)
	Order(id string) (domain.Order, error)
	SaveOrder(o domain.Order) error

	Account(userID string) (domain.Account, error)
	AccountByEmail(email string) (domain.Account, error)
	SaveAccount(a domain.Account) error

	SaveDevice(d domain.Device) error
	Promotions() ([]domain.Promotion, error)
}

type Memory struct {
	mu         sync.RWMutex
	products   map[string]domain.Product
	carts      map[string]domain.Cart
	orders     map[string]domain.Order
	accounts   map[string]domain.Account
	devices    map[string]domain.Device
	promotions []domain.Promotion
	seq        int
}

func NewMemory() *Memory {
	return &Memory{
		products: map[string]domain.Product{},
		carts:    map[string]domain.Cart{},
		orders:   map[string]domain.Order{},
		accounts: map[string]domain.Account{},
		devices:  map[string]domain.Device{},
	}
}

// NextID returns a new identifier with the given prefix.
func (m *Memory) NextID(prefix string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	return fmt.Sprintf("%s_%d", prefix, m.seq)
}

func (m *Memory) Products() ([]domain.Product, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Product, 0, len(m.products))
	for _, p := range m.products {
		out = append(out, p)
	}
	return out, nil
}

func (m *Memory) Product(id string) (domain.Product, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.products[id]
	if !ok {
		return domain.Product{}, domain.ErrNotFound
	}
	return p, nil
}

func (m *Memory) SaveProduct(p domain.Product) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.products[p.ID] = p
	return nil
}

func (m *Memory) Cart(userID string) (domain.Cart, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.carts[userID]
	if !ok {
		return domain.Cart{UserID: userID}, nil
	}
	return c, nil
}

func (m *Memory) SaveCart(c domain.Cart) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.carts[c.UserID] = c
	return nil
}

func (m *Memory) Orders(userID string) ([]domain.Order, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.Order
	for _, o := range m.orders {
		if o.UserID == userID {
			out = append(out, o)
		}
	}
	return out, nil
}

func (m *Memory) AllOrders() ([]domain.Order, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Order, 0, len(m.orders))
	for _, o := range m.orders {
		out = append(out, o)
	}
	return out, nil
}

func (m *Memory) Order(id string) (domain.Order, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	o, ok := m.orders[id]
	if !ok {
		return domain.Order{}, domain.ErrNotFound
	}
	return o, nil
}

func (m *Memory) SaveOrder(o domain.Order) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.orders[o.ID] = o
	return nil
}

func (m *Memory) Account(userID string) (domain.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.accounts[userID]
	if !ok {
		return domain.Account{}, domain.ErrNotFound
	}
	return a, nil
}

func (m *Memory) AccountByEmail(email string) (domain.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, a := range m.accounts {
		if a.Email == email {
			return a, nil
		}
	}
	return domain.Account{}, domain.ErrNotFound
}

func (m *Memory) SaveAccount(a domain.Account) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.accounts[a.UserID] = a
	return nil
}

func (m *Memory) SaveDevice(d domain.Device) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.devices[d.Token] = d
	return nil
}

func (m *Memory) Promotions() ([]domain.Promotion, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]domain.Promotion(nil), m.promotions...), nil
}

// Seed fills the store with a small catalogue and one customer.
func Seed(m *Memory) {
	for _, p := range []domain.Product{
		{ID: "p_1", Name: "Espresso beans", Description: "1 kg, dark roast", PriceCents: 2490, Stock: 40},
		{ID: "p_2", Name: "Pour-over kettle", Description: "Gooseneck, 1 l", PriceCents: 5900, Stock: 12},
		{ID: "p_3", Name: "Ceramic mug", Description: "350 ml", PriceCents: 1450, Stock: 80},
	} {
		_ = m.SaveProduct(p)
	}
	_ = m.SaveAccount(domain.Account{UserID: "u_1", Email: "ada@example.com", Name: "Ada", Phone: "+49 30 000000"})
	m.promotions = []domain.Promotion{{ID: "promo_1", Title: "Winter roast", Discount: 15}}
}
