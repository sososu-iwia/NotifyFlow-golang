package messaging

import (
	"encoding/json"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sososu-iwia/notification-service/internal/domain"
	"github.com/sososu-iwia/notification-service/internal/usecase"
)

const (
	QueueName    = "payment.completed"
	ExchangeName = ""
)

// RabbitMQConsumer слушает очередь RabbitMQ
type RabbitMQConsumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	uc      *usecase.NotificationUseCase
}

// NewRabbitMQConsumer — подключается к RabbitMQ и объявляет durable очередь
func NewRabbitMQConsumer(amqpURL string, uc *usecase.NotificationUseCase) (*RabbitMQConsumer, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	// Объявляем очередь как durable — переживёт перезапуск брокера.
	// Аргументы должны совпадать с тем, что объявляет publisher.
	_, err = ch.QueueDeclare(
		QueueName, // имя очереди
		true,      // durable — сохраняется при рестарте RabbitMQ
		false,     // auto-delete
		false,     // exclusive
		false,     // no-wait
		nil,
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	// Prefetch = 1: берём одно сообщение за раз.
	// Не берём следующее пока не ACK текущее — честная балансировка нагрузки.
	if err := ch.Qos(1, 0, false); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	return &RabbitMQConsumer{conn: conn, channel: ch, uc: uc}, nil
}

// Start начинает слушать очередь в бесконечном цикле
func (c *RabbitMQConsumer) Start() error {
	// autoAck = false — РУЧНОЕ подтверждение (главное требование задания!)
	// Сообщение не удаляется из очереди пока мы явно не вызовем msg.Ack()
	msgs, err := c.channel.Consume(
		QueueName,
		"",    // consumer tag
		false, // autoAck = false (РУЧНОЙ ACK)
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,
	)
	if err != nil {
		return err
	}

	log.Printf("[Notification] Waiting for messages on queue '%s'...", QueueName)

	// Обрабатываем сообщения в бесконечном цикле
	for msg := range msgs {
		c.handleMessage(msg)
	}

	return nil
}

// handleMessage десериализует и обрабатывает одно сообщение
func (c *RabbitMQConsumer) handleMessage(msg amqp.Delivery) {
	var event domain.PaymentEvent

	if err := json.Unmarshal(msg.Body, &event); err != nil {
		log.Printf("[Notification] ERROR: не удалось десериализовать сообщение: %v", err)
		// Nack без requeue — сообщение выбрасываем (битое, retry не поможет)
		msg.Nack(false, false)
		return
	}

	// Передаём в usecase — там проверяется идемпотентность
	processed := c.uc.ProcessEvent(event)
	if !processed {
		// Дубликат — всё равно ACK, чтобы убрать из очереди
		msg.Ack(false)
		return
	}

	// --- РУЧНОЙ ACK после успешной обработки ---
	// Сообщение подтверждается ТОЛЬКО если уведомление успешно отправлено.
	// Если сервис упадёт ДО этой строки — брокер повторно доставит сообщение.
	if err := msg.Ack(false); err != nil {
		log.Printf("[Notification] ERROR: не удалось ack сообщение: %v", err)
	}
}

// Close закрывает соединения (Graceful Shutdown)
func (c *RabbitMQConsumer) Close() {
	log.Println("[Notification] Закрываем соединение с RabbitMQ...")
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}
