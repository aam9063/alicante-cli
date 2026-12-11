// Package normativa is the only package that knows the municipal regulation
// listing of the portal (SRC-NORMA, docs/ARRANQUE.md §2): the Drupal view at
// /es/normativa (front page), its twenty area filters and the ficha of each
// norma at /es/normativa/<slug>. No other package may import or interpret
// its bytes, taxonomy or field shapes (AGENTS.md §5.1).
//
// The listing is a single Drupal view without pagination (SPIKE-03 §2),
// grouped by the two-level Tipo taxonomy (h3.lineage-item). The parser
// answers exactly the rows in page order; a row that no longer matches the
// documented shape stops the parse with source_changed (exit 7) instead of
// returning fewer norms in silence (P-04). The bulletin reference of a norm
// only lives inside its PDF (SPIKE-03 §3), so the listing never carries one
// (S5): the callers mark every norm unverified until NORM-02/NORM-03 read
// the PDF (P-05).
package normativa
