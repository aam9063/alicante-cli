package sede

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// inhabilesServer serves the committed capture over 127.0.0.1: the tests
// never touch the network beyond the loopback (ARRANQUE §10).
func inhabilesServer(t *testing.T) *httptest.Server {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", "inhabiles.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestFetchParsesCapture: one polite fetch of the calendar returns the
// published year and its listed holidays (S7).
func TestFetchParsesCapture(t *testing.T) {
	c := NewClient(inhabilesServer(t).URL, "0.1.0")
	cal, err := c.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(cal.Years) != 1 || cal.Years[0] != 2026 {
		t.Errorf("years %v, want [2026]", cal.Years)
	}
	if len(cal.Holidays) != 14 {
		t.Errorf("got %d holidays, want 14", len(cal.Holidays))
	}
	if cal.RetrievedAt.IsZero() {
		t.Error("the calendar carries no retrieved_at (P-08)")
	}
	if c.SourceURL() != InhabilesURL {
		t.Errorf("source URL %q, want %q", c.SourceURL(), InhabilesURL)
	}
}

// TestFetchServesTheSecondCallFromItsCache: within the TTL the second call
// is served from the in-process cache and the server is hit once (P-06).
func TestFetchServesTheSecondCallFromItsCache(t *testing.T) {
	hits := 0
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", "inhabiles.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	cacheSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		_, _ = w.Write(body)
	}))
	t.Cleanup(cacheSrv.Close)
	c := NewClient(cacheSrv.URL, "0.1.0")
	if _, err := c.Fetch(context.Background(), Query{}); err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	if _, err := c.Fetch(context.Background(), Query{}); err != nil {
		t.Fatalf("second Fetch: %v", err)
	}
	if hits != 1 {
		t.Errorf("the source was hit %d times, want 1", hits)
	}
}

// TestFetchHTTPErrorIsSourceChanged: a non-2xx answer is a page that no
// longer answers as documented: source_changed, exit code 7.
func TestFetchHTTPErrorIsSourceChanged(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "0.1.0")
	_, err := c.Fetch(context.Background(), Query{})
	if err == nil {
		t.Fatal("want an error for a 404 answer")
	}
	var e *errs.Error
	if !errorsAs(err, &e) {
		t.Fatalf("%v is not a typed error", err)
	}
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}

// TestFetchOfflineWithoutCacheIsSourceUnavailable: --offline in a fresh
// process has nothing cached: source_unavailable, exit code 6, never a
// network request.
func TestFetchOfflineWithoutCacheIsSourceUnavailable(t *testing.T) {
	c := NewClient(inhabilesServer(t).URL, "0.1.0")
	_, err := c.Fetch(context.Background(), Query{Offline: true})
	if err == nil {
		t.Fatal("want an error for an offline fetch with an empty cache")
	}
	var e *errs.Error
	if !errorsAs(err, &e) {
		t.Fatalf("%v is not a typed error", err)
	}
	if e.Type != errs.TypeSourceUnavailable {
		t.Errorf("error type %q, want source_unavailable", e.Type)
	}
}

// TestFetchRefusesAForeignHostThroughARedirect is the real allowlist guard:
// the allowlist holds on every hop, so a redirect towards a host outside it
// is refused before any socket is opened (AGENTS.md §5.1), typed as
// outside_sede (exit code 2), never degraded into a plain network failure.
func TestFetchRefusesAForeignHostThroughARedirect(t *testing.T) {
	var mu sync.Mutex
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		http.Redirect(w, req, "https://www.alicante.es/", http.StatusMovedPermanently)
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "0.1.0")
	_, err := c.Fetch(context.Background(), Query{})
	var e *errs.Error
	if !errorsAs(err, &e) {
		t.Fatalf("Fetch: %v is not a typed error", err)
	}
	if e.Type != errs.TypeOutsideSede {
		t.Errorf("error type %q, want outside_sede: the redirect hop outside the allowlist was followed or degraded into network (detail: %s)", e.Type, e.Detail)
	}
	if errs.ExitCode(e.Type) != 2 {
		t.Errorf("exit code %d, want 2 (outside_sede, ARRANQUE §6.3)", errs.ExitCode(e.Type))
	}
	mu.Lock()
	defer mu.Unlock()
	if hits != 1 {
		t.Errorf("the loopback server saw %d requests, want 1 (the page itself; the refused hop opens no socket)", hits)
	}
}

// errorsAs unwraps into a typed errs.Error.
func errorsAs(err error, target **errs.Error) bool {
	for err != nil {
		if e, ok := err.(*errs.Error); ok {
			*target = e
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

// TestNewWithClientKeepsTheInjectedHTTPClient: the injection point the
// composition roots use is honoured, so tests and MCP can share a client.
func TestNewWithClientKeepsTheInjectedHTTPClient(t *testing.T) {
	hc := httpx.New(httpx.Options{Version: "0.1.0", Cache: httpx.NewCache(nil)})
	c := NewWithClient(inhabilesServer(t).URL, hc)
	if _, err := c.Fetch(context.Background(), Query{}); err != nil {
		t.Fatalf("Fetch with the injected client: %v", err)
	}
}
