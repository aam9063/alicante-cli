package normativa

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// fixtureInitiatives loads the committed capture of the listing
// (testdata/proyectos/, SPIKE-URB-PROY). Tests never transcode it.
func fixtureInitiatives(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "proyectos", "listado", "iniciativas-normativas.html"))
	if err != nil {
		t.Fatalf("reading the committed capture of the initiatives: %v", err)
	}
	return body
}

// fixtureDraftPhase mirrors one phase of the entries.json the spike committed
// next to the capture: the literal text, the link and the link text the page
// gives.
type fixtureDraftPhase struct {
	Text     string  `json:"text"`
	LinkURL  *string `json:"link_url"`
	LinkText *string `json:"link_text"`
}

type fixtureDraftDoc struct {
	URL  string `json:"url"`
	Text string `json:"text"`
}

type fixtureDraftEntry struct {
	SectionH2 string `json:"section_h2"`
	SectionH3 string `json:"section_h3"`
	Title     string `json:"title"`
	// The four phases arrive as optional top-level keys of the object.
	AprobacionInicial    *fixtureDraftPhase `json:"aprobacion_inicial"`
	ExposicionPublica    *fixtureDraftPhase `json:"exposicion_publica"`
	AprobacionDefinitiva *fixtureDraftPhase `json:"aprobacion_definitiva"`
	PublicacionBOP       *fixtureDraftPhase `json:"publicacion_bop"`
	Documentos           []fixtureDraftDoc  `json:"documentos"`
}

// draftFixturePhase is one (class, phase) row of a fixture entry.
type draftFixturePhase struct {
	class string
	phase fixtureDraftPhase
}

// phasesOf returns the fixture phases in the fixed portal order.
func (e fixtureDraftEntry) phasesOf() []draftFixturePhase {
	out := []draftFixturePhase{}
	add := func(class string, p *fixtureDraftPhase) {
		if p != nil {
			out = append(out, draftFixturePhase{class: class, phase: *p})
		}
	}
	add("aprobacion_inicial", e.AprobacionInicial)
	add("exposicion_publica", e.ExposicionPublica)
	add("aprobacion_definitiva", e.AprobacionDefinitiva)
	add("publicacion_bop", e.PublicacionBOP)
	return out
}

func fixtureDraftEntries(t *testing.T) []fixtureDraftEntry {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "proyectos", "listado", "iniciativas-normativas.entries.json"))
	if err != nil {
		t.Fatalf("reading the committed entries: %v", err)
	}
	var out []fixtureDraftEntry
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("parsing the committed entries: %v", err)
	}
	return out
}

// phaseOf returns the parsed phase of one class, or nil when the entry does
// not carry it.
func phaseOf(entry DraftEntry, class string) *DraftPhase {
	for i := range entry.Phases {
		if entry.Phases[i].Class == class {
			return &entry.Phases[i]
		}
	}
	return nil
}

// TestParseDraftsAnswersThe65CapturedEntries: the parser answers the 65
// initiatives in page order, each with its section, its title and the four
// optional phases exactly as the capture carries them (S5, T1, P-04).
func TestParseDraftsAnswersThe65CapturedEntries(t *testing.T) {
	entries, err := parseDrafts(fixtureInitiatives(t))
	if err != nil {
		t.Fatalf("parseDrafts: %v", err)
	}
	want := fixtureDraftEntries(t)
	if len(entries) != len(want) {
		t.Fatalf("parseDrafts answered %d entries, want the %d of the capture", len(entries), len(want))
	}
	for i, w := range want {
		got := entries[i]
		if got.SectionH2 != w.SectionH2 || got.SectionH3 != w.SectionH3 {
			t.Errorf("entry %d: section (%q, %q), want (%q, %q)", i, got.SectionH2, got.SectionH3, w.SectionH2, w.SectionH3)
		}
		if got.Title != w.Title {
			t.Errorf("entry %d: title %q, want %q", i, got.Title, w.Title)
		}
		for _, row := range w.phasesOf() {
			phase := phaseOf(got, row.class)
			if phase == nil {
				t.Errorf("entry %d (%q): the %s phase is missing", i, got.Title, row.class)
				continue
			}
			if phase.Text != row.phase.Text {
				t.Errorf("entry %d (%q): %s text %q, want %q", i, got.Title, row.class, phase.Text, row.phase.Text)
			}
			if row.phase.LinkURL == nil {
				if phase.LinkURL != "" {
					t.Errorf("entry %d (%q): %s link %q, want no link", i, got.Title, row.class, phase.LinkURL)
				}
			} else if phase.LinkURL != *row.phase.LinkURL {
				t.Errorf("entry %d (%q): %s link %q, want %q", i, got.Title, row.class, phase.LinkURL, *row.phase.LinkURL)
			}
			if row.phase.LinkText == nil {
				if phase.LinkText != "" {
					t.Errorf("entry %d (%q): %s link text %q, want none", i, got.Title, row.class, phase.LinkText)
				}
			} else if phase.LinkText != *row.phase.LinkText {
				t.Errorf("entry %d (%q): %s link text %q, want %q", i, got.Title, row.class, phase.LinkText, *row.phase.LinkText)
			}
		}
		if wantDocs := len(w.Documentos); len(got.Docs) != wantDocs {
			t.Errorf("entry %d (%q): %d documents, want %d", i, got.Title, len(got.Docs), wantDocs)
		}
	}
}

