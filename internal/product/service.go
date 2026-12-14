package product

import (
	"context"
)

type Repository interface {
	Create(context.Context, Product) error
	ByID(context.Context, string) (Product, error)
	Get(context.Context) ([]Product, error)
}

type Service struct {
	repo Repository
}

func NewServer(repo Repository) *Service {

	return &Service{
		repo: repo,
	}
}

func (s *Service) GetProductByID(ctx context.Context, id string) (Product, error) {
	product, err := s.repo.ByID(ctx, id)
	if err != nil {
		return Product{}, err
	}

	return product, nil
}

func (s *Service) GetAllProducts(ctx context.Context) ([]Product, error) {
	return s.repo.Get(ctx)
}
