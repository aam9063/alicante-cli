package farmacias

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
)

// fixture loads one of the committed captures of the COF API (SPIKE-12).
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "farmacias", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// testClock is a controllable clock shared by the httpx cache and the client,
// so the TTL boundary tests move both hands together.
type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func newClock(at time.Time) *testClock {
	return &testClock{now: at}
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// fixtureServer serves the four captures on loopback, routed by path and
// query, and counts every request it receives.
type fixtureServer struct {
	srv     *httptest.Server
	hits    *int64
	lastURL atomic.Value // string
}

// newFixtureServer maps the two API endpoints onto the committed captures:
// /locations serves the catalogue and /pharmacies routes on d and l.
func newFixtureServer(t *testing.T) *fixtureServer {
	t.Helper()
	e := &fixtureServer{hits: new(int64)}
	mux := http.NewServeMux()
	mux.HandleFunc("/wp-json/wp-cofa/v2/locations", func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(e.hits, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture(t, "locations.json"))
	})
	mux.HandleFunc("/wp-json/wp-cofa/v2/pharmacies", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(e.hits, 1)
		e.lastURL.Store(r.URL.String())
		q := r.URL.Query()
		var name string
		switch {
		case q.Get("d") == "2026-12-12" && q.Get("l") == "13":
			name = "alicante-2026-12-12.json"
		case q.Get("l") == "58":
			name = "torrevieja-2026-12-11.json"
		default:
			name = "alicante-2026-12-11.json"
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture(t, name))
	})
	e.srv = httptest.NewServer(mux)
	t.Cleanup(e.srv.Close)
	return e
}

// newTestClient builds a client over the fixture server with the given clock
// wired into both the cache and the TTL computation.
func newTestClient(e *fixtureServer, clk *testClock) *Client {
	// The same clock goes into the httpx client (cache get/set) and the
	// cache, so the TTL boundary moves both hands together.
	hc := httpx.New(httpx.Options{Version: "test", Cache: httpx.NewCache(clk), Clock: clk})
	c := NewWithClient(e.srv.URL, hc)
	c.now = clk.Now
	return c
}

// plainClient builds a client with the system clock, for tests that do not
// touch the cache windows.
func plainClient(t *testing.T, base string) *Client {
	t.Helper()
	return NewWithClient(base, httpx.New(httpx.Options{Version: "test"}))
}

func mustDate(t *testing.T, s string) model.Date {
	t.Helper()
	d, err := model.ParseDate(s)
	if err != nil {
		t.Fatalf("parsing %s: %v", s, err)
	}
	return d
}

// typeIs reports whether err is a typed error of that type.
func typeIs(err error, want errs.Type) bool {
	var e *errs.Error
	return errors.As(err, &e) && e.Type == want
}

func alicanteQuery(t *testing.T) DutyQuery {
	t.Helper()
	return DutyQuery{Date: mustDate(t, "2026-12-11"), Zone: "Alicante/Alacant", Locality: strPtr("13")}
}

// TestDutiesFetchesAlicanteCapture proves the client fetches the roster of
// one day and one place and maps it onto the model: 10 pharmacies of the
// Alicante capture (T5).
func TestDutiesFetchesAlicanteCapture(t *testing.T) {
	e := newFixtureServer(t)
	clk := newClock(time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid()))
	c := newTestClient(e, clk)

	feed, err := c.Duties(context.Background(), alicanteQuery(t))
	if err != nil {
		t.Fatalf("Duties: %v", err)
	}
	if len(feed.Duties) != 10 {
		t.Fatalf("the Alicante capture holds 10 pharmacies, got %d", len(feed.Duties))
	}
	if feed.QueryDatetime != "2026-12-11 13:49" {
		t.Errorf("query_datetime %q, want 2026-12-11 13:49", feed.QueryDatetime)
	}
	if feed.RetrievedAt.IsZero() {
		t.Error("the feed has no retrieved_at")
	}
}

