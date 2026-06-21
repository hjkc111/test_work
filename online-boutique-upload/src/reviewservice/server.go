package main

import (
	"context"
	"fmt"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/reviewservice/genproto"
	log "github.com/sirupsen/logrus"
)

type ReviewServer struct {
	pb.UnimplementedReviewServiceServer
	store *ReviewStore
}

func NewReviewServer(store *ReviewStore) *ReviewServer { return &ReviewServer{store: store} }

func (s *ReviewServer) CreateReview(ctx context.Context, req *pb.CreateReviewRequest) (*pb.Review, error) {
	log.WithFields(log.Fields{"user_id": req.UserId, "product_id": req.ProductId, "rating": req.Rating}).Info("CreateReview")
	if req.Rating < 1 || req.Rating > 5 {
		return nil, fmt.Errorf("rating must be 1-5")
	}
	if req.Content == "" {
		return nil, fmt.Errorf("content is required")
	}
	r, err := s.store.Create(req.UserId, req.ProductId, int(req.Rating), req.Content)
	if err != nil { return nil, err }
	return r, nil
}

func (s *ReviewServer) ListReviews(ctx context.Context, req *pb.ListReviewsRequest) (*pb.ListReviewsResponse, error) {
	page, size := int(req.Page), int(req.PageSize)
	if page < 1 { page = 1 }
	if size < 1 || size > 50 { size = 20 }
	reviews, total, _ := s.store.List(req.ProductId, page, size)
	return &pb.ListReviewsResponse{Reviews: reviews, Total: int32(total)}, nil
}

func (s *ReviewServer) GetAverageRating(ctx context.Context, req *pb.GetRatingRequest) (*pb.RatingResponse, error) {
	avg, count := s.store.GetRating(req.ProductId)
	return &pb.RatingResponse{ProductId: req.ProductId, AverageRating: avg, ReviewCount: int32(count)}, nil
}

func (s *ReviewServer) DeleteReview(ctx context.Context, req *pb.DeleteReviewRequest) (*pb.Empty, error) {
	s.store.Delete(req.ReviewId, req.UserId)
	return &pb.Empty{}, nil
}
