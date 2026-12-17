package repositories

import (
	"time"

	"rozon-go-bot/internal/database"
)

type TicketActivity struct {
	ChannelID    string
	LastActivity time.Time
}

type TicketRepository struct {
	db *database.DB
}

func NewTicketRepository(db *database.DB) *TicketRepository {
	return &TicketRepository{db: db}
}

func (r *TicketRepository) Upsert(channelID string, at time.Time) error {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()
	_, err := r.db.Conn.Exec(
		`INSERT INTO ticket_activity (channel_id, last_activity) VALUES (?, ?)
		 ON CONFLICT(channel_id) DO UPDATE SET last_activity = excluded.last_activity`,
		channelID, at.Unix(),
	)
	return err
}

func (r *TicketRepository) Touch(channelID string, at time.Time) (bool, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()
	result, err := r.db.Conn.Exec(
		`UPDATE ticket_activity SET last_activity = ? WHERE channel_id = ?`, at.Unix(), channelID,
	)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

func (r *TicketRepository) Delete(channelID string) error {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()
	_, err := r.db.Conn.Exec(`DELETE FROM ticket_activity WHERE channel_id = ?`, channelID)
	return err
}

func (r *TicketRepository) ListAll() ([]TicketActivity, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()
	rows, err := r.db.Conn.Query(`SELECT channel_id, last_activity FROM ticket_activity`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var activities []TicketActivity
	for rows.Next() {
		var item TicketActivity
		var unixTime int64
		if err := rows.Scan(&item.ChannelID, &unixTime); err != nil {
			return nil, err
		}
		item.LastActivity = time.Unix(unixTime, 0)
		activities = append(activities, item)
	}
	return activities, rows.Err()
}