// TestDutiesRequestIsISOAndScoped pins the request shape: the date goes in
// ISO (S8: a Spanish date answers an empty list with 200, so the client must
// never send one) and the locality value scopes the query.
func TestDutiesRequestIsISOAndScoped(t *testing.T) {
	e := newFixtureServer(t)
	clk := newClock(time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid()))
	c := newTestClient(e, clk)

	if _, err := c.Duties(context.Background(), alicanteQuery(t)); err != nil {
		t.Fatalf("Duties: %v", err)
	}
	url, _ := e.lastURL.Load().(string)
	if url == "" {
		t.Fatal("the client issued no pharmacies request")
	}
	if !strings.Contains(url, "d=2026-12-11") {
		t.Errorf("the request does not carry the ISO date: %s", url)
	}
	if strings.Contains(url, "11%2F12%2F2026") || strings.Contains(url, "11/12/2026") {
		t.Errorf("the request carries a Spanish date: %s", url)
	}
	if !strings.Contains(url, "l=13") {
		t.Errorf("the request does not carry the locality value: %s", url)
	}
}

// TestPostalCodeQuery pins the pc path: a five-digit zone goes into pc, never
// into l (SPIKE-12 L4: the pedanias resolve by postal code).
func TestPostalCodeQuery(t *testing.T) {
	e := newFixtureServer(t)
	clk := newClock(time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid()))
	c := newTestClient(e, clk)

	_, err := c.Duties(context.Background(), DutyQuery{
		Date:       mustDate(t, "2026-12-11"),
		Zone:       "03110",
		PostalCode: strPtr("03110"),
	})
	if err != nil {
		t.Fatalf("Duties: %v", err)
	}
	url, _ := e.lastURL.Load().(string)
	if !strings.Contains(url, "pc=03110") {
		t.Errorf("the request does not carry the postal code: %s", url)
	}
	if strings.Contains(url, "l=") {
		t.Errorf("a postal-code query must not carry l: %s", url)
	}
}

// TestDutiesTorreviejaCapture proves the Torrevieja capture answers 6
// pharmacies with its own shift change (09:00, not 09:30).
func TestDutiesTorreviejaCapture(t *testing.T) {
	e := newFixtureServer(t)
	clk := newClock(time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid()))
	c := newTestClient(e, clk)

	feed, err := c.Duties(context.Background(), DutyQuery{
		Date: mustDate(t, "2026-12-11"), Zone: "Torrevieja", Locality: strPtr("58"),
	})
	if err != nil {
		t.Fatalf("Duties: %v", err)
	}
	if len(feed.Duties) != 6 {
		t.Fatalf("the Torrevieja capture holds 6 pharmacies, got %d", len(feed.Duties))
	}
	for _, d := range feed.Duties {
		if d.From != "09:00" || d.To != "09:00" {
			t.Errorf("%s: shift %s-%s, want 09:00-09:00", d.Name, d.From, d.To)
		}
	}
}

// TestDutiesTwoDaysDiffer proves the roster of the 11th and the roster of the
// 12th are different lists (T5): the guard changes from one day to the next.
func TestDutiesTwoDaysDiffer(t *testing.T) {
	e := newFixtureServer(t)
	clk := newClock(time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid()))
	c := newTestClient(e, clk)

	first, err := c.Duties(context.Background(), DutyQuery{
		Date: mustDate(t, "2026-12-11"), Zone: "Alicante/Alacant", Locality: strPtr("13"),
	})
	if err != nil {
		t.Fatalf("Duties of the 11th: %v", err)
	}
	second, err := c.Duties(context.Background(), DutyQuery{
		Date: mustDate(t, "2026-12-12"), Zone: "Alicante/Alacant", Locality: strPtr("13"),
	})
	if err != nil {
		t.Fatalf("Duties of the 12th: %v", err)
	}
	if len(first.Duties) != 10 || len(second.Duties) != 10 {
		t.Fatalf("both days hold 10 pharmacies, got %d and %d", len(first.Duties), len(second.Duties))
	}
	seen := map[string]bool{}
	for _, d := range first.Duties {
		seen[d.ID] = true
	}
	overlap := 0
	for _, d := range second.Duties {
		if seen[d.ID] {
			overlap++
		}
	}
	if overlap == len(second.Duties) {
		t.Error("the two days answer the same roster: the lists must differ")
	}
}

