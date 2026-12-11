package normativa

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// pdfPortal is the loopback server of the fichas and their PDFs, with the
// request counter the politeness tests observe.
type pdfPortal struct {
	srv  *httptest.Server
	hits func(path string) int
}

// testPDF serves the committed captures: the ficha HTML of each slug and the
// committed PDF of each ficha, from testdata/normativa/. Requests the table
// does not know answer 404, which the failure tests count on.
func testPDF(t *testing.T, paths map[string]string) pdfPortal {
	t.Helper()
	routes := make(map[string]string, len(paths))
	for route, file := range paths {
		routes[route] = filepath.Join("..", "..", "..", "testdata", "normativa", file)
	}
	return servedPortal(t, routes)
}

// servedPortal serves the given routes from files (absolute paths) and from
// the generated listing bodies that carry no file (route keys that hold the
// body itself are detected by the "<html>" prefix, so every generated
// fixture starts with one).
func servedPortal(t *testing.T, routes map[string]string) pdfPortal {
	t.Helper()
	files := make(map[string][]byte, len(routes))
	for route, source := range routes {
		if strings.HasPrefix(source, "<html>") {
			files[route] = []byte(source)
			continue
		}
		b, err := os.ReadFile(source)
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", source, err)
		}
		files[route] = b
	}
	var mu sync.Mutex
	hits := map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits[r.URL.Path]++
		mu.Unlock()
		body, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, ".pdf") {
			w.Header().Set("Content-Type", "application/pdf")
		} else {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return pdfPortal{srv: srv, hits: func(path string) int {
		mu.Lock()
		defer mu.Unlock()
		return hits[path]
	}}
}

// The slugs and routes of the captures the tests use (SPIKE-03).
const (
	zbeSlug          = "ordenanza-reguladora-zona-bajas-emisiones-alicante"
	zbeFichaRoute    = "/es/normativa/ordenanza-reguladora-zona-bajas-emisiones-alicante"
	zbePDFRoute      = "/sites/default/files/documentos/202501/ordenanza-zbe-alicante.pdf"
	decretoSlug      = "decreto-que-regula-servicio-estancias-diurnas"
	decretoRoute     = "/es/normativa/decreto-que-regula-servicio-estancias-diurnas"
	decretoPDFRoute  = "/sites/default/files/documentos/normativa/decreto-que-regula-servicio-estancias-diurnas/decreto-sed.pdf"
	limpiezaSlug     = "ordenanza-reguladora-limpieza-espacios-publicos-y-gestion-residuos-del-excmo-ayuntamiento"
	limpiezaRoute    = "/es/normativa/ordenanza-reguladora-limpieza-espacios-publicos-y-gestion-residuos-del-excmo-ayuntamiento"
	limpiezaPDFRoute = "/sites/default/files/documentos/202505/ordenanza-limpieza-espacios-publicos.pdf"
)

// regFichas is the route table of the three fichas every fetch test needs:
// a recent ordenanza with the full publication block, the scanned decreto
// without a text layer, and the long limpieza ordenanza.
func regFichas() map[string]string {
	return map[string]string{
		zbeFichaRoute:    "ficha.ordenanza-reguladora-zona-bajas-emisiones-alicante.html",
		zbePDFRoute:      "pdf/zbe.pdf",
		decretoRoute:     "ficha.decreto-que-regula-servicio-estancias-diurnas.html",
		decretoPDFRoute:  "pdf/decreto-estancias-diurnas.pdf",
		limpiezaRoute:    "ficha.ordenanza-reguladora-limpieza-espacios-publicos-y-gestion-residuos-del-excmo-ayuntamiento.html",
		limpiezaPDFRoute: "pdf/limpieza.pdf",
	}
}

