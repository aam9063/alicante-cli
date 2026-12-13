package equip

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// The loopback server of these tests serves the committed capture of the
// Biblioteca Central Florida-Babel sheet plus a synthetic sibling sheet
// with the same Drupal shape: the walk discovers the sibling from the
// capture's own related-content links, and no test touches the network
// beyond 127.0.0.1 (ARRANQUE §10).
func walkServer(t *testing.T) (*httptest.Server, func() int) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "equip", "biblioteca-central-florida-babel.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	pages := map[string][]byte{
		"/es/equipamientos/biblioteca-central-florida-babel": body,
	}
	// Every sibling the capture links is served too, so the walk the test
	// drives is exactly the walk a complete portal serves: eleven sheets,
	// the seed plus the ten siblings of its related-content block.
	seed, err := parseFicha(body, "biblioteca-central-florida-babel")
	if err != nil {
		t.Fatalf("parsing the capture to enumerate its siblings: %v", err)
	}
	for _, sib := range seed.Siblings {
		pages["/es/equipamientos/"+sib] = []byte(siblingSheetFor(sib))
	}
	var mu sync.Mutex
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		page, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	}))
	t.Cleanup(srv.Close)
	return srv, func() int {
		mu.Lock()
		defer mu.Unlock()
		return requests
	}
}

// siblingSheetFor builds the minimal facility sheet of one sibling the
// walk discovers: same content type, its own title, a schedule line and a
// sibling link back to the seed, so the walk terminates. The masked
// placeholders keep the same anonymisation the committed capture uses.
func siblingSheetFor(slug string) string {
	return `<!DOCTYPE html><html lang="es"><body class="node-type-equipamientos">
<h1 class="title" id="page-title">Biblioteca ` + slug + `</h1>
<div class="field field-name-field-equipamiento-tipo field-type-taxonomy-term-reference"><div class="field-items"><div class="field-item even"><span class="lineage-item lineage-item-level-0">Equipamientos culturales</span><span class="hierarchical-select-item-separator">›</span><span class="lineage-item lineage-item-level-1">Bibliotecas</span></div></div></div>
<div class="field field-name-field-equipamiento-horario field-type-text-long"><div class="field-items"><div class="field-item even"><p>De lunes a viernes, de 8:30 h a 14:00 h</p></div></div></div>
<div class="field field-name-field-ubicacion field-type-field-collection"><div class="field-items"><div class="field-item even">
<div class="field field-name-field-ubicacion-tipocalle"><div class="field-items"><div class="field-item even">Calle</div></div></div>
<div class="field field-name-field-ubicacion-calle"><div class="field-items"><div class="field-item even">Pintor Gastón Castelló</div></div></div>
</div></div></div>
<a href="/es/equipamientos/biblioteca-central-florida-babel">Biblioteca Central Florida-Babel</a>
</body></html>`
}

// recordingSink is the index half the walk asks: it remembers every sheet
// and can answer as if the store already held them.
type recordingSink struct {
	mu      sync.Mutex
	stored  []Ficha
	already bool
}

func (s *recordingSink) Put(f Ficha) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stored = append(s.stored, f)
	return s.already, nil
}

// newWalkClient builds a client pointed at the loopback server, with the
// crawl delay recorded instead of slept, so the test never waits ten real
// seconds.
func newWalkClient(t *testing.T, srv *httptest.Server, sleeps *[]time.Duration) *Client {
	t.Helper()
	c := NewWithClient(srv.URL, httpx.New(httpx.Options{Version: "test", Cache: httpx.NewCache(nil)}))
	c.sleep = func(d time.Duration) { *sleeps = append(*sleeps, d) }
	return c
}

// TestSyncWalksTheSiblingsAndHonoursTheCrawlDelay: the walk starts at the
// seed sheet, discovers every sibling from the capture's own links, stores
// them all and waits exactly one crawl delay between two network requests
// (S9, L3). The test never waits a real second: the delay is injected.
func TestSyncWalksTheSiblingsAndHonoursTheCrawlDelay(t *testing.T) {
	srv, requests := walkServer(t)
	var sleeps []time.Duration
	c := newWalkClient(t, srv, &sleeps)
	sink := &recordingSink{}
	summary, err := c.Sync(t.Context(), SyncQuery{}, sink)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if summary.Seen != 11 || summary.Downloaded != 11 || summary.Skipped != 0 || summary.Failed != 0 {
		t.Fatalf("summary %+v, want the seed and its ten siblings stored", summary)
	}
	sink.mu.Lock()
	slugs := make([]string, 0, len(sink.stored))
	for _, f := range sink.stored {
		slugs = append(slugs, f.Slug)
	}
	sink.mu.Unlock()
	if len(slugs) != 11 || slugs[0] != "biblioteca-central-florida-babel" || slugs[1] != "biblioteca-pla-carolinas" {
		t.Errorf("the walk stored %v, want seed first and the siblings in discovery order", slugs)
	}
	sink.mu.Lock()
	for _, f := range sink.stored {
		if f.SHA256 == "" {
			t.Errorf("sheet %s carries no sha256", f.Slug)
		}
		if f.Title == "" || len(f.Schedule) == 0 {
			t.Errorf("sheet %s lost its title or its schedule", f.Slug)
		}
	}
	sink.mu.Unlock()
	if requests() != 11 {
		t.Errorf("the walk made %d requests, want exactly eleven (seed + siblings)", requests())
	}
	if len(sleeps) != 10 {
		t.Fatalf("the walk waited %d times, want one delay between two requests: %v", len(sleeps), sleeps)
	}
	for i, d := range sleeps {
		if d != CrawlDelay {
			t.Errorf("wait %d = %v, want the published Crawl-delay %v", i, d, CrawlDelay)
		}
	}
}

