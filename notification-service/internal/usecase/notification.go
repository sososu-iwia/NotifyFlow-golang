package usecase

import (
	"fmt"
	"log"
	"sync"

	"github.com/sososu-iwia/notification-service/internal/domain"
)

// NotificationUseCase содержит бизнес-логику отправки уведомлений
type NotificationUseCase struct {
	// processedIDs — in-memory хранилище уже обработанных event_id.
	// Обеспечивает ИДЕМПОТЕНТНОСТЬ: одно и то же событие не обработается дважды.
	mu           sync.Mutex
	processedIDs map[string]bool
}

func NewNotificationUseCase() *NotificationUseCase {
	return &NotificationUseCase{
		processedIDs: make(map[string]bool),
	}
}

// ProcessEvent обрабатывает событие оплаты.
// Возвращает false если событие уже было обработано (дубликат).
func (uc *NotificationUseCase) ProcessEvent(event domain.PaymentEvent) bool {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	// --- ПРОВЕРКА ИДЕМПОТЕНТНОСТИ ---
	// Если event_id уже встречался — это дубликат, пропускаем
	if uc.processedIDs[event.EventID] {
		log.Printf("[Notification] DUPLICATE event_id=%s — пропускаем", event.EventID)
		return false
	}

	// Симулируем отправку email согласно требованию задания
	fmt.Printf("[Notification] Sent email to %s for Order #%s. Amount: $%.2f Status: %s\n",
		event.CustomerEmail,
		event.OrderID,
		float64(event.Amount)/100.0,
		event.Status,
	)

	// Запоминаем event_id как обработанный
	uc.processedIDs[event.EventID] = true
	return true
}
