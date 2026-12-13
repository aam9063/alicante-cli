package aire

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// fixtureServer serves the committed capture the way the portal serves it:
// one CSV download, text/csv. The host is 127.0.0.1, the only host a test
// may touch (AGENTS.md §5.1).
func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "aire", "mediciones-ultimos-2000.csv"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return bytesServer(t, body)
}

// bytesServer serves one fixed body as text/csv.
func bytesServer(t *testing.T, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestClientFetchServesTheCaptureReadings: the client fetches over HTTP
// (loopback) and hands the CSV to the parser, so the command sees the 200
// readings of the Alicante stations, stamped with the source identity (P-05)
// and the fetch moment (P-08).
func TestClientFetchServesTheCaptureReadings(t *testing.T) {
	srv := fixtureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	feed, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(feed.Readings) != 200 {
		t.Fatalf("got %d readings, want the 200 of the Alicante stations in the capture", len(feed.Readings))
	}
	if len(feed.Stations) != 8 {
		t.Fatalf("got %d stations, want the 8 of the capture", len(feed.Stations))
	}
	first := feed.Readings[0]
	if first.Source != SourceID {
		t.Errorf("reading source %q, want %q", first.Source, SourceID)
	}
	if first.SourceURL != DataURL {
		t.Errorf("reading source_url %q, want the dataset URL for attribution (P-05)", first.SourceURL)
	}
	if first.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the fetch moment was not stamped")
	}
	if feed.RetrievedAt.IsZero() {
		t.Error("feed RetrievedAt is zero: the fetch moment was not stamped")
	}
	if feed.FromCache {
		t.Error("a first fetch cannot come from the cache")
	}
}

// TestClientFetchServesTheCaptureDoubled: the same CSV served twice back to
// back parses into twice the readings: the parser is shaped by the file
// (header, rows) and serves every row it is given, without deduplication
// magic nobody asked for (P-04: what the source publishes is what the
// answer carries).
func TestClientFetchServesTheCaptureDoubled(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "aire", "mediciones-ultimos-2000.csv"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := bytesServer(t, append(append([]byte{}, body...), body...))
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	feed, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(feed.Readings) != 400 {
		t.Fatalf("got %d readings, want the 400 of the capture doubled", len(feed.Readings))
	}
	if len(feed.Stations) != 8 {
		t.Errorf("got %d stations, want the same 8: the station list is a set, the readings are rows", len(feed.Stations))
	}
}

// TestClientFetchServesCacheWithinTTL: a second fetch inside the TTL comes
// from the cache, one request per window at most (P-06).
func TestClientFetchServesCacheWithinTTL(t *testing.T) {
	srv := fixtureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	if _, err := client.Fetch(context.Background(), Query{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	feed, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if !feed.FromCache {
		t.Error("the second fetch inside the TTL did not come from the cache")
	}
}

// TestClientRefreshRefetches: --refresh ignores the cache.
func TestClientRefreshRefetches(t *testing.T) {
	srv := fixtureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	if _, err := client.Fetch(context.Background(), Query{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	feed, err := client.Fetch(context.Background(), Query{Refresh: true})
	if err != nil {
		t.Fatalf("refresh fetch: %v", err)
	}
	if feed.FromCache {
		t.Error("--refresh was served from the cache")
	}
}

// TestClientOfflineWithoutCacheFails: --offline with nothing cached fails
// with the source_unavailable type, exit code 6.
func TestClientOfflineWithoutCacheFails(t *testing.T) {
	srv := fixtureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(context.Background(), Query{Offline: true})
	if err == nil {
		t.Fatal("offline without cache must fail")
	}
	assertErrs(t, err, errs.TypeSourceUnavailable)
}

// TestClientMapsMissingDataset: a 404 of the dataset URL means the portal
// changed: the source_changed type, exit code 7.
func TestClientMapsMissingDataset(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(context.Background(), Query{})
	assertErrs(t, err, errs.TypeSourceChanged)
}

// TestClientMapsBlocked: a 403 of the portal is a blocked upstream, never
// retried (P-06), the blocked type, exit code 5.
func TestClientMapsBlocked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(context.Background(), Query{})
	assertErrs(t, err, errs.TypeBlocked)
}

// TestClientMapsUpstreamUnavailable: a 500 that survives the retries is the
// upstream_unavailable type, exit code 5.
func TestClientMapsUpstreamUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{
		TestMode: true,
		BaseWait: time.Millisecond,
		Sleep:    func(_ context.Context, _ time.Duration) error { return nil },
	}))
	_, err := client.Fetch(context.Background(), Query{})
	assertErrs(t, err, errs.TypeUpstreamUnavailable)
}

// TestClientNetworkErrorSplitsMessageAndDetail: in text mode the typed error
// carries a one-sentence Spanish message for the person and the technical
// cause only in Detail, so the CLI never prints the same raw error twice and
// never shows it in English.
func TestClientNetworkErrorSplitsMessageAndDetail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	url := srv.URL
	srv.Close() // connection refused: the network failure without a network.
	client := NewWithClient(url, httpx.New(httpx.Options{
		TestMode: true,
		BaseWait: time.Millisecond,
		Sleep:    func(_ context.Context, _ time.Duration) error { return nil },
	}))
	_, err := client.Fetch(context.Background(), Query{})
	assertErrs(t, err, errs.TypeNetwork)
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not a typed error", err, err)
	}
	if e.Message == e.Detail {
		t.Errorf("message and detail are the same string %q: the text mode would print it twice", e.Message)
	}
	if !strings.Contains(e.Message, "calidad del aire") {
		t.Errorf("message %q is not the Spanish sentence of the source", e.Message)
	}
	if strings.Contains(e.Message, "intentos") || strings.Contains(e.Message, "connection refused") {
		t.Errorf("message %q carries the technical detail, which belongs in Detail", e.Message)
	}
	if e.Detail == "" {
		t.Error("the technical cause is missing from Detail")
	}
}

// TestClientSourceURLIsCanonical: whatever base the fetch used (the loopback
// of the tests, the env of the fetch harness), the attribution names the
// real dataset of the portal (P-05).
func TestClientSourceURLIsCanonical(t *testing.T) {
	srv := fixtureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	if client.SourceURL() != DataURL {
		t.Errorf("SourceURL %q, want the canonical dataset URL", client.SourceURL())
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
	if e.Message == "" || strings.Contains(e.Message, "sin implementar") {
		t.Errorf("error message %q is not a user-facing Spanish sentence", e.Message)
	}
	if code := errs.ExitCode(e.Type); code != errs.ExitCode(want) {
		t.Errorf("exit code for %q is %d, want %d", e.Type, code, errs.ExitCode(want))
	}
}
