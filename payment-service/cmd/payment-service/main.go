package main

import (
	"context"
	"database/sql"
	"fmt"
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

	db, err := connectDB(dbDSN)
	if err != nil {
		log.Fatalf("[PaymentService] DB connection failed: %v", err)
	}
	defer db.Close()

	publisher, err := messaging.NewRabbitMQPublisher(amqpURL)
	if err != nil {
		log.Fatalf("[PaymentService] RabbitMQ connection failed: %v", err)
	}
	defer publisher.Close()

	repo := repository.NewPostgresPaymentRepository(db)
	uc := usecase.NewPaymentUseCase(repo, publisher)
	grpcHandler := handler.NewPaymentGRPCHandler(uc)

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("[PaymentService] listen failed: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(loggingInterceptor),
	)

	paymentpb.RegisterPaymentServiceServer(grpcServer, grpcHandler)

	go func() {
		log.Printf("[PaymentService] gRPC listening on :%s", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("[PaymentService] gRPC serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[PaymentService] Shutting down gracefully...")
	grpcServer.GracefulStop()
	log.Println("[PaymentService] Stopped.")
}

func loggingInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	h grpc.UnaryHandler,
) (interface{}, error) {
	start := time.Now()
	resp, err := h(ctx, req)
	log.Printf("[PaymentService] %s — %s — err=%v", info.FullMethod, time.Since(start), err)
	return resp, err
}

func connectDB(dsn string) (*sql.DB, error) {
	for i := 1; i <= 10; i++ {
		db, err := sql.Open("postgres", dsn)
		if err == nil {
			if err = db.Ping(); err == nil {
				log.Println("[PaymentService] Connected to Postgres")
				return db, nil
			}
			_ = db.Close()
		}

		log.Printf("[PaymentService] Waiting for Postgres... attempt %d/10", i)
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
