package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/sososu-iwia/order-service/internal/domain"
)

type MockOrderRepo struct {
	mu     sync.RWMutex
	orders map[string]*domain.Order
}

func NewMockOrderRepo() *MockOrderRepo {
	return &MockOrderRepo{
		orders: make(map[string]*domain.Order),
	}
}

func (r *MockOrderRepo) Create(ctx context.Context, order *domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[order.ID] = order
	return nil
}

func (r *MockOrderRepo) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	order, ok := r.orders[id]
	if !ok {
		return nil, errors.New("order not found")
	}
	return order, nil
}

func (r *MockOrderRepo) UpdateStatus(ctx context.Context, id, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	order, ok := r.orders[id]
	if !ok {
		return errors.New("order not found")
	}
	order.Status = domain.OrderStatus(status)
	return nil
}

func (r *MockOrderRepo) GetCustomerRevenue(ctx context.Context, customerID string) (int64, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var total, count int64
	for _, o := range r.orders {
		if o.CustomerID == customerID && o.Status == domain.StatusPaid {
			total += o.Amount
			count++
		}
	}
	return total, count, nil
}
