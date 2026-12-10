// Package sede reads the pages of sedeelectronica.alicante.es this CLI
// serves (ARRANQUE §2.1, SRC-SEDE). For now it owns one page only: the
// calendar of non-working days of /inhabiles.php (SPIKE-02 §5, SEDE-02). It
// is the only place that knows the shape of that page: every other package
// goes through it via internal/app (AGENTS.md §5.1).
//
// The page publishes one year at a time (the committed capture holds 2026
// alone), so a year it does not publish is never answered as a working day:
// the caller sees which years the calendar covers.
package sede
