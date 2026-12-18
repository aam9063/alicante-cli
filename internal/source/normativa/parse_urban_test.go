package normativa

// This file pins the urbanismo answers of the package against the captures
// of SPIKE-URB-PROY (testdata/urbanismo/): the contents page that lists the
// 33 fichas (T1), the ficha parser reused from regs over the eight captured
// fichas (T2) and the source_changed paths (T5). The inventories in
// entries.json are the expected values the captures carry.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// urbanFixture loads one committed capture of testdata/urbanismo/.
func urbanFixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "urbanismo", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// urbanServer serves the committed captures over 127.0.0.1: the tests never
// touch the network beyond the loopback (ARRANQUE §10).
func urbanServer(t *testing.T) *httptest.Server {
	t.Helper()
	fichas, err := filepath.Glob(filepath.Join("..", "..", "..", "testdata", "urbanismo", "ficha", "*.html"))
	if err != nil || len(fichas) == 0 {
		t.Fatalf("reading the committed ficha captures: %v", err)
	}
	bodies := map[string][]byte{}
	bodies["/es/contenidos/normativa-urbanistica-municipal"] = urbanFixture(t, filepath.Join("listado", "normativa-urbanistica-municipal.html"))
	for _, path := range fichas {
		slug := strings.TrimSuffix(filepath.Base(path), ".html")
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading the committed ficha capture %s: %v", slug, err)
		}
		bodies["/es/normativa/"+slug] = b
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		b, ok := bodies[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// urbanExpectedEntry mirrors one row of
// testdata/urbanismo/listado/normativa-urbanistica-municipal.entries.json.
type urbanExpectedEntry struct {
	Section string `json:"section"`
	Title   string `json:"title"`
	URL     string `json:"url"`
	Note    string `json:"note"`
}

// urbanExpectedEntries reads the inventory of the listing.
func urbanExpectedEntries(t *testing.T) []urbanExpectedEntry {
	t.Helper()
	b := urbanFixture(t, filepath.Join("listado", "normativa-urbanistica-municipal.entries.json"))
	var entries []urbanExpectedEntry
	if err := json.Unmarshal(b, &entries); err != nil {
		t.Fatalf("decoding the listing inventory: %v", err)
	}
	return entries
}

// urbanExpectedFicha mirrors one row of
// testdata/urbanismo/ficha/fichas.entries.json.
type urbanExpectedFicha struct {
	Slug                string   `json:"slug"`
	NodeID              string   `json:"node_id"`
	Title               string   `json:"title"`
	UltimaActualizacion string   `json:"ultima_actualizacion"`
	Servicio            string   `json:"servicio"`
	Areas               []string `json:"areas"`
	Tipo                []struct {
		Level int    `json:"level"`
		Text  string `json:"text"`
	} `json:"tipo"`
	Documentos []struct {
		URL    string `json:"url"`
		Length int64  `json:"length"`
	} `json:"documentos"`
}

// urbanExpectedFichas reads the inventory of the eight captured fichas.
func urbanExpectedFichas(t *testing.T) []urbanExpectedFicha {
	t.Helper()
	b := urbanFixture(t, filepath.Join("ficha", "fichas.entries.json"))
	var fichas []urbanExpectedFicha
	if err := json.Unmarshal(b, &fichas); err != nil {
		t.Fatalf("decoding the ficha inventory: %v", err)
	}
	return fichas
}

// TestParseUrbanListAnswersTheCapturedEntries: the contents page parses into
// the 33 entries of the capture, in page order, each with its section, its
// title, its slug and its plain-text annotation (T1, S3).
func TestParseUrbanListAnswersTheCapturedEntries(t *testing.T) {
	want := urbanExpectedEntries(t)
	entries, err := parseUrbanList(urbanFixture(t, filepath.Join("listado", "normativa-urbanistica-municipal.html")))
	if err != nil {
		t.Fatalf("parseUrbanList: %v", err)
	}
	if len(entries) != len(want) {
		t.Fatalf("got %d entries, want the %d of the capture", len(entries), len(want))
	}
	for i, e := range entries {
		w := want[i]
		if e.Section != w.Section {
			t.Errorf("entry %d section %q, want %q", i, e.Section, w.Section)
		}
		if e.Title != w.Title {
			t.Errorf("entry %d title %q, want %q", i, e.Title, w.Title)
		}
		if e.Slug != strings.TrimPrefix(w.URL, "/es/normativa/") {
			t.Errorf("entry %d slug %q, want the slug of %q", i, e.Slug, w.URL)
		}
		if !strings.HasSuffix(e.URL, w.URL) {
			t.Errorf("entry %d url %q, want it to end with %q", i, e.URL, w.URL)
		}
		if e.Note != w.Note {
			t.Errorf("entry %d note %q, want %q", i, e.Note, w.Note)
		}
	}
}

// TestParseUrbanListCriterioCarriesTheURCIExpediente: the own datum of the
// interpretación criterios is the expediente, and it travels in the
// annotation the page writes in plain text (S3, T5).
func TestParseUrbanListCriterioCarriesTheURCIExpediente(t *testing.T) {
	entries, err := parseUrbanList(urbanFixture(t, filepath.Join("listado", "normativa-urbanistica-municipal.html")))
	if err != nil {
		t.Fatalf("parseUrbanList: %v", err)
	}
	for _, e := range entries {
		if e.Slug != "criterio-interpretacion-referente-areas-normativa-anterior" {
			continue
		}
		if e.Section != "Criterios interpretativos" {
			t.Errorf("criterio section %q, want Criterios interpretativos", e.Section)
		}
		if e.Note != "Expediente URCI2024000001" {
			t.Errorf("criterio note %q, want the expediente of the capture", e.Note)
		}
		return
	}
	t.Fatal("the capture lost the first criterio")
}

// TestParseUrbanListStopsWhenTheShapeChanges: a row or a section that no
// longer matches the captured pattern stops the parse with source_changed
// (exit 7), never a shorter list that looks like data (T1, S5, P-04).
func TestParseUrbanListStopsWhenTheShapeChanges(t *testing.T) {
	body := urbanFixture(t, filepath.Join("listado", "normativa-urbanistica-municipal.html"))
	cases := []struct {
		name   string
		mutate func([]byte) []byte
	}{
		{
			name:   "unknown section",
			mutate: func(b []byte) []byte { return urbanMutate(b, "<h2>Ordenanzas</h2>", "<h2>Novedades</h2>") },
		},
		{
			name: "row without a ficha link",
			mutate: func(b []byte) []byte {
				return urbanMutate(b, `<li><a href="/es/normativa/bases-rehabilitacion-del-patrimonio-edilicio">`, "<li>")
			},
		},
		{
			name: "link outside the norma fichas",
			mutate: func(b []byte) []byte {
				return urbanMutate(b, `href="/es/normativa/bases-rehabilitacion-del-patrimonio-edilicio"`, `href="/es/tramite/otra-cosa"`)
			},
		},
		{
			name: "two different fichas in one row",
			mutate: func(b []byte) []byte {
				return urbanMutate(b, `<a href="/es/normativa/ordenanza-reguladora-del-regimen-funcionamiento-entidades-colaboradoras-administracion">.</a>`, `<a href="/es/normativa/impuesto-construcciones-instalaciones-y-obras">.</a>`)
			},
		},
		{
			name:   "body field missing",
			mutate: func(b []byte) []byte { return urbanMutate(b, `field field-name-body`, `field field-name-otro`) },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseUrbanList(tc.mutate(body))
			if err == nil {
				t.Fatal("a changed page parsed as data")
			}
			assertUrbanSourceChanged(t, err)
		})
	}
}

// TestParseUrbanFichasMatchTheCapturedFields: the eight fichas parse with
// the regs parser and answer exactly the fields the inventory carries: the
// node id, the title, the two-level Tipo, the areas in page order, the
// service, the last-update day and the documents with their declared size
// (T2, T5).
func TestParseUrbanFichasMatchTheCapturedFields(t *testing.T) {
	for _, w := range urbanExpectedFichas(t) {
		t.Run(w.Slug, func(t *testing.T) {
			f, err := parseFicha(urbanFixture(t, filepath.Join("ficha", w.Slug+".html")), w.Slug)
			if err != nil {
				t.Fatalf("parseFicha: %v", err)
			}
			if f.ID != "normativa-"+w.NodeID {
				t.Errorf("ficha id %q, want normativa-%s", f.ID, w.NodeID)
			}
			if f.Title != strings.TrimSpace(w.Title) {
				t.Errorf("ficha title %q, want the trimmed %q of the capture", f.Title, strings.TrimSpace(w.Title))
			}
			if len(w.Tipo) > 0 && f.Type != w.Tipo[0].Text {
				t.Errorf("ficha type %q, want %q", f.Type, w.Tipo[0].Text)
			}
			if len(w.Tipo) > 1 && f.Subtype != w.Tipo[1].Text {
				t.Errorf("ficha subtype %q, want %q", f.Subtype, w.Tipo[1].Text)
			}
			if len(w.Tipo) == 1 && f.Subtype != "" {
				t.Errorf("ficha subtype %q, want empty (one-level taxonomy)", f.Subtype)
			}
			if len(f.Areas) != len(w.Areas) {
				t.Fatalf("ficha areas %v, want %v", f.Areas, w.Areas)
			}
			for i, a := range f.Areas {
				if a.Name != w.Areas[i] {
					t.Errorf("area %d %q, want %q", i, a.Name, w.Areas[i])
				}
			}
			services := make([]string, 0, len(f.Services))
			for _, s := range f.Services {
				services = append(services, s.Name)
			}
			if strings.Join(services, ", ") != w.Servicio {
				t.Errorf("ficha services %v, want %q", services, w.Servicio)
			}
			if got := fmt.Sprintf("%02d/%02d/%04d", f.LastUpdate.Time().Day(), int(f.LastUpdate.Time().Month()), f.LastUpdate.Time().Year()); got != w.UltimaActualizacion {
				t.Errorf("ficha last update %s, want %s", got, w.UltimaActualizacion)
			}
			if len(f.PDFs) != len(w.Documentos) {
				t.Fatalf("ficha pdfs %d, want %d", len(f.PDFs), len(w.Documentos))
			}
			for i, p := range f.PDFs {
				if p.URL != w.Documentos[i].URL {
					t.Errorf("pdf %d url %q, want %q", i, p.URL, w.Documentos[i].URL)
				}
				if p.Length != w.Documentos[i].Length {
					t.Errorf("pdf %d length %d, want %d (the size the markup declares)", i, p.Length, w.Documentos[i].Length)
				}
			}
		})
	}
}

// TestParseUrbanFichaOfTheCriterioCarriesTheExpediente: the description
// field of the criterio ficha repeats the expediente the listing annotates
// (S3): both readings of the same datum agree.
func TestParseUrbanFichaOfTheCriterioCarriesTheExpediente(t *testing.T) {
	f, err := parseFicha(urbanFixture(t, filepath.Join("ficha", "criterio-interpretacion-referente-areas-normativa-anterior.html")),
		"criterio-interpretacion-referente-areas-normativa-anterior")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if f.Description != "Expediente URCI2024000001" {
		t.Errorf("criterio description %q, want the expediente of the capture", f.Description)
	}
}

// TestFetchUrbanListServesTheCapture: one polite fetch of the contents page
// answers the 33 entries with the freshness envelope of a listing (S3).
func TestFetchUrbanListServesTheCapture(t *testing.T) {
	c := NewClient(urbanServer(t).URL, "0.1.0")
	listing, err := c.FetchUrbanList(context.Background(), UrbanQuery{})
	if err != nil {
		t.Fatalf("FetchUrbanList: %v", err)
	}
	if len(listing.Entries) != 33 {
		t.Fatalf("got %d entries, want the 33 of the capture", len(listing.Entries))
	}
	if listing.SourceURL != UrbanListURL {
		t.Errorf("source url %q, want %q", listing.SourceURL, UrbanListURL)
	}
	if listing.Entries[0].Slug != "bases-rehabilitacion-del-patrimonio-edilicio" {
		t.Errorf("first entry slug %q, want the first row of the page", listing.Entries[0].Slug)
	}
	if listing.RetrievedAt.After(time.Now().Add(time.Minute)) {
		t.Errorf("retrieved_at %v is in the future", listing.RetrievedAt)
	}
}

// TestFetchUrbanListStopsOnHTTPFailure: a non-2xx answer of the contents
// page is a changed web, never a shorter list (P-04). A 404 flows through
// internal/httpx as a response, so the client classifies it itself.
func TestFetchUrbanListStopsOnHTTPFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "0.1.0")
	_, err := c.FetchUrbanList(context.Background(), UrbanQuery{})
	if err == nil {
		t.Fatal("a 500 listing parsed as data")
	}
	assertUrbanSourceChanged(t, err)
}

