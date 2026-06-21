package main

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	log "github.com/sirupsen/logrus"
)

type StockRecord struct {
	ProductID string
	Available int
	Reserved  int
}

type InventoryStore struct {
	db *sql.DB
}

func NewInventoryStore(dbPath string) (*InventoryStore, error) {
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	store := &InventoryStore{db: db}
	if err := store.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migration failed: %w", err)
	}
	return store, nil
}

func (s *InventoryStore) Close() error { return s.db.Close() }

func (s *InventoryStore) migrate() error {
	q := `CREATE TABLE IF NOT EXISTS inventory (
		product_id TEXT PRIMARY KEY,
		available INTEGER NOT NULL DEFAULT 9999,
		reserved INTEGER NOT NULL DEFAULT 0
	)`
	_, err := s.db.Exec(q)
	if err != nil {
		return err
	}
	log.Info("Inventory database migrations completed")
	return nil
}

// SeedDefaultStock initializes stock for known product IDs
func (s *InventoryStore) SeedDefaultStock() {
	// Known Online Boutique product IDs
	defaultProducts := []string{
		"0PUK6V6EV0", "1YMWWN1N4O", "2ZYFJ3GM2N", "66VCHSJNUP",
		"6E92ZMYYFZ", "9SIQT8TOJO", "L9ECAV7KIM", "LS4PSXUNUM",
		"OLJCESPC7Z", "HR5B4ME5FG",
		"BACKPACK01", "DESKLAMP01", "COFFEEMK01", "PLANTPOT01",
		"NOTEBOOK01", "SNEAKER01", "SPEAKER01", "HOODIE01",
		"WALLET01", "PILLOW01",
	}

	for _, pid := range defaultProducts {
		s.db.Exec(
			"INSERT OR IGNORE INTO inventory (product_id, available, reserved) VALUES (?, 9999, 0)",
			pid,
		)
	}
}

func (s *InventoryStore) GetStock(productID string) (available, reserved int) {
	s.db.QueryRow(
		"SELECT available, reserved FROM inventory WHERE product_id = ?", productID,
	).Scan(&available, &reserved)
	return
}

func (s *InventoryStore) ReserveStock(productID string, qty int) (bool, string) {
	// Ensure row exists
	s.db.Exec("INSERT OR IGNORE INTO inventory (product_id, available, reserved) VALUES (?, 9999, 0)", productID)

	tx, err := s.db.Begin()
	if err != nil {
		return false, "transaction error"
	}
	defer tx.Rollback()

	var available int
	err = tx.QueryRow(
		"SELECT available FROM inventory WHERE product_id = ?",
		productID,
	).Scan(&available)
	if err != nil {
		return false, "product not found"
	}

	if available < qty {
		return false, fmt.Sprintf("insufficient stock: have %d, need %d", available, qty)
	}

	_, err = tx.Exec(
		"UPDATE inventory SET available = available - ?, reserved = reserved + ? WHERE product_id = ?",
		qty, qty, productID,
	)
	if err != nil {
		return false, "update failed"
	}

	tx.Commit()
	return true, "reserved"
}

func (s *InventoryStore) ReleaseStock(productID string, qty int) bool {
	s.db.Exec("INSERT OR IGNORE INTO inventory (product_id, available, reserved) VALUES (?, 9999, 0)", productID)

	res, err := s.db.Exec(
		"UPDATE inventory SET available = available + ?, reserved = reserved - ? WHERE product_id = ? AND reserved >= ?",
		qty, qty, productID, qty,
	)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

func (s *InventoryStore) ListAllStock() []StockRecord {
	rows, err := s.db.Query("SELECT product_id, available, reserved FROM inventory")
	if err != nil {
		return nil
	}
	defer rows.Close()

	var result []StockRecord
	for rows.Next() {
		var r StockRecord
		if rows.Scan(&r.ProductID, &r.Available, &r.Reserved) == nil {
			result = append(result, r)
		}
	}
	return result
}
