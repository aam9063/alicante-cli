package httpx_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/httpx"
)

// T3: a fresh cache entry within its TTL is served without hitting the server.
func TestCacheServesFreshEntry(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{Cache: httpx.NewCache(nil)})
	req := httpx.Request{Source: "edictos", URL: srv.URL, TTL: 15 * time.Minute}

	first, err := c.Fetch(context.Background(), req)
	if err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	if first.FromCache {
		t.Error("first Fetch must not come from cache")
	}
	if got := atomic.LoadInt32(hits); got != 1 {
		t.Fatalf("server hits after first Fetch = %d, want 1", got)
	}

	second, err := c.Fetch(context.Background(), req)
	if err != nil {
		t.Fatalf("second Fetch: %v", err)
	}
	if got := atomic.LoadInt32(hits); got != 1 {
		t.Errorf("server hits after second Fetch = %d, want 1 (served from cache)", got)
	}
	if !second.FromCache {
		t.Error("second Fetch must come from cache")
	}
	if second.Stale {
		t.Error("a fresh entry must not be stale")
	}
	if second.AgeSeconds != 0 {
		t.Errorf("AgeSeconds = %d, want 0", second.AgeSeconds)
	}
}

// T3: past the TTL the entry is refetched and the freshness data is refreshed.
func TestCacheExpiredEntryIsRefetched(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	c, clock, _ := newTestClient(t, httpx.Options{Cache: httpx.NewCache(nil)})
	req := httpx.Request{Source: "oposiciones", URL: srv.URL, TTL: 1 * time.Hour}

	if _, err := c.Fetch(context.Background(), req); err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	clock.Advance(2 * time.Hour)

	second, err := c.Fetch(context.Background(), req)
	if err != nil {
		t.Fatalf("second Fetch: %v", err)
	}
	if got := atomic.LoadInt32(hits); got != 2 {
		t.Errorf("server hits = %d, want 2 (the entry expired)", got)
	}
	if second.FromCache {
		t.Error("a refetched result must not be marked as from cache")
	}
	if second.Stale {
		t.Error("a refetched result must not be stale")
	}
	if !second.RetrievedAt.Equal(clock.Now()) {
		t.Errorf("RetrievedAt = %v, want the current clock reading %v", second.RetrievedAt, clock.Now())
	}
}

// T3: --refresh ignores a fresh cache entry and goes to the server.
func TestRefreshIgnoresCache(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{Cache: httpx.NewCache(nil)})
	req := httpx.Request{Source: "edictos", URL: srv.URL, TTL: 15 * time.Minute}

	if _, err := c.Fetch(context.Background(), req); err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	second, err := c.Fetch(context.Background(), httpx.Request{
		Source: "edictos", URL: srv.URL, TTL: 15 * time.Minute, Refresh: true,
	})
	if err != nil {
		t.Fatalf("second Fetch: %v", err)
	}
	if got := atomic.LoadInt32(hits); got != 2 {
		t.Errorf("server hits = %d, want 2 (--refresh ignores the cache)", got)
	}
	if second.FromCache {
		t.Error("a --refresh result must not come from cache")
	}
}

// MINOR 4: a non-2xx response describes the fetch, not the data of the
// source: it must never enter the cache.
func TestNon2xxIsNotCached(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		handler(w, r)
	}))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{Cache: httpx.NewCache(nil)})
	req := httpx.Request{Source: "test", URL: srv.URL, TTL: time.Hour}

	first, err := c.Fetch(context.Background(), req)
	if err != nil {
		t.Fatalf("first Fetch (a 404 is handed back, not an error): %v", err)
	}
	if first.StatusCode != http.StatusNotFound {
		t.Fatalf("StatusCode = %d, want 404", first.StatusCode)
	}

	second, err := c.Fetch(context.Background(), req)
	if err != nil {
		t.Fatalf("second Fetch: %v", err)
	}
	if got := atomic.LoadInt32(hits); got != 2 {
		t.Errorf("server hits = %d, want 2 (a 404 must not be cached)", got)
	}
	if second.FromCache {
		t.Error("a non-2xx response must not come from cache")
	}
}

