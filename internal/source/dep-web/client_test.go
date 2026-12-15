package depweb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// fichaServer serves the committed captures the way the portal serves
// them: one file per path, all on 127.0.0.1, the only host a test may
// touch (AGENTS.md §5.1). The counter lets a test count the requests the
// fetch made.
type captureServer struct {
	url   string
	hits  atomic.Int64
	delay func()
}

func newCaptureServer(t *testing.T) *captureServer {
	t.Helper()
	srv := &captureServer{}
	mux := http.NewServeMux()
	files := map[string]string{
		"/es/equipamientos/deportes":                                            "guia-deportes.html",
		"/es/equipamientos/campo-futbol-cabo":                                   "campo-futbol-cabo.html",
		"/es/noticias/horario-bano-libre-piscinas-municipales-4":                "horario-bano-libre.html",
		"/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes": "alta-usuario.html",
	}
	for path, file := range files {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			srv.hits.Add(1)
			if srv.delay != nil {
				srv.delay()
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(capture(t, file))
		})
	}
	// Every other equipamientos path is a ficha: the client fetches them by
	// slug and the captures carry one file per slug.
	mux.HandleFunc("/es/equipamientos/", func(w http.ResponseWriter, r *http.Request) {
		slug := strings.TrimPrefix(r.URL.Path, "/es/equipamientos/")
		srv.hits.Add(1)
		if srv.delay != nil {
			srv.delay()
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(capture(t, slug+".html"))
	})
	httpSrv := httptest.NewServer(mux)
	t.Cleanup(httpSrv.Close)
	srv.url = httpSrv.URL
	return srv
}

// TestClientFetchGuidePinsTheListing: one fetch of the guide path over the
// committed capture lists the 27 sheets with the freshness data of the
// fetch (P-08) and the source URL of the listing (P-05).
func TestClientFetchGuidePinsTheListing(t *testing.T) {
	srv := newCaptureServer(t)
	c := NewClient(srv.url, "test")
	guide, err := c.FetchGuide(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchGuide: %v", err)
	}
	if len(guide.Entries) != 27 {
		t.Fatalf("the guide lists %d sheets, want 27", len(guide.Entries))
	}
	if guide.SourceURL != GuideURL {
		t.Errorf("source url %q, want %q", guide.SourceURL, GuideURL)
	}
	if guide.RetrievedAt.IsZero() {
		t.Error("the fetch carries no retrieved_at")
	}
	if guide.FromCache {
		t.Error("the first fetch is not from the cache")
	}
	if srv.hits.Load() != 1 {
		t.Errorf("the guide fetch made %d requests, want 1", srv.hits.Load())
	}
}

// TestClientFetchFichaPinsTheSheetAndTheAttribution: the fetched sheet
// carries the source URL of its own page.
func TestClientFetchFichaPinsTheSheetAndTheAttribution(t *testing.T) {
	srv := newCaptureServer(t)
	c := NewClient(srv.url, "test")
	ficha, err := c.FetchFicha(context.Background(), FichaQuery{Slug: "campo-futbol-cabo"})
	if err != nil {
		t.Fatalf("FetchFicha: %v", err)
	}
	if ficha.Slug != "campo-futbol-cabo" {
		t.Errorf("slug %q", ficha.Slug)
	}
	if ficha.SourceURL != "https://www.alicante.es/es/equipamientos/campo-futbol-cabo" {
		t.Errorf("source url %q", ficha.SourceURL)
	}
	if ficha.Title != "Campo de Fútbol El Cabo" {
		t.Errorf("title %q", ficha.Title)
	}
}

