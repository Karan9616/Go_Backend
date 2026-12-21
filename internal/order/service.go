package order

import (
	"ECommerce_APP/internal/product"
	"context"
	"crypto/rand"
	"encoding/hex"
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

func (s *Service) PlaceOrder(ctx context.Context, customerID string, req PlaceOrderRequest) (Order, error) {
	if customerID == "" {
		return Order{}, ErrCustomerRequired
	}
    
	//here i will be checking that when user Places an Order , The order Item list has only the existing Products in the ProductList
	for _,value := range req.Items {
		
		if _,err := s.products.ByID(ctx,value.ProductID);err != nil{
			return Order{}, fmt.Errorf(" %q  %w", value.ProductID, ErrProductNotFound )
		}
	}
	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return Order{}, fmt.Errorf("generate Order form Customer: %w", err)
	}
	newID := hex.EncodeToString(idBytes)
	
	order := Order{
		ID:         newID,
		CustomerID: customerID,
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

func (s *Service) GetAllOrders(ctx context.Context) ([]Order, error) {
	return s.repo.GetAllOrders(ctx)
}

