package store

import (
	"database/sql"
	"path/filepath"
	"sync"
	"testing"
)

// seedOldDatabase builds, by hand, the database shape an installation could
// have after the first migration shipped: user_version = 1, regulations and
// articles stored, no FTS index yet.
func seedOldDatabase(t *testing.T, path string) {
	t.Helper()
	if len(migrations) < 2 {
		t.Fatalf("need at least two migrations to test an upgrade, have %d", len(migrations))
	}
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open old database: %v", err)
	}
	if _, err := old.Exec(migrations[0].sql); err != nil {
		t.Fatalf("apply first migration by hand: %v", err)
	}
	if _, err := old.Exec(`PRAGMA user_version = 1`); err != nil {
		t.Fatalf("pin old schema version: %v", err)
	}
	if _, err := old.Exec(`INSERT INTO regulations (id, title, kind) VALUES (?, ?, ?)`,
		"reg-vieja", "Ordenanza de convivencia", "ordenanza"); err != nil {
		t.Fatalf("seed old regulation: %v", err)
	}
	if _, err := old.Exec(`INSERT INTO articles (regulation_id, number, heading, text, path)
		VALUES (?, ?, ?, ?, ?)`,
		"reg-vieja", "3", "Días inhábiles", "Los plazos no cuentan los días inhàbils.", "Capítulo I"); err != nil {
		t.Fatalf("seed old article: %v", err)
	}
	if err := old.Close(); err != nil {
		t.Fatalf("close old database: %v", err)
	}
}

// T2, T5: opening an older database upgrades it in place, without data loss.
func TestOpenUpgradesOlderDatabaseWithoutDataLoss(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alicante.db")
	seedOldDatabase(t, path)

	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open upgraded: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})

	var version int
	if err := db.sql.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	if version != len(migrations) {
		t.Fatalf("schema version = %d, want %d", version, len(migrations))
	}

	var title string
	if err := db.sql.QueryRow(`SELECT title FROM regulations WHERE id = ?`, "reg-vieja").Scan(&title); err != nil {
		t.Fatalf("seeded regulation lost during migration: %v", err)
	}
	if title != "Ordenanza de convivencia" {
		t.Errorf("title = %q, want %q", title, "Ordenanza de convivencia")
	}

	// The FTS index must be re-syncable for the migrated rows and watch_state
	// must be usable straight after the upgrade.
	arts := []ArticleRow{{
		Number:  "3",
		Heading: "Días inhábiles",
		Text:    "Los plazos no cuentan los días inhàbils.",
		Path:    "Capítulo I",
	}}
	if err := db.ReplaceArticles("reg-vieja", arts); err != nil {
		t.Fatalf("ReplaceArticles after upgrade: %v", err)
	}
	hits, err := db.SearchArticles("inhabil", 10)
	if err != nil {
		t.Fatalf("SearchArticles after upgrade: %v", err)
	}
	if len(hits) != 1 || hits[0].RegulationID != "reg-vieja" || hits[0].ArticleNumber != "3" {
		t.Fatalf("search after upgrade = %+v, want one hit on reg-vieja/3", hits)
	}
	if err := db.SetWatchState("edictos-bop", "e-1", "h-1", "2025-01-01T00:00:00+01:00"); err != nil {
		t.Fatalf("SetWatchState after upgrade: %v", err)
	}
}

// MAJOR: migration 2 used to create articles_fts empty and never backfilled
// the articles migration 1 already stored, so opening an existing
// user_version = 1 database silently left SearchArticles returning nothing.
// The assertion is immediate: search right after Open, before any re-sync.
func TestOpenUpgradesOlderDatabaseBackfillsFTS(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alicante.db")
	seedOldDatabase(t, path)

	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})

	hits, err := db.SearchArticles("inhabil", 10)
	if err != nil {
		t.Fatalf("SearchArticles right after Open: %v", err)
	}
	if len(hits) != 1 || hits[0].RegulationID != "reg-vieja" || hits[0].ArticleNumber != "3" {
		t.Fatalf("search right after Open = %+v, want one hit on reg-vieja/3 before any re-sync", hits)
	}

	// The backfill must also be idempotent: exactly one index row per article.
	var n int
	if err := db.sql.QueryRow(`SELECT count(*) FROM articles_fts WHERE regulation_id = ?`, "reg-vieja").Scan(&n); err != nil {
		t.Fatalf("count articles_fts rows: %v", err)
	}
	if n != 1 {
		t.Errorf("articles_fts rows for reg-vieja = %d, want 1", n)
	}
}