// TestDutiesCacheNeverCrossesTheShiftChange is the S4 boundary at the source:
// with a controlled clock, a roster fetched inside one shift is served from
// the cache until the next 09:30 and never beyond it, and never older than
// six hours (docs/feature-map.md: caché hasta el próximo cambio de turno y
// nunca más de 6 h).
func TestDutiesCacheNeverCrossesTheShiftChange(t *testing.T) {
	e := newFixtureServer(t)

	t.Run("refetches past the 09:30 change", func(t *testing.T) {
		baseline := atomic.LoadInt64(e.hits) // the subtests share the server
		clk := newClock(time.Date(2026, time.December, 11, 8, 0, 0, 0, model.Madrid()))
		c := newTestClient(e, clk)
		q := alicanteQuery(t)

		if _, err := c.Duties(context.Background(), q); err != nil {
			t.Fatalf("first fetch: %v", err)
		}
		clk.advance(89 * time.Minute) // 09:29, still the same shift
		if _, err := c.Duties(context.Background(), q); err != nil {
			t.Fatalf("fetch at 09:29: %v", err)
		}
		if got := atomic.LoadInt64(e.hits) - baseline; got != 1 {
			t.Errorf("at 09:29 the roster must come from the cache, requests = %d", got)
		}
		clk.advance(2 * time.Minute) // 09:31: the shift changed at 09:30
		if _, err := c.Duties(context.Background(), q); err != nil {
			t.Fatalf("fetch at 09:31: %v", err)
		}
		if got := atomic.LoadInt64(e.hits) - baseline; got != 2 {
			t.Errorf("at 09:31 the cache must not serve the previous shift, requests = %d", got)
		}
	})

	t.Run("caps the cache at six hours", func(t *testing.T) {
		baseline := atomic.LoadInt64(e.hits) // the subtests share the server
		clk := newClock(time.Date(2026, time.December, 11, 10, 0, 0, 0, model.Madrid()))
		c := newTestClient(e, clk)
		q := alicanteQuery(t)

		if _, err := c.Duties(context.Background(), q); err != nil {
			t.Fatalf("first fetch: %v", err)
		}
		clk.advance(5 * time.Hour) // 15:00, still under the 6 h cap
		if _, err := c.Duties(context.Background(), q); err != nil {
			t.Fatalf("fetch at 15:00: %v", err)
		}
		if got := atomic.LoadInt64(e.hits) - baseline; got != 1 {
			t.Errorf("at 15:00 the roster must come from the cache, requests = %d", got)
		}
		clk.advance(1 * time.Hour) // 16:00, past the 6 h cap
		if _, err := c.Duties(context.Background(), q); err != nil {
			t.Fatalf("fetch at 16:00: %v", err)
		}
		if got := atomic.LoadInt64(e.hits) - baseline; got != 2 {
			t.Errorf("past 6 h the cache must not serve the roster, requests = %d", got)
		}
	})
}

// TestLocationsCatalogueFetchesAndCaches proves the catalogue endpoint
// answers the 140 localities of the capture and is fetched once per process
// window, not once per lookup.
func TestLocationsCatalogueFetchesAndCaches(t *testing.T) {
	e := newFixtureServer(t)
	clk := newClock(time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid()))
	c := newTestClient(e, clk)
	ctx := context.Background()

	first, err := c.Locations(ctx, Query{})
	if err != nil {
		t.Fatalf("Locations: %v", err)
	}
	if len(first) != 140 {
		t.Fatalf("the catalogue holds 140 localities, got %d", len(first))
	}
	second, err := c.Locations(ctx, Query{})
	if err != nil {
		t.Fatalf("Locations again: %v", err)
	}
	if got := atomic.LoadInt64(e.hits); got != 1 {
		t.Errorf("the catalogue must be cached, requests = %d", got)
	}
	if len(second) != len(first) {
		t.Error("the cached catalogue differs from the fetched one")
	}
}

