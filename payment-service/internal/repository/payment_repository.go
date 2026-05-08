package repository

import (
	"database/sql"

	"github.com/sososu-iwia/payment-service/internal/domain"
)

type PaymentRepository interface {
	Save(p *domain.Payment) error
}

type postgresPaymentRepository struct {
	db *sql.DB
}

func NewPostgresPaymentRepository(db *sql.DB) PaymentRepository {
	return &postgresPaymentRepository{db: db}
}

func (r *postgresPaymentRepository) Save(p *domain.Payment) error {
	_, err := r.db.Exec(
		`INSERT INTO payments (id, order_id, customer_email, amount, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		p.ID, p.OrderID, p.CustomerEmail, p.Amount, string(p.Status), p.CreatedAt,
	)
	return err
}
