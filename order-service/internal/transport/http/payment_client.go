package http

import (
	"context"
	"fmt"
	"os"

	pb "github.com/ekosik7/ap2-generated/payment"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GRPCPaymentClient struct {
	client pb.PaymentServiceClient
}

func NewPaymentClient() (*GRPCPaymentClient, error) {
	host := os.Getenv("PAYMENT_GRPC_HOST")
	port := os.Getenv("PAYMENT_GRPC_PORT")
	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "50051"
	}

	addr := fmt.Sprintf("%s:%s", host, port)
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &GRPCPaymentClient{client: pb.NewPaymentServiceClient(conn)}, nil
}

func (c *GRPCPaymentClient) Authorize(ctx context.Context, orderID string, amount int64) (string, error) {
	resp, err := c.client.ProcessPayment(ctx, &pb.PaymentRequest{
		OrderId: orderID,
		Amount:  amount,
	})
	if err != nil {
		return "", err
	}
	if resp.Status == "Declined" {
		return "", fmt.Errorf("payment declined")
	}
	return resp.TransactionId, nil
}