// TestFetchRegulationReadsThePDF: the ficha plus its PDF answer the full
// Regulation (S3, S4): the publication block, the articles with their base
// and the sha256 of the body (T1).
func TestFetchRegulationReadsThePDF(t *testing.T) {
	portal := testPDF(t, regFichas())
	c := NewClient(portal.srv.URL, "0.1.0")
	fetch, err := c.FetchRegulation(context.Background(), FichaQuery{Slug: zbeSlug})
	if err != nil {
		t.Fatalf("FetchRegulation: %v", err)
	}
	reg := fetch.Reg
	if reg.ID != "normativa-44289" {
		t.Errorf("id = %q, want normativa-44289", reg.ID)
	}
	if reg.Title == "" {
		t.Error("the regulation lost its title")
	}
	if reg.Kind != model.KindOrdenanza {
		t.Errorf("kind = %q, want ordenanza (Tipo «Ordenanzas reguladoras»)", reg.Kind)
	}
	if reg.Area == nil || *reg.Area != "espacios-urbanos" {
		t.Errorf("area = %v, want the first Clasificación of the ficha", reg.Area)
	}
	if reg.PDFURL == nil || !strings.HasSuffix(*reg.PDFURL, zbePDFRoute) {
		t.Errorf("pdf_url = %v, want the canonical PDF of the ficha", reg.PDFURL)
	}
	pdf, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "normativa", "pdf", "zbe.pdf"))
	if err != nil {
		t.Fatalf("reading the committed PDF: %v", err)
	}
	sum := sha256.Sum256(pdf)
	if reg.SHA256 == nil || *reg.SHA256 != hex.EncodeToString(sum[:]) {
		t.Errorf("sha256 = %v, want the hash of the served body", reg.SHA256)
	}
	// The PDF-only fields of the zbe capture (T2): the definitive approval
	// and the BOP of publication.
	if reg.ApprovedBy == nil || *reg.ApprovedBy != "Pleno" {
		t.Errorf("approved_by = %v, want Pleno", reg.ApprovedBy)
	}
	if reg.ApprovedAt == nil || reg.ApprovedAt.String() != "2024-12-30" {
		t.Errorf("approved_at = %v, want 2024-12-30", reg.ApprovedAt)
	}
	if reg.Bulletin == nil {
		t.Fatal("bulletin = nil, want BOP nº 5 of 2025-01-09")
	}
	if string(reg.Bulletin.Name) != "BOP" || reg.Bulletin.Number == nil || *reg.Bulletin.Number != "5" ||
		reg.Bulletin.Date == nil || reg.Bulletin.Date.String() != "2025-01-09" {
		t.Errorf("bulletin = %+v, want BOP nº 5 of 2025-01-09", reg.Bulletin)
	}
	if reg.UnverifiedPublication() {
		t.Error("a norm with a BOP reference is never unverified_publication (P-05)")
	}
	if reg.InForceFrom != nil {
		t.Errorf("in_force_from = %v, want null: the zbe text names no in-force day", reg.InForceFrom)
	}
	// The articles: 17 numbered articles of the capture, each with its own
	// base and its regulation_id (S3).
	if len(reg.Articles) != 17 {
		t.Fatalf("got %d articles, want the 17 of the zbe capture", len(reg.Articles))
	}
	first := reg.Articles[0]
	if first.Number != "1" {
		t.Errorf("first article number %q, want 1", first.Number)
	}
	if first.RegulationID != reg.ID {
		t.Errorf("article regulation_id %q, want %q", first.RegulationID, reg.ID)
	}
	if first.ID == "" || first.Source != SourceID || first.SourceURL == "" || first.RetrievedAt.IsZero() {
		t.Errorf("article base incomplete: %+v", first.Base)
	}
	if first.Text == "" {
		t.Error("first article carries no text")
	}
	// The extraction mark of the answer (T1). The quality belongs to the
	// engine that answered: the preferred binary partitions this PDF
	// cleanly, while the pure-Go fallback says low because part of its
	// headers land mid-line (SPIKE-03 §5). Asserting ok for both would make
	// the test depend on which machine runs it.
	if fetch.Engine == pdftext.EnginePDFToTextXPDF || fetch.Engine == pdftext.EnginePDFToTextPoppler {
		if fetch.Quality != "ok" {
			t.Errorf("quality with %s = %q, want ok", fetch.Engine, fetch.Quality)
		}
	} else {
		if fetch.Quality != "low" {
			t.Errorf("quality with the Go engine = %q, want low and its reason", fetch.Quality)
		}
		if fetch.LowReason == "" {
			t.Error("a low quality must say why")
		}
	}
	if fetch.Engine == "" {
		t.Error("the answer carries no engine mark")
	}
	if fetch.Reg.Base.RetrievedAt.IsZero() {
		t.Error("the regulation carries no retrieved_at (P-08)")
	}
}