// TestParseDraftsShapeCounts: the counts of the capture are the shape the
// parser answers for (S5): 65 items, every phase count and the three
// documents of the initiatives in tramitación.
func TestParseDraftsShapeCounts(t *testing.T) {
	entries, err := parseDrafts(fixtureInitiatives(t))
	if err != nil {
		t.Fatalf("parseDrafts: %v", err)
	}
	counts := map[string]int{"aprobacion_inicial": 0, "exposicion_publica": 0, "aprobacion_definitiva": 0, "publicacion_bop": 0}
	docs := 0
	for _, e := range entries {
		for class := range counts {
			if phaseOf(e, class) != nil {
				counts[class]++
			}
		}
		docs += len(e.Docs)
	}
	want := map[string]int{"aprobacion_inicial": 65, "exposicion_publica": 59, "aprobacion_definitiva": 63, "publicacion_bop": 62}
	for class, n := range want {
		if counts[class] != n {
			t.Errorf("%s: %d entries carry it, want %d", class, counts[class], n)
		}
	}
	if docs != 3 {
		t.Errorf("the listing carries %d documents, want the 3 of the initiatives in tramitación", docs)
	}
}

// TestParseDraftsBothShapesOfTheDefinitivePhase: the approval is a plain
// calendar day (26 items) or the «no hubo alegaciones» sentence (37 items);
// both carry their day in the text (S5).
func TestParseDraftsBothShapesOfTheDefinitivePhase(t *testing.T) {
	entries, err := parseDrafts(fixtureInitiatives(t))
	if err != nil {
		t.Fatalf("parseDrafts: %v", err)
	}
	plain, noAllegations := 0, 0
	for _, e := range entries {
		phase := phaseOf(e, "aprobacion_definitiva")
		if phase == nil {
			continue
		}
		if strings.Contains(phase.Text, "No hubo alegaciones") {
			noAllegations++
		} else {
			plain++
		}
	}
	if plain != 26 || noAllegations != 37 {
		t.Errorf("the definitive phase: %d plain days and %d «no hubo alegaciones», want 26 and 37", plain, noAllegations)
	}
}

// TestParseDraftsDates: the day of a phase is the dd/mm/yyyy its text
// carries, parsed explicitly and never reordered (T2).
func TestParseDraftsDates(t *testing.T) {
	entries, err := parseDrafts(fixtureInitiatives(t))
	if err != nil {
		t.Fatalf("parseDrafts: %v", err)
	}
	first := entries[0]
	if first.Title != "Modificación del Reglamento Orgánico por el que se regula el Tribunal Económico Administrativo Municipal, así como el procedimiento para la resolución de las reclamaciones económico administrativas" {
		t.Fatalf("the first entry is not the Tribunal Económico: %q", first.Title)
	}
	if d := phaseOf(first, "aprobacion_inicial").Date; d == nil || d.String() != "2019-10-31" {
		t.Errorf("aprobacion_inicial date %v, want 2019-10-31", d)
	}
	if d := phaseOf(first, "exposicion_publica").Date; d == nil || d.String() != "2019-11-05" {
		t.Errorf("exposicion_publica date %v, want 2019-11-05", d)
	}
	aldes := entries[61]
	if d := phaseOf(aldes, "aprobacion_definitiva").Date; d == nil || d.String() != "2026-11-26" {
		t.Errorf("the «no hubo alegaciones» date %v, want 2026-11-26", d)
	}
}

