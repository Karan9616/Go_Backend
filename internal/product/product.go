package product

import (
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("Product not found")
)

type Product struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Price     int       `json:"price"`
	Stock     int       `json:"stock"`
	CreatedAt time.Time `json:"created_at"`
}
