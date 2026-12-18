package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func openTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "alicante.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return db
}

// S1, T1: opening an empty file creates the full schema without CGO.
func TestOpenCreatesSchemaInEmptyFile(t *testing.T) {
	db := openTestDB(t)

	var version int
	if err := db.sql.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	if version != len(migrations) {
		t.Fatalf("schema version = %d, want %d", version, len(migrations))
	}
	for _, table := range []string{"regulations", "articles", "articles_fts", "job_status_history", "watch_state"} {
		var name string
		err := db.sql.QueryRow(
			`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table,
		).Scan(&name)
		if err != nil {
			t.Fatalf("table %q missing after Open: %v", table, err)
		}
	}
}

// S1, T1: concurrency pragmas are applied on every open.
func TestOpenAppliesConcurrencyPragmas(t *testing.T) {
	db := openTestDB(t)

	for _, tc := range []struct {
		pragma string
		want   string
	}{
		{"journal_mode", "wal"},
		{"foreign_keys", "1"},
		{"synchronous", "1"},
		{"busy_timeout", "5000"},
	} {
		var got string
		if err := db.sql.QueryRow("PRAGMA " + tc.pragma).Scan(&got); err != nil {
			t.Fatalf("PRAGMA %s: %v", tc.pragma, err)
		}
		if got != tc.want {
			t.Errorf("PRAGMA %s = %q, want %q", tc.pragma, got, tc.want)
		}
	}
}

// MINOR: the pragmas live in the DSN, so every connection the pool opens —
// including replacement connections after a crashed one — inherits them, not
// just the first one. Force a second physical connection and check both.
func TestPragmasInheritedByReplacementConnection(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	db.sql.SetMaxOpenConns(2)

	conns := make([]*sql.Conn, 2)
	for i := range conns {
		c, err := db.sql.Conn(ctx)
		if err != nil {
			t.Fatalf("open physical connection %d: %v", i, err)
		}
		defer func() {
			if err := c.Close(); err != nil {
				t.Errorf("close connection %d: %v", i, err)
			}
		}()
		conns[i] = c
	}

	for i, c := range conns {
		var got string
		if err := c.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&got); err != nil {
			t.Fatalf("PRAGMA foreign_keys on connection %d: %v", i, err)
		}
		if got != "1" {
			t.Errorf("PRAGMA foreign_keys on connection %d = %q, want 1", i, got)
		}
		if err := c.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&got); err != nil {
			t.Fatalf("PRAGMA busy_timeout on connection %d: %v", i, err)
		}
		if got != "5000" {
			t.Errorf("PRAGMA busy_timeout on connection %d = %q, want 5000", i, got)
		}
	}
}

// T2: opening an already migrated database is a no-op and keeps its data.
func TestOpenCurrentDatabaseTwiceKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alicante.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	reg := RegulationRow{ID: "ord-fiscal-ibex-2025", Title: "Ordenanza fiscal del IBEX"}
	if err := db.UpsertRegulation(reg); err != nil {
		t.Fatalf("UpsertRegulation: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}

	db, err = Open(path)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("second Close: %v", err)
		}
	}()

	var title string
	err = db.sql.QueryRow(`SELECT title FROM regulations WHERE id = ?`, reg.ID).Scan(&title)
	if err != nil {
		t.Fatalf("regulation lost after reopen: %v", err)
	}
	if title != reg.Title {
		t.Errorf("title = %q, want %q", title, reg.Title)
	}
}
