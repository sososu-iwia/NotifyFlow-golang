package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/sososu-iwia/order-service/internal/domain"
)

type OrderRepo struct {
	db *sql.DB
}

func NewOrderRepo(db *sql.DB) *OrderRepo {
	return &OrderRepo{db: db}
}

func (r *OrderRepo) Create(ctx context.Context, order *domain.Order) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO orders (id, customer_id, item_name, amount, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		order.ID, order.CustomerID, order.ItemName, order.Amount, order.Status, order.CreatedAt,
	)
	return err
}

func (r *OrderRepo) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	order := &domain.Order{}
	row := r.db.QueryRowContext(ctx,
		`SELECT id, customer_id, item_name, amount, status, created_at
		 FROM orders WHERE id = $1`, id,
	)
	err := row.Scan(&order.ID, &order.CustomerID, &order.ItemName, &order.Amount, &order.Status, &order.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}
	return order, nil
}

func (r *OrderRepo) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE orders SET status = $1 WHERE id = $2`, status, id,
	)
	return err
}

func (r *OrderRepo) GetCustomerRevenue(ctx context.Context, customerID string) (totalAmount int64, ordersCount int64, err error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0), COUNT(*)
		 FROM orders WHERE customer_id = $1 AND status = 'Paid'`, customerID,
	)
	err = row.Scan(&totalAmount, &ordersCount)
	return
}

func (r *OrderRepo) WatchStatus(ctx context.Context, orderID string, ch chan<- string) {
	lastStatus := ""
	for {
		select {
		case <-ctx.Done():
			return
		default:
			var currentStatus string
			row := r.db.QueryRowContext(ctx, `SELECT status FROM orders WHERE id = $1`, orderID)
			if err := row.Scan(&currentStatus); err != nil {
				time.Sleep(1 * time.Second)
				continue
			}
			if currentStatus != lastStatus {
				lastStatus = currentStatus
				ch <- currentStatus
			}
			time.Sleep(1 * time.Second)
		}
	}
}
