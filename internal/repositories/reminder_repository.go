package repositories

import (
	"fmt"
	"strings"
	"time"

	"rozon-go-bot/internal/database"
	"rozon-go-bot/internal/models"
)

type ReminderRepository struct {
	db *database.DB
}

func NewReminderRepository(db *database.DB) *ReminderRepository {
	return &ReminderRepository{db: db}
}

func (r *ReminderRepository) Insert(userID, channelID, task string, waktu time.Time, isPublic bool) error {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	_, err := r.db.Conn.Exec(
		`INSERT INTO deadlines (user_id, channel_id, tugas, waktu, is_public) VALUES (?, ?, ?, ?, ?)`,
		userID, channelID, task, waktu, isPublic,
	)
	return err
}

func (r *ReminderRepository) ListAll() ([]models.Reminder, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	rows, err := r.db.Conn.Query(`SELECT id, user_id, channel_id, tugas, waktu, is_public FROM deadlines ORDER BY waktu ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Reminder
	for rows.Next() {
		var item models.Reminder
		if err := rows.Scan(&item.ID, &item.UserID, &item.ChannelID, &item.Task, &item.Time, &item.IsPublic); err == nil {
			list = append(list, item)
		}
	}
	return list, rows.Err()
}

func (r *ReminderRepository) ListDue(now time.Time) ([]models.Reminder, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	rows, err := r.db.Conn.Query(`SELECT id, user_id, channel_id, tugas, is_public FROM deadlines WHERE waktu <= ?`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Reminder
	for rows.Next() {
		var item models.Reminder
		if err := rows.Scan(&item.ID, &item.UserID, &item.ChannelID, &item.Task, &item.IsPublic); err == nil {
			list = append(list, item)
		}
	}
	return list, rows.Err()
}

func (r *ReminderRepository) DeleteByID(id int) error {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	_, err := r.db.Conn.Exec(`DELETE FROM deadlines WHERE id = ?`, id)
	return err
}

// UpdateByID updates the task, scheduled time, and visibility of a reminder.
func (r *ReminderRepository) UpdateByID(id int, task string, waktu time.Time, isPublic bool) error {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	_, err := r.db.Conn.Exec(
		`UPDATE deadlines SET tugas = ?, waktu = ?, is_public = ? WHERE id = ?`,
		task, waktu, isPublic, id,
	)
	return err
}

func (r *ReminderRepository) DeleteByIDs(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	_, err := r.db.Conn.Exec(fmt.Sprintf(`DELETE FROM deadlines WHERE id IN (%s)`, strings.Join(ids, ",")))
	return err
}
