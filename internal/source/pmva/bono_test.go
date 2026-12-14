package pmva

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// This file pins the two captures of the municipal Bono call (VIV-04,
// testdata/convocatorias/, 2026-12-14): the news (HTML, engine-independent)
// and the bases PDF (read through internal/pdftext; a test with a PDF
// passes without pdftotext, S8 — under the Go engine the honest answer of
// the capture is the typed unreadable sentinel, never a shorter point list
// and never a false changed web, L5).

// convocatoriasFixture reads one committed capture of the Bono call.
func convocatoriasFixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "convocatorias", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// bonoFixtureServer serves the two committed captures of the Bono call the
// way the portal serves them; the host is 127.0.0.1, the only host a test
// may touch (ARRANQUE §10).
func bonoFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	news := convocatoriasFixture(t, "bono-noticia.html")
	bases := convocatoriasFixture(t, "bases-bono-2026.pdf")
	mux := http.NewServeMux()
	mux.HandleFunc("/es/noticias/bases-ayudas-destinadas-al-alquiler-vivienda", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(news)
	})
	mux.HandleFunc(BonoBasesPath, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(bases)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// TestParseBonoNews pins the news of the call over the committed capture:
// the title, the amount line, the conditions, the deadline line with its
// two dates, the submission links and the bases PDF link, all verbatim.
func TestParseBonoNews(t *testing.T) {
	news, err := parseBonoNews(convocatoriasFixture(t, "bono-noticia.html"))
	if err != nil {
		t.Fatalf("parseBonoNews: %v", err)
	}
	if got, want := news.Title, "Bases Ayudas destinadas al Alquiler de la Vivienda."; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
	if !strings.Contains(news.Amount, "400 euros mensuales") || !strings.Contains(news.Amount, "4.800 euros") {
		t.Errorf("the amount line lost the published figures: %q", news.Amount)
	}
	if got, want := news.OpenFrom, "2026-05-14"; got != want {
		t.Errorf("open_from = %q, want %q", got, want)
	}
	if got, want := news.OpenTo, "2026-06-12"; got != want {
		t.Errorf("open_to = %q, want %q", got, want)
	}
	if !strings.Contains(news.Deadline, "sede electrónica municipal") {
		t.Errorf("the deadline line lost the published channel: %q", news.Deadline)
	}
	if len(news.Conditions) != 2 {
		t.Fatalf("the news answered %d condition lines, want the two published ones", len(news.Conditions))
	}
	if !strings.Contains(news.Conditions[0], "contrato de arrendamiento") || !strings.Contains(news.Conditions[1], "subarrendamientos") {
		t.Error("the condition lines are not the published ones, verbatim")
	}
	if got, want := news.BasesLink.URL, BonoBasesURL; got != want {
		t.Errorf("bases link = %q, want %q", got, want)
	}
	if got, want := news.BasesLink.Label, "Bases Ayudas Alquiler Vivienda 2026"; got != want {
		t.Errorf("bases label = %q, want %q", got, want)
	}
	var tramitar bool
	for _, link := range news.Links {
		if link.Label == "Enlace directo para tramitar la solicitud" {
			tramitar = true
		}
	}
	if !tramitar {
		t.Error("the published submission link is missing")
	}
	if got, want := news.PublishedAt, "2026-05-08T13:30:30+02:00"; got != want {
		t.Errorf("published_at = %q, want %q", got, want)
	}
}

// TestParseBonoNewsChanged: a news piece that lost a part its capture
// documents stops with source_changed, never a shorter answer.
func TestParseBonoNewsChanged(t *testing.T) {
	body := convocatoriasFixture(t, "bono-noticia.html")
	cases := map[string]func([]byte) []byte{
		"no news node": func(b []byte) []byte {
			return []byte(strings.Replace(string(b), "node-type-noticias", "node-type-otro", 1))
		},
		"no body field": func(b []byte) []byte {
			return []byte(strings.Replace(string(b), "field-name-field-noticia-contenido", "field-name-field-otro", 1))
		},
		"no title": func(b []byte) []byte {
			return []byte(strings.Replace(string(b), "property=\"dc:title\"", "property=\"dc:otro\"", 1))
		},
		"no bases link": func(b []byte) []byte {
			return []byte(strings.Replace(string(b), "field-name-field-vista-info-complementaria", "field-name-field-otro", 1))
		},
		"no related links": func(b []byte) []byte {
			return []byte(strings.Replace(string(b), "field-name-field-enlace", "field-name-field-otro", 1))
		},
		"no amount line": func(b []byte) []byte {
			return []byte(strings.Replace(string(b), "La cuantía de las ayudas", "Las cuantías de las ayudas", 1))
		},
		"no deadline": func(b []byte) []byte {
			return []byte(strings.Replace(string(b), "El plazo para presentación de solicitudes", "El tiempo para presentación de solicitudes", 1))
		},
	}
	for name, mutate := range cases {
		if _, err := parseBonoNews(mutate(body)); err == nil {
			t.Errorf("%s parsed anyway", name)
			continue
		} else {
			e, ok := err.(*errs.Error)
			if !ok || e.Type != errs.TypeSourceChanged {
				t.Errorf("%s: error = %v, want the typed source_changed failure", name, err)
			}
		}
	}
}

// TestParseBonoDeadlineWithoutTheTwoDates: a deadline line without both
// published dates is a changed web, never a guessed date.
func TestParseBonoDeadlineWithoutTheTwoDates(t *testing.T) {
	if _, _, err := bonoDeadlineDates("El plazo para presentación de solicitudes será pronto."); err == nil {
		t.Fatal("a deadline without dates parsed anyway")
	}
}

// TestClientFetchBonoNews: the client fetches the news over HTTP and hands
// it to the parser.
func TestClientFetchBonoNews(t *testing.T) {
	client := NewWithClient(bonoFixtureServer(t).URL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	news, err := client.FetchBonoNews(t.Context(), Query{})
	if err != nil {
		t.Fatalf("FetchBonoNews: %v", err)
	}
	if news.Title == "" || news.Amount == "" || news.OpenFrom == "" || news.OpenTo == "" {
		t.Fatalf("the fetch lost parts of the news: %+v", news)
	}
	if news.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the fetch moment was not stamped")
	}
	if got, want := news.BasesLink.URL, BonoBasesURL; got != want {
		t.Errorf("bases link = %q, want %q", got, want)
	}
}

// TestClientFetchBonoBases: the client fetches the bases PDF over HTTP and
// parses its numbered points through the extraction engine. On a machine
// without pdftotext the honest answer is the typed unreadable sentinel,
// never a shorter list (S8, L5).
func TestClientFetchBonoBases(t *testing.T) {
	client := NewWithClient(bonoFixtureServer(t).URL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	bases, err := client.FetchBonoBases(t.Context(), Query{})
	_, lookErr := exec.LookPath("pdftotext")
	if lookErr != nil {
		if !errors.Is(err, ErrBonoBasesUnreadableHere) {
			t.Fatalf("error = %v, want the typed unreadable answer", err)
		}
		return
	}
	if err != nil {
		t.Fatalf("FetchBonoBases: %v", err)
	}
	if got, want := len(bases.Sections), len(bonoSectionAnchors); got != want {
		t.Fatalf("the fetch answered %d sections, want %d", got, want)
	}
	if bases.Pages != 9 {
		t.Errorf("the fetch answered %d pages, want 9", bases.Pages)
	}
	byNumber := map[string]BonoSection{}
	for _, s := range bases.Sections {
		byNumber[s.Number] = s
	}
	for number, want := range map[string]string{
		"1": "OBJETO Y FINALIDAD",
		"3": "REQUISITOS DE LOS SOLICITANTES PARA PODER ACCEDER A LA AYUDA",
		"7": "SOLICITUDES Y PLAZO",
		"8": "CUANTÍA Y FINANCIACIÓN DE LAS AYUDAS",
	} {
		got, ok := byNumber[number]
		if !ok {
			t.Errorf("the point %s is missing from the parse", number)
			continue
		}
		if got.Heading != want {
			t.Errorf("point %s heading = %q, want %q", number, got.Heading, want)
		}
		if len(got.Lines) == 0 {
			t.Errorf("point %s lost its published lines", number)
		}
	}
	if !strings.Contains(byNumber["7"].Lines[0], "Las solicitudes") {
		t.Errorf("the point 7 lost its published prose: %q", byNumber["7"].Lines[0])
	}
}

// TestParseBonoBasesUnderTheGoEngineIsTheSentinel: with pdftotext off the
// PATH, the Go engine cannot decode this capture's text and the honest
// answer is the typed unreadable sentinel (L5, S8) — never a shorter
// point list and never a false changed web.
func TestParseBonoBasesUnderTheGoEngineIsTheSentinel(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, lookErr := exec.LookPath("pdftotext"); lookErr == nil {
		t.Skip("the PATH override did not hide the binary")
	}
	_, err := parseBonoBases(convocatoriasFixture(t, "bases-bono-2026.pdf"))
	if err == nil {
		t.Fatal("the Go engine answered points anyway")
	}
	if !errors.Is(err, ErrBonoBasesUnreadableHere) {
		t.Fatalf("error = %v, want the typed unreadable sentinel", err)
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("error type = %v, want upstream_unavailable (exit 5)", e.Type)
	}
	if !strings.Contains(e.Message, BonoBasesURL) {
		t.Errorf("the sentinel does not link the original: %s", e.Message)
	}
}

// TestBonoBasesShapeFailureByEngine: the same missing points mean different
// things depending on which engine read the PDF. The built-in engine cannot
// decode this document on this machine (the sentinel the use case composes
// around), while an external engine that read it and still misses a point is
// a web that changed — the branch the Feature Map promises and that had no
// test (VIV-04, JD-A-004).
func TestBonoBasesShapeFailureByEngine(t *testing.T) {
	err := bonoBasesShapeFailure(pdftext.EngineGo, "7")
	if !errors.Is(err, ErrBonoBasesUnreadableHere) {
		t.Errorf("built-in engine: %v, want the unreadable-here sentinel", err)
	}
	ext := bonoBasesShapeFailure(pdftext.EnginePDFToTextXPDF, "7")
	var e *errs.Error
	if !errors.As(ext, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("external engine: %v, want the typed source_changed failure", ext)
	}
	if !strings.Contains(e.Detail, "7") {
		t.Errorf("the detail does not name the missing point: %q", e.Detail)
	}
}