// MINOR 4: --offline must not serve a cached non-2xx page as if it were
// source data with stale=false.
func TestOfflineNeverServesNon2xx(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		handler(w, r)
	}))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{Cache: httpx.NewCache(nil)})
	req := httpx.Request{Source: "test", URL: srv.URL, TTL: time.Hour}
	if _, err := c.Fetch(context.Background(), req); err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	res, err := c.Fetch(context.Background(), httpx.Request{
		Source: "test", URL: srv.URL, TTL: time.Hour, Offline: true,
	})
	if err == nil {
		t.Fatalf("--offline served a cached 404 (stale=%v) instead of failing", res.Stale)
	}
	if !isSourceUnavailable(t, err) {
		t.Errorf("error = %v, want source_unavailable (exit code 6)", err)
	}
	if got := atomic.LoadInt32(hits); got != 1 {
		t.Errorf("server hits = %d, want 1 (--offline must not dial)", got)
	}
}

// MINOR 10: the cache serves a defensive copy of the body, so a caller that
// mutates its result cannot corrupt the stored entry (in either direction).
func TestCacheServesDefensiveCopy(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{Cache: httpx.NewCache(nil)})
	req := httpx.Request{Source: "test", URL: srv.URL, TTL: time.Hour}

	first, err := c.Fetch(context.Background(), req)
	if err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	first.Body[0] = 'X' // caller mutates its copy

	second, err := c.Fetch(context.Background(), req)
	if err != nil {
		t.Fatalf("second Fetch: %v", err)
	}
	if string(second.Body) != "ok" {
		t.Errorf("cached Body = %q, want %q: the caller's mutation leaked into the cache", second.Body, "ok")
	}

	second.Body[0] = 'Y' // caller mutates the served copy too
	third, err := c.Fetch(context.Background(), req)
	if err != nil {
		t.Fatalf("third Fetch: %v", err)
	}
	if string(third.Body) != "ok" {
		t.Errorf("cached Body = %q, want %q: mutating a served copy corrupted the cache", third.Body, "ok")
	}
	if got := atomic.LoadInt32(hits); got != 1 {
		t.Errorf("server hits = %d, want 1", got)
	}
}

// T3: --offline serves the cached entry even when it is past its TTL, and it
// says so with meta data (stale).
func TestOfflineServesStaleCache(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	c, clock, _ := newTestClient(t, httpx.Options{Cache: httpx.NewCache(nil)})
	req := httpx.Request{Source: "boletines", URL: srv.URL, TTL: 6 * time.Hour}

	if _, err := c.Fetch(context.Background(), req); err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	clock.Advance(24 * time.Hour)

	res, err := c.Fetch(context.Background(), httpx.Request{
		Source: "boletines", URL: srv.URL, TTL: 6 * time.Hour, Offline: true,
	})
	if err != nil {
		t.Fatalf("offline Fetch: %v", err)
	}
	if got := atomic.LoadInt32(hits); got != 1 {
		t.Errorf("server hits = %d, want 1 (--offline never goes to the network)", got)
	}
	if !res.FromCache {
		t.Error("an offline result must come from cache")
	}
	if !res.Stale {
		t.Error("an entry past its TTL served offline must be marked stale")
	}
	if res.AgeSeconds != 24*60*60 {
		t.Errorf("AgeSeconds = %d, want 86400", res.AgeSeconds)
	}
	if !res.RetrievedAt.Equal(clock.Now().Add(-24 * time.Hour)) {
		t.Errorf("RetrievedAt = %v, want the original fetch time", res.RetrievedAt)
	}
}

// T3: --offline without a cache entry fails without ever touching the network.
func TestOfflineWithoutCacheFails(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{Cache: httpx.NewCache(nil)})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "edictos", URL: srv.URL, Offline: true})
	if err == nil {
		t.Fatal("want an error for --offline with no cache entry")
	}
	if got := atomic.LoadInt32(hits); got != 0 {
		t.Errorf("server hits = %d, want 0 (--offline must not dial)", got)
	}
	if !isSourceUnavailable(t, err) {
		t.Errorf("error = %v, want a source_unavailable error for exit code 6", err)
	}
}