// TestClientHonoursTheCrawlDelayBetweenNetworkHits: the walk of the guide
// plus one ficha makes two network requests and waits the published
// Crawl-delay between them; a fetch answered from the cache waits nothing
// (P-06). Under `go test` the delay is skipped — the test host is
// 127.0.0.1 and no PR test waits ten seconds — so the test drives the
// decision through WithSleep, the way the equip client is tested.
func TestClientHonoursTheCrawlDelayBetweenNetworkHits(t *testing.T) {
	srv := newCaptureServer(t)
	var waits int
	c := NewClient(srv.url, "test").WithSleep(func(time.Duration) { waits++ })
	if _, err := c.FetchGuide(context.Background(), Query{}); err != nil {
		t.Fatalf("FetchGuide: %v", err)
	}
	if _, err := c.FetchFicha(context.Background(), FichaQuery{Slug: "campo-futbol-cabo"}); err != nil {
		t.Fatalf("FetchFicha: %v", err)
	}
	// One wait before the ficha that follows the network hit of the guide;
	// the conservative wait the equip walk applies before a fetch that may
	// hit the network.
	if waits != 1 {
		t.Errorf("the client waited %d times after the guide hit, want 1", waits)
	}
	if srv.hits.Load() != 2 {
		t.Errorf("the walk made %d requests, want 2", srv.hits.Load())
	}
	// A second fetch of the same sheet is answered from the in-memory
	// cache: no new request. The wait before it is the conservative one the
	// equip walk applies too: the previous fetch hit the network and the
	// client cannot know in advance that the cache will answer.
	if _, err := c.FetchFicha(context.Background(), FichaQuery{Slug: "campo-futbol-cabo"}); err != nil {
		t.Fatalf("cached FetchFicha: %v", err)
	}
	if srv.hits.Load() != 2 || waits != 2 {
		t.Errorf("the cache did not serve the second fetch (hits %d, waits %d)", srv.hits.Load(), waits)
	}
}

// TestClientFetchHoursNewsAndAccount: the two other pages of the source
// parse over the real captures through the client.
func TestClientFetchHoursNewsAndAccount(t *testing.T) {
	srv := newCaptureServer(t)
	c := NewClient(srv.url, "test")
	news, err := c.FetchHoursNews(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchHoursNews: %v", err)
	}
	if len(news.Entries) != 7 {
		t.Fatalf("the news carries 7 entries, got %d", len(news.Entries))
	}
	if news.SourceURL != HoursNewsURL {
		t.Errorf("news source url %q, want %q", news.SourceURL, HoursNewsURL)
	}
	acc, err := c.FetchAccount(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchAccount: %v", err)
	}
	if len(acc.Points) != 10 {
		t.Fatalf("the account carries 10 sign-up points, got %d", len(acc.Points))
	}
	if acc.SourceURL != AccountURL {
		t.Errorf("account source url %q, want %q", acc.SourceURL, AccountURL)
	}
}

// TestClientChangedShapeIsATypedError: a portal answer that no longer
// matches the capture stops with the typed source_changed error, never
// with a shorter page (P-04).
func TestClientChangedShapeIsATypedError(t *testing.T) {
	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body>la web cambió</body></html>"))
	}))
	t.Cleanup(httpSrv.Close)
	c := NewClient(httpSrv.URL, "test")
	if _, err := c.FetchGuide(context.Background(), Query{}); err == nil {
		t.Fatal("a foreign guide must fail")
	} else if got := errType(err); got != "source_changed" {
		t.Errorf("error type %q, want source_changed", got)
	}
	if _, err := c.FetchFicha(context.Background(), FichaQuery{Slug: "campo-futbol-cabo"}); err == nil {
		t.Fatal("a foreign ficha must fail")
	}
}

// TestClientOfflineWithoutCacheAnswersSourceUnavailable: --offline with an
// empty cache answers the typed source_unavailable error (§5.2), the
// envelope the CLI turns into exit code 6.
func TestClientOfflineWithoutCacheAnswersSourceUnavailable(t *testing.T) {
	srv := newCaptureServer(t)
	c := NewClient(srv.url, "test")
	_, err := c.FetchGuide(context.Background(), Query{Offline: true})
	if err == nil {
		t.Fatal("an offline fetch without cache must fail")
	}
	if got := errType(err); got != "source_unavailable" {
		t.Errorf("error type %q, want source_unavailable", got)
	}
}

// errType reads the typed error's type for the table above.
func errType(err error) string {
	var e *errs.Error
	if !errors.As(err, &e) {
		return ""
	}
	return string(e.Type)
}
