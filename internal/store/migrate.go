package store

import "fmt"

// migrations holds every schema version in order. The applied version is
// stored in PRAGMA user_version: a database at version N gets migrations
// N+1..len(migrations) applied on the next Open, in wrapped transactions, so
// older databases upgrade in place without data loss.
var migrations = []string{
	// 1: regulations and their articles (ARRANQUE §4, §7.3).
	`CREATE TABLE IF NOT EXISTS regulations (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		kind TEXT NOT NULL,
		subkind TEXT NOT NULL DEFAULT '',
		area TEXT NOT NULL DEFAULT '',
		approved_by TEXT NOT NULL DEFAULT '',
		approved_at TEXT NOT NULL DEFAULT '',
		bulletin_name TEXT NOT NULL DEFAULT '',
		bulletin_number TEXT NOT NULL DEFAULT '',
		bulletin_date TEXT NOT NULL DEFAULT '',
		in_force_from TEXT NOT NULL DEFAULT '',
		pdf_url TEXT NOT NULL DEFAULT '',
		sha256 TEXT NOT NULL DEFAULT '',
		source TEXT NOT NULL DEFAULT '',
		source_url TEXT NOT NULL DEFAULT '',
		retrieved_at TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE IF NOT EXISTS articles (
		regulation_id TEXT NOT NULL REFERENCES regulations(id) ON DELETE CASCADE,
		number TEXT NOT NULL,
		heading TEXT NOT NULL DEFAULT '',
		text TEXT NOT NULL DEFAULT '',
		path TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (regulation_id, number)
	);`,
	// 2: the FTS5 index for `regs search` (text is pre-folded in Go, see
	// foldText) and the remaining §7.3 tables.
	`CREATE VIRTUAL TABLE IF NOT EXISTS articles_fts USING fts5(
		regulation_id UNINDEXED,
		article_number UNINDEXED,
		heading,
		body,
		path UNINDEXED,
		tokenize = 'unicode61'
	);
	CREATE TABLE IF NOT EXISTS job_status_history (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		job_year INTEGER NOT NULL,
		nconv TEXT NOT NULL,
		status TEXT NOT NULL,
		observed_at TEXT NOT NULL,
		UNIQUE (job_year, nconv, status, observed_at)
	);
	CREATE TABLE IF NOT EXISTS watch_state (
		watch_id TEXT PRIMARY KEY,
		entry_id TEXT NOT NULL,
		entry_hash TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);`,
}

// migrate applies every pending migration, one wrapped transaction each.
func (db *DB) migrate() error {
	var version int
	if err := db.sql.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return fmt.Errorf("store: read schema version: %w", err)
	}
	for next := version; next < len(migrations); next++ {
		tx, err := db.sql.Begin()
		if err != nil {
			return fmt.Errorf("store: begin migration %d: %w", next+1, err)
		}
		if _, err := tx.Exec(migrations[next]); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("store: apply migration %d: %w", next+1, err)
		}
		// user_version cannot be parameterized: the version is an integer
		// derived from len(migrations), never from user input.
		if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, next+1)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("store: set schema version %d: %w", next+1, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("store: commit migration %d: %w", next+1, err)
		}
	}
	return nil
}
