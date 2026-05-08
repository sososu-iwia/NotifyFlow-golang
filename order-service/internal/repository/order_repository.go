package repository

import (
	"database/sql"
	"fmt"

	"github.com/sososu-iwia/order-service/internal/domain"
)

type OrderRepository interface {
	Create(order *domain.Order) error
	GetByID(id string) (*domain.Order, error)
	UpdateStatus(id string, status domain.OrderStatus) error
	List() ([]*domain.Order, error)
}

type postgresOrderRepository struct {
	db *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) OrderRepository {
	return &postgresOrderRepository{db: db}
}

func (r *postgresOrderRepository) Create(order *domain.Order) error {
	_, err := r.db.Exec(
		`INSERT INTO orders
		 (id, customer_id, customer_email, item_name, amount, status, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		order.ID, order.CustomerID, order.CustomerEmail,
		order.ItemName, order.Amount, string(order.Status),
		order.CreatedAt, order.UpdatedAt,
	)
	return err
}

func (r *postgresOrderRepository) GetByID(id string) (*domain.Order, error) {
	row := r.db.QueryRow(
		`SELECT id, customer_id, customer_email, item_name, amount, status, created_at, updated_at
		 FROM orders WHERE id = $1`, id,
	)
	o := &domain.Order{}
	var status string
	err := row.Scan(
		&o.ID, &o.CustomerID, &o.CustomerEmail,
		&o.ItemName, &o.Amount, &status,
		&o.CreatedAt, &o.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("order not found: %s", id)
	}
	if err != nil {
		return nil, err
	}
	o.Status = domain.OrderStatus(status)
	return o, nil
}

func (r *postgresOrderRepository) UpdateStatus(id string, status domain.OrderStatus) error {
	res, err := r.db.Exec(
		`UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2`,
		string(status), id,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("order not found: %s", id)
	}
	return nil
}

func (r *postgresOrderRepository) List() ([]*domain.Order, error) {
	rows, err := r.db.Query(
		`SELECT id, customer_id, customer_email, item_name, amount, status, created_at, updated_at
		 FROM orders ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*domain.Order
	for rows.Next() {
		o := &domain.Order{}
		var status string
		if err := rows.Scan(
			&o.ID, &o.CustomerID, &o.CustomerEmail,
			&o.ItemName, &o.Amount, &status,
			&o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		o.Status = domain.OrderStatus(status)
		orders = append(orders, o)
	}
	return orders, nil
}
