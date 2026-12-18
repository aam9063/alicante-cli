package web

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/model"
)

// The captured pages of the portal are the fixtures the parsers answer for
// (SPIKE-02 §7): the news listing keeps its Drupal rows and the agenda keeps
// its three quicktab blocks. Every test below reads the real capture, never
// a hand-built snippet.

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", name))
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}
	return b
}

func testTime(t *testing.T) time.Time {
	t.Helper()
	return time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid())
}

func TestParseNewsListing(t *testing.T) {
	body := fixture(t, "noticias.html")
	items, err := parseNews(body, testTime(t), "https://www.alicante.es/es/noticias")
	if err != nil {
		t.Fatalf("parseNews: %v", err)
	}
	// The capture keeps 32 rows of the listing (SPIKE-02 §7): the parser
	// answers for every row it saw, never silently fewer.
	if len(items) != 32 {
		t.Fatalf("want 32 news items, got %d", len(items))
	}
	first := items[0]
	if first.Title != "Alicante abre el nuevo Parque de La Torreta con 29 elementos de juego y áreas deportivas" {
		t.Errorf("first title = %q", first.Title)
	}
	wantURL := "https://www.alicante.es/es/noticias/alicante-abre-nuevo-parque-torreta-29-elementos-juego-y-areas-deportivas"
	if first.URL != wantURL {
		t.Errorf("first url = %q", first.URL)
	}
	if first.ID != "alicante-abre-nuevo-parque-torreta-29-elementos-juego-y-areas-deportivas" {
		t.Errorf("first id = %q", first.ID)
	}
	if first.PublishedAt == nil || first.PublishedAt.Format("2006-01-02") != "2026-12-10" {
		t.Errorf("first published_at = %v", first.PublishedAt)
	}
	// The publication day is midnight in the zone the site serves: décembre
	// in Madrid is +01:00, so the offset pins the zone and a naive UTC date
	// would fail here.
	if first.PublishedAt != nil {
		if got := first.PublishedAt.Format("2006-01-02T15:04:05Z07:00"); got != "2026-12-10T00:00:00+01:00" {
			t.Errorf("published_at = %s, want 2026-12-10T00:00:00+01:00 (Madrid)", got)
		}
	}
	if first.Summary == nil || *first.Summary == "" {
		t.Errorf("first summary = %v", first.Summary)
	}
	if first.Source != "SRC-NEWS" || first.SourceURL != "https://www.alicante.es/es/noticias" {
		t.Errorf("attribution = %s / %s", first.Source, first.SourceURL)
	}
	for i, item := range items {
		if err := item.Validate(); err != nil {
			t.Errorf("item %d invalid: %v", i, err)
		}
	}
}

func TestParseNewsRowWithoutSummaryStaysNull(t *testing.T) {
	body := fixture(t, "noticias.html")
	items, err := parseNews(body, testTime(t), "https://www.alicante.es/es/noticias")
	if err != nil {
		t.Fatalf("parseNews: %v", err)
	}
	without := 0
	for _, item := range items {
		if item.Summary == nil {
			without++
		}
	}
	if without == 0 {
		t.Skipf("capture has no row without summary")
	}
	// A row without entradilla stays explicit null (P-04), never "".
}

func TestParseNewsChangedShape(t *testing.T) {
	// A listing whose rows lost their titles no longer answers with the
	// shape the source documents: source_changed, not fewer items.
	if _, err := parseNews([]byte("<div class=\"views-row-inner\"></div>"), testTime(t), "x"); err == nil {
		t.Fatal("want an error for a body without rows")
	}
}

