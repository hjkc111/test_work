package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
	log "github.com/sirupsen/logrus"
)

// User represents a user record in the database.
type User struct {
	ID           string
	Username     string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

// Store handles all database operations for the user service.
type Store struct {
	db *sql.DB
}

func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(1) // SQLite works best with single writer
	db.SetMaxIdleConns(1)

	store := &Store{db: db}
	if err := store.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			username TEXT UNIQUE NOT NULL,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			order_count INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS tokens (
			user_id TEXT PRIMARY KEY,
			token TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_users_email ON users(email)`,
		`CREATE INDEX IF NOT EXISTS idx_users_username ON users(username)`,
	}

	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	log.Info("Database migrations completed")
	return nil
}

// CreateUser inserts a new user into the database.
func (s *Store) CreateUser(username, email, passwordHash string) (*User, error) {
	id, err := generateID()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	_, err = s.db.Exec(
		"INSERT INTO users (id, username, email, password_hash, created_at) VALUES (?, ?, ?, ?, ?)",
		id, username, email, passwordHash, now,
	)
	if err != nil {
		// Check for unique constraint violation
		if isUniqueConstraintError(err) {
			return nil, fmt.Errorf("username or email already exists")
		}
		return nil, fmt.Errorf("failed to insert user: %w", err)
	}

	return &User{
		ID:           id,
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    now,
	}, nil
}

// GetUserByEmail looks up a user by email address.
func (s *Store) GetUserByEmail(email string) (*User, error) {
	user := &User{}
	err := s.db.QueryRow(
		"SELECT id, username, email, password_hash, created_at FROM users WHERE email = ?",
		email,
	).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("query failed: %w", err)
	}
	return user, nil
}

// GetUserByID looks up a user by ID.
func (s *Store) GetUserByID(userID string) (*User, error) {
	user := &User{}
	err := s.db.QueryRow(
		"SELECT id, username, email, password_hash, created_at FROM users WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("query failed: %w", err)
	}
	return user, nil
}

// UpdateUser updates user profile fields.
func (s *Store) UpdateUser(userID, username, email, passwordHash string) error {
	result, err := s.db.Exec(
		"UPDATE users SET username = ?, email = ?, password_hash = ? WHERE id = ?",
		username, email, passwordHash, userID,
	)
	if err != nil {
		return fmt.Errorf("update failed: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

// StoreToken saves an authentication token for a user.
func (s *Store) StoreToken(userID, token string) error {
	_, err := s.db.Exec(
		"INSERT INTO tokens (user_id, token, created_at) VALUES (?, ?, ?) ON CONFLICT(user_id) DO UPDATE SET token = ?, created_at = ?",
		userID, token, time.Now(), token, time.Now(),
	)
	return err
}

// GetOrderCount returns the number of orders for a user.
func (s *Store) GetOrderCount(userID string) int {
	var count int
	err := s.db.QueryRow("SELECT order_count FROM users WHERE id = ?", userID).Scan(&count)
	if err != nil {
		return 0
	}
	return count
}

// IncrementOrderCount increments the order count for a user.
func (s *Store) IncrementOrderCount(userID string) {
	s.db.Exec("UPDATE users SET order_count = order_count + 1 WHERE id = ?", userID)
}

// Helper functions

func generateID() (string, error) {
	// Simple random ID generation using time and random
	b := make([]byte, 16)
	for i := range b {
		b[i] = byte(time.Now().UnixNano()%256 + int64(i*37))
	}
	// Mix in nanosecond entropy
	ns := time.Now().UnixNano()
	for i := range b {
		b[i] = byte(int(b[i]) ^ int(ns>>(i*4)))
	}
	return fmt.Sprintf("%x", b), nil
}

func isUniqueConstraintError(err error) bool {
	errStr := err.Error()
	return contains(errStr, "UNIQUE") || contains(errStr, "unique")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
