package store

// The read side of the regulations index (NORM-03, tasks T3/T4): what
// `regs show --offline` serves and what the incremental sync checks. The
// write side (UpsertRegulation, ReplaceArticles) lives in tables.go.

import (
	"database/sql"
	"fmt"
	"strings"
)

// Regulation reads one stored regulation whole, in the §4 column order of
// RegulationRow. found=false for an id the sync never stored: the honest
// empty of `regs show --offline` (T4).
func (db *DB) Regulation(id string) (RegulationRow, bool, error) {
	row := db.sql.QueryRow(`SELECT id, title, kind, subkind, area, approved_by, approved_at,
			bulletin_name, bulletin_number, bulletin_date,
			in_force_from, pdf_url, sha256, source, source_url, retrieved_at
		FROM regulations WHERE id = ?`, id)
	var r RegulationRow
	err := row.Scan(&r.ID, &r.Title, &r.Kind, &r.Subkind, &r.Area, &r.ApprovedBy, &r.ApprovedAt,
		&r.BulletinName, &r.BulletinNumber, &r.BulletinDate,
		&r.InForceFrom, &r.PDFURL, &r.SHA256, &r.Source, &r.SourceURL, &r.RetrievedAt)
	switch {
	case err == sql.ErrNoRows:
		return RegulationRow{}, false, nil
	case err != nil:
		return RegulationRow{}, false, fmt.Errorf("store: read regulation %s: %w", id, err)
	default:
		return r, true, nil
	}
}

// Articles returns the stored articles of one regulation, in numeric order
// of their number (the order the norm publishes them, the order `regs show`
// renders). The order is the natural order of the number as an integer when
// it parses as one, the plain lexicographic order otherwise.
func (db *DB) Articles(regulationID string) ([]ArticleRow, error) {
	rows, err := db.sql.Query(`SELECT number, heading, text, path
		FROM articles WHERE regulation_id = ?`, regulationID)
	if err != nil {
		return nil, fmt.Errorf("store: articles of %s: %w", regulationID, err)
	}
	defer rows.Close()

	var articles []ArticleRow
	for rows.Next() {
		var a ArticleRow
		if err := rows.Scan(&a.Number, &a.Heading, &a.Text, &a.Path); err != nil {
			return nil, fmt.Errorf("store: scan article of %s: %w", regulationID, err)
		}
		articles = append(articles, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate articles of %s: %w", regulationID, err)
	}
	sortArticles(articles)
	return articles, nil
}

// sortArticles orders the articles by their numeric value when every number
// parses as one (1, 2, ..., 96), falling back to the stored order otherwise,
// so article 10 never lands between 1 and 2.
func sortArticles(articles []ArticleRow) {
	numeric := true
	for _, a := range articles {
		if !isDigits(a.Number) {
			numeric = false
			break
		}
	}
	if !numeric {
		return
	}
	for i := 1; i < len(articles); i++ {
		for j := i; j > 0 && articleLess(articles[j].Number, articles[j-1].Number); j-- {
			articles[j], articles[j-1] = articles[j-1], articles[j]
		}
	}
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func articleLess(a, b string) bool {
	// Both are digit strings here: compare by length first (10 > 9), then
	// lexicographically inside the same length.
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return strings.Compare(a, b) < 0
}

// RegulationSHA256 returns the hash of the stored PDF body of one norm, the
// identity the incremental sync compares against (T3). found=false for an
// id the sync never stored.
func (db *DB) RegulationSHA256(id string) (string, bool, error) {
	row := db.sql.QueryRow(`SELECT sha256 FROM regulations WHERE id = ?`, id)
	var sha string
	err := row.Scan(&sha)
	switch {
	case err == sql.ErrNoRows:
		return "", false, nil
	case err != nil:
		return "", false, fmt.Errorf("store: sha256 of %s: %w", id, err)
	default:
		return sha, true, nil
	}
}
