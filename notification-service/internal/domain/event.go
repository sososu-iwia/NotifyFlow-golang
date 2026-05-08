package domain

// PaymentEvent — событие, которое публикует Payment Service
// и получает Notification Service
type PaymentEvent struct {
	EventID       string `json:"event_id"`       // уникальный ID для идемпотентности
	OrderID       string `json:"order_id"`
	Amount        int64  `json:"amount"`
	CustomerEmail string `json:"customer_email"`
	Status        string `json:"status"`
}