// MAJOR: the migration loop used to read user_version outside the
// transaction and commit each step separately, so two processes opening the
// same old database both read version 1 and both applied the same step. With
// BEGIN IMMEDIATE and the version re-read inside the transaction, the second
// process waits for the write lock, sees the version the first advanced and
// skips the steps already applied.
func TestConcurrentOpenOnOldDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alicante.db")
	seedOldDatabase(t, path)

	const openers = 2
	dbs := make([]*DB, openers)
	errs := make([]error, openers)
	var wg sync.WaitGroup
	for i := 0; i < openers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			dbs[i], errs[i] = Open(path)
		}(i)
	}
	wg.Wait()
	for i := 0; i < openers; i++ {
		if errs[i] != nil {
			t.Fatalf("concurrent Open %d: %v", i, errs[i])
		}
		i := i
		t.Cleanup(func() {
			if err := dbs[i].Close(); err != nil {
				t.Errorf("Close: %v", err)
			}
		})
	}

	for i, db := range dbs {
		var version int
		if err := db.sql.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
			t.Fatalf("read user_version on opener %d: %v", i, err)
		}
		if version != len(migrations) {
			t.Errorf("opener %d: user_version = %d, want %d", i, version, len(migrations))
		}
		hits, err := db.SearchArticles("inhabil", 10)
		if err != nil {
			t.Fatalf("SearchArticles on opener %d: %v", i, err)
		}
		if len(hits) != 1 {
			t.Errorf("opener %d: len(hits) = %d, want 1", i, len(hits))
		}
	}

	// Every migration step must have been applied exactly once, not twice:
	// a duplicated backfill would double the index rows for reg-vieja.
	var n int
	if err := dbs[0].sql.QueryRow(`SELECT count(*) FROM articles_fts WHERE regulation_id = ?`, "reg-vieja").Scan(&n); err != nil {
		t.Fatalf("count articles_fts rows: %v", err)
	}
	if n != 1 {
		t.Errorf("articles_fts rows for reg-vieja = %d, want 1 (each step applied exactly once)", n)
	}
}

// MINOR: ON DELETE CASCADE cleans `articles` but not `articles_fts`, which is
// a virtual table without foreign keys; the trigger added in migration 3
// mirrors every article removal into the index, so no orphan index row
// survives a deleted regulation.
func TestDeletingRegulationLeavesNoOrphanIndexRows(t *testing.T) {
	db := openTestDB(t)
	seedRegulationWithArticles(t, db, "ord-orphan", []ArticleRow{
		{Number: "1", Text: "Contiene la palabra farola en su texto.", Path: ""},
	})
	if _, err := db.sql.Exec(`DELETE FROM regulations WHERE id = ?`, "ord-orphan"); err != nil {
		t.Fatalf("delete regulation: %v", err)
	}

	hits, err := db.SearchArticles("farola", 10)
	if err != nil {
		t.Fatalf("SearchArticles: %v", err)
	}
	if len(hits) != 0 {
		t.Errorf("after deleting the regulation, len(hits) = %d, want 0", len(hits))
	}
	var n int
	if err := db.sql.QueryRow(`SELECT count(*) FROM articles_fts WHERE regulation_id = ?`, "ord-orphan").Scan(&n); err != nil {
		t.Fatalf("count orphan articles_fts rows: %v", err)
	}
	if n != 0 {
		t.Errorf("orphan articles_fts rows = %d, want 0", n)
	}
}
