package tributos

import (
	"context"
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

// calendarFixtureServer serves the committed capture of the calendar page
// over 127.0.0.1, the only host a test may touch (ARRANQUE §10), and counts
// the requests it served, so the tests observe the one request per cache
// window politeness (P-06).
type fixtureServer struct {
	url      string
	requests atomic.Int64
	status   int
	body     []byte
}

func newFixtureServer(t *testing.T) *fixtureServer {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "tributos", "calendario-del-contribuyente.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	s := &fixtureServer{status: http.StatusOK, body: body}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		s.requests.Add(1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(s.status)
		_, _ = w.Write(s.body)
	}))
	t.Cleanup(srv.Close)
	s.url = srv.URL
	return s
}

// nanoClock is the fixed clock of the tests, the pattern of the sibling
// sources.
type nanoClock struct{ t time.Time }

func (c nanoClock) Now() time.Time { return c.t }

// newTestClient builds a client pointed at the fixture server with a fresh
// in-process cache and a fixed clock, so the freshness stamps are
// deterministic.
func newTestClient(srv *fixtureServer, now time.Time) *Client {
	return NewWithClient(srv.url, httpx.New(httpx.Options{
		TestMode: true,
		Clock:    nanoClock{t: now},
		Cache:    httpx.NewCache(nil),
	}))
}

// TestFetchReadsTheCapture: one fetch of the fixture page answers the
// calendar the page publishes, with the year of the consultation stamped on
// the recurring dates.
func TestFetchReadsTheCapture(t *testing.T) {
	srv := newFixtureServer(t)
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	client := newTestClient(srv, now)
	cal, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if cal.Year != 2026 {
		t.Errorf("Year = %d, want the consultation year 2026", cal.Year)
	}
	if len(cal.Periods) != 13 {
		t.Errorf("the calendar yields %d periods, want 13", len(cal.Periods))
	}
	if cal.RetrievedAt != now.Truncate(time.Second) {
		t.Errorf("RetrievedAt = %s, want %s", cal.RetrievedAt, now.Truncate(time.Second))
	}
	if cal.Stale || cal.FromCache {
		t.Errorf("a fresh fetch answers fresh: stale=%v fromCache=%v", cal.Stale, cal.FromCache)
	}
}

// TestFetchStampsTheRequestedYear: the query year decides the year of the
// dates, whatever the consultation year is.
func TestFetchStampsTheRequestedYear(t *testing.T) {
	srv := newFixtureServer(t)
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	client := newTestClient(srv, now)
	cal, err := client.Fetch(context.Background(), Query{Year: 2029})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if cal.Year != 2029 {
		t.Errorf("Year = %d, want 2029", cal.Year)
	}
	if cal.Periods[0].From == nil || cal.Periods[0].From.String() != "2029-03-01" {
		t.Errorf("the first period carries %v, want 2029-03-01", cal.Periods[0].From)
	}
}

// TestFetchCachesOneRequestPerWindow: two fetches inside the TTL of §7.2
// (seven days) cost the server one request (P-06).
func TestFetchCachesOneRequestPerWindow(t *testing.T) {
	srv := newFixtureServer(t)
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	client := newTestClient(srv, now)
	if _, err := client.Fetch(context.Background(), Query{}); err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	cal, err := client.Fetch(context.Background(), Query{})
	if err != nil {
		t.Fatalf("second Fetch: %v", err)
	}
	if n := srv.requests.Load(); n != 1 {
		t.Errorf("the server saw %d requests, want 1 inside the TTL", n)
	}
	if !cal.FromCache {
		t.Error("the second fetch was served fresh, want the in-process cache")
	}
}

// TestFetchRefreshBypassesTheCache: --refresh refetches even inside the TTL.
func TestFetchRefreshBypassesTheCache(t *testing.T) {
	srv := newFixtureServer(t)
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	client := newTestClient(srv, now)
	if _, err := client.Fetch(context.Background(), Query{}); err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	if _, err := client.Fetch(context.Background(), Query{Refresh: true}); err != nil {
		t.Fatalf("refreshed Fetch: %v", err)
	}
	if n := srv.requests.Load(); n != 2 {
		t.Errorf("the server saw %d requests, want 2 with --refresh", n)
	}
}

// TestFetchOfflineWithoutCache: --offline with an empty in-process cache
// answers source_unavailable (§6.3, exit 6), never the network.
func TestFetchOfflineWithoutCache(t *testing.T) {
	srv := newFixtureServer(t)
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	client := newTestClient(srv, now)
	_, err := client.Fetch(context.Background(), Query{Offline: true})
	if err == nil {
		t.Fatal("offline with an empty cache answered, want source_unavailable")
	}
	var e *errs.Error
	if !errorsAs(err, &e) || e.Type != errs.TypeSourceUnavailable {
		t.Fatalf("error = %v, want source_unavailable", err)
	}
}

// TestFetchNotFoundIsSourceChanged: a URL that no longer answers 200 is the
// source_changed of §6.3 with the pre-filled issue link, exit 7.
func TestFetchNotFoundIsSourceChanged(t *testing.T) {
	srv := newFixtureServer(t)
	srv.status = http.StatusNotFound
	client := newTestClient(srv, time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC))
	_, err := client.Fetch(context.Background(), Query{})
	if err == nil {
		t.Fatal("a 404 answered, want source_changed")
	}
	var e *errs.Error
	if !errorsAs(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error = %v, want source_changed", err)
	}
	if !strings.Contains(e.Message, "issues/new") {
		t.Errorf("the message does not carry the pre-filled issue link: %q", e.Message)
	}
}

// TestFetchUnexpectedShapeIsSourceChanged: a page without the calendar table
// stops with source_changed instead of an empty list (S6).
func TestFetchUnexpectedShapeIsSourceChanged(t *testing.T) {
	srv := newFixtureServer(t)
	srv.body = []byte("<html><body><p>Otra cosa</p></body></html>")
	client := newTestClient(srv, time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC))
	_, err := client.Fetch(context.Background(), Query{})
	if err == nil {
		t.Fatal("an alien page answered, want source_changed")
	}
	var e *errs.Error
	if !errorsAs(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error = %v, want source_changed", err)
	}
}

// TestFetchDownIsUpstreamUnavailable: a 500 is the upstream failure of
// §6.3, exit 5, after the retries of httpx.
func TestFetchDownIsUpstreamUnavailable(t *testing.T) {
	srv := newFixtureServer(t)
	srv.status = http.StatusInternalServerError
	client := NewWithClient(srv.url, httpx.New(httpx.Options{
		TestMode: true,
		Clock:    nanoClock{t: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)},
		Cache:    httpx.NewCache(nil),
		Sleep:    func(context.Context, time.Duration) error { return nil },
	}))
	_, err := client.Fetch(context.Background(), Query{})
	if err == nil {
		t.Fatal("a 500 answered, want upstream_unavailable")
	}
	var e *errs.Error
	if !errorsAs(err, &e) || e.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("error = %v, want upstream_unavailable", err)
	}
}

// errorsAs unwraps an errs.Error through errors.As, kept here for the
// readable assertions above.
func errorsAs(err error, target **errs.Error) bool {
	if e, ok := err.(*errs.Error); ok {
		*target = e
		return true
	}
	return false
}