// TestParseDraftsKeepsTheThreeDocumentLinksVerbatim: the project document
// of an initiative in tramitación keeps the href the page publishes, the
// opaque descarga-documento.php included, without resolving it (T4).
func TestParseDraftsKeepsTheThreeDocumentLinksVerbatim(t *testing.T) {
	entries, err := parseDrafts(fixtureInitiatives(t))
	if err != nil {
		t.Fatalf("parseDrafts: %v", err)
	}
	want := []struct {
		title string
		url   string
	}{
		{"Reglamento de Organización y Funcionamiento del Consejo Local de Protección Animal de Alicante", "descarga-documento.php?r=SGP&a=2018&e=283"},
		{"Modificación de los Estatutos de la Agencia Local de Desarrollo Económico y Social de Alicante", "descarga-documento.php?r=SGP&a=2026&e=113"},
		{"Modificación de la Ordenanza Municipal de Mercados de Alicante", "descarga-documento.php?r=SGP&a=2026&e=406"},
	}
	got := 0
	for _, e := range entries {
		if len(e.Docs) == 0 {
			continue
		}
		if len(e.Docs) != 1 {
			t.Fatalf("the initiative %q carries %d documents, want 1", e.Title, len(e.Docs))
		}
		doc := e.Docs[0]
		w := want[got]
		got++
		if doc.Title != w.title {
			t.Errorf("document title %q, want %q", doc.Title, w.title)
		}
		if doc.URL != w.url {
			t.Errorf("document URL %q, want the href the page publishes (%q), unresolved", doc.URL, w.url)
		}
	}
	if got != len(want) {
		t.Errorf("parsed %d documents, want %d", got, len(want))
	}
}

