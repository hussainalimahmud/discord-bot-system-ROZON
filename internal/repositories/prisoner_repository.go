package repositories

import (
	"database/sql"

	"rozon-go-bot/internal/database"
	"rozon-go-bot/internal/models"
)

type PrisonerRepository struct {
	db *database.DB
}

func NewPrisonerRepository(db *database.DB) *PrisonerRepository {
	return &PrisonerRepository{db: db}
}

func (r *PrisonerRepository) Exists(userID string) (bool, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	var count int
	err := r.db.Conn.QueryRow(`SELECT COUNT(*) FROM penjara WHERE user_id = ?`, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *PrisonerRepository) Insert(p models.Prisoner) error {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	var releaseVal interface{}
	if p.ReleaseAt != nil {
		releaseVal = *p.ReleaseAt
	}
	_, err := r.db.Conn.Exec(
		`INSERT OR IGNORE INTO penjara (user_id, saved_roles, jailed_by, jailed_at, release_at) VALUES (?, ?, ?, ?, ?)`,
		p.UserID, p.SavedRoles, p.JailedBy, p.JailedAt, releaseVal,
	)
	return err
}

func (r *PrisonerRepository) Get(userID string) (*models.Prisoner, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	var p models.Prisoner
	var releaseAt sql.NullInt64
	err := r.db.Conn.QueryRow(
		`SELECT user_id, saved_roles, jailed_by, jailed_at, release_at FROM penjara WHERE user_id = ?`,
		userID,
	).Scan(&p.UserID, &p.SavedRoles, &p.JailedBy, &p.JailedAt, &releaseAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if releaseAt.Valid {
		val := releaseAt.Int64
		p.ReleaseAt = &val
	}
	return &p, nil
}

func (r *PrisonerRepository) ListAll() ([]models.Prisoner, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	rows, err := r.db.Conn.Query(`SELECT user_id, saved_roles, jailed_by, jailed_at, release_at FROM penjara ORDER BY jailed_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prisoners []models.Prisoner
	for rows.Next() {
		var p models.Prisoner
		var releaseAt sql.NullInt64
		if err := rows.Scan(&p.UserID, &p.SavedRoles, &p.JailedBy, &p.JailedAt, &releaseAt); err != nil {
			return nil, err
		}
		if releaseAt.Valid {
			val := releaseAt.Int64
			p.ReleaseAt = &val
		}
		prisoners = append(prisoners, p)
	}
	return prisoners, rows.Err()
}

func (r *PrisonerRepository) ListDue(now int64) ([]models.Prisoner, error) {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	rows, err := r.db.Conn.Query(
		`SELECT user_id, saved_roles, jailed_by, jailed_at, release_at FROM penjara WHERE release_at IS NOT NULL AND release_at <= ? ORDER BY release_at ASC`,
		now,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prisoners []models.Prisoner
	for rows.Next() {
		var p models.Prisoner
		var releaseAt sql.NullInt64
		if err := rows.Scan(&p.UserID, &p.SavedRoles, &p.JailedBy, &p.JailedAt, &releaseAt); err != nil {
			return nil, err
		}
		if releaseAt.Valid {
			val := releaseAt.Int64
			p.ReleaseAt = &val
		}
		prisoners = append(prisoners, p)
	}
	return prisoners, rows.Err()
}

func (r *PrisonerRepository) Delete(userID string) error {
	r.db.Mu.Lock()
	defer r.db.Mu.Unlock()

	_, err := r.db.Conn.Exec(`DELETE FROM penjara WHERE user_id = ?`, userID)
	return err
}