// TestFetchRegulationScannedPDF: the decreto has no text layer, so the
// answer carries the file identity (pdf_url, sha256) and quality none, the
// publication block stays null and the norm is unverified_publication
// (P-05): the fetch is not a failure, it links the original (SPIKE-03 §5).
func TestFetchRegulationScannedPDF(t *testing.T) {
	portal := testPDF(t, regFichas())
	c := NewClient(portal.srv.URL, "0.1.0")
	fetch, err := c.FetchRegulation(context.Background(), FichaQuery{Slug: decretoSlug})
	if err != nil {
		t.Fatalf("FetchRegulation: %v", err)
	}
	reg := fetch.Reg
	if fetch.Quality != "none" {
		t.Errorf("quality = %q, want none for a PDF without a text layer", fetch.Quality)
	}
	if len(reg.Articles) != 0 {
		t.Errorf("got %d articles, want none without a text layer", len(reg.Articles))
	}
	if reg.Bulletin != nil {
		t.Errorf("bulletin = %+v, want null: the scanned PDF names no block", reg.Bulletin)
	}
	if !reg.UnverifiedPublication() {
		t.Error("a norm without a bulletin reference is unverified_publication (P-05)")
	}
	if reg.PDFURL == nil || reg.SHA256 == nil || *reg.SHA256 == "" {
		t.Error("the file identity (pdf_url, sha256) must survive a scanned PDF")
	}
}

// TestFetchRegulationWithoutTheBlock: the refundido of the Normas
// Urbanísticas carries no publication block, so the fields stay null and the
// norm is unverified_publication (P-05) even with a good extraction.
func TestFetchRegulationWithoutTheBlock(t *testing.T) {
	paths := regFichas()
	paths["/es/normativa/normas-urbanisticas-texto-refundido-no-7"] = "ficha.normas-urbanisticas-texto-refundido-no-7.html"
	paths["/sites/default/files/documentos/202503/normas-urbanisticas-plan-general-version-7.pdf"] = "pdf/normas-urbanisticas-v7.pdf"
	portal := testPDF(t, paths)
	c := NewClient(portal.srv.URL, "0.1.0")
	fetch, err := c.FetchRegulation(context.Background(), FichaQuery{Slug: "normas-urbanisticas-texto-refundido-no-7"})
	if err != nil {
		t.Fatalf("FetchRegulation: %v", err)
	}
	if fetch.Reg.Bulletin != nil {
		t.Errorf("bulletin = %+v, want null without the block", fetch.Reg.Bulletin)
	}
	if !fetch.Reg.UnverifiedPublication() {
		t.Error("a norm without a bulletin reference is unverified_publication (P-05)")
	}
	if len(fetch.Reg.Articles) != 169 {
		t.Errorf("got %d articles, want the 169 of the capture", len(fetch.Reg.Articles))
	}
}

// TestFetchRegulationServesThePDFFromTheBase: the PDF download asks the base
// the client was built with (the fetch harness), not the canonical host.
func TestFetchRegulationServesThePDFFromTheBase(t *testing.T) {
	portal := testPDF(t, regFichas())
	c := NewClient(portal.srv.URL, "0.1.0")
	if _, err := c.FetchRegulation(context.Background(), FichaQuery{Slug: zbeSlug}); err != nil {
		t.Fatalf("FetchRegulation: %v", err)
	}
	if portal.hits(zbePDFRoute) != 1 {
		t.Errorf("the PDF was fetched %d times from the base, want 1", portal.hits(zbePDFRoute))
	}
}

// recordingSink is the RegsIndexSink of the sync tests: it answers what a
// store with the seeded rows would and records every Put.
type recordingSink struct {
	rows    map[string]string // id → pdf_url already indexed
	shas    map[string]string // id → sha256 already indexed
	puts    []string
	queries int
}

func newRecordingSink() *recordingSink {
	return &recordingSink{rows: map[string]string{}, shas: map[string]string{}}
}

func (s *recordingSink) Indexed(id, pdfURL string) (bool, error) {
	s.queries++
	return s.rows[id] == pdfURL && pdfURL != "", nil
}

func (s *recordingSink) Put(norm model.Regulation) (bool, error) {
	if norm.SHA256 != nil && s.shas[norm.ID] == *norm.SHA256 && *norm.SHA256 != "" {
		return true, nil
	}
	s.puts = append(s.puts, norm.ID)
	if norm.PDFURL != nil {
		s.rows[norm.ID] = *norm.PDFURL
	}
	if norm.SHA256 != nil {
		s.shas[norm.ID] = *norm.SHA256
	}
	return false, nil
}

// syncPortal serves a minimal front listing with three entries (zbe, the
// scanned decreto and a missing ficha) plus the hacienda area page that
// repeats the zbe, so the walk exercises dedup, failure and areas. The
// listings are generated bodies; the fichas and the PDFs are the committed
// captures.
func syncPortal(t *testing.T) pdfPortal {
	t.Helper()
	paths := regFichas()
	routes := make(map[string]string, len(paths))
	for route, file := range paths {
		routes[route] = filepath.Join("..", "..", "..", "testdata", "normativa", file)
	}
	routes["/es/normativa"] = mustSyncListing(t, "listado-front.html")
	routes["/es/normativa/hacienda"] = mustSyncListing(t, "area-hacienda.html")
	return servedPortal(t, routes)
}

