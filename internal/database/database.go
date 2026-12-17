package database

import (
	"database/sql"
	"strings"
	"sync"

	_ "modernc.org/sqlite"
)

type DB struct {
	Conn *sql.DB
	Mu   sync.Mutex
}

func Open(path string) (*DB, error) {
	conn, err := sql.Open("sqlite", path+"?_pragma=cache_size(-2048)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)")
	if err != nil {
		return nil, err
	}

	conn.SetMaxOpenConns(1)
	conn.SetMaxIdleConns(1)

	if err := initSchema(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return &DB{Conn: conn}, nil
}

func (d *DB) Close() error {
	return d.Conn.Close()
}

func initSchema(conn *sql.DB) error {
	if _, err := conn.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			user_id INTEGER PRIMARY KEY,
			msg_count INTEGER DEFAULT 0,
			points INTEGER DEFAULT 0
		)
	`); err != nil {
		return err
	}

	if _, err := conn.Exec(`
		CREATE TABLE IF NOT EXISTS deadlines (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id TEXT,
			channel_id TEXT,
			tugas TEXT,
			waktu DATETIME,
			is_public BOOLEAN DEFAULT 0
		)
	`); err != nil {
		return err
	}

	if _, err := conn.Exec(`
		CREATE TABLE IF NOT EXISTS penjara (
			user_id TEXT PRIMARY KEY,
			saved_roles TEXT NOT NULL DEFAULT '',
			jailed_by TEXT NOT NULL DEFAULT '',
			jailed_at INTEGER NOT NULL,
			release_at INTEGER
		)
	`); err != nil {
		return err
	}

	if _, err := conn.Exec(`
		CREATE TABLE IF NOT EXISTS ticket_activity (
			channel_id TEXT PRIMARY KEY,
			last_activity INTEGER NOT NULL
		)
	`); err != nil {
		return err
	}

	if _, err := conn.Exec(`
		CREATE TABLE IF NOT EXISTS bot_updates (
			version TEXT PRIMARY KEY,
			message_id TEXT NOT NULL,
			announced_at INTEGER NOT NULL
		)
	`); err != nil {
		return err
	}

	if _, err := conn.Exec(`
		CREATE TABLE IF NOT EXISTS permanent_vip (
			user_id TEXT PRIMARY KEY,
			added_by TEXT NOT NULL DEFAULT '',
			added_at INTEGER NOT NULL
		)
	`); err != nil {
		return err
	}

	if _, err := conn.Exec(`DROP TABLE IF EXISTS bot_access`); err != nil {
		return err
	}
	if _, err := conn.Exec(`DROP TABLE IF EXISTS gambreng`); err != nil {
		return err
	}
	if _, err := conn.Exec(`DROP TABLE IF EXISTS undian`); err != nil {
		return err
	}

	if _, err := conn.Exec(`ALTER TABLE deadlines ADD COLUMN is_public BOOLEAN DEFAULT 0`); err != nil {
		lowerErr := strings.ToLower(err.Error())
		if !strings.Contains(lowerErr, "duplicate column name") {
			return err
		}
	}

	return nil
}
