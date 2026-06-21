package main

import (
	"context"
	"fmt"
	"time"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/notificationservice/genproto"
	log "github.com/sirupsen/logrus"
)

type NotifServer struct {
	pb.UnimplementedNotificationServiceServer
	store *NotifStore
}

func NewNotifServer(store *NotifStore) *NotifServer { return &NotifServer{store: store} }

func (s *NotifServer) SendNotification(ctx context.Context, req *pb.SendNotificationRequest) (*pb.SendNotificationResponse, error) {
	log.WithFields(log.Fields{"user_id": req.UserId, "type": req.Type}).Info("SendNotification")

	id, err := s.store.Insert(req.UserId, req.Type, req.Title, req.Message, req.OrderId)
	if err != nil {
		return &pb.SendNotificationResponse{Success: false}, err
	}
	return &pb.SendNotificationResponse{NotificationId: id, Success: true}, nil
}

func (s *NotifServer) ListNotifications(ctx context.Context, req *pb.ListNotificationsRequest) (*pb.ListNotificationsResponse, error) {
	page, size := int(req.Page), int(req.PageSize)
	if page < 1 { page = 1 }
	if size < 1 || size > 50 { size = 20 }

	items, total, _ := s.store.List(req.UserId, page, size)
	return &pb.ListNotificationsResponse{Notifications: items, Total: int32(total)}, nil
}

func (s *NotifServer) MarkAsRead(ctx context.Context, req *pb.MarkAsReadRequest) (*pb.Empty, error) {
	s.store.MarkRead(req.NotificationId)
	return &pb.Empty{}, nil
}

func generateNotifID() string {
	b := make([]byte, 6)
	for i := range b { b[i] = byte(int(time.Now().UnixNano()%256) + i*7) }
	return fmt.Sprintf("NOTIF-%x", b)
}