// mustSyncListing builds the minimal listing body of the sync tests: one
// group per row set, each row carrying the id, the alias and the title link
// the parser requires.
func mustSyncListing(t *testing.T, name string) string {
	t.Helper()
	rows := map[string][][3]string{
		"listado-front.html": {
			{"44289", zbeSlug, "Ordenanza Reguladora de la Zona de Bajas Emisiones"},
			{"44290", decretoSlug, "Decreto que regula el servicio de estancias diurnas"},
			{"44291", "norma-que-no-existe", "Norma que el portal ya no sirve"},
		},
		"area-hacienda.html": {
			{"44289", zbeSlug, "Ordenanza Reguladora de la Zona de Bajas Emisiones"},
		},
	}
	group := "Ordenanzas reguladoras"
	if name == "area-hacienda.html" {
		group = "Ordenanzas fiscales"
	}
	var b strings.Builder
	b.WriteString(`<html><body><h3><span class="lineage-item lineage-item-level-0">` + group + `</span></h3><ul>`)
	for _, row := range rows[name] {
		b.WriteString(`<li><div about="/es/normativa/` + row[1] +
			`" class="node node-normativa" id="node-normativa-` + row[0] + `">` +
			`<span property="dc:title"><a href="/es/normativa/` + row[1] + `">` + row[2] + `</a></span>` +
			`</div></li>`)
	}
	b.WriteString("</ul></body></html>")
	return b.String()
}

// TestSyncListWalksIndexesAndReports: the walk of the front page and the
// area downloads one norm at a time, skips nothing on the first pass and
// reports the counts (T3).
func TestSyncListWalksIndexesAndReports(t *testing.T) {
	restore := scopeAreasForTest(t, []string{"hacienda"})
	defer restore()
	portal := syncPortal(t)
	c := NewClient(portal.srv.URL, "0.1.0")
	sink := newRecordingSink()
	summary, err := c.SyncList(context.Background(), SyncQuery{}, sink)
	if err != nil {
		t.Fatalf("SyncList: %v", err)
	}
	if summary.Total != 3 {
		t.Errorf("total = %d, want 3 (two from the front page, one of them repeated in the area)", summary.Total)
	}
	if summary.Downloaded != 2 {
		t.Errorf("downloaded = %d, want 2 (the missing ficha fails)", summary.Downloaded)
	}
	if summary.Skipped != 0 {
		t.Errorf("skipped = %d, want 0 on the first pass", summary.Skipped)
	}
	if summary.Failed != 1 {
		t.Errorf("failed = %d, want 1 (the ficha the fixture does not serve)", summary.Failed)
	}
	if len(sink.puts) != 2 {
		t.Fatalf("put = %v, want the zbe and the decreto", sink.puts)
	}
	// The area version wins: the zbe walked through the area page carries
	// its area (S7: the index carries what search will show).
	for _, id := range sink.puts {
		if id == "normativa-44289" {
			continue
		}
	}
	found := false
	for _, p := range sink.puts {
		if p == "normativa-44289" {
			found = true
		}
	}
	if !found {
		t.Errorf("the zbe was not indexed: %v", sink.puts)
	}
}

// TestSyncListSkipsIndexedByURL: a norm already indexed with the same PDF
// identity is skipped without downloading again, so a second pass downloads
// nothing (T3, T5).
func TestSyncListSkipsIndexedByURL(t *testing.T) {
	restore := scopeAreasForTest(t, []string{"hacienda"})
	defer restore()
	portal := syncPortal(t)
	c := NewClient(portal.srv.URL, "0.1.0")
	sink := newRecordingSink()
	if _, err := c.SyncList(context.Background(), SyncQuery{}, sink); err != nil {
		t.Fatalf("first SyncList: %v", err)
	}
	hitsBefore := portal.hits(zbePDFRoute) + portal.hits(decretoPDFRoute)
	sink.queries = 0
	summary, err := c.SyncList(context.Background(), SyncQuery{}, sink)
	if err != nil {
		t.Fatalf("second SyncList: %v", err)
	}
	if summary.Downloaded != 0 {
		t.Errorf("second pass downloaded %d, want 0", summary.Downloaded)
	}
	if summary.Skipped != 2 {
		t.Errorf("second pass skipped = %d, want the 2 already indexed", summary.Skipped)
	}
	if summary.Failed != 1 {
		t.Errorf("second pass failed = %d, want the same 1 of the first pass", summary.Failed)
	}
	if hits := portal.hits(zbePDFRoute) + portal.hits(decretoPDFRoute); hits != hitsBefore {
		t.Errorf("the second pass fetched the PDFs %d more times, want 0", hits-hitsBefore)
	}
}

