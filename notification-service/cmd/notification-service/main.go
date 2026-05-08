package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/sososu-iwia/notification-service/internal/messaging"
	"github.com/sososu-iwia/notification-service/internal/usecase"
)

func main() {
	// Берём URL брокера из переменной окружения (задаётся в docker-compose)
	amqpURL := os.Getenv("RABBITMQ_URL")
	if amqpURL == "" {
		amqpURL = "amqp://guest:guest@localhost:5672/"
	}

	log.Println("[Notification] Сервис запускается...")

	// Создаём usecase с idempotency-хранилищем (in-memory)
	notificationUC := usecase.NewNotificationUseCase()

	// Подключаемся к RabbitMQ и создаём consumer
	consumer, err := messaging.NewRabbitMQConsumer(amqpURL, notificationUC)
	if err != nil {
		log.Fatalf("[Notification] Не удалось подключиться к RabbitMQ: %v", err)
	}

	// --- GRACEFUL SHUTDOWN ---
	// Ловим сигналы завершения (Ctrl+C или docker stop)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Запускаем consumer в отдельной горутине
	go func() {
		if err := consumer.Start(); err != nil {
			log.Printf("[Notification] Consumer остановлен: %v", err)
		}
	}()

	// Ждём сигнала завершения
	<-quit
	log.Println("[Notification] Получен сигнал завершения...")

	// Закрываем соединения корректно
	consumer.Close()
	log.Println("[Notification] Сервис остановлен.")
}
