package http

import (
	"context"

	"github.com/sososu-iwia/order-service/internal/domain"
)

type OrderUseCase interface {
	CreateOrder(ctx context.Context, customerID, itemName string, amount int64) (*domain.Order, error)
	GetOrder(ctx context.Context, id string) (*domain.Order, error)
	CancelOrder(ctx context.Context, id string) error
	GetCustomerRevenue(ctx context.Context, customerID string) (totalAmount int64, ordersCount int64, err error)
}

type PaymentClient interface {
	Authorize(ctx context.Context, orderID string, amount int64) (string, error)
}
