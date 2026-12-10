// Package store holds the local SQLite database of alicante-cli: the
// regulations and articles index queried by `regs search`, the observed job
// call status history and the watch state.
//
// It only owns persistence. Row types are defined here (the column names of
// ARRANQUE §4) and mapping to the domain models belongs to internal/app.
package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// DB is a handle to the local SQLite database.
type DB struct {
	sql *sql.DB
}

// Open opens (and, if needed, migrates) the database at path. Opening an
// empty file creates the full schema; opening an older database upgrades it
// in place without losing data.
func Open(path string) (*DB, error) {
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("store: open %s: %w", path, err)
	}
	// A single connection keeps the WAL file consistent for CLI usage and
	// avoids SQLITE_BUSY in concurrent MCP reads.
	sqlDB.SetMaxOpenConns(1)
	db := &DB{sql: sqlDB}
	if err := db.applyPragmas(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if err := db.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return db, nil
}

func (db *DB) applyPragmas() error {
	for _, pragma := range []string{
		`PRAGMA journal_mode = WAL`,   // concurrent reads during writes
		`PRAGMA synchronous = NORMAL`, // durability without fsync per commit
		`PRAGMA busy_timeout = 5000`,  // wait instead of failing on a busy file
		`PRAGMA foreign_keys = ON`,    // articles depend on their regulation
	} {
		if _, err := db.sql.Exec(pragma); err != nil {
			return fmt.Errorf("store: %s: %w", pragma, err)
		}
	}
	return nil
}

// Close releases the database handle.
func (db *DB) Close() error {
	if err := db.sql.Close(); err != nil {
		return fmt.Errorf("store: close: %w", err)
	}
	return nil
}
