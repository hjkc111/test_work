package main

import (
	"context"
	"fmt"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/emailservice-go/genproto"
	log "github.com/sirupsen/logrus"
)

type EmailServer struct {
	pb.UnimplementedEmailServiceServer
	mailer *Mailer
}

func NewEmailServer(mailer *Mailer) *EmailServer { return &EmailServer{mailer: mailer} }

func (s *EmailServer) SendOrderConfirmation(ctx context.Context, req *pb.SendOrderConfirmationRequest) (*pb.Empty, error) {
	log.WithFields(log.Fields{"email": req.Email, "order_id": req.Order.OrderId}).Info("SendOrderConfirmation")

	// Build email body
	subject := fmt.Sprintf("Order Confirmation - %s", req.Order.OrderId)
	body := buildOrderEmail(req)

	if err := s.mailer.Send(req.Email, subject, body); err != nil {
		log.Errorf("Failed to send email: %v", err)
		return &pb.Empty{}, err
	}

	log.Infof("Order confirmation email sent to %s", req.Email)
	return &pb.Empty{}, nil
}

func buildOrderEmail(req *pb.SendOrderConfirmationRequest) string {
	body := fmt.Sprintf(`
========================================
  Online Boutique - Order Confirmation
========================================

Order ID: %s

Shipping Address:
  %s
  %s, %s %d
  %s

Items:
`, req.Order.OrderId,
		req.Order.ShippingAddress.StreetAddress,
		req.Order.ShippingAddress.City,
		req.Order.ShippingAddress.State,
		req.Order.ShippingAddress.ZipCode,
		req.Order.ShippingAddress.Country)

	for _, item := range req.Order.Items {
		body += fmt.Sprintf("  - %s x%d\n", item.Item.ProductId, item.Item.Quantity)
	}

	body += fmt.Sprintf(`
Tracking ID: %s

Thank you for your order!
========================================
`, req.Order.ShippingTrackingId)

	return body
}