func isSourceUnavailable(t *testing.T, err error) bool {
	t.Helper()
	hxErr, ok := err.(*httpx.Error)
	if !ok {
		return false
	}
	return hxErr.Type == httpx.ErrTypeSourceUnavailable && hxErr.ExitCode == 6
}

// T3: cache entries are per source: two sources over the same URL do not share.
func TestCacheIsPerSource(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{Cache: httpx.NewCache(nil)})
	if _, err := c.Fetch(context.Background(), httpx.Request{Source: "cita", URL: srv.URL, TTL: 24 * time.Hour}); err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	if _, err := c.Fetch(context.Background(), httpx.Request{Source: "tramites", URL: srv.URL, TTL: 24 * time.Hour}); err != nil {
		t.Fatalf("second Fetch: %v", err)
	}
	if got := atomic.LoadInt32(hits); got != 2 {
		t.Errorf("server hits = %d, want 2 (different sources do not share the cache)", got)
	}
}

// T3: with TTL 0 nothing is cached.
func TestNoCacheWithoutTTL(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{Cache: httpx.NewCache(nil)})
	for i := 0; i < 2; i++ {
		if _, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL}); err != nil {
			t.Fatalf("Fetch %d: %v", i, err)
		}
	}
	if got := atomic.LoadInt32(hits); got != 2 {
		t.Errorf("server hits = %d, want 2 (TTL 0 means no cache)", got)
	}
}

// T3: without a cache in the options nothing is cached either.
func TestNoCacheWhenClientHasNoCache(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{})
	for i := 0; i < 2; i++ {
		if _, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL, TTL: time.Hour}); err != nil {
			t.Fatalf("Fetch %d: %v", i, err)
		}
	}
	if got := atomic.LoadInt32(hits); got != 2 {
		t.Errorf("server hits = %d, want 2", got)
	}
}

// T4: in test mode, a host that is not 127.0.0.1 fails before dialling.
func TestTestModeRefusesNonLocalHost(t *testing.T) {
	c, _, _ := newTestClient(t, httpx.Options{TestMode: true})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: "http://www.alicante.es/edictos"})
	if err == nil {
		t.Fatal("want an error for a non-127.0.0.1 host in test mode")
	}
	if got := err.Error(); !strings.Contains(got, "127.0.0.1") {
		t.Errorf("error = %q, want it to name the only allowed host", got)
	}
}

// T4: 127.0.0.1 keeps working in test mode (httptest servers live there).
func TestTestModeAllowsLocalHost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{TestMode: true})
	if _, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL}); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
}

// T4: even without the explicit option, code running under `go test` is guarded.
func TestTestingModeIsAutomaticUnderGoTest(t *testing.T) {
	c, _, _ := newTestClient(t, httpx.Options{})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: "http://www.alicante.es/edictos"})
	if err == nil {
		t.Fatal("want an error for a non-127.0.0.1 host under go test")
	}
}

// T4: the test guard runs before the cache lookup dialle would, and ports are
// part of the URL but not of the host check.
func TestTestModeChecksHostnameNotPort(t *testing.T) {
	c, _, _ := newTestClient(t, httpx.Options{TestMode: true})
	// A different port on localhost is still 127.0.0.1; the guard must let the
	// request through (it will fail to connect, but that is a classified
	// network error, not a plain test-mode guard error).
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: "http://127.0.0.1:1/no-hay-nada"})
	if err == nil {
		t.Fatal("want a connection error for a closed port")
	}
	var hxErr *httpx.Error
	if !errors.As(err, &hxErr) || hxErr.Type != httpx.ErrTypeNetwork {
		t.Errorf("error = %v, want a classified network error, not a plain test-mode guard error", err)
	}
}
