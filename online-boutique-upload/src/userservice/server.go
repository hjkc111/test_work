package main

import (
	"context"
	"fmt"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/userservice/genproto"
	log "github.com/sirupsen/logrus"
)

// UserServer implements the UserService gRPC server.
type UserServer struct {
	pb.UnimplementedUserServiceServer
	store *Store
}

func NewUserServer(store *Store) *UserServer {
	return &UserServer{store: store}
}

// Register creates a new user account.
func (s *UserServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	log.WithField("email", req.Email).Info("Register request")

	// Validate input
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return nil, fmt.Errorf("username, email, and password are required")
	}
	if len(req.Password) < 6 {
		return nil, fmt.Errorf("password must be at least 6 characters")
	}
	if !isValidEmail(req.Email) {
		return nil, fmt.Errorf("invalid email format")
	}

	// Hash password
	hashedPassword, err := HashPassword(req.Password)
	if err != nil {
		log.Errorf("Failed to hash password: %v", err)
		return nil, fmt.Errorf("internal error")
	}

	// Create user in database
	user, err := s.store.CreateUser(req.Username, req.Email, hashedPassword)
	if err != nil {
		log.Errorf("Failed to create user: %v", err)
		return nil, fmt.Errorf("username or email already exists")
	}

	// Generate token
	token, err := GenerateToken()
	if err != nil {
		log.Errorf("Failed to generate token: %v", err)
		return nil, fmt.Errorf("internal error")
	}

	// Store token
	if err := s.store.StoreToken(user.ID, token); err != nil {
		log.Errorf("Failed to store token: %v", err)
		return nil, fmt.Errorf("internal error")
	}

	log.WithField("user_id", user.ID).Info("User registered successfully")
	return &pb.RegisterResponse{
		UserId: user.ID,
		Token:  token,
	}, nil
}

// Login authenticates a user.
func (s *UserServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	log.WithField("email", req.Email).Info("Login request")

	if req.Email == "" || req.Password == "" {
		return &pb.LoginResponse{
			Success: false,
			Message: "Email and password are required",
		}, nil
	}

	// Look up user by email
	user, err := s.store.GetUserByEmail(req.Email)
	if err != nil {
		log.Warnf("Login failed for %s: user not found", req.Email)
		return &pb.LoginResponse{
			Success: false,
			Message: "Invalid email or password",
		}, nil
	}

	// Verify password
	if !CheckPassword(req.Password, user.PasswordHash) {
		log.Warnf("Login failed for %s: wrong password", req.Email)
		return &pb.LoginResponse{
			Success: false,
			Message: "Invalid email or password",
		}, nil
	}

	// Generate new token
	token, err := GenerateToken()
	if err != nil {
		log.Errorf("Failed to generate token: %v", err)
		return nil, fmt.Errorf("internal error")
	}

	if err := s.store.StoreToken(user.ID, token); err != nil {
		log.Errorf("Failed to store token: %v", err)
		return nil, fmt.Errorf("internal error")
	}

	log.WithField("user_id", user.ID).Info("User logged in successfully")
	return &pb.LoginResponse{
		UserId:  user.ID,
		Token:   token,
		Success: true,
		Message: "Login successful",
	}, nil
}

// GetProfile returns user profile information.
func (s *UserServer) GetProfile(ctx context.Context, req *pb.GetProfileRequest) (*pb.UserProfile, error) {
	log.WithField("user_id", req.UserId).Info("GetProfile request")

	if req.UserId == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	user, err := s.store.GetUserByID(req.UserId)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	orderCount := s.store.GetOrderCount(req.UserId)

	return &pb.UserProfile{
		UserId:    user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Unix(),
		OrderCount: int32(orderCount),
	}, nil
}

// UpdateProfile updates user profile information.
func (s *UserServer) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.UserProfile, error) {
	log.WithField("user_id", req.UserId).Info("UpdateProfile request")

	if req.UserId == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	// Get existing user
	user, err := s.store.GetUserByID(req.UserId)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Update fields if provided
	username := user.Username
	email := user.Email
	passwordHash := user.PasswordHash

	if req.Username != "" {
		username = req.Username
	}
	if req.Email != "" {
		email = req.Email
	}
	if req.Password != "" {
		if len(req.Password) < 6 {
			return nil, fmt.Errorf("password must be at least 6 characters")
		}
		hashed, err := HashPassword(req.Password)
		if err != nil {
			return nil, fmt.Errorf("internal error")
		}
		passwordHash = hashed
	}

	if err := s.store.UpdateUser(req.UserId, username, email, passwordHash); err != nil {
		return nil, fmt.Errorf("failed to update profile: %v", err)
	}

	orderCount := s.store.GetOrderCount(req.UserId)

	return &pb.UserProfile{
		UserId:     user.ID,
		Username:   username,
		Email:      email,
		CreatedAt:  user.CreatedAt.Unix(),
		OrderCount: int32(orderCount),
	}, nil
}

// isValidEmail performs basic email validation.
func isValidEmail(email string) bool {
	if len(email) < 3 {
		return false
	}
	atIdx := -1
	for i, c := range email {
		if c == '@' {
			if atIdx != -1 {
				return false // multiple @
			}
			atIdx = i
		}
	}
	if atIdx <= 0 || atIdx >= len(email)-1 {
		return false
	}
	// Must have a dot after @
	for i := atIdx + 1; i < len(email); i++ {
		if email[i] == '.' && i > atIdx+1 && i < len(email)-1 {
			return true
		}
	}
	return false
}

// UpdateOrderCount increments the order count for a user.
func (s *UserServer) UpdateOrderCount(userID string) {
	s.store.IncrementOrderCount(userID)
}

