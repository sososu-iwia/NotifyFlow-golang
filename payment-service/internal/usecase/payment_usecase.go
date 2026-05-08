package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sososu-iwia/payment-service/internal/domain"
	"github.com/sososu-iwia/payment-service/internal/messaging"
	"github.com/sososu-iwia/payment-service/internal/repository"
)

type PaymentUseCase struct {
	repo      repository.PaymentRepository
	publisher *messaging.RabbitMQPublisher
}

func NewPaymentUseCase(repo repository.PaymentRepository, publisher *messaging.RabbitMQPublisher) *PaymentUseCase {
	return &PaymentUseCase{
		repo:      repo,
		publisher: publisher,
	}
}

func (uc *PaymentUseCase) ProcessPayment(ctx context.Context, orderID string, amount int64, customerEmail string) (*domain.Payment, error) {
	status := domain.PaymentSuccess

	payment := &domain.Payment{
		ID:            uuid.New().String(),
		OrderID:       orderID,
		TransactionID: uuid.New().String(),
		CustomerEmail: customerEmail,
		Amount:        float64(amount),
		Status:        status,
		CreatedAt:     time.Now(),
	}

	if err := uc.repo.Save(payment); err != nil {
		return nil, fmt.Errorf("failed to save payment: %w", err)
	}

	if uc.publisher != nil {
		_ = uc.publisher.PublishPaymentCompleted(payment, customerEmail)
	}

	return payment, nil
}
