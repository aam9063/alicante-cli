package placsp

import (
	"context"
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

// fixtureServer serves the derived capture over 127.0.0.1: the only host a
// test may touch (ARRANQUE §10). Every path answers the same body — the
// path-insensitive convention the e2e harness of the other rows uses — so the
// tests point the source at it with ALICANTE_BASE_URL_PLACSP.
type fixtureServer struct {
	URL       string
	status    int
	body      []byte
	requests  int
	lastPath  string
	lastAgent string
}

func newFixtureServer(t *testing.T, body []byte) *fixtureServer {
	t.Helper()
	s := &fixtureServer{status: http.StatusOK, body: body}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests++
		s.lastPath = r.URL.Path
		s.lastAgent = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/atom+xml; charset=utf-8")
		w.WriteHeader(s.status)
		_, _ = w.Write(s.body)
	}))
	t.Cleanup(srv.Close)
	s.URL = srv.URL
	return s
}

// newTestClient builds a client pointed at the fixture server with a fresh
// in-process cache and no retry waits.
func newTestClient(srv *fixtureServer) *Client {
	return NewWithClient(srv.URL, httpx.New(httpx.Options{
		TestMode: true,
		Cache:    httpx.NewCache(nil),
		Sleep:    func(context.Context, time.Duration) error { return nil },
	}))
}

// TestTendersReadTheFixtureAndApplyTheDIR3Criterion: the feed of the capture
// carries six entries; only the real one of the Ayuntamiento (DIR3 L01030149,
// expediente 69/26) enters — the five real entries of other órganos stay out
// (S5).
func TestTendersReadTheFixtureAndApplyTheDIR3Criterion(t *testing.T) {
	srv := newFixtureServer(t, fixtureBytes(t))
	client := newTestClient(srv)
	feed, err := client.Tenders(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Tenders: %v", err)
	}
	if feed.Total != 6 {
		t.Errorf("Total %d, want the six entries the feed carried", feed.Total)
	}
	if len(feed.Tenders) != 1 {
		t.Fatalf("tenders %d, want only the real Alicante entry", len(feed.Tenders))
	}
	td := feed.Tenders[0]
	if td.Expediente != "69/26" {
		t.Errorf("expediente %q, want the real Alicante entry", td.Expediente)
	}
	if td.DIR3 != "L01030149" {
		t.Errorf("dir3 %q, want L01030149", td.DIR3)
	}
	if td.Source != SourceID {
		t.Errorf("source %q, want %q", td.Source, SourceID)
	}
	if td.SourceURL != FeedURL {
		t.Errorf("source_url %q, want the canonical feed", td.SourceURL)
	}
	if td.RetrievedAt.IsZero() {
		t.Error("retrieved_at is zero: the fetch moment was not stamped")
	}
	if feed.FromCache {
		t.Error("a first fetch cannot come from the cache")
	}
	if feed.ChannelUpdated == "" {
		t.Error("the channel updated stamp was lost")
	}
}

// TestTendersForeignDIR3StaysOut is the test that fails if the emisor
// criterion loosens (S5): every DIR3 of the foreign entries — the city
// councils of Chillón, Écija, Carmona and the army office of the capture —
// stays out, and a name that says «Ayuntamiento» is never enough.
func TestTendersForeignDIR3StaysOut(t *testing.T) {
	parsed, err := parseFeed(fixtureBytes(t))
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	seen := map[string]string{}
	for _, e := range parsed.entries {
		if e.dir3 == "" {
			t.Fatalf("entry %s has no DIR3: the criterion cannot be pinned", e.expediente)
		}
		seen[e.dir3] = e.expediente
	}
	for dir3, expediente := range seen {
		if dir3 == "L01030149" {
			continue
		}
		if isEmisor(dir3) {
			t.Errorf("the foreign DIR3 %s of expediente %s entered the emisor criterion", dir3, expediente)
		}
	}
	// The real Alicante entry: the criterion is still the DIR3, and the
	// published name of its órgano comes untouched in the real bytes the
	// complete copy of the channel carries (S5).
	for _, e := range parsed.entries {
		if e.expediente == "69/26" && isEmisor(e.dir3) {
			if e.organ != "Junta de Gobierno Local del Ayuntamiento de Alicante" { // los bytes de la captura, sin retoques
				t.Fatalf("the real Alicante entry was edited: organ %q", e.organ)
			}
			return
		}
	}
	t.Fatal("the real Alicante entry 69/26 is not in the parsed capture")
}

// TestTendersCriterionAcceptsEveryDIR3OfTheEmisor: the Ayuntamiento and its
// autonomous organisms enter by their DIR3 (S5); today only L01030149 is
// documented, and the list grows only with derived codes.
func TestTendersCriterionAcceptsEveryDIR3OfTheEmisor(t *testing.T) {
	if !isEmisor("L01030149") {
		t.Error("L01030149 (Ayuntamiento de Alicante) must enter")
	}
	for _, foreign := range []string{"L01130381", "L01193264", "EA9999999", "E04884901", "", "L0103014", "l01030149", " L01030149 "} {
		if isEmisor(foreign) {
			t.Errorf("isEmisor(%q) answered true", foreign)
		}
	}
}

