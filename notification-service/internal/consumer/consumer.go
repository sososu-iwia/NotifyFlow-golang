package consumer

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sososu-iwia/notification-service/internal/idempotency"
)

const (
	mainQueue  = "payment.completed"
	dlxName    = "payment.dlx"
	dlqName    = "payment.dead-letter"
	maxRetries = 3
)

// PaymentEvent mirrors the domain.PaymentEvent published by the payment-service.
type PaymentEvent struct {
	EventID       string    `json:"event_id"`
	OrderID       string    `json:"order_id"`
	Amount        float64   `json:"amount"`
	CustomerEmail string    `json:"customer_email"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// NotificationConsumer listens on the payment.completed queue and logs a
// simulated email notification for every successfully processed event.
type NotificationConsumer struct {
	conn  *amqp.Connection
	ch    *amqp.Channel
	store idempotency.Store
}

// NewNotificationConsumer dials RabbitMQ (with retries) and declares the full
// queue topology.  It shares the same topology constants as the publisher so
// both sides always agree on queue arguments.
func NewNotificationConsumer(amqpURL string, store idempotency.Store) (*NotificationConsumer, error) {
	conn, err := dialWithRetry(amqpURL)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("open channel: %w", err)
	}

	if err := declareTopology(ch); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	// Process one message at a time so a slow handler doesn't starve other
	// consumers and we can control the retry / DLQ flow precisely.
	if err := ch.Qos(1, 0, false); err != nil {
		return nil, fmt.Errorf("set QoS: %w", err)
	}

	log.Printf("[NotificationService] Connected to RabbitMQ, listening on %q", mainQueue)
	return &NotificationConsumer{conn: conn, ch: ch, store: store}, nil
}

// Start begins consuming messages.  It blocks until the stop channel is closed
// or the AMQP channel is closed by the broker.
func (c *NotificationConsumer) Start(stop <-chan struct{}) error {
	// autoAck = false — we MUST manually ACK every message.
	msgs, err := c.ch.Consume(mainQueue, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("start consume: %w", err)
	}

	log.Println("[NotificationService] Waiting for messages…")

	for {
		select {
		case <-stop:
			log.Println("[NotificationService] Stop signal — exiting consumer loop")
			return nil

		case msg, ok := <-msgs:
			if !ok {
				log.Println("[NotificationService] Delivery channel closed")
				return nil
			}
			c.handle(msg)
		}
	}
}

// handle contains the full message-processing pipeline:
//  1. Parse JSON
//  2. Idempotency check
//  3. Retry / DLQ guard
//  4. Business logic (simulated email)
//  5. Persist idempotency record
//  6. Manual ACK
func (c *NotificationConsumer) handle(msg amqp.Delivery) {
	// Step 1 — parse
	var event PaymentEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		log.Printf("[NotificationService] ERROR unparseable message: %v — rejecting to DLQ", err)
		// Reject without requeue → message goes to DLQ immediately
		_ = msg.Nack(false, false)
		return
	}

	// Step 2 — idempotency check
	if c.store.IsProcessed(event.EventID) {
		log.Printf("[NotificationService] DUPLICATE event_id=%s order=%s — skipping",
			event.EventID, event.OrderID)
		// ACK so the duplicate is removed from the queue
		_ = msg.Ack(false)
		return
	}

	// Step 3 — respect max-retry count carried in the x-death header
	if retries := xDeathCount(msg); retries >= maxRetries {
		log.Printf("[NotificationService] event_id=%s exceeded %d retries — moving to DLQ",
			event.EventID, maxRetries)
		_ = msg.Nack(false, false)
		return
	}

	// Step 4 — business logic: simulate sending an email notification
	if err := sendEmail(event); err != nil {
		log.Printf("[NotificationService] sendEmail failed for event_id=%s: %v — requeuing",
			event.EventID, err)
		// Nack with requeue=true so the broker retries later
		_ = msg.Nack(false, true)
		return
	}

	// Step 5 — record event_id so duplicate deliveries are skipped next time
	if err := c.store.MarkProcessed(event.EventID); err != nil {
		log.Printf("[NotificationService] WARNING: MarkProcessed failed for event_id=%s: %v",
			event.EventID, err)
		// Still continue — the notification was already sent.  Failing to persist
		// here means a future duplicate could be processed twice, which is
		// acceptable in this demo.
	}

	// Step 6 — manual ACK: only reached after successful processing
	_ = msg.Ack(false)
}

// sendEmail simulates sending an email.  In production this would call an
// SMTP server or a service like SendGrid / SES.
func sendEmail(e PaymentEvent) error {
	log.Printf("[Notification] Sent email to %s for Order #%s. Amount: $%.2f",
		e.CustomerEmail, e.OrderID, e.Amount)
	return nil
}

// xDeathCount reads the x-death header that RabbitMQ appends when a message is
// dead-lettered and returns the cumulative retry count.
func xDeathCount(msg amqp.Delivery) int {
	if msg.Headers == nil {
		return 0
	}
	raw, ok := msg.Headers["x-death"]
	if !ok {
		return 0
	}
	list, ok := raw.([]interface{})
	if !ok || len(list) == 0 {
		return 0
	}
	entry, ok := list[0].(amqp.Table)
	if !ok {
		return 0
	}
	count, _ := entry["count"].(int64)
	return int(count)
}

// Close releases the AMQP channel and connection cleanly.
func (c *NotificationConsumer) Close() {
	if c.ch != nil {
		c.ch.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
	log.Println("[NotificationService] RabbitMQ connection closed")
}

// ── helpers ──────────────────────────────────────────────────────────────────

func dialWithRetry(amqpURL string) (*amqp.Connection, error) {
	for i := 1; i <= 10; i++ {
		conn, err := amqp.Dial(amqpURL)
		if err == nil {
			return conn, nil
		}
		log.Printf("[NotificationService] Waiting for RabbitMQ… attempt %d/10", i)
		time.Sleep(3 * time.Second)
	}
	return nil, fmt.Errorf("could not connect to RabbitMQ after 10 attempts")
}

// declareTopology must be identical to the publisher's topology so both sides
// agree on queue arguments (durable, DLX, etc.).
func declareTopology(ch *amqp.Channel) error {
	if err := ch.ExchangeDeclare(dlxName, "direct", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare DLX: %w", err)
	}
	if _, err := ch.QueueDeclare(dlqName, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare DLQ: %w", err)
	}
	if err := ch.QueueBind(dlqName, dlqName, dlxName, false, nil); err != nil {
		return fmt.Errorf("bind DLQ: %w", err)
	}
	args := amqp.Table{
		"x-dead-letter-exchange":    dlxName,
		"x-dead-letter-routing-key": dlqName,
	}
	if _, err := ch.QueueDeclare(mainQueue, true, false, false, false, args); err != nil {
		return fmt.Errorf("declare main queue: %w", err)
	}
	return nil
}
