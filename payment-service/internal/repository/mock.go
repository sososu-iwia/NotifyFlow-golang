package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/sososu-iwia/payment-service/internal/domain"
)

type MockPaymentRepo struct {
	mu       sync.RWMutex
	payments map[string]*domain.Payment
}

func NewMockPaymentRepo() *MockPaymentRepo {
	return &MockPaymentRepo{
		payments: make(map[string]*domain.Payment),
	}
}

func (r *MockPaymentRepo) Create(ctx context.Context, payment *domain.Payment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.payments[payment.ID] = payment
	return nil
}

func (r *MockPaymentRepo) GetByOrderID(ctx context.Context, orderID string) (*domain.Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, p := range r.payments {
		if p.OrderID == orderID {
			return p, nil
		}
	}
	return nil, errors.New("payment not found")
}
