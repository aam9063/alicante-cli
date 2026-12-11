package store

import (
	"database/sql"
	"fmt"
)

// UpsertRegulation inserts or updates a regulation by its stable ID.
// sqlExecer is the slice of *sql.DB and *sql.Tx these writes need, so the
// same statement runs inside or outside a transaction.
type sqlExecer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func (db *DB) UpsertRegulation(r RegulationRow) error {
	return upsertRegulation(db.sql, r)
}

// upsertRegulation inserts or updates one norm by its stable ID.
func upsertRegulation(ex sqlExecer, r RegulationRow) error {
	_, err := ex.Exec(`INSERT INTO regulations (
			id, title, kind, subkind, area, approved_by, approved_at,
			bulletin_name, bulletin_number, bulletin_date,
			in_force_from, pdf_url, sha256, source, source_url, retrieved_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			kind = excluded.kind,
			subkind = excluded.subkind,
			area = excluded.area,
			approved_by = excluded.approved_by,
			approved_at = excluded.approved_at,
			bulletin_name = excluded.bulletin_name,
			bulletin_number = excluded.bulletin_number,
			bulletin_date = excluded.bulletin_date,
			in_force_from = excluded.in_force_from,
			pdf_url = excluded.pdf_url,
			sha256 = excluded.sha256,
			source = excluded.source,
			source_url = excluded.source_url,
			retrieved_at = excluded.retrieved_at`,
		r.ID, r.Title, r.Kind, r.Subkind, r.Area, r.ApprovedBy, r.ApprovedAt,
		r.BulletinName, r.BulletinNumber, r.BulletinDate,
		r.InForceFrom, r.PDFURL, r.SHA256, r.Source, r.SourceURL, r.RetrievedAt)
	if err != nil {
		return fmt.Errorf("store: upsert regulation %s: %w", r.ID, err)
	}
	return nil
}

// ReplaceArticles stores the current article set of a regulation: it drops
// the previous rows and their FTS entries, then indexes the new ones.
func (db *DB) ReplaceArticles(regulationID string, articles []ArticleRow) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("store: begin ReplaceArticles(%s): %w", regulationID, err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := replaceArticles(tx, regulationID, articles); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: commit ReplaceArticles(%s): %w", regulationID, err)
	}
	return nil
}

// replaceArticles rewrites the articles of one norm and their FTS entries.
// The text is folded in Go before indexing so that accents, case and
// Valencian diacritics do not hide matches (see foldText).
func replaceArticles(ex sqlExecer, regulationID string, articles []ArticleRow) error {
	if _, err := ex.Exec(`DELETE FROM articles_fts WHERE regulation_id = ?`, regulationID); err != nil {
		return fmt.Errorf("store: clear FTS for %s: %w", regulationID, err)
	}
	if _, err := ex.Exec(`DELETE FROM articles WHERE regulation_id = ?`, regulationID); err != nil {
		return fmt.Errorf("store: clear articles of %s: %w", regulationID, err)
	}
	for _, a := range articles {
		if _, err := ex.Exec(`INSERT INTO articles (regulation_id, number, heading, text, path)
			VALUES (?, ?, ?, ?, ?)`,
			regulationID, a.Number, a.Heading, a.Text, a.Path); err != nil {
			return fmt.Errorf("store: insert article %s/%s: %w", regulationID, a.Number, err)
		}
		if _, err := ex.Exec(`INSERT INTO articles_fts (regulation_id, article_number, heading, body, path)
			VALUES (?, ?, ?, ?, ?)`,
			regulationID, a.Number, foldText(a.Heading), foldText(a.Text), a.Path); err != nil {
			return fmt.Errorf("store: index article %s/%s: %w", regulationID, a.Number, err)
		}
	}
	return nil
}

// AppendJobStatus records one observed state of a job call. Repeating the
// same observation is a no-op.
func (db *DB) AppendJobStatus(s JobStatusRow) error {
	_, err := db.sql.Exec(`INSERT INTO job_status_history (job_year, nconv, status, observed_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (job_year, nconv, status, observed_at) DO NOTHING`,
		s.JobYear, s.Nconv, s.Status, s.ObservedAt)
	if err != nil {
		return fmt.Errorf("store: append job status: %w", err)
	}
	return nil
}

// JobStatusHistory returns the observed states of a job call, oldest first.
func (db *DB) JobStatusHistory(jobYear int, nconv string) ([]JobStatusRow, error) {
	rows, err := db.sql.Query(`SELECT job_year, nconv, status, observed_at
		FROM job_status_history
		WHERE job_year = ? AND nconv = ?
		ORDER BY observed_at ASC, id ASC`,
		jobYear, nconv)
	if err != nil {
		return nil, fmt.Errorf("store: job status history: %w", err)
	}
	defer rows.Close()

	var history []JobStatusRow
	for rows.Next() {
		var s JobStatusRow
		if err := rows.Scan(&s.JobYear, &s.Nconv, &s.Status, &s.ObservedAt); err != nil {
			return nil, fmt.Errorf("store: scan job status: %w", err)
		}
		history = append(history, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate job status: %w", err)
	}
	return history, nil
}

// SetWatchState records, for a watch, the identifier and the hash of the last
// entry seen (P-07: never the notice body). It replaces any previous state.
func (db *DB) SetWatchState(watchID, entryID, entryHash, updatedAt string) error {
	_, err := db.sql.Exec(`INSERT INTO watch_state (watch_id, entry_id, entry_hash, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(watch_id) DO UPDATE SET
			entry_id = excluded.entry_id,
			entry_hash = excluded.entry_hash,
			updated_at = excluded.updated_at`,
		watchID, entryID, entryHash, updatedAt)
	if err != nil {
		return fmt.Errorf("store: set watch state %s: %w", watchID, err)
	}
	return nil
}

// WatchState returns the identifier and hash of the last entry seen for a
// watch. found is false when the watch has no stored state yet.
func (db *DB) WatchState(watchID string) (entryID, entryHash string, found bool, err error) {
	err = db.sql.QueryRow(`SELECT entry_id, entry_hash FROM watch_state WHERE watch_id = ?`, watchID).
		Scan(&entryID, &entryHash)
	switch {
	case err == sql.ErrNoRows:
		return "", "", false, nil
	case err != nil:
		return "", "", false, fmt.Errorf("store: watch state %s: %w", watchID, err)
	default:
		return entryID, entryHash, true, nil
	}
}

// SaveRegulation writes one norm and its articles in a single transaction:
// either the index holds the new norm with its new text, or it keeps the
// previous one. A crash or a rejected article can never leave a fresh sha256
// next to stale text, which the incremental sync would then trust forever.
func (db *DB) SaveRegulation(r RegulationRow, articles []ArticleRow) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("store: begin SaveRegulation(%s): %w", r.ID, err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := upsertRegulation(tx, r); err != nil {
		return err
	}
	if err := replaceArticles(tx, r.ID, articles); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: commit SaveRegulation(%s): %w", r.ID, err)
	}
	return nil
}
