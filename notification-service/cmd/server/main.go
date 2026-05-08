package main

import (
	"database/sql"
	"fmt"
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
	amqpURL := getEnv("RABBITMQ_URL",          "amqp://guest:guest@localhost:5672/")
	dbDSN   := getEnv("NOTIFICATION_DB_DSN",   "postgres://postgres:postgres@localhost:5432/notification_db?sslmode=disable")

	db, err := connectDB(dbDSN)
	if err != nil {
		log.Fatalf("[NotificationService] DB connection failed: %v", err)
	}
	defer db.Close()

	store := idempotency.NewPostgresStore(db)

	c, err := consumer.NewNotificationConsumer(amqpURL, store)
	if err != nil {
		log.Fatalf("[NotificationService] RabbitMQ connection failed: %v", err)
	}
	defer c.Close()

	// Graceful shutdown: SIGINT / SIGTERM → close the stop channel →
	// consumer loop exits → deferred Close() runs.
	stop := make(chan struct{})
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("[NotificationService] Shutdown signal received")
		close(stop)
	}()

	if err := c.Start(stop); err != nil {
		log.Fatalf("[NotificationService] consumer error: %v", err)
	}

	log.Println("[NotificationService] Exited cleanly.")
}

func connectDB(dsn string) (*sql.DB, error) {
	for i := 1; i <= 10; i++ {
		db, err := sql.Open("postgres", dsn)
		if err == nil {
			if err = db.Ping(); err == nil {
				log.Println("[NotificationService] Connected to Postgres")
				return db, nil
			}
		}
		log.Printf("[NotificationService] Waiting for Postgres… attempt %d/10", i)
		time.Sleep(3 * time.Second)
	}
	return nil, fmt.Errorf("could not connect to postgres after 10 attempts")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
