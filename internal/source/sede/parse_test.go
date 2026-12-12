package sede

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// captureBytes loads the committed capture of /inhabiles.php (SPIKE-02, full
// page of 2026-12-10): the only shape the parser is allowed to know.
func captureBytes(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", "inhabiles.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// retrieved is a fixed instant for the stamps of every parsed holiday.
var retrieved = time.Date(2026, 12, 10, 12, 49, 3, 0, time.FixedZone("CET", 3600))

// TestParseInhabilesCapture parses the committed capture: one published year
// (2026) and its 14 listed holidays, each with the date and the name the
// prose gives (SPIKE-02 §5), in page order sorted by date.
func TestParseInhabilesCapture(t *testing.T) {
	years, holidays, err := parseInhabiles(captureBytes(t), retrieved, InhabilesURL)
	if err != nil {
		t.Fatalf("parseInhabiles: %v", err)
	}
	if len(years) != 1 || years[0] != 2026 {
		t.Fatalf("years %v, want [2026]: the capture publishes one year only", years)
	}
	if len(holidays) != 14 {
		t.Fatalf("got %d holidays, want the 14 listed entries of the capture", len(holidays))
	}
	wantFirst := struct{ id, date, name string }{"inhabil-2026-01-01", "2026-01-01", "AÑO NUEVO"}
	first := holidays[0]
	if first.ID != wantFirst.id {
		t.Errorf("first id %q, want %q", first.ID, wantFirst.id)
	}
	if first.Date.String() != wantFirst.date {
		t.Errorf("first date %q, want %q", first.Date.String(), wantFirst.date)
	}
	if first.Name != wantFirst.name {
		t.Errorf("first name %q, want %q", first.Name, wantFirst.name)
	}
	if first.Scope != nil {
		t.Errorf("first scope %v, want null: the page does not mark the scope of AÑO NUEVO (P-04, T2)", *first.Scope)
	}
	if first.Source != SourceID || first.SourceURL != InhabilesURL {
		t.Errorf("first base %q/%q, want %s/%s", first.Source, first.SourceURL, SourceID, InhabilesURL)
	}
	if first.RetrievedAt != retrieved {
		t.Errorf("first retrieved_at %v, want %v", first.RetrievedAt, retrieved)
	}
}

// TestParseInhabilesScopeOnlyWhenThePageSaysIt is T2: the scope comes from
// the literal marker the page writes into the name («(Fiesta Comunidad)»,
// «(Fiesta Local)»); a day without a marker stays null, and the scope is
// never inferred from the date or the name (P-04).
func TestParseInhabilesScopeOnlyWhenThePageSaysIt(t *testing.T) {
	_, holidays, err := parseInhabiles(captureBytes(t), retrieved, InhabilesURL)
	if err != nil {
		t.Fatalf("parseInhabiles: %v", err)
	}
	byDate := map[string]model.Holiday{}
	for _, h := range holidays {
		byDate[h.Date.String()] = h
	}
	if h := byDate["2026-03-19"]; h.Name != "SAN JOSÉ (Fiesta Comunidad)" {
		t.Errorf("2026-03-19 name %q, want the verbatim prose of the capture", h.Name)
	} else if h.Scope == nil || *h.Scope != model.ScopeAutonomico {
		t.Errorf("2026-03-19 scope %v, want autonomico: the page marks it «Fiesta Comunidad»", h.Scope)
	}
	if h := byDate["2026-06-24"]; h.Scope == nil || *h.Scope != model.ScopeLocal {
		t.Errorf("2026-06-24 scope %v, want local: the page marks it «Fiesta Local»", h.Scope)
	}
	for _, day := range []string{"2026-01-01", "2026-01-06", "2026-04-03", "2026-05-01", "2026-08-15", "2026-12-08", "2026-12-25"} {
		if h := byDate[day]; h.Scope != nil {
			t.Errorf("%s scope %v, want null: the page does not mark how far it reaches", day, *h.Scope)
		}
	}
}

// TestParseInhabilesSortedByDate: the holidays come out in calendar order,
// whatever the order of the sections of the page.
func TestParseInhabilesSortedByDate(t *testing.T) {
	_, holidays, err := parseInhabiles(captureBytes(t), retrieved, InhabilesURL)
	if err != nil {
		t.Fatalf("parseInhabiles: %v", err)
	}
	for i := 1; i < len(holidays); i++ {
		if !holidays[i-1].Date.Time().Before(holidays[i].Date.Time()) {
			t.Errorf("holiday %d (%s) does not follow %d (%s) in calendar order",
				i, holidays[i].Date, i-1, holidays[i-1].Date)
		}
	}
}

// TestParseInhabilesRejectsEntryWithoutColon is the worst-failure-direction
// guard: a listed entry that slips even slightly (no colon after
// `</strong>`) must stop the parse, never be skipped in silence; a silent
// skip would make `holidays check` answer «hábil» for a day the source
// lists as non-working. The count of `<li …><strong` starts of the section
// must match the entries actually parsed.
func TestParseInhabilesRejectsEntryWithoutColon(t *testing.T) {
	body := captureBytes(t)
	broken := replaceOnce(t, body, "<strong>1 de enero de 2026</strong>: AÑO NUEVO", "<strong>1 de enero de 2026</strong> AÑO NUEVO")
	_, _, err := parseInhabiles(broken, retrieved, InhabilesURL)
	assertSourceChanged(t, err)
}

// TestParseInhabilesRejectsUnknownMonth pins the month map: an unknown month
// name («1 de enro de 2026») is a date the parser cannot read, so the parse
// stops instead of guessing (P-04).
func TestParseInhabilesRejectsUnknownMonth(t *testing.T) {
	body := captureBytes(t)
	broken := replaceOnce(t, body, "<strong>1 de enero de 2026</strong>", "<strong>1 de enro de 2026</strong>")
	_, _, err := parseInhabiles(broken, retrieved, InhabilesURL)
	assertSourceChanged(t, err)
}

// TestParseInhabilesRejectsImpossibleDate is the round-trip guard: a prose
// date that does not exist («30 de febrero de 2026») must never be
// normalised into a real day (the Go clock would overflow it into
// 2026-03-02); the parse stops with source_changed.
func TestParseInhabilesRejectsImpossibleDate(t *testing.T) {
	body := captureBytes(t)
	broken := replaceOnce(t, body, "<strong>1 de enero de 2026</strong>", "<strong>30 de febrero de 2026</strong>")
	_, _, err := parseInhabiles(broken, retrieved, InhabilesURL)
	assertSourceChanged(t, err)
}

// TestParseInhabilesRejectsImpossibleLeapDate is the leap-year half of the
// round-trip guard: «29 de febrero de 2027» does not exist and must not be
// overflowed into 2027-03-01 (its own year section, so the section-year
// guard does not fire first).
func TestParseInhabilesRejectsImpossibleLeapDate(t *testing.T) {
	body := []byte("<html><body><h3>Año 2027</h3><ul><li><strong>29 de febrero de 2027</strong>: DÍA IMPOSIBLE</li></ul></body></html>")
	_, _, err := parseInhabiles(body, retrieved, InhabilesURL)
	assertSourceChanged(t, err)
}

// TestParseInhabilesRejectsDateOutsideItsSection: an entry whose date does
// not belong to the year of its section is a page that changed shape, not
// data to normalize: the parse stops with source_changed (exit code 7).
func TestParseInhabilesRejectsDateOutsideItsSection(t *testing.T) {
	body := captureBytes(t)
	broken := replaceOnce(t, body, "<strong>1 de enero de 2026</strong>", "<strong>1 de enero de 2027</strong>")
	_, _, err := parseInhabiles(broken, retrieved, InhabilesURL)
	assertSourceChanged(t, err)
}

// TestParseInhabilesRejectsPageWithoutYear: without the year header the page
// is no longer the documented shape: nothing may be guessed from the dates
// alone (L4).
func TestParseInhabilesRejectsPageWithoutYear(t *testing.T) {
	body := captureBytes(t)
	broken := replaceOnce(t, body, "<h3>Año 2026</h3>", "<h3>Otro asunto</h3>")
	_, _, err := parseInhabiles(broken, retrieved, InhabilesURL)
	assertSourceChanged(t, err)
}

// TestParseInhabilesRejectsDuplicateDate: the same day listed twice inside
// one year is a page the parser does not know.
func TestParseInhabilesRejectsDuplicateDate(t *testing.T) {
	body := captureBytes(t)
	entry := "<li><strong>1 de enero de 2026</strong>: AÑO NUEVO</li>\n"
	broken := replaceOnce(t, body, entry, entry+entry)
	_, _, err := parseInhabiles(broken, retrieved, InhabilesURL)
	assertSourceChanged(t, err)
}

// TestParseInhabilesRejectsEmptySection: a year header with no listed day
// is not an empty calendar the caller could read as "no holidays": the parse
// stops (L3: silence is never a calendar).
func TestParseInhabilesRejectsEmptySection(t *testing.T) {
	body := []byte("<html><body><h3>Año 2026</h3><ul></ul></body></html>")
	_, _, err := parseInhabiles(body, retrieved, InhabilesURL)
	assertSourceChanged(t, err)
}

// replaceOnce replaces the first occurrence of old in body with new, failing
// the test when old is not there, so a capture edit never silently no-ops.
func replaceOnce(t *testing.T, body []byte, old, new string) []byte {
	t.Helper()
	if !strings.Contains(string(body), old) {
		t.Fatalf("the capture does not contain %q; the fixture edit would not run", old)
	}
	return []byte(strings.Replace(string(body), old, new, 1))
}

// assertSourceChanged checks that err is the typed source_changed error
// (exit code 7, §6.3).
func assertSourceChanged(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("want a source_changed error, got nil")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("%v is not a typed error", err)
	}
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}
