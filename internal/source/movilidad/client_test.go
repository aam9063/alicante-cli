package movilidad

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// errorsAs reports whether err is a typed error of internal/errs.
func errorsAs(err error, target **errs.Error) bool {
	return errors.As(err, target)
}

// zipCaptureServer serves the committed capture the way the operator serves
// it: the whole GTFS in one ZIP download (S2). The host is 127.0.0.1, the
// only host a test may touch (AGENTS.md §5.1).
func zipCaptureServer(t *testing.T) *httptest.Server {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "tram", "google_transit.zip"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/zip")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestClientFetchParsesServedFixture: the client downloads over HTTP
// (loopback), parses the ZIP in memory and hands the timetable to the use
// case with the freshness stamped (P-08).
func TestClientFetchParsesServedFixture(t *testing.T) {
	srv := zipCaptureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	feed, err := client.Fetch(t.Context(), Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(feed.Routes) != 53 || len(feed.Stops) != 70 {
		t.Fatalf("got %d routes and %d stops, want 53 and 70", len(feed.Routes), len(feed.Stops))
	}
	if feed.FromCache {
		t.Error("a first fetch cannot come from the cache")
	}
	if feed.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the fetch moment was not stamped")
	}
	if client.SourceURL() != FeedURL {
		t.Error("the canonical URL for attribution is not the feed URL")
	}
}

// TestClientFetchServesCacheWithinTTL: a second fetch inside the long TTL of
// the timetable comes from the cache, one download per window at most (P-06).
func TestClientFetchServesCacheWithinTTL(t *testing.T) {
	srv := zipCaptureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	if _, err := client.Fetch(t.Context(), Query{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	feed, err := client.Fetch(t.Context(), Query{})
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if !feed.FromCache {
		t.Error("the second fetch inside the TTL did not come from the cache")
	}
}

// TestClientFetchRefusesOfflineWithoutCache: --offline in a fresh process
// has nothing to serve; the typed answer is source_unavailable, exit code 6.
func TestClientFetchRefusesOfflineWithoutCache(t *testing.T) {
	srv := zipCaptureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(t.Context(), Query{Offline: true})
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var e *errs.Error
	if !errorsAs(err, &e) || e.Type != errs.TypeSourceUnavailable {
		t.Fatalf("type %v, want source_unavailable", err)
	}
}

// TestClientFetchNamesADownloadThatIsNotTheTimetable: an HTTP error page
// where the ZIP should be is not parsed into a timetable; it answers the
// classified network failure the person reads.
func TestClientFetchNamesADownloadThatIsNotTheTimetable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true, MaxRetries: 0}))
	_, err := client.Fetch(t.Context(), Query{})
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var e *errs.Error
	if !errorsAs(err, &e) || e.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("type %v, want upstream_unavailable", err)
	}
	if e.Detail == "" {
		t.Error("the technical cause did not reach the detail for stderr")
	}
}