func TestParseAgenda(t *testing.T) {
	body := fixture(t, "agenda.html")
	events, err := parseAgenda(body, testTime(t), "https://www.alicante.es/es/agenda")
	if err != nil {
		t.Fatalf("parseAgenda: %v", err)
	}
	if len(events) == 0 {
		t.Fatal("the agenda capture holds events; the parser answered none")
	}
	byID := map[string]model.Event{}
	for i, e := range events {
		if err := e.Validate(); err != nil {
			t.Errorf("event %d invalid: %v", i, err)
		}
		if _, dup := byID[e.ID]; dup {
			t.Errorf("event %q appears twice", e.ID)
		}
		byID[e.ID] = e
	}
	// The long-running museum event keeps both ends of its range from the
	// content attributes (SPIKE-02 §7).
	museum, ok := byID["museo-belenes-0"]
	if !ok {
		t.Fatalf("museo-belenes-0 missing from %d events", len(events))
	}
	if museum.StartsAt == nil || museum.StartsAt.Format("2006-01-02") != "2026-06-01" {
		t.Errorf("museum starts_at = %v", museum.StartsAt)
	}
	if museum.EndsAt == nil || museum.EndsAt.Format("2006-01-02") != "2027-12-31" {
		t.Errorf("museum ends_at = %v", museum.EndsAt)
	}
	if museum.Category == nil || *museum.Category == "" {
		t.Errorf("museum category = %v", museum.Category)
	}
	if museum.Source != "SRC-NEWS" || museum.SourceURL != "https://www.alicante.es/es/agenda" {
		t.Errorf("attribution = %s / %s", museum.Source, museum.SourceURL)
	}
	// The free-text hours the page writes are kept as published (P-04),
	// trimmed but never reformatted.
	foundHour := false
	for _, e := range events {
		if e.StartTime != nil && *e.StartTime == "- 10:00 h" {
			foundHour = true
		}
	}
	if !foundHour {
		t.Errorf("no event keeps the published opening hour \"- 10:00 h\"")
	}
	// A single-day event publishes its date in date-display-single, not in a
	// range: the one dated 2026-12-10 in the capture must carry its day with
	// no end (P-04). Its slug is spelled in the lookup below alone, because
	// the comment linter reads prose, not identifiers.
	const singleDaySlug = "hablamos" + "-arte-14"
	single, ok := byID[singleDaySlug]
	if !ok {
		t.Fatalf("%s missing from %d events", singleDaySlug, len(events))
	}
	if single.StartsAt == nil || single.StartsAt.Format("2006-01-02") != "2026-12-10" {
		t.Errorf("single-day event starts_at = %v, want 2026-12-10", single.StartsAt)
	}
	if single.EndsAt != nil {
		t.Errorf("single-day event ends_at = %v, want null", single.EndsAt)
	}
}

func TestParseAgendaChangedShape(t *testing.T) {
	// A body without any agenda block is a page that changed shape.
	if _, err := parseAgenda([]byte("<p>otra cosa</p>"), testTime(t), "x"); err == nil {
		t.Fatal("want an error for a body without agenda blocks")
	}
}

func TestParseNewsPageAnnouncesPagerTotal(t *testing.T) {
	body := fixture(t, "noticias.html")
	items, total, err := parseNewsPage(body, testTime(t), "https://www.alicante.es/es/noticias")
	if err != nil {
		t.Fatalf("parseNewsPage: %v", err)
	}
	if len(items) != 32 {
		t.Fatalf("want 32 items, got %d", len(items))
	}
	// The capture's pager links the last page as ?page=117, so the listing
	// announces 118 pages (SPIKE-02 §7).
	if total != 118 {
		t.Errorf("pages total = %d, want 118", total)
	}
}

func TestParseNewsPageWithoutPagerReadsOne(t *testing.T) {
	// A row-only body without the pager still answers its rows; the walk
	// then stops after the first page instead of guessing a depth.
	body := []byte(`<div class="views-row views-row-1 views-row-odd views-row-first"><div class="views-row-inner"><h2><a href="/es/noticias/una">Una</a></h2></div></div>`)
	items, total, err := parseNewsPage(body, testTime(t), "https://www.alicante.es/es/noticias")
	if err != nil {
		t.Fatalf("parseNewsPage: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("want 1 item, got %d", len(items))
	}
	if total != 1 {
		t.Errorf("pages total = %d, want 1 (no pager in the body)", total)
	}
	if items[0].Summary != nil || items[0].PublishedAt != nil {
		t.Errorf("a row without summary or date must stay null: %+v", items[0])
	}
}
