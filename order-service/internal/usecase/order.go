package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/sososu-iwia/order-service/internal/domain"
)

type OrderUseCase struct {
	repo          OrderRepository
	paymentClient PaymentClient
}

func NewOrderUseCase(repo OrderRepository, paymentClient PaymentClient) *OrderUseCase {
	return &OrderUseCase{
		repo:          repo,
		paymentClient: paymentClient,
	}
}

func (uc *OrderUseCase) CreateOrder(ctx context.Context, customerID, itemName string, amount int64) (*domain.Order, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be greater than 0")
	}

	now := time.Now()

	order := &domain.Order{
		ID:         uuid.New().String(),
		CustomerID: customerID,
		ItemName:   itemName,
		Amount:     amount,
		Status:     domain.StatusPending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := uc.repo.Create(ctx, order); err != nil {
		return nil, err
	}

	_, err := uc.paymentClient.Authorize(ctx, order.ID, order.Amount)
	if err != nil {
		_ = uc.repo.UpdateStatus(ctx, order.ID, string(domain.StatusFailed))
		order.Status = domain.StatusFailed
		order.UpdatedAt = time.Now()
		return order, err
	}

	if err := uc.repo.UpdateStatus(ctx, order.ID, string(domain.StatusPaid)); err != nil {
		return order, err
	}

	order.Status = domain.StatusPaid
	order.UpdatedAt = time.Now()

	return order, nil
}

func (uc *OrderUseCase) GetOrder(ctx context.Context, id string) (*domain.Order, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *OrderUseCase) GetCustomerRevenue(ctx context.Context, customerID string) (int64, int64, error) {
	return uc.repo.GetCustomerRevenue(ctx, customerID)
}

func (uc *OrderUseCase) CancelOrder(ctx context.Context, id string) error {
	order, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if order.Status == domain.StatusPaid {
		return errors.New("cannot cancel paid order")
	}

	return uc.repo.UpdateStatus(ctx, id, string(domain.StatusCancelled))
}
