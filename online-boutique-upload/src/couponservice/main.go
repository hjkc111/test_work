package main

import (
	"fmt"
	"net"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/couponservice/genproto"
	log "github.com/sirupsen/logrus"
)

func main() {
	log.SetFormatter(&log.JSONFormatter{})
	log.SetOutput(os.Stdout)
	port := os.Getenv("PORT")
	if port == "" { port = "50057" }
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" { dbPath = "/data/coupons.db" }

	store, err := NewCouponStore(dbPath)
	if err != nil { log.Fatalf("DB init: %v", err) }
	defer store.Close()

	lis, _ := net.Listen("tcp", fmt.Sprintf(":%s", port))
	srv := grpc.NewServer()
	pb.RegisterCouponServiceServer(srv, NewCouponServer(store))
	hs := health.NewServer()
	grpc_health_v1.RegisterHealthServer(srv, hs)
	hs.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	reflection.Register(srv)
	log.Infof("CouponService on port %s", port)
	srv.Serve(lis)
}
