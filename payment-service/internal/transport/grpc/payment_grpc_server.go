package grpc

import (
	"context"
	"log"
	"time"

	pb "github.com/ekosik7/ap2-generated/payment"
	"github.com/sososu-iwia/payment-service/internal/usecase"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PaymentGRPCServer struct {
	pb.UnimplementedPaymentServiceServer
	useCase *usecase.PaymentUseCase
}

func NewPaymentGRPCServer(uc *usecase.PaymentUseCase) *PaymentGRPCServer {
	return &PaymentGRPCServer{useCase: uc}
}

func (s *PaymentGRPCServer) ProcessPayment(ctx context.Context, req *pb.PaymentRequest) (*pb.PaymentResponse, error) {
	log.Printf("[gRPC] ProcessPayment called: order_id=%s amount=%d", req.OrderId, req.Amount)
	start := time.Now()

	customerEmail := "unknown@example.com"

	payment, err := s.useCase.ProcessPayment(ctx, req.OrderId, req.Amount, customerEmail)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "payment processing failed: %v", err)
	}

	log.Printf("[gRPC] ProcessPayment done in %v", time.Since(start))

	return &pb.PaymentResponse{
		TransactionId: payment.TransactionID,
		Status:        string(payment.Status),
		CreatedAt:     timestamppb.New(payment.CreatedAt),
	}, nil
}
