package order

import (
	"ECommerce_APP/internal/product"
	"ECommerce_APP/internal/user"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

type Repository interface {
	Create(ctx context.Context, o Order) (Order, error)
	ByID(ctx context.Context, orderID string) (Order, error)
	GetAllOrders(ctx context.Context) ([]Order, error)
}

type Service struct {
	repo      Repository
	products  product.Repository
	customers interface {
		ByID(context.Context, string) (user.User, error)
	}
}

func NewServer(repo Repository, products product.Repository, customers interface {
	ByID(context.Context, string) (user.User, error)
}) *Service {

	return &Service{
		repo:      repo,
		products:  products,
		customers: customers,
	}
}

func (s *Service) PlaceOrder(ctx context.Context, req PlaceOrderRequest) (Order, error) {
	if req.CustomerID == "" {
		return Order{}, ErrCustomerRequired
	}
	if _, err := s.customers.ByID(ctx, req.CustomerID); err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return Order{}, fmt.Errorf("%w: %s", ErrCustomerNotFound, req.CustomerID)
		}
		return Order{}, fmt.Errorf("look up customer: %w", err)
	}

	items := make([]OrderItem, 0, len(req.Items))
	for _, value := range req.Items {
		if value.Quantity <= 0 {
			return Order{}, fmt.Errorf("%w: %q", ErrInvalidQuantity, value.ProductID)
		}
		p, err := s.products.ByID(ctx, value.ProductID)
		if err != nil {
			if errors.Is(err, product.ErrNotFound) {
				return Order{}, fmt.Errorf("%q: %w", value.ProductID, ErrProductNotFound)
			}
			return Order{}, fmt.Errorf("look up product %q: %w", value.ProductID, err)
		}
		items = append(items, OrderItem{
			ProductID: value.ProductID,
			Quantity:  value.Quantity,
			UnitPrice: p.Price,
		})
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
		Items:      items,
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

func (s *Service) GetAllOrders(ctx context.Context) ([]Order, error) {
	return s.repo.GetAllOrders(ctx)
}
