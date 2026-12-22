// Package domain holds the types every layer of the API shares.
package domain

import (
	"errors"
	"time"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrInvalid      = errors.New("invalid request")
)

type Product struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	PriceCents  int64  `json:"priceCents"`
	Stock       int    `json:"stock"`
}

type CartItem struct {
	ID        string `json:"id"`
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type Cart struct {
	UserID string     `json:"userId"`
	Items  []CartItem `json:"items"`
}

type OrderStatus string

const (
	OrderPlaced  OrderStatus = "placed"
	OrderShipped OrderStatus = "shipped"
)

type Order struct {
	ID         string      `json:"id"`
	UserID     string      `json:"userId"`
	Items      []CartItem  `json:"items"`
	TotalCents int64       `json:"totalCents"`
	Status     OrderStatus `json:"status"`
	PlacedAt   time.Time   `json:"placedAt"`
}

type Account struct {
	UserID string `json:"userId"`
	Email  string `json:"email"`
	Name   string `json:"name"`
	Phone  string `json:"phone"`
}

type Device struct {
	UserID   string `json:"userId"`
	Token    string `json:"token"`
	Platform string `json:"platform"`
}

type Promotion struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Discount int    `json:"discountPercent"`
}

type Session struct {
	Token  string `json:"token"`
	UserID string `json:"userId"`
}
