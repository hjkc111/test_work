package main

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
	pb "github.com/GoogleCloudPlatform/microservices-demo/src/reviewservice/genproto"
	log "github.com/sirupsen/logrus"
)

type ReviewStore struct{ db *sql.DB }

func NewReviewStore(path string) (*ReviewStore, error) {
	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL")
	if err != nil { return nil, err }
	db.SetMaxOpenConns(1)
	s := &ReviewStore{db: db}
	s.db.Exec(`CREATE TABLE IF NOT EXISTS reviews (
		id TEXT PRIMARY KEY, user_id TEXT, product_id TEXT, rating INTEGER,
		content TEXT, created_at DATETIME DEFAULT CURRENT_TIMESTAMP)`)
	s.db.Exec(`CREATE INDEX IF NOT EXISTS idx_rev_product ON reviews(product_id, created_at DESC)`)
	log.Info("Review DB ready")
	return s, nil
}

func (s *ReviewStore) Close() error { return s.db.Close() }

func (s *ReviewStore) Create(userID, productID string, rating int, content string) (*pb.Review, error) {
	id := generateRevID()
	now := time.Now()
	_, err := s.db.Exec(`INSERT INTO reviews (id,user_id,product_id,rating,content,created_at) VALUES (?,?,?,?,?,?)`,
		id, userID, productID, rating, content, now)
	if err != nil { return nil, err }
	return &pb.Review{Id: id, UserId: userID, ProductId: productID, Rating: int32(rating), Content: content, CreatedAt: now.Unix()}, nil
}

func (s *ReviewStore) List(productID string, page, size int) ([]*pb.Review, int, error) {
	var total int
	s.db.QueryRow("SELECT COUNT(*) FROM reviews WHERE product_id=?", productID).Scan(&total)
	rows, err := s.db.Query(`SELECT id,user_id,product_id,rating,content,created_at FROM reviews WHERE product_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		productID, size, (page-1)*size)
	if err != nil { return nil, 0, err }
	defer rows.Close()
	var items []*pb.Review
	for rows.Next() {
		var r pb.Review
		var ts time.Time
		rows.Scan(&r.Id, &r.UserId, &r.ProductId, &r.Rating, &r.Content, &ts)
		r.CreatedAt = ts.Unix()
		items = append(items, &r)
	}
	return items, total, nil
}

func (s *ReviewStore) GetRating(productID string) (float64, int) {
	var sum float64
	var count int
	s.db.QueryRow("SELECT COALESCE(AVG(rating),0), COUNT(*) FROM reviews WHERE product_id=?", productID).Scan(&sum, &count)
	return sum, count
}

func (s *ReviewStore) Delete(reviewID, userID string) {
	s.db.Exec("DELETE FROM reviews WHERE id=? AND user_id=?", reviewID, userID)
}

func generateRevID() string { return "REV-" + time.Now().Format("150405") + "-" + randomHex(4) }

func randomHex(n int) string {
	hex := make([]byte, n)
	for i := range hex {
		v := byte(int(time.Now().UnixNano()%16) + i)
		if v < 10 { hex[i] = '0' + v } else { hex[i] = 'a' + v - 10 }
	}
	return string(hex)
}
