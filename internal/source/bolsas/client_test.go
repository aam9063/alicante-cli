package bolsas

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// fixtureServer serves the committed capture the way w3.alicante.es serves
// it: an HTML listing in UTF-8. The host is 127.0.0.1, the only host a test
// may touch (ARRANQUE §10).
func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(listingFixture(t))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestClientFetchParsesServedListing: the client fetches over HTTP
// (loopback) and hands the body to the parser, so the command sees the
// normalized bolsas of the capture.
func TestClientFetchParsesServedListing(t *testing.T) {
	srv := fixtureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	listing, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(listing.Cards) != 1 {
		t.Fatalf("got %d cards, want 1", len(listing.Cards))
	}
	if listing.FromCache {
		t.Error("a first fetch cannot come from the cache")
	}
	if listing.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the fetch moment was not stamped")
	}
}

// TestClientFetchServesCacheWithinTTL: a second fetch inside the one-hour
// TTL of the source comes from the cache, one request per window at most
// (P-06).
func TestClientFetchServesCacheWithinTTL(t *testing.T) {
	srv := fixtureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	if _, err := client.Fetch(context.Background(), Query{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	listing, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if !listing.FromCache {
		t.Error("the second fetch inside the TTL did not come from the cache")
	}
}

// TestClientRefreshRefetches: --refresh ignores the cache.
func TestClientRefreshRefetches(t *testing.T) {
	srv := fixtureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	if _, err := client.Fetch(context.Background(), Query{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	listing, err := client.Fetch(context.Background(), Query{Refresh: true})
	if err != nil {
		t.Fatalf("refresh fetch: %v", err)
	}
	if listing.FromCache {
		t.Error("--refresh was served from the cache")
	}
}

// TestClientOfflineWithoutCacheFails: --offline with nothing cached fails
// with the source_unavailable envelope type, exit code 6.
func TestClientOfflineWithoutCacheFails(t *testing.T) {
	srv := fixtureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(context.Background(), Query{Offline: true})
	if err == nil {
		t.Fatal("offline without cache must fail")
	}
	assertErrs(t, err, errs.TypeSourceUnavailable)
}

// TestClientNetworkErrorSplitsMessageAndDetail: in text mode the typed error
// carries a one-sentence Spanish message for the person and the technical
// cause only in Detail.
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
	if !strings.Contains(e.Message, "bolsas") {
		t.Errorf("message %q is not the Spanish sentence of the source", e.Message)
	}
	if strings.Contains(e.Message, "intentos") || strings.Contains(e.Message, "connection refused") {
		t.Errorf("message %q carries the technical detail, which belongs in Detail", e.Message)
	}
	if e.Detail == "" {
		t.Error("the technical cause is missing from Detail")
	}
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

// TestClientMapsMissingListing: a 404 of the listing URL means the web
// changed: the source_changed type, exit code 7.
func TestClientMapsMissingListing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	_, err := client.Fetch(context.Background(), Query{})
	assertErrs(t, err, errs.TypeSourceChanged)
}

// nanoClock is a fixed clock that returns an instant with nanoseconds, the
// way a real clock does, so timestamp normalisation is observable.
type nanoClock struct{ t time.Time }

func (c nanoClock) Now() time.Time { return c.t }

// TestFetchNormalisesTimestampsToSeconds: the meta block and the items share
// the same timestamp precision: every retrieved_at is truncated to seconds.
func TestFetchNormalisesTimestampsToSeconds(t *testing.T) {
	srv := fixtureServer(t)
	now := time.Date(2026, 12, 10, 9, 12, 3, 123456789, time.FixedZone("CET", 3600))
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{
		TestMode: true,
		Clock:    nanoClock{t: now},
	}))
	listing, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if listing.RetrievedAt.Nanosecond() != 0 {
		t.Errorf("listing.RetrievedAt carries %d ns, want second precision", listing.RetrievedAt.Nanosecond())
	}
	if listing.Cards[0].RetrievedAt.Nanosecond() != 0 {
		t.Errorf("card.RetrievedAt carries %d ns, want second precision", listing.Cards[0].RetrievedAt.Nanosecond())
	}
	b, err := json.Marshal(listing.Cards[0])
	if err != nil {
		t.Fatalf("marshal card: %v", err)
	}
	if strings.Contains(string(b), ":03.123456789") {
		t.Errorf("the card JSON carries nanoseconds: %s", b)
	}
}

// TestSourceURLIsCanonicalWhateverBase: the attribution of every response is
// the real URL of the source, never the loopback of a fixture (P-05).
func TestSourceURLIsCanonicalWhateverBase(t *testing.T) {
	srv := fixtureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true}))
	if client.SourceURL() != ListURL {
		t.Errorf("SourceURL %q, want the canonical %q", client.SourceURL(), ListURL)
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
