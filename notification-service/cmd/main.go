package main

import (
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	"github.com/sososu-iwia/notification-service/internal/consumer"
	"github.com/sososu-iwia/notification-service/internal/idempotency"
)

func main() {
	amqpURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	dbDSN := getEnv("NOTIFICATION_DB_DSN", "postgres://postgres:postgres@localhost:5432/notification_db?sslmode=disable")

	// Connect to DB for idempotency store
	db, err := connectDB(dbDSN)
	if err != nil {
		log.Fatalf("[NotificationService] Failed to connect to DB: %v", err)
	}
	defer db.Close()

	store := idempotency.NewPostgresStore(db)

	// Create consumer
	c, err := consumer.NewNotificationConsumer(amqpURL, store)
	if err != nil {
		log.Fatalf("[NotificationService] Failed to create consumer: %v", err)
	}
	defer c.Close()

	// Graceful shutdown via os/signal
	stop := make(chan struct{})
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("[NotificationService] Shutdown signal received")
		close(stop)
	}()

	if err := c.Start(stop); err != nil {
		log.Fatalf("[NotificationService] Consumer error: %v", err)
	}

	log.Println("[NotificationService] Exited cleanly.")
}

func connectDB(dsn string) (*sql.DB, error) {
	var db *sql.DB
	var err error
	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil {
			if pingErr := db.Ping(); pingErr == nil {
				log.Println("[NotificationService] Connected to DB")
				return db, nil
			}
		}
		log.Printf("[NotificationService] Waiting for DB... attempt %d/10", i+1)
		time.Sleep(3 * time.Second)
	}
	return nil, err
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
