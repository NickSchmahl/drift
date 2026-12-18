// Package store persists the world in SQLite (pure Go, no CGO).
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/NickSchmahl/drift/world-api/internal/world"
	_ "modernc.org/sqlite"
)

// SQLite implements world.Store.
type SQLite struct {
	db *sql.DB
}

const schema = `
CREATE TABLE IF NOT EXISTS objects (
	id   TEXT PRIMARY KEY,
	kind TEXT NOT NULL,
	data TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS logbook (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	station_time REAL NOT NULL,
	type         TEXT NOT NULL,
	message      TEXT NOT NULL,
	data         TEXT
);
CREATE TABLE IF NOT EXISTS meta (
	key   TEXT PRIMARY KEY,
	value BLOB NOT NULL
);
`

// Open opens or creates the database at path. Use ":memory:" for tests.
func Open(path string) (*SQLite, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // the world writes from one goroutine at a time; this also keeps :memory: in one connection
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("Schema anlegen: %w", err)
	}
	return &SQLite{db: db}, nil
}

// Close closes the database.
func (s *SQLite) Close() error { return s.db.Close() }

// Load reads objects and meta data.
func (s *SQLite) Load() (*world.Loaded, error) {
	l := &world.Loaded{Meta: map[string][]byte{}}
	rows, err := s.db.Query(`SELECT data FROM objects ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var data string
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		o := &world.Object{}
		if err := json.Unmarshal([]byte(data), o); err != nil {
			return nil, err
		}
		l.Objects = append(l.Objects, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	mrows, err := s.db.Query(`SELECT key, value FROM meta`)
	if err != nil {
		return nil, err
	}
	defer mrows.Close()
	for mrows.Next() {
		var k string
		var v []byte
		if err := mrows.Scan(&k, &v); err != nil {
			return nil, err
		}
		l.Meta[k] = v
	}
	return l, mrows.Err()
}

// SaveObject inserts or replaces an object.
func (s *SQLite) SaveObject(o *world.Object) error {
	b, err := json.Marshal(o)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO objects (id, kind, data) VALUES (?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET kind = excluded.kind, data = excluded.data`, o.ID, string(o.Kind), string(b))
	return err
}

// DeleteObject removes an object.
func (s *SQLite) DeleteObject(id string) error {
	_, err := s.db.Exec(`DELETE FROM objects WHERE id = ?`, id)
	return err
}

// AppendLog writes a logbook entry and sets its ID.
func (s *SQLite) AppendLog(e *world.LogEntry) error {
	var data []byte
	if e.Data != nil {
		var err error
		if data, err = json.Marshal(e.Data); err != nil {
			return err
		}
	}
	res, err := s.db.Exec(`INSERT INTO logbook (station_time, type, message, data) VALUES (?, ?, ?, ?)`,
		e.StationTime, e.Type, e.Message, nullable(data))
	if err != nil {
		return err
	}
	e.ID, err = res.LastInsertId()
	return err
}

// SaveMeta stores a meta value.
func (s *SQLite) SaveMeta(key string, value []byte) error {
	_, err := s.db.Exec(`INSERT INTO meta (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

// Reset deletes all objects, the logbook and the meta data, in one transaction.
func (s *SQLite) Reset() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, table := range []string{"objects", "logbook", "meta"} {
		if _, err := tx.Exec(`DELETE FROM ` + table); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Logbook returns entries with ID greater than after, oldest first, at most limit.
func (s *SQLite) Logbook(after int64, limit int) ([]world.LogEntry, error) {
	rows, err := s.db.Query(`SELECT id, station_time, type, message, data FROM logbook
		WHERE id > ? ORDER BY id LIMIT ?`, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []world.LogEntry{}
	for rows.Next() {
		var e world.LogEntry
		var data sql.NullString
		if err := rows.Scan(&e.ID, &e.StationTime, &e.Type, &e.Message, &data); err != nil {
			return nil, err
		}
		if data.Valid {
			if err := json.Unmarshal([]byte(data.String), &e.Data); err != nil {
				return nil, err
			}
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func nullable(b []byte) any {
	if b == nil {
		return nil
	}
	return string(b)
}
