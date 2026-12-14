package perdidos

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
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "perdidos", "objetos-perdidos.html"))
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
// published page.
func TestClientFetchParsesServedFixture(t *testing.T) {
	client := NewWithClient(fixtureServer(t).URL, httpx.New(httpx.Options{TestMode: true}))
	page, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if page.Title == "" || len(page.Procedure) == 0 || page.Office == "" || len(page.Hours) == 0 {
		t.Fatalf("the fetch lost parts of the page: %+v", page)
	}
	if page.FromCache {
		t.Error("a first fetch cannot come from the cache")
	}
	if page.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the fetch moment was not stamped")
	}
	if client.SourceURL() != PageURL {
		t.Errorf("SourceURL %q, want the canonical page (P-05)", client.SourceURL())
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
	if err == nil {
		t.Fatal("offline without cache must fail")
	}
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

// TestClientMapsMissingPage: a 404 of the page URL means the web changed:
// the source_changed type, exit code 7.
func TestClientMapsMissingPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(context.Background(), Query{})
	assertErrs(t, err, errs.TypeSourceChanged)
}

// TestClientFetchRejectsAChangedPage: a 200 body that lost the parts the
// answer serves is a source_changed, never a shorter page (P-04).
func TestClientFetchRejectsAChangedPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "perdidos", "objetos-perdidos.html"))
		if err != nil {
			t.Fatalf("reading the committed capture: %v", err)
		}
		_, _ = w.Write([]byte(strings.ReplaceAll(string(body), "Oficina situada en", "eliminado")))
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(context.Background(), Query{})
	assertErrs(t, err, errs.TypeSourceChanged)
}

// TestClientServesAPageThatNoLongerAnnouncesThePortal: the announcement is a
// promise, not a datum the command serves, so a page that stops promising it
// is served with the fact unset — the day the service may have arrived — and
// never refused (L5, the `service-online` vigilance watches that change).
func TestClientServesAPageThatNoLongerAnnouncesThePortal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "perdidos", "objetos-perdidos.html"))
		if err != nil {
			t.Fatalf("reading the committed capture: %v", err)
		}
		_, _ = w.Write([]byte(strings.ReplaceAll(string(body), "portal on line", "eliminado")))
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	page, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("a page without the announcement must be served, got %v", err)
	}
	if page.OnlineQueryAnnounced != nil {
		t.Errorf("online announcement %v, want nil when the page says nothing", *page.OnlineQueryAnnounced)
	}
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
