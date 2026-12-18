package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// S2, S4, T3, T5: watch_state stores only the identifier and the hash of the
// last entry seen. P-07 forbids indexing or keeping notice bodies.
func TestWatchStateStoresOnlyIdentifierAndHash(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "alicante.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	// A full notice body must never reach the database, even if a caller
	// accidentally kept it around: the API has nowhere to put it.
	body := "Edicto de notificación a D. Juan Pérez con DNI 12345678Z sobre el expediente 2025/991."
	if err := db.SetWatchState("edictos-bop", "bop-2025-42-0007", "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08", "2025-01-02T03:04:05+01:00"); err != nil {
		t.Fatalf("SetWatchState: %v", err)
	}

	entryID, entryHash, found, err := db.WatchState("edictos-bop")
	if err != nil {
		t.Fatalf("WatchState: %v", err)
	}
	if !found {
		t.Fatal("found = false, want true for a stored watch state")
	}
	if entryID != "bop-2025-42-0007" {
		t.Errorf("entryID = %q, want %q", entryID, "bop-2025-42-0007")
	}
	if entryHash != "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08" {
		t.Errorf("entryHash = %q, want the stored hash", entryHash)
	}

	// The stored value replaces the previous one: one row per watch.
	if err := db.SetWatchState("edictos-bop", "bop-2025-42-0012", "aa", "2025-01-03T03:04:05+01:00"); err != nil {
		t.Fatalf("SetWatchState second time: %v", err)
	}
	var rowCount int
	if err := db.sql.QueryRow(`SELECT count(*) FROM watch_state WHERE watch_id = ?`, "edictos-bop").Scan(&rowCount); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rowCount != 1 {
		t.Errorf("rows for watch = %d, want 1", rowCount)
	}
	entryID, _, _, err = db.WatchState("edictos-bop")
	if err != nil {
		t.Fatalf("WatchState: %v", err)
	}
	if entryID != "bop-2025-42-0012" {
		t.Errorf("entryID after update = %q, want %q", entryID, "bop-2025-42-0012")
	}

	if _, _, found, err := db.WatchState("desconocido"); err != nil || found {
		t.Errorf("WatchState(desconocido) = found %v, err %v; want not found", found, err)
	}

	// The schema itself has no column where a body could hide.
	columns, err := watchStateColumns(t, db)
	if err != nil {
		t.Fatalf("read watch_state columns: %v", err)
	}
	want := []string{"watch_id", "entry_id", "entry_hash", "updated_at"}
	if len(columns) != len(want) {
		t.Fatalf("watch_state columns = %v, want exactly %v", columns, want)
	}
	for i, col := range want {
		if columns[i] != col {
			t.Errorf("watch_state column %d = %q, want %q", i, columns[i], col)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// The notice text never reached any database file on disk.
	for _, name := range []string{"alicante.db", "alicante.db-wal"} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			t.Fatalf("read %s: %v", name, err)
		}
		if strings.Contains(string(raw), body) {
			t.Errorf("the notice body was found in %s; P-07 forbids storing it", name)
		}
	}
}

func watchStateColumns(t *testing.T, db *DB) ([]string, error) {
	t.Helper()
	rows, err := db.sql.Query(`SELECT name FROM pragma_table_info('watch_state') ORDER BY cid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var columns []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		columns = append(columns, name)
	}
	return columns, rows.Err()
}
