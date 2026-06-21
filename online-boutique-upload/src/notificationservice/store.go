package main

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
	pb "github.com/GoogleCloudPlatform/microservices-demo/src/notificationservice/genproto"
	log "github.com/sirupsen/logrus"
)

type NotifStore struct{ db *sql.DB }

func NewNotifStore(path string) (*NotifStore, error) {
	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL")
	if err != nil { return nil, err }
	db.SetMaxOpenConns(1)
	s := &NotifStore{db: db}
	s.db.Exec(`CREATE TABLE IF NOT EXISTS notifications (
		id TEXT PRIMARY KEY, user_id TEXT, type TEXT, title TEXT, message TEXT,
		order_id TEXT, read INTEGER DEFAULT 0, created_at DATETIME DEFAULT CURRENT_TIMESTAMP)`)
	s.db.Exec(`CREATE INDEX IF NOT EXISTS idx_notif_user ON notifications(user_id, created_at DESC)`)
	log.Info("Notification DB ready")
	return s, nil
}

func (s *NotifStore) Close() error { return s.db.Close() }

func (s *NotifStore) Insert(userID, ntype, title, msg, orderID string) (string, error) {
	id := generateNotifID()
	_, err := s.db.Exec(`INSERT INTO notifications (id,user_id,type,title,message,order_id,created_at) VALUES (?,?,?,?,?,?,?)`,
		id, userID, ntype, title, msg, orderID, time.Now())
	return id, err
}

func (s *NotifStore) List(userID string, page, size int) ([]*pb.NotificationItem, int, error) {
	var total int
	s.db.QueryRow("SELECT COUNT(*) FROM notifications WHERE user_id=?", userID).Scan(&total)
	rows, err := s.db.Query(`SELECT id,type,title,message,order_id,read,created_at FROM notifications WHERE user_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		userID, size, (page-1)*size)
	if err != nil { return nil, 0, err }
	defer rows.Close()
	var items []*pb.NotificationItem
	for rows.Next() {
		var it pb.NotificationItem
		var ts time.Time
		rows.Scan(&it.Id, &it.Type, &it.Title, &it.Message, &it.OrderId, &it.Read, &ts)
		it.CreatedAt = ts.Unix()
		items = append(items, &it)
	}
	return items, total, nil
}

func (s *NotifStore) MarkRead(id string) {
	s.db.Exec("UPDATE notifications SET read=1 WHERE id=?", id)
}
