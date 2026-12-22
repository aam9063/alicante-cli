package transparencia

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// fixtureServer serves the committed captures over 127.0.0.1, the only host
// a test may touch (ARRANQUE §10): the budget listing, the exercise
// documentation page of 2025, its two chapter-summary PDFs, and the
// credit-modifications listing, each under its canonical path.
func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	pages := map[string]struct {
		body []byte
		typ  string
	}{
		"partidas-presupuestarias":                       {capture(t, "presupuestos.html"), "text/html; charset=utf-8"},
		"modificaciones-presupuestarias":                 {capture(t, "modificaciones.html"), "text/html; charset=utf-8"},
		"presupuesto-general-ayuntamiento-alicante-2025": {capture(t, "presupuesto-2025.html"), "text/html; charset=utf-8"},
		"01-ingresos-resumen-capitulos_0.pdf":            {capture(t, "ingresos-resumen-capitulos-2025.pdf"), "application/pdf"},
		"03-gastos-resumen-capitulos.pdf":                {capture(t, "gastos-resumen-capitulos-2025.pdf"), "application/pdf"},
		"alicante-ejercicio-2026":                        {capture(t, "presupuesto-2026.html"), "text/html; charset=utf-8"},
		"alicante-2024":                                  {capture(t, "presupuesto-2024.html"), "text/html; charset=utf-8"},
		"01-resumen-capitulos-ingresos.pdf":              {capture(t, "ingresos-resumen-capitulos-2024.pdf"), "application/pdf"},
		"03-caratula-presup-gastos-enmiendas.pdf":        {capture(t, "gastos-resumen-capitulos-2024.pdf"), "application/pdf"},
		"2022-ejercicio-2023":                            {capture(t, "presupuesto-2023.html"), "text/html; charset=utf-8"},
		"2018-formato-reutilizable":                      {capture(t, "presupuesto-2018.html"), "text/html; charset=utf-8"},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for suffix, page := range pages {
			if strings.HasSuffix(r.URL.Path, suffix) {
				w.Header().Set("Content-Type", page.typ)
				_, _ = w.Write(page.body)
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// chaptersReadableHere reports whether the local engine pairs the rows of
// the captured chapter summaries, the way the sibling sources detect their
// engine (internal/source/pleno): the pure Go engine merges the table rows
// of these PDFs and cannot pair them; a pdftotext engine lays the table out
// and the amounts pair. The probe is the product's own parse of the
// capture, so the test branches on what this machine can honestly do.
func chaptersReadableHere(t *testing.T) bool {
	t.Helper()
	_, _, err := parseChapterPDF(capture(t, "ingresos-resumen-capitulos-2025.pdf"), SideIngresos, 2025)
	if err == nil {
		return true
	}
	var u *chapterUnreadable
	if errors.As(err, &u) {
		return false
	}
	t.Fatalf("the captured ingresos summary failed with an unexpected error: %v", err)
	return false
}

// TestFetchAssemblesTheExercise: one query over the captures returns the 37
// documents of the exercise page and the 10 published documents of the
// modifications of 2025, with the chapters of the municipal summaries filled
// from their PDFs (S5). On a machine whose local engine cannot pair the
// rows of those PDFs, the documents of the exercise still serve — they come
// from the HTML, no PDF needed — the summaries stay links without amounts,
// and the answer carries the reason (the degradation rule: one part that
// cannot be read does not sink the answer).
func TestFetchAssemblesTheExercise(t *testing.T) {
	client := NewClient(fixtureServer(t).URL, "0.0-test")
	b, err := client.Fetch(testContext(t), Query{Year: 2025})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if b.Year != 2025 {
		t.Errorf("year %d, want 2025", b.Year)
	}
	if len(b.Items) != 47 {
		t.Fatalf("the answer carries %d documents, want 37 of the exercise page plus 10 of the modifications", len(b.Items))
	}
	var ingresos, gastos *Document
	municipal := "Presupuesto General del Ayuntamiento de Alicante 2025"
	for i := range b.Items {
		d := &b.Items[i]
		if d.Organism != municipal || !strings.HasSuffix(d.Title, "resumen por capítulos") {
			continue
		}
		switch chapterSide(strings.ToLower(d.Title)) {
		case SideIngresos:
			ingresos = d
		case SideGastos:
			gastos = d
		}
	}
	if ingresos == nil || gastos == nil {
		t.Fatal("the chapter summaries of the municipal section are missing from the answer")
	}
	if !chaptersReadableHere(t) {
		if len(ingresos.Chapters) != 0 || ingresos.Total != nil || ingresos.Currency != "" ||
			len(gastos.Chapters) != 0 || gastos.Total != nil || gastos.Currency != "" {
			t.Errorf("the summaries carry amounts the local engine did not read")
		}
		if len(b.ChapterNotes) != 2 {
			t.Fatalf("the degraded answer carries %d notes, want one per unreadable summary", len(b.ChapterNotes))
		}
		for _, note := range b.ChapterNotes {
			if !strings.Contains(note, "motor de extracción local") || !strings.Contains(note, "no separa sus filas de capítulo") {
				t.Errorf("the note does not say why and by whom: %q", note)
			}
		}
		joined := strings.Join(b.ChapterNotes, " ")
		if !strings.Contains(joined, "ingresos") || !strings.Contains(joined, "gastos") {
			t.Errorf("the notes do not name both unreadable summaries: %v", b.ChapterNotes)
		}
		return
	}
	if len(ingresos.Chapters) != 8 || len(gastos.Chapters) != 9 {
		t.Errorf("chapters: ingresos %d, gastos %d, want 8 and 9 as the PDFs publish them", len(ingresos.Chapters), len(gastos.Chapters))
	}
	if ingresos.Total == nil || *ingresos.Total != "347.291.019,24" {
		t.Errorf("ingresos total %v, want the published total", ingresos.Total)
	}
	if gastos.Total == nil || *gastos.Total != "347.291.019,24" {
		t.Errorf("gastos total %v, want the published total", gastos.Total)
	}
	if ingresos.Currency != "EUR" || gastos.Currency != "EUR" {
		t.Errorf("currency %q/%q, want EUR as the PDFs state", ingresos.Currency, gastos.Currency)
	}
	if ingresos.Chapters[0].Amount != "133.176.863,60" {
		t.Errorf("first ingresos chapter amount %q", ingresos.Chapters[0].Amount)
	}
	// Nothing else carries amounts: the portal publishes them only in the
	// chapter summaries (S6). The organism sections publish a document with
	// the same title; their copies stay links.
	for i := range b.Items {
		d := &b.Items[i]
		if d != ingresos && d != gastos && (len(d.Chapters) != 0 || d.Total != nil || d.Currency != "") {
			t.Errorf("document %q carries amounts the portal does not publish on it", d.Title)
		}
	}
	for i := range b.Items {
		d := &b.Items[i]
		if d != ingresos && d != gastos && strings.Contains(strings.ToLower(d.Organism), "agencia") && strings.HasSuffix(d.Title, "resumen por capítulos") {
			if d.Currency != "" || len(d.Chapters) != 0 {
				t.Errorf("the organism copy %q carries amounts", d.Title)
			}
		}
	}
	if b.UpdatedAt == nil || b.UpdatedAt.Format("2006-01-02") != "2026-02-02" {
		t.Errorf("updated stamp %v", b.UpdatedAt)
	}
}

// TestFetchServesEveryPublishedShape: the exercises whose page is worded or
// laid out in another way than 2025 answer with their documents, and the note
// says what their dates cannot (TRIB-03, S4). Without --year the newest one,
// 2026, is served from its definitive row.
func TestFetchServesEveryPublishedShape(t *testing.T) {
	client := NewClient(fixtureServer(t).URL, "0.0-test")
	for _, tc := range []struct {
		asked, year, docs int
		note              string
	}{
		{0, 2026, 5, "no da una fecha de aprobación definitiva"},
		{2024, 2024, 34, ""},
		{2023, 2023, 1, "prórroga del presupuesto anterior («Decreto prórroga Presupuesto 2022 para ejercicio 2023»)"},
		{2018, 2018, 5, "no da una fecha de aprobación definitiva"},
	} {
		b, err := client.Fetch(testContext(t), Query{Year: tc.asked})
		if err != nil {
			t.Errorf("%d: %v", tc.year, err)
			continue
		}
		docs := 0
		for _, d := range b.Items {
			if d.Kind != KindModificacion {
				docs++
			}
		}
		if b.Year != tc.year || docs != tc.docs {
			t.Errorf("%d: year %d with %d documents, want %d", tc.year, b.Year, docs, tc.docs)
		}
		if tc.year == 2024 && len(b.ChapterNotes) == 0 && (b.Items[0].Total == nil || *b.Items[0].Total != "359.259.905,51" || len(b.Items[0].Chapters) != 7) {
			t.Errorf("2024: the ingresos summary gives %d chapters and total %v", len(b.Items[0].Chapters), b.Items[0].Total)
		}
		if (tc.note == "") != (b.ExerciseNote == "") || !strings.Contains(b.ExerciseNote, tc.note) {
			t.Errorf("%d: note %q, want %q", tc.year, b.ExerciseNote, tc.note)
		}
	}
}

// TestExerciseNoteInitialApproval: while the listing only carries the initial
// approval of an exercise, the answer says it is not the definitive budget.
func TestExerciseNoteInitialApproval(t *testing.T) {
	row := listing{Entries: []listingEntry{{Title: "Presupuesto municipal 2027 (Aprobación Inicial)", URL: "https://x", ExerciseYear: 2027}}}.exerciseRow(2027)
	if note := exerciseNote(row, nil); !strings.Contains(note, "solo publica la aprobación inicial del ejercicio 2027") {
		t.Errorf("note = %q", note)
	}
}

// TestFetchServesTheCacheWithinTheWindow: the second fetch of the same
// window is served from the cache, no new request (P-06).
func TestFetchServesTheCacheWithinTheWindow(t *testing.T) {
	client := NewClient(fixtureServer(t).URL, "0.0-test")
	first, err := client.Fetch(testContext(t), Query{Year: 2025})
	if err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	second, err := client.Fetch(testContext(t), Query{Year: 2025})
	if err != nil {
		t.Fatalf("second Fetch: %v", err)
	}
	if !second.FromCache {
		t.Error("the second fetch did not come from the cache")
	}
	if !first.RetrievedAt.Equal(second.RetrievedAt) {
		t.Errorf("the cached answer carries a different freshness: %v vs %v", first.RetrievedAt, second.RetrievedAt)
	}
}

// TestFetchUnknownYearIsEmpty: a year the listing does not publish is an
// empty answer with its freshness, never an error (S5).
func TestFetchUnknownYearIsEmpty(t *testing.T) {
	client := NewClient(fixtureServer(t).URL, "0.0-test")
	b, err := client.Fetch(testContext(t), Query{Year: 2027})
	if err != nil {
		t.Fatalf("Fetch of an unpublished year: %v", err)
	}
	if b.Year != 2027 {
		t.Errorf("year %d, want 2027", b.Year)
	}
	if len(b.Items) != 0 {
		t.Errorf("the answer carries %d documents, want none", len(b.Items))
	}
	if b.RetrievedAt.IsZero() {
		t.Error("the empty answer carries no freshness")
	}
}

// TestFetchDefaultYearIsTheNewestPublished: with no year asked, the newest
// exercise the listing publishes is the one served, through a synthetic
// listing in the captured shape whose newest exercise is 2025.
func TestFetchDefaultYearIsTheNewestPublished(t *testing.T) {
	listing := `<div class="field field-name-field-itemtransparencia-enlace"><a href="` + fixtureURL2025alt + `">Presupuesto municipal 2025 (formato reutilizable)</a></div>
<div class="field field-name-field-itemtransparencia-enlace"><a href="/es/contenidos/presupuesto-general-ayuntamiento-alicante-2025">Presupuesto municipal 2025</a></div>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "presupuesto-general-ayuntamiento-alicante-2025"):
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(capture(t, "presupuesto-2025.html"))
		case strings.HasSuffix(r.URL.Path, "partidas-presupuestarias"):
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(listing))
		case strings.HasSuffix(r.URL.Path, "01-ingresos-resumen-capitulos_0.pdf"):
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(capture(t, "ingresos-resumen-capitulos-2025.pdf"))
		case strings.HasSuffix(r.URL.Path, "03-gastos-resumen-capitulos.pdf"):
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(capture(t, "gastos-resumen-capitulos-2025.pdf"))
		case strings.HasSuffix(r.URL.Path, "modificaciones-presupuestarias"):
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(capture(t, "modificaciones.html"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	client := NewClient(srv.URL, "0.0-test")
	b, err := client.Fetch(testContext(t), Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if b.Year != 2025 {
		t.Errorf("default year %d, want the newest the synthetic listing publishes (2025)", b.Year)
	}
	if len(b.Items) != 47 {
		t.Errorf("the answer carries %d documents, want 47", len(b.Items))
	}
}

// TestFetchSourceDown: a 500 of the portal is upstream_unavailable (5), with
// its Spanish message and the technical detail (§6.3).
func TestFetchSourceDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	client := NewClient(srv.URL, "0.0-test")
	_, err := client.Fetch(testContext(t), Query{Year: 2025})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("error = %v, want upstream_unavailable", err)
	}
}

// TestFetchChangedShape: a portal page of another shape stops with
// source_changed (7) and the pre-filled issue link (§6.3).
func TestFetchChangedShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>otra cosa</p></body></html>"))
	}))
	t.Cleanup(srv.Close)
	client := NewClient(srv.URL, "0.0-test")
	_, err := client.Fetch(testContext(t), Query{Year: 2025})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error = %v, want source_changed", err)
	}
	if !strings.Contains(e.Message, "issues/new") {
		t.Errorf("the message does not carry the pre-filled issue link: %q", e.Message)
	}
}

// TestFetchExerciseMissing: an exercise page the listing names that answers
// 404 is a changed portal, not an empty answer (§6.3: 404 on a known URL).
func TestFetchExerciseMissing(t *testing.T) {
	listing := `<div class="field field-name-field-itemtransparencia-enlace"><a href="/es/contenidos/presupuesto-municipal-2020">Presupuesto municipal 2020</a></div>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "partidas-presupuestarias") {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(listing))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	client := NewClient(srv.URL, "0.0-test")
	_, err := client.Fetch(testContext(t), Query{Year: 2020})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error = %v, want source_changed", err)
	}
}

// TestFetchOfflineWithoutCache: --offline with an empty cache is
// source_unavailable (6), the honest failure of the in-process cache.
func TestFetchOfflineWithoutCache(t *testing.T) {
	srv := fixtureServer(t)
	client := NewClient(srv.URL, "0.0-test")
	_, err := client.Fetch(testContext(t), Query{Year: 2025, Offline: true})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceUnavailable {
		t.Fatalf("error = %v, want source_unavailable", err)
	}
}

// fixtureURL2025alt is an unreachable canonical URL for the reusable-format
// row of the synthetic listing: the selection must never fetch it.
const fixtureURL2025alt = "https://www.alicante.es/es/contenidos/inaccesible-2025"

// testContext is the context one fetch runs under.
func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}
