package main

import (
	"context"
	"fmt"
	"time"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/orderhistoryservice/genproto"
	log "github.com/sirupsen/logrus"
)

// OrderServer implements the OrderHistoryService gRPC server.
type OrderServer struct {
	pb.UnimplementedOrderHistoryServiceServer
	store *OrderStore
}

func NewOrderServer(store *OrderStore) *OrderServer {
	return &OrderServer{store: store}
}

// CreateOrder records a new order in the history.
func (s *OrderServer) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	log.WithField("user_id", req.UserId).Info("CreateOrder request")

	if req.UserId == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	if req.Order == nil {
		return nil, fmt.Errorf("order is required")
	}

	orderID := req.Order.OrderId
	if orderID == "" {
		orderID = generateOrderID()
	}

	// Ensure the order has the correct ID
	req.Order.OrderId = orderID

	if err := s.store.CreateOrder(req.UserId, req.Order); err != nil {
		log.Errorf("Failed to create order: %v", err)
		return nil, fmt.Errorf("failed to create order: %v", err)
	}

	log.WithField("order_id", orderID).Info("Order created successfully")
	return &pb.CreateOrderResponse{
		OrderId: orderID,
	}, nil
}

// ListOrders returns a paginated list of orders for a user.
func (s *OrderServer) ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	log.WithField("user_id", req.UserId).Info("ListOrders request")

	if req.UserId == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}

	orders, total, err := s.store.ListOrders(req.UserId, int(page), int(pageSize))
	if err != nil {
		log.Errorf("Failed to list orders: %v", err)
		return nil, fmt.Errorf("failed to list orders: %v", err)
	}

	return &pb.ListOrdersResponse{
		Orders: orders,
		Total:  int32(total),
	}, nil
}

// GetOrder returns a single order by ID.
func (s *OrderServer) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.OrderResult, error) {
	log.WithField("order_id", req.OrderId).Info("GetOrder request")

	if req.OrderId == "" {
		return nil, fmt.Errorf("order_id is required")
	}

	order, err := s.store.GetOrder(req.OrderId)
	if err != nil {
		return nil, fmt.Errorf("order not found: %v", err)
	}

	return order, nil
}

// CancelOrder cancels an order if it's in PLACED status.
func (s *OrderServer) CancelOrder(ctx context.Context, req *pb.CancelOrderRequest) (*pb.CancelOrderResponse, error) {
	log.WithField("order_id", req.OrderId).Info("CancelOrder request")

	if req.OrderId == "" {
		return &pb.CancelOrderResponse{Success: false, Message: "order_id is required"}, nil
	}

	if err := s.store.CancelOrder(req.OrderId, req.UserId); err != nil {
		return &pb.CancelOrderResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.CancelOrderResponse{
		Success: true,
		Message: "Order cancelled successfully",
	}, nil
}

func generateOrderID() string {
	b := make([]byte, 8)
	for i := range b {
		b[i] = byte(int(time.Now().UnixNano()%256) + i*13)
	}
	return fmt.Sprintf("ORD-%x", b)
}
