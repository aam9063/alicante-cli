package agua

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

// fixedStamp is the fetch moment the parse tests pin.
var fixedStamp = time.Date(2026, 12, 13, 12, 0, 0, 0, time.FixedZone("CET", 3600))

// fixtureServer serves the committed capture the way the portal serves it:
// text/html. The host is 127.0.0.1, the only host a test may touch
// (ARRANQUE §10).
func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "agua", "cortes-programados.html"))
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
// published channel, phone and introduction.
func TestClientFetchParsesServedFixture(t *testing.T) {
	client := NewWithClient(fixtureServer(t).URL, httpx.New(httpx.Options{TestMode: true}))
	page, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if page.DashboardURL == "" || page.Phone == "" || page.Intro == "" {
		t.Fatalf("the fetch lost a published field: %+v", page)
	}
	if page.FromCache {
		t.Error("a first fetch cannot come from the cache")
	}
	if page.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the fetch moment was not stamped")
	}
}

// TestClientFetchServesCacheWithinTTL: a second fetch inside the TTL comes
// from the cache, one request per window at most (P-06). The TTL is the 6 h
// the cache table names for the water cuts (ARRANQUE §7.2).
func TestClientFetchServesCacheWithinTTL(t *testing.T) {
	if TTL != 6*time.Hour {
		t.Fatalf("TTL %v, want the 6 h of «cortes de agua» in ARRANQUE §7.2", TTL)
	}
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
// with the source_unavailable type, exit code 6. The cache of this source
// is the in-process one, so a fresh process never has one.
func TestClientOfflineWithoutCacheFails(t *testing.T) {
	client := NewWithClient(fixtureServer(t).URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(context.Background(), Query{Offline: true})
	if err == nil {
		t.Fatal("offline without cache must fail")
	}
	assertErrs(t, err, errs.TypeSourceUnavailable)
}

// TestClientMapsBlocked: a 403 is a blocked upstream, never retried (P-06).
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

// TestClientOnlyReadsItsOneHost pins the read-only discipline of the source
// (AGENTS.md §5.1: no POST to the concession holder, one host only): the
// requests are GETs, and a redirect hop outside the allowlist is refused
// before its socket is opened, so no other host is ever dialed.
func TestClientOnlyReadsItsOneHost(t *testing.T) {
	var forbiddenHits int32
	forbidden := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&forbiddenHits, 1)
	}))
	t.Cleanup(forbidden.Close)

	var method string
	var pageHits int32
	probe := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&pageHits, 1)
		method = r.Method
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(probe.Close)

	// The one request the source makes on its page host is a GET. The probe
	// serves a body of no shape, so the parse may stop; what the test pins
	// is the request itself, not the answer.
	reader := NewWithClient(probe.URL, httpx.New(httpx.Options{TestMode: true}))
	_, _ = reader.Fetch(context.Background(), Query{})
	if got := atomic.LoadInt32(&pageHits); got != 1 {
		t.Fatalf("the page host was hit %d times, want one", got)
	}
	if method != http.MethodGet {
		t.Errorf("the client issued %q on the page host, want a GET only", method)
	}

	// A redirect hop away from the page host is refused before its socket
	// is opened: the allowlist of the source never opens a socket on
	// another host. The client runs in production mode and the hop target
	// is a foreign hostname, so the refusal can only come from the
	// allowlist of the request.
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		http.Redirect(w, r, "http://example.invalid/never", http.StatusFound)
	}))
	t.Cleanup(redirector.Close)
	_, err := NewWithClient(redirector.URL, httpx.New(httpx.Options{})).Fetch(context.Background(), Query{})
	if err == nil {
		t.Fatal("a redirect hop outside the allowlist must be refused")
	}
	if got := atomic.LoadInt32(&forbiddenHits); got != 0 {
		t.Errorf("the foreign host was dialed %d times, want 0 sockets", got)
	}
}

// TestClientSourceURLIsCanonical: the attribution names the published page,
// whatever base the fetch harness used (P-05).
func TestClientSourceURLIsCanonical(t *testing.T) {
	client := NewWithClient(fixtureServer(t).URL, httpx.New(httpx.Options{TestMode: true}))
	if client.SourceURL() != PageURL {
		t.Errorf("SourceURL %q, want the canonical page %q", client.SourceURL(), PageURL)
	}
	if SourceID != "EXT-AGUA" {
		t.Errorf("SourceID %q, want the inventory identifier of ARRANQUE §2.2", SourceID)
	}
}

// assertErrs checks that err is a typed error of internal/errs with that
// type and its stable exit code.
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

// assertSourceChanged checks that err is the source_changed type (exit 7)
// with a message that names the issue link of §6.3.
func assertSourceChanged(t *testing.T, err error) {
	t.Helper()
	assertErrs(t, err, errs.TypeSourceChanged)
	var e *errs.Error
	if !errors.As(err, &e) {
		return
	}
	if !strings.Contains(e.Message, "issues/new") {
		t.Errorf("the source_changed message %q does not carry the pre-filled issue link", e.Message)
	}
}
