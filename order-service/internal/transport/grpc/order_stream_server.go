package grpc

import (
	"log"

	pb "github.com/ekosik7/ap2-generated/order"
	"github.com/sososu-iwia/order-service/internal/repository"
)

type OrderGRPCServer struct {
	pb.UnimplementedOrderServiceServer
	repo *repository.OrderRepo
}

func NewOrderGRPCServer(repo *repository.OrderRepo) *OrderGRPCServer {
	return &OrderGRPCServer{repo: repo}
}

func (s *OrderGRPCServer) SubscribeToOrderUpdates(req *pb.OrderRequest, stream pb.OrderService_SubscribeToOrderUpdatesServer) error {
	log.Printf("[gRPC Stream] Subscribe to order: %s", req.OrderId)

	ch := make(chan string, 10)
	go s.repo.WatchStatus(stream.Context(), req.OrderId, ch)

	for {
		select {
		case <-stream.Context().Done():
			return nil
		case status := <-ch:
			if err := stream.Send(&pb.OrderStatusUpdate{
				OrderId: req.OrderId,
				Status:  status,
			}); err != nil {
				return err
			}
		}
	}
}
