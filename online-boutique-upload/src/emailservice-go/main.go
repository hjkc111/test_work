package main

import (
	"fmt"
	"net"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/emailservice-go/genproto"
	log "github.com/sirupsen/logrus"
)

func main() {
	log.SetFormatter(&log.JSONFormatter{})
	log.SetOutput(os.Stdout)

	port := os.Getenv("PORT")
	if port == "" { port = "8080" }

	smtpHost := os.Getenv("SMTP_HOST")
	if smtpHost == "" { smtpHost = "smtp.163.com" }
	smtpPort := os.Getenv("SMTP_PORT")
	if smtpPort == "" { smtpPort = "465" }
	smtpUser := os.Getenv("SMTP_USER")
	smtpPass := os.Getenv("SMTP_PASS")
	recipient := os.Getenv("RECIPIENT_EMAIL")

	mailer := NewMailer(smtpHost, smtpPort, smtpUser, smtpPass, recipient)
	log.Infof("SMTP configured: %s:%s -> %s", smtpHost, smtpPort, recipient)

	lis, _ := net.Listen("tcp", fmt.Sprintf(":%s", port))
	srv := grpc.NewServer()
	emailServer := NewEmailServer(mailer)
	pb.RegisterEmailServiceServer(srv, emailServer)

	hs := health.NewServer()
	grpc_health_v1.RegisterHealthServer(srv, hs)
	hs.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	reflection.Register(srv)

	log.Infof("EmailService (Go) starting on port %s", port)
	srv.Serve(lis)
}