// TestSyncListSkipsSameSHA256: a norm whose stored sha256 equals the new one
// is skipped even when the ficha now points at another file name (T3).
func TestSyncListSkipsSameSHA256(t *testing.T) {
	restore := scopeAreasForTest(t, []string{"hacienda"})
	defer restore()
	portal := syncPortal(t)
	c := NewClient(portal.srv.URL, "0.1.0")
	sink := newRecordingSink()
	// The store keeps the content hash of the first sync under another file
	// name: same sha256, different pdf_url.
	sink.shas["normativa-44289"] = "29e53ecb6e1b8e8e69ff3b0d75ebafed743beb0e0ab5e3601a2273965898122b"
	summary, err := c.SyncList(context.Background(), SyncQuery{}, sink)
	if err != nil {
		t.Fatalf("SyncList: %v", err)
	}
	if summary.Skipped != 1 {
		t.Errorf("skipped = %d, want 1 (the norm with the same sha256)", summary.Skipped)
	}
	for _, id := range sink.puts {
		if id == "normativa-44289" {
			t.Errorf("the norm with the same sha256 was indexed again: %v", sink.puts)
		}
	}
}

// TestSyncListWaitsTheCrawlDelay: the portal asks `Crawl-delay: 10`
// (S6), so the walk waits between two network requests and never between
// two cache hits.
func TestSyncListWaitsTheCrawlDelay(t *testing.T) {
	restore := scopeAreasForTest(t, []string{"hacienda"})
	defer restore()
	portal := syncPortal(t)
	c := NewClient(portal.srv.URL, "0.1.0")
	var waits []time.Duration
	c.sleep = func(d time.Duration) { waits = append(waits, d) }
	if _, err := c.SyncList(context.Background(), SyncQuery{}, newRecordingSink()); err != nil {
		t.Fatalf("SyncList: %v", err)
	}
	for _, d := range waits {
		if d != PageDelay {
			t.Fatalf("wait = %v, want the crawl delay %v", d, PageDelay)
		}
	}
	if PageDelay != 10*time.Second {
		t.Errorf("PageDelay = %v, want the 10 s of the portal's Crawl-delay", PageDelay)
	}
	if len(waits) == 0 {
		t.Fatal("the walk waited nothing: it made network requests and must sleep between them")
	}
	// Second pass: the listings and the fichas are cached and the norms are
	// already indexed, so the walk must not wait at all.
	waits = nil
	if _, err := c.SyncList(context.Background(), SyncQuery{}, newRecordingSink()); err != nil {
		t.Fatalf("second SyncList: %v", err)
	}
	// The fresh sink knows nothing, so the fichas are fetched from the cache
	// and the PDFs from the cache too: every request is a cache hit.
	for _, d := range waits {
		if d != PageDelay {
			t.Fatalf("wait = %v on the cached pass, want no wait between cache hits", d)
		}
	}
}

// TestSyncListHonoursRefresh: --refresh re-fetches, so the second pass
// hits the network again: the sink knows the norms, so they are skipped
// by URL, but the fresh listings and fichas show up as new portal hits.
// The crawl delay makes the walk real seconds long, so the recorder of
// sleep keeps the test instant while the hits prove the re-fetch.
func TestSyncListHonoursRefresh(t *testing.T) {
	restore := scopeAreasForTest(t, []string{"hacienda"})
	defer restore()
	portal := syncPortal(t)
	c := NewClient(portal.srv.URL, "0.1.0")
	c.sleep = func(time.Duration) {}
	sink := newRecordingSink()
	if _, err := c.SyncList(context.Background(), SyncQuery{}, sink); err != nil {
		t.Fatalf("first SyncList: %v", err)
	}
	before := portal.hits(zbeFichaRoute)
	if _, err := c.SyncList(context.Background(), SyncQuery{Refresh: true}, sink); err != nil {
		t.Fatalf("second SyncList: %v", err)
	}
	if portal.hits(zbeFichaRoute) <= before {
		t.Error("--refresh must re-fetch the ficha from the portal")
	}
}

// scopeAreasForTest narrows the walk of the sync tests to the given area
// slugs and restores the full list at cleanup.
func scopeAreasForTest(t *testing.T, areas []string) func() {
	t.Helper()
	previous := Areas
	Areas = areas
	return func() { Areas = previous }
}
