package handler

import (
	"context"
	"log"

	paymentpb "github.com/sososu-iwia/grpc-contracts-artifacts/payment"
	"github.com/sososu-iwia/payment-service/internal/usecase"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PaymentGRPCHandler struct {
	paymentpb.UnimplementedPaymentServiceServer
	uc *usecase.PaymentUseCase
}

func NewPaymentGRPCHandler(uc *usecase.PaymentUseCase) *PaymentGRPCHandler {
	return &PaymentGRPCHandler{uc: uc}
}

func (h *PaymentGRPCHandler) ProcessPayment(
	ctx context.Context,
	req *paymentpb.PaymentRequest,
) (*paymentpb.PaymentResponse, error) {

	log.Printf("[PaymentService] gRPC ProcessPayment order=%s amount=%d",
		req.OrderId, req.Amount)

	if req.OrderId == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}
	if req.Amount <= 0 {
		return nil, status.Error(codes.InvalidArgument, "amount must be positive")
	}

	customerEmail := "unknown@example.com"

	payment, err := h.uc.ProcessPayment(ctx, req.OrderId, req.Amount, customerEmail)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "processing failed: %v", err)
	}

	return &paymentpb.PaymentResponse{
		TransactionId: payment.TransactionID,
		Status:        string(payment.Status),
	}, nil
}
