package http

import (
	"context"

	"github.com/sososu-iwia/payment-service/internal/domain"
)

type PaymentUseCase interface {
	ProcessPayment(ctx context.Context, orderID string, amount int64, customerEmail string) (*domain.Payment, error)
	GetPaymentByOrderID(ctx context.Context, orderID string) (*domain.Payment, error)
}