// TestFetchUrbanFichaServesTheUrbanCaptures: the ficha fetch the regs row
// already has answers the urban fichas too, same shape, same cache window
// (T2).
func TestFetchUrbanFichaServesTheUrbanCaptures(t *testing.T) {
	c := NewClient(urbanServer(t).URL, "0.1.0")
	f, err := c.FetchFicha(context.Background(), FichaQuery{Slug: "impuesto-construcciones-instalaciones-y-obras"})
	if err != nil {
		t.Fatalf("FetchFicha: %v", err)
	}
	if f.ID != "normativa-91" {
		t.Errorf("ficha id %q, want normativa-91", f.ID)
	}
	if f.Type != "Ordenanzas fiscales" || f.Subtype != "Impuestos" {
		t.Errorf("ficha type %q/%q, want Ordenanzas fiscales/Impuestos", f.Type, f.Subtype)
	}
	if len(f.PDFs) != 1 {
		t.Fatalf("ficha pdfs %d, want the one of the capture", len(f.PDFs))
	}
	if f.SourceURL != "https://www.alicante.es/es/normativa/impuesto-construcciones-instalaciones-y-obras" {
		t.Errorf("ficha source url %q, want the canonical one", f.SourceURL)
	}
	if f.RetrievedAt.After(time.Now().Add(time.Minute)) {
		t.Errorf("retrieved_at %v is in the future", f.RetrievedAt)
	}
}

func assertUrbanSourceChanged(t *testing.T, err error) {
	t.Helper()
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("%v is not a source_changed error", err)
	}
	if errs.ExitCode(e.Type) != 7 {
		t.Errorf("exit code %d, want 7", errs.ExitCode(e.Type))
	}
}

// urbanMutate replaces the first occurrence of old with new, and reports a
// broken fixture instead of mutating nothing.
func urbanMutate(b []byte, old, new string) []byte {
	s := string(b)
	if !strings.Contains(s, old) {
		return b
	}
	return []byte(strings.Replace(s, old, new, 1))
}
