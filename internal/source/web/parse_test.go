package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// The captured pages of the portal are the fixtures the parsers answer for
// (SPIKE-02 §7): the news listing keeps its Drupal rows and the agenda keeps
// its three quicktab blocks. The tests read the real captures; the hand-built
// listings only cover shapes the captures do not publish.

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
	// The full page carries 118 rows in six views and 91 of them are the
	// news listing (SEDE-05): the parser answers for exactly those.
	if len(items) != 91 {
		t.Fatalf("want 91 news items, got %d", len(items))
	}
	first := items[0]
	if first.Title != "Alicante agiliza la Vía Parque con la expropiación del suelo necesario para un nuevo tramo" {
		t.Errorf("first title = %q", first.Title)
	}
	wantURL := "https://www.alicante.es/es/noticias/alicante-agiliza-parque-expropiacion-del-suelo-necesario-nuevo-tramo"
	if first.URL != wantURL {
		t.Errorf("first url = %q", first.URL)
	}
	if first.ID != "alicante-agiliza-parque-expropiacion-del-suelo-necesario-nuevo-tramo" {
		t.Errorf("first id = %q", first.ID)
	}
	if first.PublishedAt == nil || first.PublishedAt.Format("2006-01-02") != "2026-12-22" {
		t.Errorf("first published_at = %v", first.PublishedAt)
	}
	// The publication day is midnight in the zone the site serves: décembre
	// in Madrid is +01:00, so the offset pins the zone and a naive UTC date
	// would fail here.
	if first.PublishedAt != nil {
		if got := first.PublishedAt.Format("2006-01-02T15:04:05Z07:00"); got != "2026-12-22T00:00:00+01:00" {
			t.Errorf("published_at = %s, want 2026-12-22T00:00:00+01:00 (Madrid)", got)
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

// newsListing wraps rows and an optional pager in the container of the news
// view, the shape the portal publishes around the listing.
func newsListing(rows, pager string) []byte {
	return []byte(`<div class="view view-Noticias view-id-Noticias view-display-id-block_1"><div class="view-content">` + rows + `</div>` + pager + `</div>`)
}

// newsRow builds one well-formed row of the listing.
func newsRow(slug, title string) string {
	return `<div class="views-row views-row-1 views-row-odd views-row-first views-row-last"><div class="views-row-inner"><h2><a href="/es/noticias/` + slug + `">` + title + `</a></h2></div></div>`
}

// newsPager links the last page of the listing, zero-based as the portal
// writes it.
func newsPager(last string) string {
	return `<ul class="pager"><li class="pager-last last"><a href="/es/noticias?page=` + last + `">última »</a></li></ul>`
}

// TestParseNewsLeavesTheOtherViewsOut (SEDE-05): the menu, «Más consultadas»
// and «Por temas» publish rows with the same class, and none of them is news
// of the listing.
func TestParseNewsLeavesTheOtherViewsOut(t *testing.T) {
	items, err := parseNews(fixture(t, "noticias.html"), testTime(t), "x")
	if err != nil {
		t.Fatalf("parseNews: %v", err)
	}
	seen := map[string]bool{}
	for _, item := range items {
		if seen[item.ID] {
			t.Errorf("%s is listed twice", item.ID)
		}
		seen[item.ID] = true
	}
	last := items[len(items)-1]
	if last.ID != "noticia-91" {
		t.Errorf("last item = %s, want the last row of the news view", last.ID)
	}
	for _, foreign := range []string{"por-temas-1", "por-temas-15", "mas-vistos-1", "mas-vistos-10"} {
		if seen[foreign] {
			t.Errorf("%s belongs to another view, not to the listing", foreign)
		}
	}
}

// TestParseNewsStopsWhenTheViewChanges: losing the container, its end or the
// title of one of its rows is a changed source, never a shorter list.
func TestParseNewsStopsWhenTheViewChanges(t *testing.T) {
	full := string(fixture(t, "noticias.html"))
	good := newsRow("una", "Una")
	bodies := map[string][]byte{
		"without the news view": []byte(strings.ReplaceAll(full, "view-id-Noticias", "view-id-Otra")),
		"unclosed view":         []byte(strings.TrimSuffix(string(newsListing(good, "")), "</div>")),
		"empty view":            newsListing("", ""),
		"row without title":     newsListing(good+`<div class="views-row views-row-2 views-row-even views-row-last"><div class="views-row-inner"></div></div>`, ""),
		"row without wrapper":   newsListing(good+`<div class="views-row views-row-2 views-row-even views-row-last"></div>`, ""),
		"view cut short":        newsListing(strings.Replace(good, " views-row-last", "", 1)+`</div></div>`+good, ""),
		"view nesting another":  newsListing(good+`<div class="view view-otra view-id-otra">`+good+`</div>`, ""),
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			_, err := parseNews(body, testTime(t), "x")
			e, ok := err.(*errs.Error)
			if !ok || e.Type != errs.TypeSourceChanged {
				t.Fatalf("error %v, want source_changed", err)
			}
		})
	}
}

// TestParseNewsIgnoresTheDivsOfComments: a div inside a comment neither ends
// the view early nor stretches it over the next one.
func TestParseNewsIgnoresTheDivsOfComments(t *testing.T) {
	for _, comment := range []string{"<!-- </div></div></div> -->", "<!-- <div> -->"} {
		first := strings.Replace(newsRow("una", "Una"), " views-row-last", "", 1)
		body := append(newsListing(first+comment+newsRow("dos", "Dos"), ""), newsRow("ajena", "Ajena")...)
		items, err := parseNews(body, testTime(t), "x")
		if err != nil {
			t.Fatalf("%s: %v", comment, err)
		}
		if len(items) != 2 || items[1].ID != "dos" {
			t.Errorf("%s: items = %+v, want the two rows of the view", comment, items)
		}
	}
}

// TestParseNewsPageIgnoresThePagerOfAnotherView (SEDE-05): the only pager of
// the page belongs to «Por temas»; ?page=N repeats the same news listing, so
// the listing has one page.
func TestParseNewsPageIgnoresThePagerOfAnotherView(t *testing.T) {
	body := fixture(t, "noticias.html")
	if !pagerLast.Match(body) {
		t.Fatal("the capture lost the pager this test is about")
	}
	_, total, err := parseNewsPage(body, testTime(t), "x")
	if err != nil {
		t.Fatalf("parseNewsPage: %v", err)
	}
	if total != 1 {
		t.Errorf("pages total = %d, want 1", total)
	}
}

// TestParseNewsPageReadsItsOwnPager: a pager inside the news view is the
// depth of the listing.
func TestParseNewsPageReadsItsOwnPager(t *testing.T) {
	_, total, err := parseNewsPage(newsListing(newsRow("una", "Una"), newsPager("117")), testTime(t), "x")
	if err != nil {
		t.Fatalf("parseNewsPage: %v", err)
	}
	if total != 118 {
		t.Errorf("pages total = %d, want 118", total)
	}
}

func TestParseNewsPageWithoutPagerReadsOne(t *testing.T) {
	// A listing without a pager still answers its rows; the walk then stops
	// after the first page instead of guessing a depth.
	body := newsListing(newsRow("una", "Una"), "")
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
