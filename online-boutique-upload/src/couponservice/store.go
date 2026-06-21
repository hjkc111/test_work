package main

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
	log "github.com/sirupsen/logrus"
)

type Coupon struct {
	Code      string
	Type      string
	Value     float64
	UsedCount int
	MaxUses   int
	ExpiresAt int64
	MinOrder  float64
	Active    bool
}

type CouponStore struct{ db *sql.DB }

func NewCouponStore(path string) (*CouponStore, error) {
	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL")
	if err != nil { return nil, err }
	db.SetMaxOpenConns(1)
	s := &CouponStore{db: db}
	s.db.Exec(`CREATE TABLE IF NOT EXISTS coupons (
		code TEXT PRIMARY KEY, type TEXT, value REAL, used_count INTEGER DEFAULT 0,
		max_uses INTEGER DEFAULT 0, expires_at INTEGER DEFAULT 0,
		min_order REAL DEFAULT 0, active INTEGER DEFAULT 1)`)
	s.db.Exec(`CREATE INDEX IF NOT EXISTS idx_coupon_code ON coupons(code)`)
	s.seedDefaults()
	log.Info("Coupon DB ready")
	return s, nil
}

func (s *CouponStore) seedDefaults() {
	defaults := []struct{ code, typ string; val float64; maxUses int; expires int64; minOrder float64 }{
		{"SAVE10", "PERCENTAGE", 10, 100, 0, 0},
		{"SAVE20", "PERCENTAGE", 20, 50, 0, 50},
		{"FLAT5", "FIXED", 5, 200, 0, 0},
		{"FREESHIP", "FREE_SHIPPING", 0, 500, 0, 30},
		{"VIP50", "PERCENTAGE", 50, 10, 0, 100},
		{"WELCOME", "FIXED", 10, 1000, 0, 0},
	}
	for _, d := range defaults {
		s.db.Exec(`INSERT OR IGNORE INTO coupons (code,type,value,max_uses,expires_at,min_order,active) VALUES (?,?,?,?,?,?,1)`,
			d.code, d.typ, d.val, d.maxUses, d.expires, d.minOrder)
	}
}

func (s *CouponStore) Close() error { return s.db.Close() }

func (s *CouponStore) Get(code string) (*Coupon, error) {
	c := &Coupon{}
	err := s.db.QueryRow(`SELECT code,type,value,used_count,max_uses,expires_at,min_order,active FROM coupons WHERE code=?`, code).
		Scan(&c.Code, &c.Type, &c.Value, &c.UsedCount, &c.MaxUses, &c.ExpiresAt, &c.MinOrder, &c.Active)
	if err != nil { return nil, err }
	return c, nil
}

func (s *CouponStore) Create(code, typ string, value float64, maxUses int, expires int64, minOrder float64) (*Coupon, error) {
	_, err := s.db.Exec(`INSERT INTO coupons (code,type,value,max_uses,expires_at,min_order) VALUES (?,?,?,?,?,?)`,
		code, typ, value, maxUses, expires, minOrder)
	if err != nil { return nil, err }
	return s.Get(code)
}

func (s *CouponStore) IncrementUse(code string) error {
	_, err := s.db.Exec(`UPDATE coupons SET used_count=used_count+1 WHERE code=?`, code)
	return err
}

func (s *CouponStore) List(page, size int) ([]*Coupon, int, error) {
	var total int
	s.db.QueryRow("SELECT COUNT(*) FROM coupons").Scan(&total)
	rows, err := s.db.Query(`SELECT code,type,value,used_count,max_uses,expires_at,min_order,active FROM coupons ORDER BY code LIMIT ? OFFSET ?`, size, (page-1)*size)
	if err != nil { return nil, 0, err }
	defer rows.Close()
	var items []*Coupon
	for rows.Next() {
		c := &Coupon{}
		rows.Scan(&c.Code, &c.Type, &c.Value, &c.UsedCount, &c.MaxUses, &c.ExpiresAt, &c.MinOrder, &c.Active)
		items = append(items, c)
	}
	return items, total, nil
}

var _ = time.Now
