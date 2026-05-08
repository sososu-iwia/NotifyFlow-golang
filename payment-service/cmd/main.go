package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	paymentpb "github.com/sososu-iwia/grpc-contracts-artifacts/payment"
	"github.com/sososu-iwia/payment-service/internal/handler"
	"github.com/sososu-iwia/payment-service/internal/messaging"
	"github.com/sososu-iwia/payment-service/internal/repository"
	"github.com/sososu-iwia/payment-service/internal/usecase"
	"google.golang.org/grpc"
)

func main() {
	dbDSN := getEnv("PAYMENT_DB_DSN", "postgres://postgres:postgres@localhost:5432/payment_db?sslmode=disable")
	grpcPort := getEnv("GRPC_PORT", "50051")
	amqpURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")

	// Connect DB
	db, err := connectDB(dbDSN)
	if err != nil {
		log.Fatalf("[PaymentService] Failed to connect to DB: %v", err)
	}
	defer db.Close()

	// Connect RabbitMQ publisher
	publisher, err := messaging.NewRabbitMQPublisher(amqpURL)
	if err != nil {
		log.Fatalf("[PaymentService] Failed to connect to RabbitMQ: %v", err)
	}
	defer publisher.Close()

	repo := repository.NewPostgresPaymentRepository(db)
	uc := usecase.NewPaymentUseCase(repo, publisher)
	grpcHandler := handler.NewPaymentGRPCHandler(uc)

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("[PaymentService] Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(loggingInterceptor),
	)
	paymentpb.RegisterPaymentServiceServer(grpcServer, grpcHandler)

	go func() {
		log.Printf("[PaymentService] gRPC server starting on :%s", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("[PaymentService] gRPC serve error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[PaymentService] Shutting down gracefully...")
	grpcServer.GracefulStop()
	log.Println("[PaymentService] Stopped.")
}

func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	log.Printf("[PaymentService] gRPC method=%s duration=%s err=%v", info.FullMethod, time.Since(start), err)
	return resp, err
}

func connectDB(dsn string) (*sql.DB, error) {
	var db *sql.DB
	var err error
	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil {
			if pingErr := db.Ping(); pingErr == nil {
				log.Println("[PaymentService] Connected to DB")
				return db, nil
			}
		}
		log.Printf("[PaymentService] Waiting for DB... attempt %d/10", i+1)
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
