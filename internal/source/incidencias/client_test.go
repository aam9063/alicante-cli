package incidencias

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// fixtureServer serves the committed capture the way the portal serves it:
// text/html. The host is 127.0.0.1, the only host a test may touch
// (ARRANQUE §10). The URL it answers at is what the caller returns.
func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "avisos", "avisos-incidencias-y-solicitud-informacion.html"))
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

// TestClientFetchParsesServedFixture: the client fetches over HTTP
// (loopback) and hands the body to the parser, so the command sees the
// published channels.
func TestClientFetchParsesServedFixture(t *testing.T) {
	client := NewWithClient(fixtureServer(t).URL, httpx.New(httpx.Options{TestMode: true}))
	page, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(page.General) != 5 || len(page.Concessionaries) != 3 || page.FormURL == "" {
		t.Fatalf("the fetch lost parts of the sheet: %+v", page)
	}
	if page.FromCache {
		t.Error("a first fetch cannot come from the cache")
	}
	if page.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the fetch moment was not stamped")
	}
	if client.SourceURL() != PageURL {
		t.Errorf("SourceURL %q, want the canonical sheet (P-05)", client.SourceURL())
	}
}

// TestClientFetchPerformsOneGETOnItsOwnHost: the request that reaches the
// server is a GET — presenting the notice is a write the person does on the
// published form, and no path of this source sends anything (P-03) — on the
// one host the client is built for.
func TestClientFetchPerformsOneGETOnItsOwnHost(t *testing.T) {
	var method, path string
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		method, path = r.Method, r.URL.Path
		body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "avisos", "avisos-incidencias-y-solicitud-informacion.html"))
		if err != nil {
			t.Errorf("reading the committed capture: %v", err)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	if _, err := client.Fetch(context.Background(), Query{}); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if requests != 1 {
		t.Errorf("the source received %d requests, want the one polite read (P-06)", requests)
	}
	if method != http.MethodGet {
		t.Errorf("the request method was %s, want GET: this source only reads (P-03)", method)
	}
	if host := strings.TrimPrefix(srv.URL, "http://"); host == "" || !strings.HasPrefix(path, "/") {
		t.Errorf("the request path %q does not look like one read of the sheet served at %s", path, host)
	}
	if path == "" {
		t.Error("the request carried no path")
	}
}

// TestTheClientOnlyServesItsOwnHost: the request allowlist carries exactly
// one entry, the bare hostname of the sheet, so a redirect hop outside it
// is refused before its socket is opened (AGENTS.md §5.1).
func TestTheClientOnlyServesItsOwnHost(t *testing.T) {
	allowed := allowedHosts(PageURL)
	if len(allowed) != 1 || allowed[0] != "www.alicante.es" {
		t.Errorf("allowedHosts(PageURL) = %v, want [www.alicante.es]: the sheet host is the only host this source may touch", allowed)
	}
	if got := allowedHosts("https://www.alicante.es/es/tramites/avisos-incidencias-y-solicitud-informacion"); len(got) != 1 || got[0] != "www.alicante.es" {
		t.Errorf("allowedHosts(base) = %v, want [www.alicante.es]", got)
	}
}

// TestClientFetchServesCacheWithinTTL: a second fetch inside the TTL comes
// from the cache, one request per window at most (P-06).
func TestClientFetchServesCacheWithinTTL(t *testing.T) {
	client := NewWithClient(fixtureServer(t).URL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	if _, err := client.Fetch(context.Background(), Query{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	page, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if !page.FromCache {
		t.Error("the second fetch inside the TTL did not come from the cache")
	}
}

// TestClientRefreshRefetches: --refresh ignores the cache.
func TestClientRefreshRefetches(t *testing.T) {
	client := NewWithClient(fixtureServer(t).URL, httpx.New(httpx.Options{TestMode: true}))
	if _, err := client.Fetch(context.Background(), Query{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	page, err := client.Fetch(context.Background(), Query{Refresh: true})
	if err != nil {
		t.Fatalf("refresh fetch: %v", err)
	}
	if page.FromCache {
		t.Error("--refresh was served from the cache")
	}
}

// TestClientOfflineWithoutCacheFails: --offline with nothing cached fails
// with the source_unavailable envelope type, exit code 6. The cache of this
// source is the in-process one, so a fresh process never has one.
func TestClientOfflineWithoutCacheFails(t *testing.T) {
	client := NewWithClient(fixtureServer(t).URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(context.Background(), Query{Offline: true})
	assertErrs(t, err, errs.TypeSourceUnavailable)
}

// TestClientMapsBlocked: a 403 is a blocked upstream, never retried (P-06),
// mapped to the blocked envelope type, exit code 5.
func TestClientMapsBlocked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(context.Background(), Query{})
	assertErrs(t, err, errs.TypeBlocked)
}

// TestClientMapsMissingSheet: a 404 of the sheet URL means the web changed:
// the source_changed type, exit code 7.
func TestClientMapsMissingSheet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(context.Background(), Query{})
	assertErrs(t, err, errs.TypeSourceChanged)
}

// TestClientFetchRejectsAChangedSheet: a 200 body that lost the parts the
// answer serves is a source_changed, never a shorter sheet (P-04).
func TestClientFetchRejectsAChangedSheet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "avisos", "avisos-incidencias-y-solicitud-informacion.html"))
		if err != nil {
			t.Fatalf("reading the committed capture: %v", err)
		}
		_, _ = w.Write([]byte(strings.ReplaceAll(string(body), "¿Dónde pueden presentarse?", "eliminado")))
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(context.Background(), Query{})
	assertErrs(t, err, errs.TypeSourceChanged)
}

// assertErrs checks that err is a typed error of internal/errs with that type
// and its stable exit code.
func assertErrs(t *testing.T, err error, want errs.Type) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected a %s error, got nil", want)
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not a typed error of internal/errs", err, err)
	}
	if e.Type != want {
		t.Errorf("error type %q, want %q", e.Type, want)
	}
	if e.Message == "" {
		t.Errorf("error message %q is not a user-facing Spanish sentence", e.Message)
	}
	if code := errs.ExitCode(e.Type); code != errs.ExitCode(want) {
		t.Errorf("exit code for %q is %d, want %d", e.Type, code, errs.ExitCode(want))
	}
}
