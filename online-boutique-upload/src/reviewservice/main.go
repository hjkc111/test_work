package main

import (
	"fmt"
	"net"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/reviewservice/genproto"
	log "github.com/sirupsen/logrus"
)

func main() {
	log.SetFormatter(&log.JSONFormatter{})
	log.SetOutput(os.Stdout)

	port := os.Getenv("PORT")
	if port == "" { port = "50056" }
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" { dbPath = "/data/reviews.db" }

	store, err := NewReviewStore(dbPath)
	if err != nil { log.Fatalf("DB init failed: %v", err) }
	defer store.Close()

	lis, _ := net.Listen("tcp", fmt.Sprintf(":%s", port))
	srv := grpc.NewServer()
	pb.RegisterReviewServiceServer(srv, NewReviewServer(store))

	hs := health.NewServer()
	grpc_health_v1.RegisterHealthServer(srv, hs)
	hs.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	reflection.Register(srv)

	log.Infof("ReviewService starting on port %s", port)
	srv.Serve(lis)
}