// TestParseDraftsItemWithoutPhases: a row whose li carries no phase
// paragraph answers honest nulls at the parse level: no phases, no dates,
// nothing invented (T5, P-04).
func TestParseDraftsItemWithoutPhases(t *testing.T) {
	body := []byte(`<html><body>
<h2>Normas Municipales en tramitación</h2>
<div class="card">
<h3 class="card-header">Ordenanzas, Reglamentos y Normas de carácter general</h3>
<ul class="list-group normas normas_tramitacion">
<li class="list-group-item"><div class="row">
<h4 class="asunto col-12">Proyecto de ordenanza sin fases en la captura</h4>
</div></li>
</ul>
</div>
</body></html>`)
	entries, err := parseDrafts(body)
	if err != nil {
		t.Fatalf("parseDrafts: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("parseDrafts answered %d entries, want 1", len(entries))
	}
	e := entries[0]
	if len(e.Phases) != 0 {
		t.Errorf("the item without phases carries %d phases, want none", len(e.Phases))
	}
	if len(e.Docs) != 0 {
		t.Errorf("the item without phases carries %d documents, want none", len(e.Docs))
	}
	if e.Title != "Proyecto de ordenanza sin fases en la captura" {
		t.Errorf("title %q, want the asunto of the row", e.Title)
	}
}

// TestParseDraftsIncoherentDateStaysNil: a day outside the calendar the text
// carries is not corrected and not clamped: the text stays verbatim and the
// date stays nil (S6, P-04).
func TestParseDraftsIncoherentDateStaysNil(t *testing.T) {
	body := []byte(`<html><body>
<h2>Normas Municipales en tramitación</h2>
<div class="card">
<h3 class="card-header">Ordenanzas, Reglamentos y Normas de carácter general</h3>
<ul class="list-group normas normas_tramitacion">
<li class="list-group-item"><div class="row">
<h4 class="asunto col-12">Proyecto con una fecha que no existe</h4>
<p class="exposicion_publica col-12 col-md-6">Exposición pública en el <a href="http://www.dip-alicante.es/bop2/pdftotal/2020/02/31_999/x.pdf">B.O.P. n 999 (31/02/2020)</a></p>
</div></li>
</ul>
</div>
</body></html>`)
	entries, err := parseDrafts(body)
	if err != nil {
		t.Fatalf("parseDrafts: %v", err)
	}
	phase := phaseOf(entries[0], "exposicion_publica")
	if phase == nil {
		t.Fatal("the exposición pública phase is missing")
	}
	if phase.Date != nil {
		t.Errorf("the incoherent day 31/02/2020 became %v, want nil", phase.Date)
	}
	if phase.Text != "Exposición pública en el B.O.P. n 999 (31/02/2020)" {
		t.Errorf("the text changed: %q", phase.Text)
	}
}

// TestParseDraftsUnknownPhaseClassPassesThrough: the parser does not close
// the phase classes: the mapping table of the use case does (T2). A class
// outside the capture flows through verbatim so the app can stop with
// source_changed instead of the parser guessing.
func TestParseDraftsUnknownPhaseClassPassesThrough(t *testing.T) {
	body := []byte(`<html><body>
<h2>Normas Municipales en tramitación</h2>
<div class="card">
<h3 class="card-header">Ordenanzas, Reglamentos y Normas de carácter general</h3>
<ul class="list-group normas normas_tramitacion">
<li class="list-group-item"><div class="row">
<h4 class="asunto col-12">Proyecto con una fase nueva</h4>
<p class="consulta_publica col-12 col-md-6">Consulta pública hasta el <a href="/consulta/1">01/03/2027</a></p>
</div></li>
</ul>
</div>
</body></html>`)
	entries, err := parseDrafts(body)
	if err != nil {
		t.Fatalf("parseDrafts: %v", err)
	}
	phase := phaseOf(entries[0], "consulta_publica")
	if phase == nil {
		t.Fatal("the unknown phase class did not flow through the parser")
	}
	if phase.Text != "Consulta pública hasta el 01/03/2027" {
		t.Errorf("text %q, want the literal sentence", phase.Text)
	}
	if phase.LinkURL != "/consulta/1" || phase.LinkText != "01/03/2027" {
		t.Errorf("link (%q, %q), want the raw href and its text", phase.LinkURL, phase.LinkText)
	}
}

// TestParseDraftsChangedShapes: a row that no longer matches the captured
// shape stops with source_changed, never with a shorter list in silence
// (T1, P-04).
func TestParseDraftsChangedShapes(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		detail string
	}{
		{
			name:   "a row that loses its asunto",
			body:   `<html><body><h2>Normas Municipales en tramitación</h2><div class="card"><h3 class="card-header">Ordenanzas</h3><ul class="list-group normas normas_tramitacion"><li class="list-group-item"><div class="row"><p class="aprobacion_inicial">Aprobación inicial en Pleno de 01/03/2027</p></div></li></ul></div></body></html>`,
			detail: "asunto",
		},
		{
			name:   "a body without cards",
			body:   `<html><body><h2>Normas Municipales en tramitación</h2></body></html>`,
			detail: "sección",
		},
		{
			name:   "a body without rows",
			body:   `<html><body><h2>Normas Municipales en tramitación</h2><div class="card"><h3 class="card-header">Ordenanzas</h3><ul class="list-group normas normas_tramitacion"></ul></div></body></html>`,
			detail: "iniciativa",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := parseDrafts([]byte(c.body))
			if err == nil {
				t.Fatal("the parse answered a shorter list instead of stopping")
			}
			e := asErrs(t, err)
			if e.Type != errs.TypeSourceChanged {
				t.Errorf("error type %q, want source_changed", e.Type)
			}
			if !strings.Contains(e.Detail, c.detail) {
				t.Errorf("detail %q does not name %q", e.Detail, c.detail)
			}
		})
	}
}

// TestParseDraftsEmptyTitleStops: a row whose asunto is empty no longer
// matches the captured shape: the parse stops (P-04).
func TestParseDraftsEmptyTitleStops(t *testing.T) {
	body := []byte(`<html><body>
<h2>Normas Municipales en tramitación</h2>
<div class="card">
<h3 class="card-header">Ordenanzas</h3>
<ul class="list-group normas normas_tramitacion">
<li class="list-group-item"><div class="row"><h4 class="asunto col-12">   </h4></div></li>
</ul>
</div>
</body></html>`)
	_, err := parseDrafts(body)
	if err == nil {
		t.Fatal("the parse answered an entry without title instead of stopping")
	}
	if e := asErrs(t, err); e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}

