package guia

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// TestClientKnowsItsOwnUserAgent: the requests carry the client of this
// repository (ARRANQUE §3 P-06: our own UA, never a fake browser).
func TestClientKnowsItsOwnUserAgent(t *testing.T) {
	var sawUA atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawUA.Store(r.UserAgent())
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, testHTTPClient(t))
	if _, err := client.Fetch(context.Background(), "mayor", Query{}); err == nil {
		t.Fatal("an empty server answered a lookup without a payload")
	}
	ua, _ := sawUA.Load().(string)
	if !strings.HasPrefix(ua, "alicante-cli/") {
		t.Errorf("User-Agent %q, want the alicante-cli one", ua)
	}
}

// TestFetchMakesTwoRequestsAndCachesThem: one lookup reads the suggestions
// and the geometry of its first hit — two requests at most, no loops (L2) —
// and inside the cache window a second lookup reads nothing again (P-06).
func TestFetchMakesTwoRequestsAndCachesThem(t *testing.T) {
	var hits atomic.Int64
	srv := captureServer(t, &hits)
	client := NewWithClient(srv.URL, testHTTPClient(t))
	ctx := context.Background()
	sugg, err := client.Fetch(ctx, "mayor", Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(sugg.Items) != 5 {
		t.Fatalf("suggestions %d, want the 5 of the capture", len(sugg.Items))
	}
	geom, err := client.FetchGeometry(ctx, sugg.Items[0].Data, Query{})
	if err != nil {
		t.Fatalf("FetchGeometry: %v", err)
	}
	if geom.Segments != 9 {
		t.Errorf("segments %d, want the 9 of the capture", geom.Segments)
	}
	if got := hits.Load(); got != 2 {
		t.Fatalf("the lookup made %d requests, want 2 (one per URL, no loops)", got)
	}
	// The cache window holds both documents: a second lookup reads the
	// network never.
	if _, err := client.Fetch(ctx, "mayor", Query{}); err != nil {
		t.Fatalf("second Fetch: %v", err)
	}
	if _, err := client.FetchGeometry(ctx, sugg.Items[0].Data, Query{}); err != nil {
		t.Fatalf("second FetchGeometry: %v", err)
	}
	if got := hits.Load(); got != 2 {
		t.Errorf("after the second lookup %d requests, want the same 2 (one per cache window, P-06)", got)
	}
}

// TestFetchWithNoResultsReadsTheSuggestionsOnly: the empty answer of the
// capture is a success, and the lookup asks for no geometry at all (L5).
func TestFetchWithNoResultsReadsTheSuggestionsOnly(t *testing.T) {
	var hits atomic.Int64
	srv := captureServer(t, &hits)
	client := NewWithClient(srv.URL, testHTTPClient(t))
	sugg, err := client.Fetch(context.Background(), "zzzzqqq", Query{})
	if err != nil {
		t.Fatalf("Fetch: %v (the empty search is a success, L5)", err)
	}
	if len(sugg.Items) != 0 {
		t.Errorf("items %v, want none", sugg.Items)
	}
	if got := hits.Load(); got != 1 {
		t.Errorf("the lookup made %d requests, want 1 (no candidates, no geometry request)", got)
	}
}

// TestOfflineWithoutCacheRefuses: --offline without anything in cache
// answers the classified source_unavailable failure, in Spanish.
func TestOfflineWithoutCacheRefuses(t *testing.T) {
	srv := captureServer(t, nil)
	client := NewWithClient(srv.URL, testHTTPClient(t))
	_, err := client.Fetch(context.Background(), "mayor", Query{Offline: true})
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v, want a typed one", err)
	}
	if e.Type != errs.TypeSourceUnavailable {
		t.Errorf("type %q, want source_unavailable", e.Type)
	}
	if !strings.Contains(e.Message, "callejero") {
		t.Errorf("message %q does not name the callejero", e.Message)
	}
}

// TestFetchStopsWhenTheShapeMoves: a payload that is no longer the JSON of
// the service answers source_changed with the pre-filled report link, never
// a guessed parse (P-04).
func TestFetchStopsWhenTheShapeMoves(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html>SPA</html>"))
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, testHTTPClient(t))
	_, err := client.Fetch(context.Background(), "mayor", Query{})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error %v, want source_changed", err)
	}
	if !strings.Contains(e.Message, "https://github.com/aam9063/alicante-cli/issues/new") {
		t.Errorf("message %q does not carry the report link", e.Message)
	}
}

// TestSourceURLIsTheCanonicalService: whatever base the fetch used, the
// attribution names the published service (P-05).
func TestSourceURLIsTheCanonicalService(t *testing.T) {
	client := NewWithClient("http://127.0.0.1:1", testHTTPClient(t))
	if client.SourceURL() != "https://guiaurbana.alicante.es/callejero/servicios/direccion/" {
		t.Errorf("SourceURL %q, want the canonical service", client.SourceURL())
	}
}

// TestFetchURLCarriesTheQuery: the search text reaches the service the way
// the SPA sends it, URL-escaped.
func TestFetchURLCarriesTheQuery(t *testing.T) {
	var sawPath atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawPath.Store(r.URL.String())
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, testHTTPClient(t))
	_, _ = client.Fetch(context.Background(), "carrer major", Query{})
	path, _ := sawPath.Load().(string)
	if path != "/callejero/servicios/direccion/?query=carrer+major" {
		t.Errorf("path %q, want the escaped query of the SPA route", path)
	}
}

// captureServer serves the committed captures on any request the service
// answers, counting network hits. The host is 127.0.0.1, the only one a
// test may touch (AGENTS.md §5.1).
func captureServer(t *testing.T, hits *atomic.Int64) *httptest.Server {
	t.Helper()
	mayor, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "guia", "direccion-mayor.json"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	empty, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "guia", "direccion-sin-resultados.json"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	geo, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "guia", "direccion-C3985-geojson.json"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits != nil {
			hits.Add(1)
		}
		w.Header().Set("Content-Type", "application/json")
		body := mayor
		if strings.Contains(r.URL.RawQuery, "query=zzzzqqq") {
			body = empty
		}
		if strings.Contains(r.URL.Path, "/geojson") {
			body = geo
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// testClock is the fixed clock of the tests, the pattern of the sibling
// sources.
type testClock struct{ t time.Time }

func (c testClock) Now() time.Time { return c.t }

// testHTTPClient builds the polite client the tests need: a cache and a
// fixed clock, so the freshness stamps are deterministic.
func testHTTPClient(t *testing.T) *httpx.Client {
	t.Helper()
	return httpx.New(httpx.Options{
		Version:  "test",
		Clock:    testClock{t: time.Unix(1765630000, 0).UTC()},
		Cache:    httpx.NewCache(nil),
		TestMode: true,
	})
}
