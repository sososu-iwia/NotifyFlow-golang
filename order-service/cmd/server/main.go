package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	paymentpb "github.com/sososu-iwia/grpc-contracts-artifacts/payment"
	"github.com/sososu-iwia/order-service/internal/handler"
	"github.com/sososu-iwia/order-service/internal/repository"
	"github.com/sososu-iwia/order-service/internal/usecase"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GRPCPaymentClient struct {
	client paymentpb.PaymentServiceClient
}

func NewGRPCPaymentClient(conn *grpc.ClientConn) *GRPCPaymentClient {
	return &GRPCPaymentClient{
		client: paymentpb.NewPaymentServiceClient(conn),
	}
}

func (c *GRPCPaymentClient) Authorize(ctx context.Context, orderID string, amount int64) (string, error) {
	resp, err := c.client.ProcessPayment(ctx, &paymentpb.PaymentRequest{
		OrderId: orderID,
		Amount:  amount,
	})
	if err != nil {
		return "", err
	}

	return resp.Status, nil
}

func main() {
	dbDSN := getEnv("ORDER_DB_DSN", "postgres://postgres:postgres@localhost:5432/order_db?sslmode=disable")
	paymentAddr := getEnv("PAYMENT_GRPC_ADDR", "localhost:50051")
	port := getEnv("PORT", "8081")

	db, err := connectDB(dbDSN)
	if err != nil {
		log.Fatalf("[OrderService] DB connection failed: %v", err)
	}
	defer db.Close()

	conn, err := grpc.NewClient(
		paymentAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("[OrderService] gRPC client creation failed: %v", err)
	}
	defer conn.Close()

	paymentClient := NewGRPCPaymentClient(conn)

	repo := repository.NewPostgresOrderRepository(db)
	uc := usecase.NewOrderUseCase(repo, paymentClient)
	h := handler.NewOrderHandler(uc)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	h.RegisterRoutes(r)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		log.Printf("[OrderService] HTTP listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[OrderService] server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[OrderService] Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[OrderService] forced shutdown: %v", err)
	}

	log.Println("[OrderService] Stopped.")
}

func connectDB(dsn string) (*sql.DB, error) {
	for i := 1; i <= 10; i++ {
		db, err := sql.Open("postgres", dsn)
		if err == nil {
			if err = db.Ping(); err == nil {
				log.Println("[OrderService] Connected to Postgres")
				return db, nil
			}
			_ = db.Close()
		}

		log.Printf("[OrderService] Waiting for Postgres... attempt %d/10", i)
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