// draftServer serves one body for the initiatives path of the listing, so
// the fetch tests never touch the network beyond the loopback (ARRANQUE §10).
func draftServer(t *testing.T, body []byte, status ...int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		code := 200
		if len(status) > 0 {
			code = status[0]
		}
		w.WriteHeader(code)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// draftClient builds a client whose listing base points at the loopback
// server; the rest stays canonical.
func draftClient(t *testing.T, srvURL string) *Client {
	t.Helper()
	c := NewClient("", "0.1.0")
	c.draftsBase = srvURL
	return c
}

// TestFetchDraftsServesTheCapture: one polite fetch of the initiatives
// listing answers the parsed entries with the canonical source URL, the
// freshness data and the P-06 flags (T1, S7).
func TestFetchDraftsServesTheCapture(t *testing.T) {
	c := draftClient(t, draftServer(t, fixtureInitiatives(t)).URL)
	listing, err := c.FetchDrafts(context.Background(), DraftsQuery{})
	if err != nil {
		t.Fatalf("FetchDrafts: %v", err)
	}
	if len(listing.Entries) != 65 {
		t.Errorf("FetchDrafts answered %d entries, want 65", len(listing.Entries))
	}
	if listing.SourceURL != DraftsURL {
		t.Errorf("source URL %q, want the canonical %q whatever base the fetch used", listing.SourceURL, DraftsURL)
	}
	if listing.RetrievedAt.IsZero() {
		t.Error("the listing lost its retrieved_at")
	}
	if listing.FromCache {
		t.Error("the first fetch answered from cache")
	}
	second, err := c.FetchDrafts(context.Background(), DraftsQuery{})
	if err != nil {
		t.Fatalf("second FetchDrafts: %v", err)
	}
	if !second.FromCache {
		t.Error("the second fetch inside the window did not come from the cache (P-06)")
	}
	if second.RetrievedAt != listing.RetrievedAt {
		t.Error("the cached listing changed its retrieved_at")
	}
}

// TestFetchDraftsStopsOnChangedWeb: a non-2xx answer of the source is a
// changed web, with the typed error of exit 7 (T1).
func TestFetchDraftsStopsOnChangedWeb(t *testing.T) {
	c := draftClient(t, draftServer(t, []byte("not the listing"), 404).URL)
	_, err := c.FetchDrafts(context.Background(), DraftsQuery{})
	if err == nil {
		t.Fatal("a 404 answer did not stop the fetch")
	}
	if e := asErrs(t, err); e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}

// TestFetchDraftsOfflineWithoutCache: --offline with an empty in-process
// cache answers source_unavailable, never the network (§5.2).
func TestFetchDraftsOfflineWithoutCache(t *testing.T) {
	c := draftClient(t, draftServer(t, fixtureInitiatives(t)).URL)
	_, err := c.FetchDrafts(context.Background(), DraftsQuery{Offline: true})
	if err == nil {
		t.Fatal("--offline without cache did not stop")
	}
	if e := asErrs(t, err); e.Type != errs.TypeSourceUnavailable {
		t.Errorf("error type %q, want source_unavailable", e.Type)
	}
}

// TestDraftsDateOfText: the phase day comes from the first dd/mm/yyyy of the
// literal text, valid on the calendar, never reordered (T2).
func TestDraftsDateOfText(t *testing.T) {
	cases := []struct {
		text string
		want *model.Date
	}{
		{"Aprobación inicial en Pleno de 31/10/2019", datePtr(2019, 10, 31)},
		{"Exposición pública en el B.O.P. nº 210 (05/11/2019)", datePtr(2019, 11, 5)},
		{"Aprobación definitiva / Dación de cuenta al Pleno: No hubo alegaciones.\tSe da cuenta al pleno de 30/01/2020", datePtr(2020, 1, 30)},
		{"Sin fecha alguna en el texto", nil},
		{"El día 31/02/2020 no existe en el calendario", nil},
	}
	for _, c := range cases {
		got := draftsDateOf(c.text)
		if c.want == nil {
			if got != nil {
				t.Errorf("draftsDateOf(%q) = %v, want nil", c.text, got)
			}
			continue
		}
		if got == nil || got.String() != c.want.String() {
			t.Errorf("draftsDateOf(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}

func datePtr(y int, m time.Month, d int) *model.Date {
	date := model.NewDate(y, m, d)
	return &date
}
