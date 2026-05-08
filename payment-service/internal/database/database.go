package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

func CreateDatabaseIfNotExists(dbname string) error {
	adminDSN := "postgres://postgres:postgres@postgres:5432/postgres?sslmode=disable"
	db, err := sql.Open("postgres", adminDSN)
	if err != nil {
		return err
	}
	defer db.Close()

	var exists int
	checkSQL := fmt.Sprintf("SELECT 1 FROM pg_database WHERE datname = '%s'", dbname)
	err = db.QueryRow(checkSQL).Scan(&exists)

	if err == sql.ErrNoRows {
		createSQL := fmt.Sprintf("CREATE DATABASE %s", dbname)
		_, err := db.Exec(createSQL)
		if err != nil {
			return err
		}
		log.Printf("[DB] Created database: %s", dbname)
	}
	return nil
}

func NewDB(dsn string) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 1; i <= 10; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil {
			if err = db.Ping(); err == nil {
				log.Println("[DB] Connected to Postgres")
				return db, nil
			}
		}
		log.Printf("[DB] Waiting for Postgres... attempt %d/10", i)
		time.Sleep(3 * time.Second)
	}
	return nil, fmt.Errorf("could not connect to postgres after 10 attempts: %w", err)
}

func InitSchema(db *sql.DB) error {
	createPaymentsTable := `
	CREATE TABLE IF NOT EXISTS payments (
		id             VARCHAR(36) PRIMARY KEY,
		order_id       VARCHAR(36) NOT NULL,
		transaction_id VARCHAR(36) NOT NULL,
		amount         BIGINT      NOT NULL,
		status         VARCHAR(50) NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_payments_order_id ON payments(order_id);
	CREATE INDEX IF NOT EXISTS idx_payments_status   ON payments(status);`

	_, err := db.Exec(createPaymentsTable)
	return err
}
