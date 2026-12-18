package store

// This file holds the facility index of `places` (DIA-02): one row per
// sheet `places sync` stored, upserted by slug, with its own FTS entries
// for `--grep`. The mapping to the answer belongs to internal/app; this
// package only owns persistence (the same division the regulations index
// keeps).

import (
	"database/sql"
	"fmt"
)

// SaveFacility writes one facility and its search entries in a single
// transaction: the index holds the new sheet or the previous one, never a
// fresh sha256 next to stale text (the rule SaveRegulation keeps).
func (db *DB) SaveFacility(r FacilityRow) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("store: begin SaveFacility(%s): %w", r.Slug, err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := saveFacility(tx, r); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: commit SaveFacility(%s): %w", r.Slug, err)
	}
	return nil
}

// saveFacility upserts the row and replaces its FTS entries. sqlExecer is
// the slice of *sql.DB and *sql.Tx these writes need.
func saveFacility(ex sqlExecer, r FacilityRow) error {
	if _, err := ex.Exec(`INSERT INTO facilities (
			slug, title, kind, lineage, address, phones, email, schedule,
			description, district, guide_url, latitude, longitude,
			published_at, changed_at, source_url, retrieved_at, sha256
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(slug) DO UPDATE SET
			title = excluded.title,
			kind = excluded.kind,
			lineage = excluded.lineage,
			address = excluded.address,
			phones = excluded.phones,
			email = excluded.email,
			schedule = excluded.schedule,
			description = excluded.description,
			district = excluded.district,
			guide_url = excluded.guide_url,
			latitude = excluded.latitude,
			longitude = excluded.longitude,
			published_at = excluded.published_at,
			changed_at = excluded.changed_at,
			source_url = excluded.source_url,
			retrieved_at = excluded.retrieved_at,
			sha256 = excluded.sha256`,
		r.Slug, r.Title, r.Kind, r.Lineage, r.Address, r.Phones, r.Email, r.Schedule,
		r.Description, r.District, r.GuideURL, r.Latitude, r.Longitude,
		r.PublishedAt, r.ChangedAt, r.SourceURL, r.RetrievedAt, r.SHA256); err != nil {
		return fmt.Errorf("store: upsert facility %s: %w", r.Slug, err)
	}
	if _, err := ex.Exec(`DELETE FROM facilities_fts WHERE slug = ?`, r.Slug); err != nil {
		return fmt.Errorf("store: clear FTS for %s: %w", r.Slug, err)
	}
	if _, err := ex.Exec(`INSERT INTO facilities_fts (slug, name, body)
		VALUES (?, ?, ?)`,
		r.Slug, foldText(r.Title), foldText(r.Title+"\n"+r.Kind+"\n"+r.Lineage+"\n"+
			r.Address+"\n"+r.Description+"\n"+r.Schedule+"\n"+r.District)); err != nil {
		return fmt.Errorf("store: index facility %s: %w", r.Slug, err)
	}
	return nil
}

// facilityColumns is the projection the three reads share.
const facilityColumns = `slug, title, kind, lineage, address, phones, email, schedule,
	description, district, guide_url, latitude, longitude,
	published_at, changed_at, source_url, retrieved_at, sha256`

// Facility answers one stored facility; found is false when the index has
// none.
func (db *DB) Facility(slug string) (FacilityRow, bool, error) {
	row, found, err := queryFacility(db.sql.QueryRow(
		`SELECT `+facilityColumns+` FROM facilities WHERE slug = ?`, slug))
	if err != nil {
		return FacilityRow{}, false, err
	}
	return row, found, nil
}

// FacilitySHA256 returns the sha256 the index holds for a sheet; found is
// false when the index has none. The incremental walk of `places sync`
// compares it before storing.
func (db *DB) FacilitySHA256(slug string) (string, bool, error) {
	var sha string
	err := db.sql.QueryRow(`SELECT sha256 FROM facilities WHERE slug = ?`, slug).Scan(&sha)
	switch {
	case err == sql.ErrNoRows:
		return "", false, nil
	case err != nil:
		return "", false, fmt.Errorf("store: facility sha256 %s: %w", slug, err)
	default:
		return sha, true, nil
	}
}

// Facilities lists every stored facility in title order: the answer of
// `places` without --grep.
func (db *DB) Facilities() ([]FacilityRow, error) {
	rows, err := db.sql.Query(`SELECT ` + facilityColumns + ` FROM facilities ORDER BY title COLLATE NOCASE, slug`)
	if err != nil {
		return nil, fmt.Errorf("store: list facilities: %w", err)
	}
	defer rows.Close()
	return scanFacilities(rows)
}

// SearchFacilities runs the FTS query of `places --grep` over the facility
// index, best first. Every query token must match (implicit AND), folded,
// so accents and case never hide a hit. A limit of zero or less returns
// all matches.
func (db *DB) SearchFacilities(query string, limit int) ([]FacilityRow, error) {
	tokens := searchTokens(query)
	if len(tokens) == 0 {
		return nil, nil
	}
	if limit <= 0 {
		// SQLite reads LIMIT 0 as "no rows"; the documented contract of this
		// method is that zero or less means every match.
		limit = -1
	}
	rows, err := db.sql.Query(`SELECT `+facilityColumns+` FROM facilities
		WHERE slug IN (SELECT slug FROM facilities_fts WHERE facilities_fts MATCH ?)
		ORDER BY title COLLATE NOCASE, slug
		LIMIT ?`,
		ftsQuery(tokens), limit)
	if err != nil {
		return nil, fmt.Errorf("store: search facilities: %w", err)
	}
	defer rows.Close()
	return scanFacilities(rows)
}

// scanFacilities drains a facility query into rows.
func scanFacilities(rows *sql.Rows) ([]FacilityRow, error) {
	var out []FacilityRow
	for rows.Next() {
		var (
			r        FacilityRow
			latitude sql.NullFloat64
			long     sql.NullFloat64
		)
		if err := rows.Scan(&r.Slug, &r.Title, &r.Kind, &r.Lineage, &r.Address,
			&r.Phones, &r.Email, &r.Schedule, &r.Description, &r.District,
			&r.GuideURL, &latitude, &long, &r.PublishedAt, &r.ChangedAt,
			&r.SourceURL, &r.RetrievedAt, &r.SHA256); err != nil {
			return nil, fmt.Errorf("store: scan facility: %w", err)
		}
		if latitude.Valid {
			lat := latitude.Float64
			r.Latitude = &lat
		}
		if long.Valid {
			lon := long.Float64
			r.Longitude = &lon
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate facilities: %w", err)
	}
	return out, nil
}

// queryFacility scans one facility row; found is false on sql.ErrNoRows.
func queryFacility(row *sql.Row) (FacilityRow, bool, error) {
	var (
		r        FacilityRow
		latitude sql.NullFloat64
		long     sql.NullFloat64
	)
	err := row.Scan(&r.Slug, &r.Title, &r.Kind, &r.Lineage, &r.Address,
		&r.Phones, &r.Email, &r.Schedule, &r.Description, &r.District,
		&r.GuideURL, &latitude, &long, &r.PublishedAt, &r.ChangedAt,
		&r.SourceURL, &r.RetrievedAt, &r.SHA256)
	switch {
	case err == sql.ErrNoRows:
		return FacilityRow{}, false, nil
	case err != nil:
		return FacilityRow{}, false, fmt.Errorf("store: scan facility: %w", err)
	}
	if latitude.Valid {
		lat := latitude.Float64
		r.Latitude = &lat
	}
	if long.Valid {
		lon := long.Float64
		r.Longitude = &lon
	}
	return r, true, nil
}
