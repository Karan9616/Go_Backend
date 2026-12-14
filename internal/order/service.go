package order

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"
	"fmt"
)

type Repository interface {
	Create(ctx context.Context, o Order) (Order, error)
	ByID(ctx context.Context, orderID string) (Order, error)
}

type Service struct {
	repo Repository
}

func NewServer(repo Repository) *Service {

	return &Service{
		repo: repo,
	}
}

func (s *Service) PlaceOrder(ctx context.Context, req PlaceOrderRequest) (Order, error) {
	if req.CustomerID == "" {
		return Order{}, ErrCustomerRequired
	}
    
	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return Order{}, fmt.Errorf("generate Order form Customer: %w", err)
	}
	newID := hex.EncodeToString(idBytes)
	
	order := Order{
		ID:         newID,
		CustomerID: req.CustomerID,
		Status:     StatusPending,
		CreatedAt:  time.Now().UTC(),
	}

	if _, err := s.repo.Create(ctx, order); err != nil {
		return Order{}, err
	}

	return order, nil
}

func (s *Service) Get(ctx context.Context, id string) (Order, error) {
	order, err := s.repo.ByID(ctx, id)
	if err != nil {
		return Order{}, err
	}

	return order, nil
}

