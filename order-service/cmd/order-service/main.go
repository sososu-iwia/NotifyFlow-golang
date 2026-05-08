package main

import (
	"log"
	"net"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"

	pb "github.com/ekosik7/ap2-generated/order"
	"github.com/sososu-iwia/order-service/internal/database"
	"github.com/sososu-iwia/order-service/internal/repository"
	transportgrpc "github.com/sososu-iwia/order-service/internal/transport/grpc"
	transporthttp "github.com/sososu-iwia/order-service/internal/transport/http"
	"github.com/sososu-iwia/order-service/internal/usecase"
)

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@postgres:5432/orders_db?sslmode=disable"
	}

	if err := database.CreateDatabaseIfNotExists("orders_db"); err != nil {
		log.Fatal("Failed to create orders_db:", err)
	}

	db, err := database.NewDB(dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := database.InitSchema(db); err != nil {
		log.Fatal("Failed to initialize schema:", err)
	}

	orderRepo := repository.NewOrderRepo(db)

	paymentClient, err := transporthttp.NewPaymentClient()
	if err != nil {
		log.Fatal("Failed to connect to Payment gRPC:", err)
	}

	orderUseCase := usecase.NewOrderUseCase(orderRepo, paymentClient)

	go func() {
		lis, err := net.Listen("tcp", ":50052")
		if err != nil {
			log.Fatal("Failed to listen order gRPC:", err)
		}
		grpcServer := grpc.NewServer()
		pb.RegisterOrderServiceServer(grpcServer, transportgrpc.NewOrderGRPCServer(orderRepo))
		log.Println("Order gRPC stream server running on :50052")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal("Order gRPC serve error:", err)
		}
	}()

	orderHandler := transporthttp.NewOrderHandler(orderUseCase)
	r := gin.Default()
	r.POST("/orders", orderHandler.CreateOrder)
	r.GET("/orders/revenue", orderHandler.GetCustomerRevenue)
	r.GET("/orders/:id", orderHandler.GetOrder)
	r.PATCH("/orders/:id/cancel", orderHandler.CancelOrder)

	log.Println("Order REST server running on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to run server:", err)
	}
}
