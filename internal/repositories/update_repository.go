package repositories

import (
	"database/sql"
	"time"

	"rozon-go-bot/internal/database"
)

type UpdateRepository struct {
	db *database.DB
}

func NewUpdateRepository(db *database.DB) *UpdateRepository {
	return &UpdateRepository{db: db}
}

func (r *UpdateRepository) HasAnyAnnouncement() (bool, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	var count int
	if err := r.db.Conn.QueryRow(`SELECT COUNT(*) FROM bot_updates`).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *UpdateRepository) WasAnnounced(version string) (bool, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()
	var messageID string
	err := r.db.Conn.QueryRow(`SELECT message_id FROM bot_updates WHERE version = ?`, version).Scan(&messageID)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return messageID != "", nil
}

func (r *UpdateRepository) RecordAnnouncement(version, messageID string, announcedAt time.Time) error {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()
	_, err := r.db.Conn.Exec(
		`INSERT INTO bot_updates (version, message_id, announced_at) VALUES (?, ?, ?)
		 ON CONFLICT(version) DO UPDATE SET message_id = excluded.message_id, announced_at = excluded.announced_at`,
		version, messageID, announcedAt.Unix(),
	)
	return err
}