// TestSyncSecondPassSkipsWhatTheSha256AlreadyHolds: a second run over an
// unchanged portal fetches nothing new into the store: every sheet the
// index already holds with the same sha256 is skipped (S9).
func TestSyncSecondPassSkipsWhatTheSha256AlreadyHolds(t *testing.T) {
	srv, requests := walkServer(t)
	var sleeps []time.Duration
	c := newWalkClient(t, srv, &sleeps)
	sink := &recordingSink{}
	if _, err := c.Sync(t.Context(), SyncQuery{}, sink); err != nil {
		t.Fatalf("first Sync: %v", err)
	}
	first := requests()
	sink.already = true
	summary, err := c.Sync(t.Context(), SyncQuery{}, sink)
	if err != nil {
		t.Fatalf("second Sync: %v", err)
	}
	if summary.Downloaded != 0 || summary.Skipped != 11 || summary.Seen != 11 {
		t.Errorf("second pass summary %+v, want every sheet skipped by sha256", summary)
	}
	if requests() > first {
		t.Errorf("the second pass fetched %d new pages; the in-process cache should have served them", requests()-first)
	}
}

// TestSyncOfflineFailsWithSourceUnavailable: without network and without a
// cache, the walk stops with the typed source_unavailable error (exit 6),
// never with a silent success (S9).
func TestSyncOfflineFailsWithSourceUnavailable(t *testing.T) {
	srv, _ := walkServer(t)
	c := NewWithClient(srv.URL, httpx.New(httpx.Options{Version: "test", Cache: httpx.NewCache(nil)}))
	var sleeps []time.Duration
	c.sleep = func(d time.Duration) { sleeps = append(sleeps, d) }
	sink := &recordingSink{}
	_, err := c.Sync(t.Context(), SyncQuery{Offline: true}, sink)
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("Sync offline answered %T (%v), want a typed error", err, err)
	}
	if e.Type != errs.TypeSourceUnavailable {
		t.Errorf("offline Sync error type %q, want source_unavailable", e.Type)
	}
	if len(sink.stored) != 0 {
		t.Errorf("the offline walk stored %d sheets", len(sink.stored))
	}
}

// TestSyncMissingSiblingCountsAFailure: a sibling link the portal no
// longer serves is one failed sheet; the walk goes on instead of dying
// (the seed sheet still gets stored), and it never invents a facility.
// Its own server serves only the seed, so every sibling link fails.
func TestSyncMissingSiblingCountsAFailure(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "equip", "biblioteca-central-florida-babel.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/es/equipamientos/biblioteca-central-florida-babel" {
			_, _ = w.Write(body)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	var sleeps []time.Duration
	c := newWalkClient(t, srv, &sleeps)
	sink := &recordingSink{}
	summary, err := c.Sync(t.Context(), SyncQuery{}, sink)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if summary.Failed != 10 || summary.Downloaded != 1 || summary.Skipped != 0 {
		t.Errorf("summary %+v, want the seed stored and its ten sibling links failed", summary)
	}
	sink.mu.Lock()
	stored := len(sink.stored)
	sink.mu.Unlock()
	if stored != 1 {
		t.Errorf("the walk stored %d sheets, want only the seed", stored)
	}
}

// TestFetchFichaPinsTheFreshness: the client answers the source URL and the
// retrieval stamp of its own fetch, whatever base the harness set (P-05,
// P-08).
func TestFetchFichaPinsTheFreshness(t *testing.T) {
	srv, _ := walkServer(t)
	c := newWalkClient(t, srv, new([]time.Duration))
	ficha, err := c.FetchFicha(t.Context(), Query{Slug: "biblioteca-central-florida-babel"})
	if err != nil {
		t.Fatalf("FetchFicha: %v", err)
	}
	if ficha.SourceURL != "https://www.alicante.es/es/equipamientos/biblioteca-central-florida-babel" {
		t.Errorf("source URL %q, want the canonical one of the portal", ficha.SourceURL)
	}
	if time.Since(ficha.RetrievedAt) > time.Minute {
		t.Errorf("retrieved_at %v is not the moment of this fetch", ficha.RetrievedAt)
	}
	if ficha.FromCache {
		t.Errorf("a fresh fetch is not served from the cache")
	}
}

// TestFetchFichaUnknownSlugIsSourceChanged: a slug the portal answers 404
// is a changed web (the sheet disappeared), typed as source_changed and
// never an empty answer (P-04).
func TestFetchFichaUnknownSlugIsSourceChanged(t *testing.T) {
	srv, _ := walkServer(t)
	c := newWalkClient(t, srv, new([]time.Duration))
	_, err := c.FetchFicha(t.Context(), Query{Slug: "biblioteca-desaparecida"})
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("a 404 sheet answered %T, want a typed error", err)
	}
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("404 error type %q, want source_changed", e.Type)
	}
	if !strings.Contains(e.Detail, "biblioteca-desaparecida") {
		t.Errorf("the detail must name the sheet: %q", e.Detail)
	}
}

// TestSyncSeedSlugIsTheCapturedSheet pins the seed: the walk starts at the
// sheet the capture holds, the one the person already has.
func TestSyncSeedSlugIsTheCapturedSheet(t *testing.T) {
	if len(Seeds) != 1 || Seeds[0] != "biblioteca-central-florida-babel" {
		t.Errorf("Seeds = %v, want the captured library sheet", Seeds)
	}
}
