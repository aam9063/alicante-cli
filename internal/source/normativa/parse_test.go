package normativa

import (
	"encoding/json"
	"errors"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// fixtureBody loads one committed capture of the normativa listing
// (testdata/normativa/, SPIKE-03). Tests never transcode it.
func fixtureBody(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "normativa", "listado", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// fixtureEntry mirrors one row of the *.entries.json files the spike
// committed next to the captures. The area files carry no kind0/kind1: the
// group alone is their expected type.
type fixtureEntry struct {
	Group string `json:"group"`
	Kind0 string `json:"kind0"`
	Kind1 string `json:"kind1"`
	Slug  string `json:"slug"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

func fixtureEntries(t *testing.T, name string) []fixtureEntry {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "normativa", "listado", name))
	if err != nil {
		t.Fatalf("reading the committed entries %s: %v", name, err)
	}
	var out []fixtureEntry
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("parsing the committed entries %s: %v", name, err)
	}
	return out
}

// wantTitle normalises a fixture title to what the parser must answer: the
// fixture keeps the raw entity form and the outer spaces of the HTML
// (&quot;Alicante Cultura&quot; with a trailing space); the parser decodes
// entities and trims the outer whitespace, never the inner text.
func wantTitle(raw string) string {
	return strings.TrimSpace(html.UnescapeString(raw))
}

func asErrs(t *testing.T, err error) *errs.Error {
	t.Helper()
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("%v is not a typed error", err)
	}
	return e
}

// TestParseIndexMatchesTheCommittedEntries: the parser of the front page
// answers exactly the 154 entries of the committed capture, in page order
// (SPIKE-03 §2, S3, S4), each one with the stable id of its Drupal node
// (`node-normativa-<n>`), the two-level Tipo and the ficha URL.
func TestParseIndexMatchesTheCommittedEntries(t *testing.T) {
	want := fixtureEntries(t, "normativa.index.entries.json")
	got, err := parseList(fixtureBody(t, "normativa.index.html"), time.Unix(0, 0).UTC())
	if err != nil {
		var e *errs.Error
		if errors.As(err, &e) {
			t.Fatalf("parseList: %v [%s]", err, e.Detail)
		}
		t.Fatalf("parseList: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("got %d entries, want the %d of the capture", len(got), len(want))
	}
	ids := map[string]bool{}
	for i := range got {
		if got[i].Slug != want[i].Slug {
			t.Errorf("entry %d slug %q, want %q", i, got[i].Slug, want[i].Slug)
		}
		if got[i].URL != want[i].URL {
			t.Errorf("entry %d url %q, want %q", i, got[i].URL, want[i].URL)
		}
		if got[i].Title != wantTitle(want[i].Title) {
			t.Errorf("entry %d title %q, want %q", i, got[i].Title, wantTitle(want[i].Title))
		}
		if got[i].Type != want[i].Kind0 {
			t.Errorf("entry %d type %q, want %q", i, got[i].Type, want[i].Kind0)
		}
		if got[i].Subtype != want[i].Kind1 {
			t.Errorf("entry %d subtype %q, want %q", i, got[i].Subtype, want[i].Kind1)
		}
		if got[i].Group != want[i].Group {
			t.Errorf("entry %d group %q, want %q", i, got[i].Group, want[i].Group)
		}
		if !strings.HasPrefix(got[i].ID, "normativa-") {
			t.Errorf("entry %d id %q is not the Drupal node id of the row", i, got[i].ID)
		}
		if ids[got[i].ID] {
			t.Errorf("entry %d repeats the id %q", i, got[i].ID)
		}
		ids[got[i].ID] = true
	}
	// The first row of the capture pins the id scheme: the impuesto node
	// carries `id="node-normativa-92"` in the markup.
	if got[0].Slug != "impuesto-actividades-economicas" || got[0].ID != "normativa-92" {
		t.Errorf("first entry = %s/%s, want impuesto-actividades-economicas/normativa-92", got[0].Slug, got[0].ID)
	}
}

// TestParseAreaPagesMatchTheirCommittedEntries: the same parser answers the
// area listing pages (four of the twenty committed filters, S3) with their
// entries in page order.
func TestParseAreaPagesMatchTheirCommittedEntries(t *testing.T) {
	for _, area := range []string{"hacienda", "trafico-y-transportes", "servicios-sociales", "asociacionismo-y-participacion"} {
		name := "area." + area + ".html"
		want := fixtureEntries(t, "area."+area+".entries.json")
		got, err := parseList(fixtureBody(t, name), time.Unix(0, 0).UTC())
		if err != nil {
			t.Fatalf("parseList(%s): %v", name, err)
		}
		if len(got) != len(want) {
			t.Fatalf("got %d entries for %s, want the %d of the capture", len(got), area, len(want))
		}
		for i := range got {
			if got[i].Slug != want[i].Slug {
				t.Errorf("%s entry %d slug %q, want %q", area, i, got[i].Slug, want[i].Slug)
			}
			if got[i].Title != wantTitle(want[i].Title) {
				t.Errorf("%s entry %d title %q, want %q", area, i, got[i].Title, wantTitle(want[i].Title))
			}
			if got[i].URL != want[i].URL {
				t.Errorf("%s entry %d url %q, want %q", area, i, got[i].URL, want[i].URL)
			}
			if got[i].Group != want[i].Group {
				t.Errorf("%s entry %d group %q, want %q", area, i, got[i].Group, want[i].Group)
			}
		}
	}
}

// TestParseListDecodesEntitiesButKeepsTheRestOfTheTitle: the titles carry
// HTML entities in the page (&quot;); the parser decodes them and keeps the
// inner spacing of the source untouched (P-04).
func TestParseListDecodesEntitiesButKeepsTheRestOfTheTitle(t *testing.T) {
	got, err := parseList(fixtureBody(t, "normativa.index.html"), time.Unix(0, 0).UTC())
	if err != nil {
		var e *errs.Error
		if errors.As(err, &e) {
			t.Fatalf("parseList: %v [%s]", err, e.Detail)
		}
		t.Fatalf("parseList: %v", err)
	}
	found := false
	for _, e := range got {
		if strings.Contains(e.Title, `"Alicante Cultura"`) {
			found = true
		}
		if strings.Contains(e.Title, "&quot;") {
			t.Errorf("title %q keeps the raw entity form", e.Title)
		}
	}
	if !found {
		t.Error("no entry decoded the &quot; entity of the capture")
	}
}

// TestParseListStopsOnARowWithoutTitle: a row the listing opens but that no
// longer carries the title link is a changed page: the parse stops with
// source_changed (exit 7) instead of returning fewer norms in silence.
func TestParseListStopsOnARowWithoutTitle(t *testing.T) {
	body := []byte(`<h3><span class="lineage-item lineage-item-level-0">Reglamentos</span></h3>
<ul><li><div about="/es/normativa/una" id="node-normativa-1"></div></li>
<li><div about="/es/normativa/otra" id="node-normativa-2"><div class="field field-name-title"><div class="field-item" property="dc:title"><a href="/es/normativa/otra">Otra</a></div></div></div></li></ul>`)
	_, err := parseList(body, time.Unix(0, 0).UTC())
	e := asErrs(t, err)
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
	if errs.ExitCode(e.Type) != 7 {
		t.Errorf("exit code %d, want 7", errs.ExitCode(e.Type))
	}
	if !strings.Contains(e.Detail, "1") {
		t.Errorf("detail %q does not name the broken row", e.Detail)
	}
}

// TestParseListStopsOnARowWithoutNodeID: the Drupal node id is the stable id
// (S4); a row without it cannot be identified, so the parse stops.
func TestParseListStopsOnARowWithoutNodeID(t *testing.T) {
	body := []byte(`<h3><span class="lineage-item lineage-item-level-0">Reglamentos</span></h3>
<ul><li><div about="/es/normativa/una"><div class="field field-name-title"><div class="field-item" property="dc:title"><a href="/es/normativa/una">Una</a></div></div></div></li></ul>`)
	_, err := parseList(body, time.Unix(0, 0).UTC())
	e := asErrs(t, err)
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}

// TestParseListStopsWithoutGroupHeaders: a body with rows but no h3 lineage
// header is not the documented shape (the two-level Tipo is the group, S3).
func TestParseListStopsWithoutGroupHeaders(t *testing.T) {
	body := []byte(`<ul><li><div about="/es/normativa/una" id="node-normativa-1"><div class="field field-name-title"><div class="field-item" property="dc:title"><a href="/es/normativa/una">Una</a></div></div></div></li></ul>`)
	_, err := parseList(body, time.Unix(0, 0).UTC())
	e := asErrs(t, err)
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}

// TestParseListStopsOnAnUnknownGroup: a taxonomy Tipo this version of the
// parser does not know is a changed taxonomy, not a guess (P-04): the parse
// stops and names the unknown type.
func TestParseListStopsOnAnUnknownGroup(t *testing.T) {
	body := []byte(`<h3><span class="lineage-item lineage-item-level-0">Directivos</span></h3>
<ul><li><div about="/es/normativa/una" id="node-normativa-1"><div class="field field-name-title"><div class="field-item" property="dc:title"><a href="/es/normativa/una">Una</a></div></div></div></li></ul>`)
	_, err := parseList(body, time.Unix(0, 0).UTC())
	e := asErrs(t, err)
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
	if !strings.Contains(e.Detail, "Directivos") {
		t.Errorf("detail %q does not name the unknown type", e.Detail)
	}
}

// TestKnownTaxonomyTypesAreClosed pins the closed set of Tipo groups the
// capture carries (SPIKE-03 §2): the parser rejects anything else, so a new
// group in the portal never degrades into a guessed kind.
func TestKnownTaxonomyTypesAreClosed(t *testing.T) {
	want := []string{
		"Ordenanzas fiscales", "Ordenanzas reguladoras", "Reglamentos",
		"Estatutos", "Decretos y acuerdos", "Instrucciones", "Otra normativa",
	}
	if len(knownTypes) != len(want) {
		t.Fatalf("knownTypes holds %d entries, want %d", len(knownTypes), len(want))
	}
	for _, k := range want {
		if !knownTypes[k] {
			t.Errorf("knownTypes misses %q", k)
		}
	}
}

// TestParseListEmptyBodyStops: a body without a single row cannot answer as
// data; it is a changed page.
func TestParseListEmptyBodyStops(t *testing.T) {
	_, err := parseList([]byte("<html><body><h3></h3></body></html>"), time.Unix(0, 0).UTC())
	e := asErrs(t, err)
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}
