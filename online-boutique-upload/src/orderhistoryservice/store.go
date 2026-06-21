package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
	pb "github.com/GoogleCloudPlatform/microservices-demo/src/orderhistoryservice/genproto"
	log "github.com/sirupsen/logrus"
)

// OrderStore handles all database operations for order history.
type OrderStore struct {
	db *sql.DB
}

func NewOrderStore(dbPath string) (*OrderStore, error) {
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	store := &OrderStore{db: db}
	if err := store.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return store, nil
}

func (s *OrderStore) Close() error {
	return s.db.Close()
}

func (s *OrderStore) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS orders (
			order_id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'PLACED',
			order_data TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status)`,
	}

	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	log.Info("Order database migrations completed")
	return nil
}

// CreateOrder inserts a new order into the database.
func (s *OrderStore) CreateOrder(userID string, order *pb.OrderResult) error {
	orderJSON, err := json.Marshal(order)
	if err != nil {
		return fmt.Errorf("failed to marshal order: %w", err)
	}

	now := time.Now()
	_, err = s.db.Exec(
		"INSERT INTO orders (order_id, user_id, status, order_data, created_at, updated_at) VALUES (?, ?, 'PLACED', ?, ?, ?)",
		order.OrderId, userID, string(orderJSON), now, now,
	)
	if err != nil {
		return fmt.Errorf("failed to insert order: %w", err)
	}

	return nil
}

// ListOrders returns paginated orders for a user.
func (s *OrderStore) ListOrders(userID string, page, pageSize int) ([]*pb.OrderWithStatus, int, error) {
	// Get total count
	var total int
	err := s.db.QueryRow("SELECT COUNT(*) FROM orders WHERE user_id = ?", userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get paginated orders
	offset := (page - 1) * pageSize
	rows, err := s.db.Query(
		"SELECT order_id, status, order_data, created_at, updated_at FROM orders WHERE user_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?",
		userID, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var orders []*pb.OrderWithStatus
	for rows.Next() {
		var orderID, status, orderJSON string
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&orderID, &status, &orderJSON, &createdAt, &updatedAt); err != nil {
			return nil, 0, err
		}

		var order pb.OrderResult
		if err := json.Unmarshal([]byte(orderJSON), &order); err != nil {
			log.Warnf("Failed to unmarshal order %s: %v", orderID, err)
			continue
		}

		orders = append(orders, &pb.OrderWithStatus{
			Order:     &order,
			Status:    status,
			CreatedAt: createdAt.Unix(),
			UpdatedAt: updatedAt.Unix(),
		})
	}

	return orders, total, nil
}

// GetOrder retrieves a single order by ID.
func (s *OrderStore) GetOrder(orderID string) (*pb.OrderResult, error) {
	var orderJSON string
	err := s.db.QueryRow("SELECT order_data FROM orders WHERE order_id = ?", orderID).Scan(&orderJSON)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order not found")
		}
		return nil, err
	}

	var order pb.OrderResult
	if err := json.Unmarshal([]byte(orderJSON), &order); err != nil {
		return nil, fmt.Errorf("failed to unmarshal order: %w", err)
	}

	return &order, nil
}

// CancelOrder cancels an order if it's in PLACED status.
func (s *OrderStore) CancelOrder(orderID, userID string) error {
	var status string
	var storedUserID string
	err := s.db.QueryRow(
		"SELECT status, user_id FROM orders WHERE order_id = ?",
		orderID,
	).Scan(&status, &storedUserID)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("order not found")
		}
		return fmt.Errorf("query failed: %w", err)
	}

	if storedUserID != userID {
		return fmt.Errorf("order does not belong to this user")
	}

	if status != "PLACED" {
		return fmt.Errorf("order cannot be cancelled (current status: %s)", status)
	}

	_, err = s.db.Exec(
		"UPDATE orders SET status = 'CANCELLED', updated_at = ? WHERE order_id = ?",
		time.Now(), orderID,
	)
	return err
}

// UpdateOrderStatus updates the status of an order.
func (s *OrderStore) UpdateOrderStatus(orderID, status string) error {
	_, err := s.db.Exec(
		"UPDATE orders SET status = ?, updated_at = ? WHERE order_id = ?",
		status, time.Now(), orderID,
	)
	return err
}
