package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// migration is one schema version: the SQL to apply plus, optionally, a Go
// step that runs inside the same transaction (SQL alone cannot express the
// Go-side text folding the FTS backfill needs, see foldText).
type migration struct {
	sql string
	fn  func(ctx context.Context, tx txContext) error
}

// txContext is what a migration step needs from its transaction; *sql.Conn,
// the connection migrate pins, satisfies it.
type txContext interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// migrations holds every schema version in order. The applied version is
// stored in PRAGMA user_version: a database at version N gets migrations
// N+1..len(migrations) applied on the next Open, in wrapped transactions, so
// older databases upgrade in place without data loss.
var migrations = []migration{
	{
		// 1: regulations and their articles (ARRANQUE §4, §7.3).
		sql: `CREATE TABLE IF NOT EXISTS regulations (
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
	},
	{
		// 2: the FTS5 index for `regs search` (text is pre-folded in Go, see
		// foldText) and the remaining §7.3 tables. The index is created
		// empty, so the Go step backfills the articles migration 1 already
		// stored: an older database must be searchable right after Open,
		// before any re-sync.
		sql: `CREATE VIRTUAL TABLE IF NOT EXISTS articles_fts USING fts5(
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
		fn: backfillArticlesFTS,
	},
	{
		// 3: keep the FTS index consistent when articles disappear: the
		// articles table cascades deletes to regulations, but articles_fts is
		// a virtual table without foreign keys, so a trigger mirrors every
		// article removal into the index. Without it, deleting a regulation
		// left orphan index rows that still matched queries.
		sql: `CREATE TRIGGER IF NOT EXISTS articles_fts_cascade_delete
	AFTER DELETE ON articles
BEGIN
	DELETE FROM articles_fts
	WHERE regulation_id = old.regulation_id AND article_number = old.number;
END;`,
	},
	{
		// 4: the facility index of `places` (DIA-02): one row per sheet
		// `places sync` stores, with its FTS entry for `--grep`. The name and
		// the body the index holds are pre-folded in Go (foldText), the same
		// trade-off the article index keeps: search folds, display keeps the
		// original text.
		sql: `CREATE TABLE IF NOT EXISTS facilities (
		slug TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		kind TEXT NOT NULL DEFAULT '',
		lineage TEXT NOT NULL DEFAULT '',
		address TEXT NOT NULL DEFAULT '',
		phones TEXT NOT NULL DEFAULT '',
		email TEXT NOT NULL DEFAULT '',
		schedule TEXT NOT NULL DEFAULT '',
		description TEXT NOT NULL DEFAULT '',
		district TEXT NOT NULL DEFAULT '',
		guide_url TEXT NOT NULL DEFAULT '',
		latitude REAL,
		longitude REAL,
		published_at TEXT NOT NULL DEFAULT '',
		changed_at TEXT NOT NULL DEFAULT '',
		source_url TEXT NOT NULL DEFAULT '',
		retrieved_at TEXT NOT NULL DEFAULT '',
		sha256 TEXT NOT NULL DEFAULT ''
	);
	CREATE VIRTUAL TABLE IF NOT EXISTS facilities_fts USING fts5(
		slug UNINDEXED,
		name,
		body,
		tokenize = 'unicode61'
	);`,
	},
}

// backfillArticlesFTS indexes, in Go with foldText, every stored article that
// is not in articles_fts yet. It only fills missing rows, so a migration that
// runs twice (two processes racing on the same old database) cannot duplicate
// entries.
func backfillArticlesFTS(ctx context.Context, tx txContext) error {
	rows, err := tx.QueryContext(ctx, `SELECT a.regulation_id, a.number, a.heading, a.text, a.path
		FROM articles AS a
		WHERE NOT EXISTS (
			SELECT 1 FROM articles_fts AS f
			WHERE f.regulation_id = a.regulation_id AND f.article_number = a.number
		)`)
	if err != nil {
		return fmt.Errorf("store: list articles to backfill: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var regID, number, heading, text, path string
		if err := rows.Scan(&regID, &number, &heading, &text, &path); err != nil {
			return fmt.Errorf("store: scan article to backfill: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO articles_fts (regulation_id, article_number, heading, body, path)
			VALUES (?, ?, ?, ?, ?)`,
			regID, number, foldText(heading), foldText(text), path); err != nil {
			return fmt.Errorf("store: backfill index for %s/%s: %w", regID, number, err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("store: iterate articles to backfill: %w", err)
	}
	return nil
}

// migrate applies every pending migration. Each step runs in a BEGIN
// IMMEDIATE transaction with user_version re-read inside the transaction, so
// two processes opening the same old database serialize: the second one waits
// for the write lock, sees the version the first advanced and skips the
// steps already applied. A plain deferred BEGIN would let both processes read
// the same version and both run the same step, which only converged by luck
// while every statement was `IF NOT EXISTS`; the Go backfill and any future
// `ALTER TABLE` would break it.
func (db *DB) migrate() error {
	ctx := context.Background()
	conn, err := acquireMigrationConn(ctx, db.sql)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	for {
		// BEGIN IMMEDIATE takes the write lock up front: waiting here, not
		// after reading user_version, is what keeps concurrent opens from
		// agreeing on a stale version.
		if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
			return fmt.Errorf("store: begin migration: %w", err)
		}
		version, err := userVersion(ctx, conn)
		if err != nil {
			_, _ = conn.ExecContext(ctx, `ROLLBACK`)
			return err
		}
		if version >= len(migrations) {
			// Nothing pending: release the write lock another process may be
			// waiting for.
			if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
				return fmt.Errorf("store: release migration lock: %w", err)
			}
			return nil
		}
		if err := applyMigration(ctx, conn, version, migrations[version]); err != nil {
			_, _ = conn.ExecContext(ctx, `ROLLBACK`)
			return err
		}
		if err := setUserVersion(ctx, conn, version+1); err != nil {
			_, _ = conn.ExecContext(ctx, `ROLLBACK`)
			return err
		}
		if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
			return fmt.Errorf("store: commit migration %d: %w", version+1, err)
		}
	}
}

// acquireMigrationConn pins one connection for the whole upgrade path.
// Creating that physical connection runs the DSN pragmas, and converting the
// journal mode to WAL needs exclusive access: SQLite returns SQLITE_BUSY
// immediately for a journal mode change, without consulting busy_timeout.
// Two processes opening the same old database can hit exactly that, so the
// acquisition retries a bounded number of times before giving up.
func acquireMigrationConn(ctx context.Context, sqlDB *sql.DB) (*sql.Conn, error) {
	const attempts, retryDelay = 6, 50 * time.Millisecond
	var err error
	for attempt := 1; attempt <= attempts; attempt++ {
		var conn *sql.Conn
		conn, err = sqlDB.Conn(ctx)
		if err == nil {
			return conn, nil
		}
		if !isBusy(err) {
			return nil, fmt.Errorf("store: connection for migrations: %w", err)
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("store: connection for migrations: %w", ctx.Err())
		case <-time.After(retryDelay):
		}
	}
	return nil, fmt.Errorf("store: connection for migrations after %d attempts: %w", attempts, err)
}

// isBusy reports whether err is SQLITE_BUSY, optionally wrapped.
func isBusy(err error) bool {
	var se *sqlite.Error
	return errors.As(err, &se) && se.Code() == sqlite3.SQLITE_BUSY
}

// applyMigration runs the SQL of migration number version+1 (version is the
// 0-based index) and its Go step, if any, inside an open transaction.
func applyMigration(ctx context.Context, tx txContext, version int, m migration) error {
	if _, err := tx.ExecContext(ctx, m.sql); err != nil {
		return fmt.Errorf("store: apply migration %d: %w", version+1, err)
	}
	if m.fn != nil {
		if err := m.fn(ctx, tx); err != nil {
			return fmt.Errorf("store: backfill migration %d: %w", version+1, err)
		}
	}
	return nil
}

func userVersion(ctx context.Context, tx txContext) (int, error) {
	rows, err := tx.QueryContext(ctx, `PRAGMA user_version`)
	if err != nil {
		return 0, fmt.Errorf("store: read schema version: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		return 0, fmt.Errorf("store: read schema version: no row returned")
	}
	var version int
	if err := rows.Scan(&version); err != nil {
		return 0, fmt.Errorf("store: scan schema version: %w", err)
	}
	return version, rows.Err()
}

func setUserVersion(ctx context.Context, tx txContext, version int) error {
	// user_version cannot be parameterized: the version is an integer derived
	// from len(migrations), never from user input.
	if _, err := tx.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d`, version)); err != nil {
		return fmt.Errorf("store: set schema version %d: %w", version, err)
	}
	return nil
}
