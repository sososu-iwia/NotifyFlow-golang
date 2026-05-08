package domain

import "time"

type PaymentStatus string

const (
	PaymentSuccess PaymentStatus = "SUCCESS"
	PaymentFailed  PaymentStatus = "FAILED"

	StatusAuthorized = "Authorized"
	StatusDeclined   = "Declined"
)

type Payment struct {
	ID            string
	OrderID       string
	TransactionID string
	CustomerEmail string
	Amount        float64
	Status        PaymentStatus
	CreatedAt     time.Time
}

type PaymentEvent struct {
	EventID       string        `json:"event_id"`
	OrderID       string        `json:"order_id"`
	Amount        float64       `json:"amount"`
	CustomerEmail string        `json:"customer_email"`
	Status        PaymentStatus `json:"status"`
	CreatedAt     time.Time     `json:"created_at"`
}
