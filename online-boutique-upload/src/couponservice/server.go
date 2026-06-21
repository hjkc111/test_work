package main

import (
	"context"
	"fmt"
	"time"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/couponservice/genproto"
	log "github.com/sirupsen/logrus"
)

type CouponServer struct {
	pb.UnimplementedCouponServiceServer
	store *CouponStore
}

func NewCouponServer(s *CouponStore) *CouponServer { return &CouponServer{store: s} }

func (s *CouponServer) ValidateCoupon(ctx context.Context, req *pb.ValidateCouponRequest) (*pb.ValidateCouponResponse, error) {
	log.WithField("code", req.Code).Info("ValidateCoupon")
	c, err := s.store.Get(req.Code)
	if err != nil {
		return &pb.ValidateCouponResponse{Valid: false, Message: "Invalid coupon code"}, nil
	}
	if !c.Active || (c.MaxUses > 0 && c.UsedCount >= c.MaxUses) {
		return &pb.ValidateCouponResponse{Valid: false, Message: "Coupon expired or used up"}, nil
	}
	if c.ExpiresAt > 0 && time.Now().Unix() > c.ExpiresAt {
		return &pb.ValidateCouponResponse{Valid: false, Message: "Coupon has expired"}, nil
	}
	orderTotal := float64(req.OrderTotal.Units) + float64(req.OrderTotal.Nanos)/1e9
	if c.MinOrder > 0 && orderTotal < c.MinOrder {
		return &pb.ValidateCouponResponse{Valid: false, Message: fmt.Sprintf("Minimum order $%.2f required", c.MinOrder)}, nil
	}

	discount := calcDiscount(c, orderTotal)
	return &pb.ValidateCouponResponse{
		Valid: true, Message: "Valid coupon!",
		Coupon: &pb.CouponInfo{Code: c.Code, Type: c.Type, Value: c.Value, Active: c.Active, UsedCount: int32(c.UsedCount), MaxUses: int32(c.MaxUses), ExpiresAt: c.ExpiresAt, MinOrder: c.MinOrder},
		DiscountAmount: toMoney(discount),
	}, nil
}

func (s *CouponServer) ApplyCoupon(ctx context.Context, req *pb.ApplyCouponRequest) (*pb.ApplyCouponResponse, error) {
	log.WithField("code", req.Code).Info("ApplyCoupon")
	c, err := s.store.Get(req.Code)
	if err != nil || !c.Active {
		return &pb.ApplyCouponResponse{Success: false, Message: "Invalid coupon"}, nil
	}
	if err := s.store.IncrementUse(req.Code); err != nil {
		return &pb.ApplyCouponResponse{Success: false, Message: "Failed to apply"}, nil
	}
	return &pb.ApplyCouponResponse{
		Success: true, Message: "Coupon applied!",
		CouponType: c.Type, DiscountAmount: toMoney(c.Value),
	}, nil
}

func (s *CouponServer) CreateCoupon(ctx context.Context, req *pb.CreateCouponRequest) (*pb.CouponInfo, error) {
	c, err := s.store.Create(req.Code, req.Type, req.Value, int(req.MaxUses), req.ExpiresAt, req.MinOrder)
	if err != nil { return nil, err }
	return &pb.CouponInfo{Code: c.Code, Type: c.Type, Value: c.Value, Active: c.Active, MaxUses: int32(c.MaxUses), UsedCount: 0, ExpiresAt: c.ExpiresAt, MinOrder: c.MinOrder}, nil
}

func (s *CouponServer) ListCoupons(ctx context.Context, req *pb.ListCouponsRequest) (*pb.ListCouponsResponse, error) {
	p, s2 := int(req.Page), int(req.PageSize)
	if p < 1 { p = 1 }
	if s2 < 1 { s2 = 50 }
	items, total, _ := s.store.List(p, s2)
	var out []*pb.CouponInfo
	for _, c := range items {
		out = append(out, &pb.CouponInfo{Code: c.Code, Type: c.Type, Value: c.Value, Active: c.Active, UsedCount: int32(c.UsedCount), MaxUses: int32(c.MaxUses), ExpiresAt: c.ExpiresAt, MinOrder: c.MinOrder})
	}
	return &pb.ListCouponsResponse{Coupons: out, Total: int32(total)}, nil
}

func calcDiscount(c *Coupon, orderTotal float64) float64 {
	switch c.Type {
	case "PERCENTAGE":
		return orderTotal * c.Value / 100.0
	case "FIXED":
		if c.Value > orderTotal { return orderTotal }
		return c.Value
	case "FREE_SHIPPING":
		return 0 // handled separately
	}
	return 0
}

func toMoney(amount float64) *pb.Money {
	units := int64(amount)
	nanos := int32((amount - float64(units)) * 1e9)
	return &pb.Money{CurrencyCode: "USD", Units: units, Nanos: nanos}
}
