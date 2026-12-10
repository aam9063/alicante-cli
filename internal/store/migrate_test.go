package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// T2, T5: opening an older database upgrades it in place, without data loss.
// The old database is hand-built with only the first migration applied, the
// shape an installation could have after CORE-04 ships its first schema.
func TestOpenUpgradesOlderDatabaseWithoutDataLoss(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alicante.db")
	if len(migrations) < 2 {
		t.Fatalf("need at least two migrations to test an upgrade, have %d", len(migrations))
	}
	{
		old, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatalf("open old database: %v", err)
		}
		if _, err := old.Exec(migrations[0]); err != nil {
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