// TestTendersCachesTheFeed: the second call inside the TTL window makes no
// request at all (P-06, S11: the cache is 6 h and lives in the process, S8).
func TestTendersCachesTheFeed(t *testing.T) {
	srv := newFixtureServer(t, fixtureBytes(t))
	client := newTestClient(srv)
	if _, err := client.Tenders(context.Background(), Query{}); err != nil {
		t.Fatalf("first Tenders: %v", err)
	}
	feed, err := client.Tenders(context.Background(), Query{})
	if err != nil {
		t.Fatalf("second Tenders: %v", err)
	}
	if !feed.FromCache {
		t.Error("the second fetch did not come from the cache")
	}
	if got := srv.requests; got != 1 {
		t.Errorf("requests %d, want 1", got)
	}
}

// TestTendersRefreshRefetches: --refresh ignores the cache.
func TestTendersRefreshRefetches(t *testing.T) {
	srv := newFixtureServer(t, fixtureBytes(t))
	client := newTestClient(srv)
	if _, err := client.Tenders(context.Background(), Query{}); err != nil {
		t.Fatalf("first Tenders: %v", err)
	}
	if _, err := client.Tenders(context.Background(), Query{Refresh: true}); err != nil {
		t.Fatalf("refreshed Tenders: %v", err)
	}
	if got := srv.requests; got != 2 {
		t.Errorf("requests %d, want 2", got)
	}
}

// TestTendersOfflineWithoutCache: with nothing cached, --offline answers
// source_unavailable (exit 6), never the network.
func TestTendersOfflineWithoutCache(t *testing.T) {
	srv := newFixtureServer(t, fixtureBytes(t))
	client := newTestClient(srv)
	_, err := client.Tenders(context.Background(), Query{Offline: true})
	if err == nil {
		t.Fatal("offline without cache answered without error")
	}
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeSourceUnavailable {
		t.Fatalf("error type %v, want source_unavailable", err)
	}
}

// TestTendersSourceDownIsUpstreamUnavailable (S11): a 5xx exits 5.
func TestTendersSourceDownIsUpstreamUnavailable(t *testing.T) {
	srv := newFixtureServer(t, fixtureBytes(t))
	srv.status = http.StatusInternalServerError
	client := newTestClient(srv)
	_, err := client.Tenders(context.Background(), Query{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("error type %v, want upstream_unavailable", err)
	}
}

// TestTendersUnknownPageIsSourceChanged (S11): a 404 on the documented
// channel means the syndication no longer answers as documented:
// source_changed with the pre-filled issue link, exit 7.
func TestTendersUnknownPageIsSourceChanged(t *testing.T) {
	srv := newFixtureServer(t, fixtureBytes(t))
	srv.status = http.StatusNotFound
	client := newTestClient(srv)
	_, err := client.Tenders(context.Background(), Query{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error type %v, want source_changed", err)
	}
	if !strings.Contains(e.Message, "issues/new") {
		t.Errorf("message %q does not carry the pre-filled issue link", e.Message)
	}
}

// TestTendersUnexpectedShapeIsSourceChanged: a body that is not the feed
// (an anti-bot page, a WAF rejection) stops with source_changed, exit 7,
// never a guess (S11).
func TestTendersUnexpectedShapeIsSourceChanged(t *testing.T) {
	srv := newFixtureServer(t, []byte("<html>The requested URL was rejected</html>"))
	client := newTestClient(srv)
	_, err := client.Tenders(context.Background(), Query{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error type %v, want source_changed", err)
	}
}

// TestClientIdentifiesItself: the User-Agent of httpx goes out on every
// request (CONT-01 S4: the live read identifies itself).
func TestClientIdentifiesItself(t *testing.T) {
	srv := newFixtureServer(t, fixtureBytes(t))
	client := newTestClient(srv)
	if _, err := client.Tenders(context.Background(), Query{}); err != nil {
		t.Fatalf("Tenders: %v", err)
	}
	if !strings.Contains(srv.lastAgent, "alicante-cli") {
		t.Errorf("User-Agent %q does not identify the CLI", srv.lastAgent)
	}
}

// TestSourceURL pins the canonical identity the attribution and the legal
// row name (P-05), whatever base the fetch used.
func TestSourceURL(t *testing.T) {
	srv := newFixtureServer(t, fixtureBytes(t))
	client := newTestClient(srv)
	if got := client.SourceURL(); got != FeedURL {
		t.Errorf("SourceURL %q, want %q", got, FeedURL)
	}
}

// TestTTLLDocumented pins the cache window the feature map documents
// (ARRANQUE §7.2 and S11: 6 h, in the process only, S8).
func TestTTLLDocumented(t *testing.T) {
	if TTL != 6*time.Hour {
		t.Errorf("TTL = %v, want 6h", TTL)
	}
}

// TestCapturePresent: the derived capture the tests need exists where the
// docs say (guard against a silent path break).
func TestCapturePresent(t *testing.T) {
	if _, err := os.Stat(filepath.Join("..", "..", "..", "testdata", "publicaciones", "placsp", "licitaciones.fixture.atom.txt")); err != nil {
		t.Errorf("the derived capture is missing: %v", err)
	}
}
