package messaging

import (
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sososu-iwia/payment-service/internal/domain"
)

const paymentQueue = "payment.completed"

// PaymentEvent — JSON-структура события, которую получит Notification Service
type PaymentEvent struct {
	EventID       string `json:"event_id"` // уникальный ID события (для идемпотентности)
	OrderID       string `json:"order_id"`
	Amount        int64  `json:"amount"`
	CustomerEmail string `json:"customer_email"`
	Status        string `json:"status"`
}

// RabbitMQPublisher — публикует события в RabbitMQ
type RabbitMQPublisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// NewRabbitMQPublisher — подключается и объявляет durable очередь
func NewRabbitMQPublisher(amqpURL string) (*RabbitMQPublisher, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	// Объявляем ту же очередь что и consumer — durable (переживёт рестарт брокера)
	_, err = ch.QueueDeclare(
		paymentQueue,
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	return &RabbitMQPublisher{conn: conn, channel: ch}, nil
}

// PublishPaymentCompleted публикует событие ПОСЛЕ успешного коммита в БД
func (p *RabbitMQPublisher) PublishPaymentCompleted(payment *domain.Payment, customerEmail string) error {
	event := PaymentEvent{
		EventID: uuid.New().String(), // уникальный ID события для идемпотентности
		OrderID: payment.OrderID,
		Amount:  int64(payment.Amount),
		Status:  string(payment.Status),
	}

	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	err = p.channel.Publish(
		"",           // exchange (пустой = default, маршрутизация напрямую в очередь)
		paymentQueue, // routing key = имя очереди
		false,        // mandatory
		false,        // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent, // сообщение переживёт рестарт RabbitMQ
			Timestamp:    time.Now(),
			Body:         body,
		},
	)
	if err != nil {
		return err
	}

	log.Printf("[Payment] Событие опубликовано: order_id=%s event_id=%s", payment.OrderID, event.EventID)
	return nil
}

// Close закрывает соединение (Graceful Shutdown)
func (p *RabbitMQPublisher) Close() {
	log.Println("[Payment] Закрываем соединение с RabbitMQ...")
	if p.channel != nil {
		p.channel.Close()
	}
	if p.conn != nil {
		p.conn.Close()
	}
}