// TestResolveZone pins the zone vocabulary: a locality of the catalogue
// resolves to its value (Alicante/Alacant = 13, Torrevieja = 58), a
// five-digit postal code goes to pc, and anything else is a usage error.
func TestResolveZone(t *testing.T) {
	e := newFixtureServer(t)
	clk := newClock(time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid()))
	c := newTestClient(e, clk)
	ctx := context.Background()

	alicante, err := c.ResolveZone(ctx, "Alicante/Alacant", Query{})
	if err != nil {
		t.Fatalf("ResolveZone Alicante: %v", err)
	}
	if alicante.Label != "Alicante/Alacant" || alicante.Locality == nil || *alicante.Locality != "13" {
		t.Errorf("Alicante resolved to %+v, want label Alicante/Alacant and value 13", alicante)
	}
	torre, err := c.ResolveZone(ctx, "Torrevieja", Query{})
	if err != nil {
		t.Fatalf("ResolveZone Torrevieja: %v", err)
	}
	if torre.Locality == nil || *torre.Locality != "58" {
		t.Errorf("Torrevieja resolved to %+v, want value 58", torre)
	}
	pc, err := c.ResolveZone(ctx, "03110", Query{})
	if err != nil {
		t.Fatalf("ResolveZone 03110: %v", err)
	}
	if pc.PostalCode == nil || *pc.PostalCode != "03110" {
		t.Errorf("03110 resolved to %+v, want postal code 03110", pc)
	}
	if _, err := c.ResolveZone(ctx, "Barcelona", Query{}); !typeIs(err, errs.TypeUsage) {
		t.Errorf("an unknown zone must be a usage error, got %v", err)
	}
}

// TestDutiesDoesNotRetryABlockedSource pins P-06 politeness on the hard
// failures: a 403 or a 429 is answered once, never retried.
func TestDutiesDoesNotRetryABlockedSource(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   errs.Type
	}{
		{http.StatusForbidden, errs.TypeBlocked},
		{http.StatusTooManyRequests, errs.TypeRateLimited},
	} {
		t.Run(fmt.Sprintf("HTTP %d", tc.status), func(t *testing.T) {
			var hits int64
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				atomic.AddInt64(&hits, 1)
				w.WriteHeader(tc.status)
			}))
			t.Cleanup(srv.Close)
			c := plainClient(t, srv.URL)
			_, err := c.Duties(context.Background(), alicanteQuery(t))
			if !typeIs(err, tc.want) {
				t.Fatalf("want %s, got %v", tc.want, err)
			}
			if got := atomic.LoadInt64(&hits); got != 1 {
				t.Errorf("the client retried a refused request: %d requests", got)
			}
		})
	}
}

// TestReshapedEnvelopeIsSourceChanged pins the strict envelope (T1): a bare
// JSON array with HTTP 200 — what a reshaped endpoint or the Spanish-date
// trap (S8) leaves — and an envelope that lost its pharmacies list both
// answer source_changed, never an empty roster.
func TestReshapedEnvelopeIsSourceChanged(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{"bare array", `[]`},
		{"no pharmacies key", `{"data":{"query_datetime":"2026-12-11 13:49"}}`},
		{"no data key", `{"pharmacies":[]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(srv.Close)
			c := plainClient(t, srv.URL)
			_, err := c.Duties(context.Background(), alicanteQuery(t))
			if !typeIs(err, errs.TypeSourceChanged) {
				t.Fatalf("want source_changed, got %v", err)
			}
		})
	}
}

// TestCOFPhoneCapture pins the provenance of the COF telephone the degraded
// answer shows (task L3): it comes from a page of the Colegio captured for
// this task, stored beside the source, never from memory.
func TestCOFPhoneCapture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", cofCaptureFile))
	if err != nil {
		t.Fatalf("reading the committed capture of the COF page: %v", err)
	}
	if !strings.Contains(string(body), `tel:+34`) {
		t.Fatalf("the committed capture of the COF page carries no tel: link")
	}
	if !strings.Contains(string(body), piiMaskToken) {
		t.Fatalf("the committed capture does not carry the scrub marker %s", piiMaskToken)
	}
	if COFPhone == "" {
		t.Fatal("COFPhone is empty: the degraded answer has no telephone to show")
	}
	if COFPhoneURL == "" {
		t.Fatal("COFPhoneURL is empty: the capture is not attributed")
	}
}

// TestLocationTTLKeepsTheCatalogueOneDay pins the catalogue cache window.
func TestLocationTTLKeepsTheCatalogueOneDay(t *testing.T) {
	if LocationTTL != 24*time.Hour {
		t.Errorf("LocationTTL = %v, want 24h", LocationTTL)
	}
}
