package repositories

import (
	"strconv"

	"rozon-go-bot/internal/database"
	"rozon-go-bot/internal/models"
)

type UserRepository struct {
	db *database.DB
}

func NewUserRepository(db *database.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) EnsureUser(userID string) error {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		return err
	}
	_, err = r.db.Conn.Exec(`INSERT OR IGNORE INTO users (user_id, msg_count, points) VALUES (?, 0, 0)`, id)
	return err
}

func (r *UserRepository) GetStats(userID string) (int64, int64, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		return 0, 0, err
	}
	if _, err := r.db.Conn.Exec(`INSERT OR IGNORE INTO users (user_id, msg_count, points) VALUES (?, 0, 0)`, id); err != nil {
		return 0, 0, err
	}

	var msgCount, points int64
	if err := r.db.Conn.QueryRow(`SELECT msg_count, points FROM users WHERE user_id = ?`, id).Scan(&msgCount, &points); err != nil {
		return 0, 0, err
	}
	return msgCount, points, nil
}

func (r *UserRepository) RecordMessage(userID string, toxic bool) (oldPoints int64, newPoints int64, err error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		return 0, 0, err
	}

	tx, err := r.db.Conn.Begin()
	if err != nil {
		return 0, 0, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.Exec(`INSERT OR IGNORE INTO users (user_id, msg_count, points) VALUES (?, 0, 0)`, id); err != nil {
		return 0, 0, err
	}
	if err = tx.QueryRow(`SELECT points FROM users WHERE user_id = ?`, id).Scan(&oldPoints); err != nil {
		return 0, 0, err
	}

	delta := int64(1)
	if toxic {
		delta = -1
	}
	if _, err = tx.Exec(`UPDATE users SET msg_count = msg_count + 1, points = points + ? WHERE user_id = ?`, delta, id); err != nil {
		return 0, 0, err
	}
	if err = tx.QueryRow(`SELECT points FROM users WHERE user_id = ?`, id).Scan(&newPoints); err != nil {
		return 0, 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, 0, err
	}
	return oldPoints, newPoints, nil
}

func (r *UserRepository) AddPoints(userID string, amount int64) (points int64, err error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		return 0, err
	}

	tx, err := r.db.Conn.Begin()
	if err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.Exec(`INSERT OR IGNORE INTO users (user_id, msg_count, points) VALUES (?, 0, 0)`, id); err != nil {
		return 0, err
	}
	if _, err = tx.Exec(`UPDATE users SET points = points + ? WHERE user_id = ?`, amount, id); err != nil {
		return 0, err
	}
	if err = tx.QueryRow(`SELECT points FROM users WHERE user_id = ?`, id).Scan(&points); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return points, nil
}

func (r *UserRepository) GetAllPoints() map[string]int64 {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	result := make(map[string]int64)
	rows, err := r.db.Conn.Query(`SELECT user_id, points FROM users`)
	if err != nil {
		return result
	}
	defer rows.Close()

	for rows.Next() {
		var uid, pts int64
		if rows.Scan(&uid, &pts) == nil {
			result[strconv.FormatInt(uid, 10)] = pts
		}
	}
	return result
}

func (r *UserRepository) ListLeaderboard() ([]models.User, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	rows, err := r.db.Conn.Query(`SELECT user_id, msg_count, points FROM users ORDER BY points DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var uid, msgCount, pts int64
		if err := rows.Scan(&uid, &msgCount, &pts); err != nil {
			continue
		}
		users = append(users, models.User{
			UserID:   strconv.FormatInt(uid, 10),
			MsgCount: msgCount,
			Points:   pts,
		})
	}
	return users, rows.Err()
}
