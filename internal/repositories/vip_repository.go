package repositories

import "rozon-go-bot/internal/database"

// VIPRepository manages permanent VIP booster exemptions stored in SQLite.
type VIPRepository struct {
	db *database.DB
}

func NewVIPRepository(db *database.DB) *VIPRepository {
	return &VIPRepository{db: db}
}

func (r *VIPRepository) Add(userID, addedBy string, addedAt int64) error {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	_, err := r.db.Conn.Exec(
		`INSERT INTO permanent_vip (user_id, added_by, added_at) VALUES (?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET added_by = excluded.added_by, added_at = excluded.added_at`,
		userID, addedBy, addedAt,
	)
	return err
}

func (r *VIPRepository) Remove(userID string) error {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	_, err := r.db.Conn.Exec(`DELETE FROM permanent_vip WHERE user_id = ?`, userID)
	return err
}

func (r *VIPRepository) Exists(userID string) (bool, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	var count int
	err := r.db.Conn.QueryRow(`SELECT COUNT(*) FROM permanent_vip WHERE user_id = ?`, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *VIPRepository) ListAll() (map[string]bool, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	rows, err := r.db.Conn.Query(`SELECT user_id FROM permanent_vip`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]bool)
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		result[userID] = true
	}
	return result, rows.Err()
}
