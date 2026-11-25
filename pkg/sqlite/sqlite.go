// Package sqlite provides a CGo-free SQLite database connection configured
// for safe concurrent web workloads.
package sqlite

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// SQLite wraps the standard database/sql connection pool.
type SQLite struct {
	DB *sql.DB
}

// New opens a SQLite database with WAL mode, busy timeout, and foreign keys enabled
// to prevent lock errors and enforce referential integrity.
func New(dbPath string) (*SQLite, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", dbPath)

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite - New - sql.Open: %w", err)
	}

	// Limit the pool to a single connection so concurrent writes serialize cleanly
	// in Go rather than failing with SQLITE_BUSY (database is locked).
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("sqlite - New - db.Ping: %w", err)
	}

	return &SQLite{DB: db}, nil
}

// Close releases the underlying database resources.
func (s *SQLite) Close() error {
	if s.DB == nil {
		return nil
	}

	if err := s.DB.Close(); err != nil {
		return fmt.Errorf("sqlite - Close - s.DB.Close: %w", err)
	}

	return nil
}
