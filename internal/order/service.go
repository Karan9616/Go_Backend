package order

import (
	"ECommerce_APP/internal/product"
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
	repo Repository
	products product.Repository
}

func NewServer(repo Repository,products product.Repository) *Service {

	return &Service{
		repo: repo,
		products: products ,
	}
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



func (s *Service) PlaceOrder(
    ctx context.Context,
    customerID string,
    req PlaceOrderRequest,
) (Order, error) {

    if customerID == "" {
        return Order{}, ErrCustomerRequired
    }

    if len(req.Items) == 0 {
        return Order{}, errors.New(
            "order must contain at least one item",
        )
    }

    orderItems := make([]OrderItem, 0, len(req.Items))

    var total int64

    for _, input := range req.Items {

        if input.Quantity <= 0 {
            return Order{}, errors.New(
                "quantity must be greater than zero",
            )
        }

        product, err := s.products.ByID(
            ctx,
            input.ProductID,
        )

        if err != nil {
            return Order{}, fmt.Errorf(
                "product %s: %w",
                input.ProductID,
                ErrProductNotFound,
            )
        }

        lineTotal := int64(product.Price) *
            int64(input.Quantity)

        total += lineTotal

        orderItems = append(
            orderItems,
            OrderItem{
                ProductID: input.ProductID,
                Quantity:  input.Quantity,
                UnitPrice: int64(product.Price),
            },
        )
    }

    idBytes := make([]byte, 16)

    if _, err := rand.Read(idBytes); err != nil {
        return Order{}, err
    }

    newID := hex.EncodeToString(idBytes)

    newOrder := Order{
        ID:          newID,
        CustomerID:  customerID,
        Status:      StatusPending,
        TotalAmount: total,
        Items:       orderItems,
        CreatedAt:   time.Now().UTC(),
    }

    return s.repo.Create(ctx, newOrder)
}
