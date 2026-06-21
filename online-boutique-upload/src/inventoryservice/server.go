package main

import (
	"context"
	"fmt"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/inventoryservice/genproto"
	log "github.com/sirupsen/logrus"
)

type InventoryServer struct {
	pb.UnimplementedInventoryServiceServer
	store *InventoryStore
}

func NewInventoryServer(store *InventoryStore) *InventoryServer {
	return &InventoryServer{store: store}
}

func (s *InventoryServer) GetStock(ctx context.Context, req *pb.GetStockRequest) (*pb.GetStockResponse, error) {
	log.WithField("product_id", req.ProductId).Info("GetStock request")

	if req.ProductId == "" {
		return nil, fmt.Errorf("product_id is required")
	}

	avail, reserved := s.store.GetStock(req.ProductId)
	return &pb.GetStockResponse{
		ProductId: req.ProductId,
		Available: int32(avail),
		Reserved:  int32(reserved),
	}, nil
}

func (s *InventoryServer) ReserveStock(ctx context.Context, req *pb.ReserveStockRequest) (*pb.ReserveStockResponse, error) {
	log.WithField("product_id", req.ProductId).WithField("quantity", req.Quantity).Info("ReserveStock request")

	if req.ProductId == "" || req.Quantity <= 0 {
		return &pb.ReserveStockResponse{Success: false, Message: "Invalid request"}, nil
	}

	ok, msg := s.store.ReserveStock(req.ProductId, int(req.Quantity))
	return &pb.ReserveStockResponse{Success: ok, Message: msg}, nil
}

func (s *InventoryServer) ReleaseStock(ctx context.Context, req *pb.ReleaseStockRequest) (*pb.ReleaseStockResponse, error) {
	log.WithField("product_id", req.ProductId).WithField("quantity", req.Quantity).Info("ReleaseStock request")

	if req.ProductId == "" || req.Quantity <= 0 {
		return &pb.ReleaseStockResponse{Success: false}, nil
	}

	ok := s.store.ReleaseStock(req.ProductId, int(req.Quantity))
	return &pb.ReleaseStockResponse{Success: ok}, nil
}

func (s *InventoryServer) ListStock(ctx context.Context, req *pb.ListStockRequest) (*pb.ListStockResponse, error) {
	log.Info("ListStock request")

	all := s.store.ListAllStock()
	var items []*pb.StockItem
	for _, v := range all {
		// Filter by requested product IDs if specified
		if len(req.ProductIds) > 0 {
			found := false
			for _, pid := range req.ProductIds {
				if pid == v.ProductID {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		items = append(items, &pb.StockItem{
			ProductId: v.ProductID,
			Available: int32(v.Available),
			Reserved:  int32(v.Reserved),
		})
	}
	return &pb.ListStockResponse{Items: items}, nil
}
