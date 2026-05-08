package usecase

import (
	"context"

	"github.com/sososu-iwia/order-service/internal/domain"
)

type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	GetByID(ctx context.Context, id string) (*domain.Order, error)
	UpdateStatus(ctx context.Context, id string, status string) error
	GetCustomerRevenue(ctx context.Context, customerID string) (int64, int64, error)
}

type PaymentClient interface {
	Authorize(ctx context.Context, orderID string, amount int64) (string, error)
}
