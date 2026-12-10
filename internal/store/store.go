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
	"net/url"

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
	// The pragmas travel in the DSN so every connection the pool opens —
	// including replacement connections after a crashed one — inherits them,
	// not just the first one. busy_timeout goes first: the driver applies
	// _pragma values in order, and any later statement of a fresh connection
	// (including journal_mode itself) may hit a file another process is
	// writing. url.Values encodes the values so Windows paths stay intact:
	// without a `file:` prefix the driver strips the query and hands the
	// plain path to SQLite.
	params := url.Values{}
	params.Add("_pragma", "busy_timeout(5000)")  // wait instead of failing on a busy file
	params.Add("_pragma", "journal_mode(WAL)")   // concurrent reads during writes
	params.Add("_pragma", "synchronous(NORMAL)") // durability without fsync per commit
	params.Add("_pragma", "foreign_keys(1)")     // articles depend on their regulation

	sqlDB, err := sql.Open("sqlite", path+"?"+params.Encode())
	if err != nil {
		return nil, fmt.Errorf("store: open %s: %w", path, err)
	}
	// A single connection keeps the WAL file consistent for CLI usage and
	// avoids SQLITE_BUSY in concurrent MCP reads.
	sqlDB.SetMaxOpenConns(1)
	db := &DB{sql: sqlDB}
	if err := db.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return db, nil
}

// Close releases the database handle.
func (db *DB) Close() error {
	if err := db.sql.Close(); err != nil {
		return fmt.Errorf("store: close: %w", err)
	}
	return nil
}
