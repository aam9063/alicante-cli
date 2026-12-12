package normativa

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// fixturePortal is the loopback server of the captures plus a counter of
// the requests it saw, so the politeness tests can observe them.
type fixturePortal struct {
	srv  *httptest.Server
	hits func() int
}

// normativaServer serves the committed captures over 127.0.0.1: the tests
// never touch the network beyond the loopback (ARRANQUE §10).
func normativaServer(t *testing.T) fixturePortal {
	t.Helper()
	index, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "normativa", "listado", "normativa.index.html"))
	if err != nil {
		t.Fatalf("reading the committed capture of the index: %v", err)
	}
	hacienda, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "normativa", "listado", "area.hacienda.html"))
	if err != nil {
		t.Fatalf("reading the committed capture of the area: %v", err)
	}
	ficha, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "normativa", "ficha.impuesto-bienes-inmuebles.html"))
	if err != nil {
		t.Fatalf("reading the committed capture of the ficha: %v", err)
	}
	var mu sync.Mutex
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/es/normativa":
			_, _ = w.Write(index)
		case "/es/normativa/hacienda":
			_, _ = w.Write(hacienda)
		case "/es/normativa/impuesto-bienes-inmuebles":
			_, _ = w.Write(ficha)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return fixturePortal{srv: srv, hits: func() int {
		mu.Lock()
		defer mu.Unlock()
		return hits
	}}
}

// TestFetchListServesTheIndexCapture: one polite fetch answers the 154 norms
// of the front page with their stable ids (S3, S4).
func TestFetchListServesTheIndexCapture(t *testing.T) {
	c := NewClient(normativaServer(t).srv.URL, "0.1.0")
	listing, err := c.FetchList(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchList: %v", err)
	}
	if len(listing.Entries) != 154 {
		t.Fatalf("got %d entries, want the 154 of the capture", len(listing.Entries))
	}
	if listing.Area != "" {
		t.Errorf("listing area %q, want empty for the front page", listing.Area)
	}
	if listing.SourceURL != IndexURL {
		t.Errorf("source url %q, want the canonical front page", listing.SourceURL)
	}
	if listing.Entries[0].ID != "normativa-92" {
		t.Errorf("first id %q, want normativa-92", listing.Entries[0].ID)
	}
	if listing.RetrievedAt.IsZero() {
		t.Error("the listing carries no retrieved_at (P-08)")
	}
}

// TestFetchListServesTheAreaCapture: --area asks one area listing page; the
// listing stamps the area it came from and the canonical URL of that page.
func TestFetchListServesTheAreaCapture(t *testing.T) {
	c := NewClient(normativaServer(t).srv.URL, "0.1.0")
	listing, err := c.FetchList(context.Background(), Query{Area: "hacienda"})
	if err != nil {
		t.Fatalf("FetchList: %v", err)
	}
	if len(listing.Entries) != 42 {
		t.Fatalf("got %d entries, want the 42 of the hacienda capture", len(listing.Entries))
	}
	if listing.Area != "hacienda" {
		t.Errorf("listing area %q, want hacienda", listing.Area)
	}
	if listing.SourceURL != IndexURL+"/hacienda" {
		t.Errorf("source url %q, want the area page", listing.SourceURL)
	}
}

// TestFetchListCachesOneRequestPerWindow: the second identical fetch comes
// from the cache and the server sees one request at most per TTL window
// (P-06).
func TestFetchListCachesOneRequestPerWindow(t *testing.T) {
	p := normativaServer(t)
	c := NewClient(p.srv.URL, "0.1.0")
	if _, err := c.FetchList(context.Background(), Query{}); err != nil {
		t.Fatalf("first FetchList: %v", err)
	}
	second, err := c.FetchList(context.Background(), Query{})
	if err != nil {
		t.Fatalf("second FetchList: %v", err)
	}
	if !second.FromCache {
		t.Error("the second fetch did not come from the cache")
	}
	if p.hits() != 1 {
		t.Errorf("the server saw %d requests, want 1 per cache window", p.hits())
	}
}

// TestFetchListRefreshIgnoresTheCache: --refresh asks the server again.
func TestFetchListRefreshIgnoresTheCache(t *testing.T) {
	p := normativaServer(t)
	c := NewClient(p.srv.URL, "0.1.0")
	if _, err := c.FetchList(context.Background(), Query{}); err != nil {
		t.Fatalf("first FetchList: %v", err)
	}
	if _, err := c.FetchList(context.Background(), Query{Refresh: true}); err != nil {
		t.Fatalf("refreshed FetchList: %v", err)
	}
	if p.hits() != 2 {
		t.Errorf("the server saw %d requests, want 2 with --refresh", p.hits())
	}
}

// TestFetchListOfflineWithoutCacheIsSourceUnavailable: with a cold cache
// --offline has nothing to serve; the honest answer is the typed
// source_unavailable error, never a network call.
func TestFetchListOfflineWithoutCacheIsSourceUnavailable(t *testing.T) {
	p := normativaServer(t)
	c := NewClient(p.srv.URL, "0.1.0")
	_, err := c.FetchList(context.Background(), Query{Offline: true})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceUnavailable {
		t.Fatalf("offline fetch: %v, want source_unavailable", err)
	}
	if p.hits() != 0 {
		t.Errorf("the offline fetch hit the server %d times", p.hits())
	}
}

// TestFetchListNon2xxIsSourceChanged: a URL the spike documented that now
// answers 404 means the web changed; the client says source_changed (exit 7)
// instead of pretending the listing is empty.
func TestFetchListNon2xxIsSourceChanged(t *testing.T) {
	c := NewClient(normativaServer(t).srv.URL, "0.1.0")
	_, err := c.FetchList(context.Background(), Query{Area: "area-que-no-existe"})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("FetchList on a 404: %v, want source_changed", err)
	}
	if errs.ExitCode(e.Type) != 7 {
		t.Errorf("exit code %d, want 7", errs.ExitCode(e.Type))
	}
}

