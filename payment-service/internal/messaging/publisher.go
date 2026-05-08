package messaging

import "github.com/sososu-iwia/payment-service/internal/domain"

// EventPublisher — интерфейс для публикации событий.
// Usecase зависит от этого интерфейса, а не от конкретного RabbitMQ.
// Это соответствует принципу Dependency Inversion.
type EventPublisher interface {
	PublishPaymentCompleted(payment *domain.Payment, customerEmail string) error
	Close()
}
