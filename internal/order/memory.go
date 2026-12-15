package order

import (
	"context"
	"sync"
)

type MemoryRepository struct {
	mu    sync.RWMutex
	orders map[string]Order
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{orders: make(map[string]Order)}
}

func (r *MemoryRepository) Create(_ context.Context, o Order) (Order ,error ){
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[o.ID] = o
	return o,nil

}
func (r *MemoryRepository) ByID(_ context.Context, id string) (Order , error ){

	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.orders[id]
	if !ok {
		return Order{}, ErrNotFound
	}
	return o, nil
}

func (r *MemoryRepository) GetAllOrders(_ context.Context) ([]Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	orders := make([]Order, 0, len(r.orders))
	for _, o := range r.orders {
		orders = append(orders, o)
	}
	return orders, nil
}