// TestFetchListStopsOnAChangedShape: a body that no longer matches the
// documented shape stops the fetch with source_changed, never a shorter
// list that looks like data.
func TestFetchListStopsOnAChangedShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body>otra cosa</body></html>"))
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "0.1.0")
	_, err := c.FetchList(context.Background(), Query{})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("FetchList on a changed body: %v, want source_changed", err)
	}
}

// TestFetchListRefusesAForeignHostThroughARedirect: the allowlist holds on
// every hop, so a redirect towards a host outside it is refused before any
// socket is opened (P-06, AGENTS.md §5.1).
func TestFetchListRefusesAForeignHostThroughARedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://example.org/", http.StatusMovedPermanently)
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "0.1.0")
	_, err := c.FetchList(context.Background(), Query{})
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("%v is not a typed error", err)
	}
	if e.Type != errs.TypeBlocked {
		t.Errorf("error type %q, want blocked (a redirect hop outside the allowlist)", e.Type)
	}
}

// TestProductionClientIsAllowlistedToThePortalHost: the production client
// only ever talks to www.alicante.es (S1, SRC-NORMA).
func TestProductionClientIsAllowlistedToThePortalHost(t *testing.T) {
	c := NewClient("", "0.1.0")
	if len(c.allowed) != 1 || c.allowed[0] != "www.alicante.es" {
		t.Errorf("allowed hosts %v, want only www.alicante.es", c.allowed)
	}
	if c.base != "https://www.alicante.es" {
		t.Errorf("base %q, want the canonical host", c.base)
	}
}

// TestFetchFichaServesTheCapture: the ficha fetch answers the parsed fields
// of the capture (S4).
func TestFetchFichaServesTheCapture(t *testing.T) {
	c := NewClient(normativaServer(t).srv.URL, "0.1.0")
	f, err := c.FetchFicha(context.Background(), FichaQuery{Slug: "impuesto-bienes-inmuebles"})
	if err != nil {
		t.Fatalf("FetchFicha: %v", err)
	}
	if f.ID != "normativa-90" || f.Type != "Ordenanzas fiscales" || f.Subtype != "Impuestos" {
		t.Errorf("ficha %s/%s/%s, want normativa-90, Ordenanzas fiscales, Impuestos", f.ID, f.Type, f.Subtype)
	}
	if len(f.PDFs) != 1 || !strings.HasSuffix(f.PDFs[0].URL, "modif-ordenanza-ibi-2026.pdf") {
		t.Errorf("ficha pdfs %+v, want the document of the capture", f.PDFs)
	}
	if f.SourceURL != IndexURL+"/impuesto-bienes-inmuebles" {
		t.Errorf("ficha source url %q, want the canonical ficha", f.SourceURL)
	}
}

// TestFetchFichaNon2xxIsSourceChanged: a ficha URL that no longer answers is
// a changed web, not a missing norma.
func TestFetchFichaNon2xxIsSourceChanged(t *testing.T) {
	c := NewClient(normativaServer(t).srv.URL, "0.1.0")
	_, err := c.FetchFicha(context.Background(), FichaQuery{Slug: "ficha-quitada"})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("FetchFicha on a 404: %v, want source_changed", err)
	}
}

// TestFetchFichaCachesItsFetch: the ficha is cached with the TTL of the
// source, one request per window (P-06).
func TestFetchFichaCachesItsFetch(t *testing.T) {
	p := normativaServer(t)
	c := NewClient(p.srv.URL, "0.1.0")
	if _, err := c.FetchFicha(context.Background(), FichaQuery{Slug: "impuesto-bienes-inmuebles"}); err != nil {
		t.Fatalf("first FetchFicha: %v", err)
	}
	if _, err := c.FetchFicha(context.Background(), FichaQuery{Slug: "impuesto-bienes-inmuebles"}); err != nil {
		t.Fatalf("second FetchFicha: %v", err)
	}
	if p.hits() != 1 {
		t.Errorf("the ficha fetch hit the server %d times, want 1 per cache window", p.hits())
	}
}

// TestFetchUsesThePoliteUserAgent: the client identifies itself with the
// alicante-cli agent, never as a browser (P-06).
func TestFetchUsesThePoliteUserAgent(t *testing.T) {
	var ua string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(""))
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "0.1.0")
	_, _ = c.FetchList(context.Background(), Query{})
	if !strings.HasPrefix(ua, "alicante-cli/0.1.0") {
		t.Errorf("User-Agent %q, want the alicante-cli agent", ua)
	}
}

// TestFetchListWithNilCacheFailsInsteadOfGuessing: a composition root
// without a cache keeps working (the cache is optional); the fetch is never
// cached but still answers.
func TestFetchListWithNilCacheStillAnswers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(""))
	}))
	t.Cleanup(srv.Close)
	hc := httpx.New(httpx.Options{Version: "0.1.0"})
	c := NewWithClient(srv.URL, hc)
	_, err := c.FetchList(context.Background(), Query{})
	if err == nil {
		t.Fatal("an empty body parsed as data")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %v, want source_changed", err)
	}
}

// TestTTLIsTheDocumentedOne: the index carries the 24 h window the feature
// map promises (docs/feature-map.md, caché 24 h).
func TestTTLIsTheDocumentedOne(t *testing.T) {
	if ListTTL != 24*time.Hour {
		t.Errorf("ListTTL = %v, want 24h", ListTTL)
	}
}
