package bdns

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// alicanteSearch is a synthetic search page with the one row the emisor
// criterion keeps (the Ayuntamiento) and one real-shaped row of Almoradí
// beside it: the pipeline tests need a page where the criterion keeps
// something, and the real captures carry no emisor row (the authorized
// window pinned the negative side instead).
const alicanteSearch = `{"content":[
	{"id":999001,"numeroConvocatoria":"948001","descripcion":"Convocatoria de subvenciones del Ayuntamiento de Alicante","fechaRecepcion":"2026-12-12","nivel1":"LOCAL","nivel2":"ALICANTE","nivel3":"AYUNTAMIENTO DE ALICANTE"},
	{"id":1149835,"numeroConvocatoria":"948274","descripcion":"EXP. 9691/2026.- CERTAMEN FOTOGRÁFICO","fechaRecepcion":"2026-12-12","nivel1":"LOCAL","nivel2":"ALMORADÍ","nivel3":"AYUNTAMIENTO DE ALMORADÍ"}
],"pageable":{},"last":false,"totalElements":670822,"totalPages":67083,"number":0,"size":10}`

// alicanteDetail is the synthetic detail of that row, with the fields the
// capture proves the detail publishes: the budget, the window of solicitud
// and the tipos de beneficiario.
const alicanteDetail = `{"id":999001,"codigoBDNS":"948001","descripcion":"Convocatoria de subvenciones del Ayuntamiento de Alicante","presupuestoTotal":1234.5,"fechaRecepcion":"2026-12-12","fechaInicioSolicitud":"2026-12-15","fechaFinSolicitud":"2027-01-15","tiposBeneficiarios":[{"descripcion":"ENTIDADES"}]}`

// fixtureServer serves the captures over 127.0.0.1: the only host a test
// may touch (ARRANQUE §10). The search pages answer by their page number,
// the detail by its numConv, the way the API itself dispatches; every other
// path answers the status the test set, so the failure shapes stay
// testable.
type fixtureServer struct {
	URL string
	// search and detail are the bodies per page or per code, served in
	// priority over the fallback.
	search    map[string][]byte
	detail    map[string][]byte
	fallback  []byte
	status    int
	requests  int
	lastAgent string
	seen      []string
}

func newFixtureServer(t *testing.T, page0 []byte) *fixtureServer {
	t.Helper()
	s := &fixtureServer{
		search:   map[string][]byte{"0": page0},
		detail:   map[string][]byte{},
		fallback: []byte(`{"content":[],"last":true}`),
		status:   http.StatusOK,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests++
		s.lastAgent = r.Header.Get("User-Agent")
		s.seen = append(s.seen, r.URL.RequestURI())
		body := s.fallback
		if r.URL.Path == SearchPath {
			if page, ok := s.search[r.URL.Query().Get("page")]; ok {
				body = page
			}
		} else if r.URL.Path == DetailPath {
			if code, ok := s.detail[r.URL.Query().Get("numConv")]; ok {
				body = code
			} else {
				body = []byte("no such convocatoria")
				s.status = http.StatusNotFound
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(s.status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	s.URL = srv.URL
	return s
}

// serveDetail registers the detail body of one BDNS code.
func (s *fixtureServer) serveDetail(code string, body []byte) {
	s.detail[code] = body
}

// servePage registers the body of one search page.
func (s *fixtureServer) servePage(page string, body []byte) {
	s.search[page] = body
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

// TestGrantsReadsTheRealCapturesAndKeepsTheEmisorOut: over the two real
// captured pages the criterion keeps nothing — every row of the day is
// another town or órgano — and the answer is an empty list, never an error.
// This is the S5 pin with the real bytes, end to end through the client.
func TestGrantsReadsTheRealCapturesAndKeepsTheEmisorOut(t *testing.T) {
	srv := newFixtureServer(t, fixtureBytes(t, "convocatorias_page0.raw.json"))
	srv.servePage("1", fixtureBytes(t, "convocatorias_page1.raw.json"))
	client := newTestClient(srv)
	feed, err := client.Grants(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Grants: %v", err)
	}
	if len(feed.Grants) != 0 {
		t.Fatalf("grants %+v, want none: the towns of the province must stay out", feed.Grants)
	}
	if feed.Total != 20 {
		t.Errorf("total %d, want the twenty rows the two pages carried", feed.Total)
	}
	if feed.PagesRead != 2 {
		t.Errorf("pages read %d, want the bounded two", feed.PagesRead)
	}
	if feed.Last {
		t.Error("the captures carry more pages; the read must not claim otherwise")
	}
	if len(srv.seen) != 2 {
		t.Errorf("the client fetched %d pages: %v", len(srv.seen), srv.seen)
	}
}

// TestGrantsFetchesTheDetailOfTheKeptRows: a page that carries an emisor
// row keeps it, fetches the detail of the same convocatoria once, and
// serves what the source publishes: the BDNS code, the órgano fields the
// criterion matched, the budget, the window, the beneficiarios and the page
// of the convocatoria in the portal. The Almoradí row beside it stays out
// and its detail is never asked for (S5, P-06).
func TestGrantsFetchesTheDetailOfTheKeptRows(t *testing.T) {
	srv := newFixtureServer(t, []byte(alicanteSearch))
	srv.servePage("1", []byte(`{"content":[],"last":true}`))
	srv.serveDetail("948001", []byte(alicanteDetail))
	client := newTestClient(srv)
	feed, err := client.Grants(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Grants: %v", err)
	}
	if len(feed.Grants) != 1 {
		t.Fatalf("grants %+v, want only the Ayuntamiento row", feed.Grants)
	}
	g := feed.Grants[0]
	if g.BDNSCode != "948001" || g.ID != "999001" {
		t.Errorf("identity %+v, want the BDNS code and the id of the row", g)
	}
	if g.Organ != "AYUNTAMIENTO DE ALICANTE" || g.Municipality != "ALICANTE" {
		t.Errorf("the emisor fields are not what the row published: %+v", g)
	}
	if g.Title != "Convocatoria de subvenciones del Ayuntamiento de Alicante" {
		t.Errorf("title %q, byte for byte what the source publishes", g.Title)
	}
	if g.ReceivedAt != "2026-12-12" {
		t.Errorf("received %q, want the fechaRecepcion of the row", g.ReceivedAt)
	}
	if g.Budget == nil || *g.Budget != 1234.5 {
		t.Errorf("budget %+v, want the published presupuestoTotal", g.Budget)
	}
	if g.OpenFrom == nil || *g.OpenFrom != "2026-12-15" || g.OpenTo == nil || *g.OpenTo != "2027-01-15" {
		t.Errorf("window %+v / %+v, want the published dates", g.OpenFrom, g.OpenTo)
	}
	if len(g.Beneficiaries) != 1 || g.Beneficiaries[0] != "ENTIDADES" {
		t.Errorf("beneficiaries %+v, want the published tipos", g.Beneficiaries)
	}
	if g.URL != PortalURL("948001") {
		t.Errorf("url %q, want the page of the convocatoria in the portal", g.URL)
	}
	if g.Source != SourceID || g.SourceURL != SourceURL {
		t.Errorf("attribution fields %+v", g)
	}
	details := 0
	for _, uri := range srv.seen {
		if got := uri[:len(uri)-len(uri[strings.Index(uri, "?"):])]; got == DetailPath {
			details++
		}
	}
	if details != 1 {
		t.Errorf("the read fetched %d details: %v — only the kept row gets one (P-06)", details, srv.seen)
	}
}

// TestGrantsServesANullWindowAndBudget: a detail that publishes no window
// and no budget — the real shape the capture proves (the convocatoria
// 948274 publishes its window only as prose) — is served with nulls, never
// with an invented date or amount (P-04).
func TestGrantsServesANullWindowAndBudget(t *testing.T) {
	srv := newFixtureServer(t, []byte(alicanteSearch))
	srv.servePage("1", []byte(`{"content":[],"last":true}`))
	srv.serveDetail("948001", []byte(`{"codigoBDNS":"948001","descripcion":"Convocatoria de subvenciones del Ayuntamiento de Alicante","presupuestoTotal":null,"fechaInicioSolicitud":null,"fechaFinSolicitud":null,"tiposBeneficiarios":[]}`))
	client := newTestClient(srv)
	feed, err := client.Grants(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Grants: %v", err)
	}
	if len(feed.Grants) != 1 {
		t.Fatalf("grants %+v", feed.Grants)
	}
	g := feed.Grants[0]
	if g.Budget != nil {
		t.Errorf("budget %+v served for a detail that publishes none", g.Budget)
	}
	if g.OpenFrom != nil || g.OpenTo != nil {
		t.Errorf("window %+v / %+v served for a detail that publishes none", g.OpenFrom, g.OpenTo)
	}
	if g.BDNSCode != "948001" {
		t.Errorf("code %q, want the row's, not the detail's", g.BDNSCode)
	}
}

// TestGrantsLimitStopsThePageRead: with a limit the read stops as soon as
// the kept rows fill it — no second page, no details beyond the cap.
func TestGrantsLimitStopsThePageRead(t *testing.T) {
	page := `{"content":[
		{"id":1,"numeroConvocatoria":"948001","descripcion":"a","fechaRecepcion":"2026-12-12","nivel1":"LOCAL","nivel2":"ALICANTE","nivel3":"AYUNTAMIENTO DE ALICANTE"},
		{"id":2,"numeroConvocatoria":"948002","descripcion":"b","fechaRecepcion":"2026-12-12","nivel1":"LOCAL","nivel2":"ALICANTE","nivel3":"AYUNTAMIENTO DE ALICANTE"}
	],"last":false}`
	srv := newFixtureServer(t, []byte(page))
	srv.serveDetail("948001", []byte(alicanteDetail))
	srv.serveDetail("948002", []byte(alicanteDetail))
	client := newTestClient(srv)
	feed, err := client.Grants(context.Background(), Query{Limit: 1})
	if err != nil {
		t.Fatalf("Grants: %v", err)
	}
	if len(feed.Grants) != 1 {
		t.Fatalf("grants %d, want the capped one", len(feed.Grants))
	}
	if feed.PagesRead != 1 || feed.Total != 2 {
		t.Errorf("pages %d total %d, want the read stopped at the first page", feed.PagesRead, feed.Total)
	}
	if len(srv.seen) != 2 {
		t.Errorf("requests %v, want one search page and one detail", srv.seen)
	}
}

// TestGrantsCachesTheWholeRead: a second call inside the cache window asks
// for nothing — the search pages and the details all live in the in-process
// cache (S7).
func TestGrantsCachesTheWholeRead(t *testing.T) {
	srv := newFixtureServer(t, []byte(alicanteSearch))
	srv.servePage("1", []byte(`{"content":[],"last":true}`))
	srv.serveDetail("948001", []byte(alicanteDetail))
	client := newTestClient(srv)
	if _, err := client.Grants(context.Background(), Query{}); err != nil {
		t.Fatalf("first Grants: %v", err)
	}
	first := srv.requests
	if _, err := client.Grants(context.Background(), Query{}); err != nil {
		t.Fatalf("second Grants: %v", err)
	}
	if srv.requests != first {
		t.Errorf("the cached read made %d more requests", srv.requests-first)
	}
}

// TestGrantsRefreshRefetches: --refresh ignores the cache and asks again.
func TestGrantsRefreshRefetches(t *testing.T) {
	srv := newFixtureServer(t, []byte(alicanteSearch))
	srv.servePage("1", []byte(`{"content":[],"last":true}`))
	srv.serveDetail("948001", []byte(alicanteDetail))
	client := newTestClient(srv)
	if _, err := client.Grants(context.Background(), Query{}); err != nil {
		t.Fatalf("first Grants: %v", err)
	}
	first := srv.requests
	if _, err := client.Grants(context.Background(), Query{Refresh: true}); err != nil {
		t.Fatalf("refreshed Grants: %v", err)
	}
	if srv.requests == first {
		t.Error("--refresh served the cache instead of refetching")
	}
}

// TestGrantsOfflineWithoutCache: with nothing cached, --offline answers the
// source_unavailable type of §6.3 (exit 6), never a guess.
func TestGrantsOfflineWithoutCache(t *testing.T) {
	srv := newFixtureServer(t, []byte(alicanteSearch))
	client := newTestClient(srv)
	_, err := client.Grants(context.Background(), Query{Offline: true})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeSourceUnavailable {
		t.Fatalf("error %v, want source_unavailable", err)
	}
}

// TestGrantsSourceDownIsUpstreamUnavailable: a 5xx of the API is the
// upstream_unavailable type (exit 5) after the polite retries.
func TestGrantsSourceDownIsUpstreamUnavailable(t *testing.T) {
	srv := newFixtureServer(t, []byte(alicanteSearch))
	srv.status = http.StatusInternalServerError
	client := newTestClient(srv)
	_, err := client.Grants(context.Background(), Query{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("error %v, want upstream_unavailable", err)
	}
}

// TestGrantsDetailDownFailsTheAnswer: a detail the API refuses fails the
// answer — a convocatoria whose detail cannot be read is never served with
// the row alone and the fields silently missing.
func TestGrantsDetailDownFailsTheAnswer(t *testing.T) {
	srv := newFixtureServer(t, []byte(alicanteSearch))
	srv.servePage("1", []byte(`{"content":[],"last":true}`))
	srv.status = http.StatusNotFound
	client := newTestClient(srv)
	_, err := client.Grants(context.Background(), Query{})
	wantSourceChanged(t, err)
}

// TestGrantsUnexpectedShapeIsSourceChanged: a JSON answer without the
// documented shape is a change of the API (exit 7), never a guess.
func TestGrantsUnexpectedShapeIsSourceChanged(t *testing.T) {
	for _, body := range []string{`{"items":[]}`, `[]`, `{"content":{}}`} {
		client := newTestClient(newFixtureServer(t, []byte(body)))
		_, err := client.Grants(context.Background(), Query{})
		wantSourceChanged(t, err)
	}
}

// TestGrantsNotJSONIsUpstreamUnavailable: the rejection page of the WAF, an
// empty body and a truncated answer come with a 200 and are not the API: the
// API did not answer, which says nothing about its shape (exit 5).
func TestGrantsNotJSONIsUpstreamUnavailable(t *testing.T) {
	for name, body := range map[string][]byte{
		"waf": fixtureBytes(t, "robots.txt"), "empty": {}, "truncated": []byte(alicanteSearch)[:40],
	} {
		t.Run(name, func(t *testing.T) {
			client := newTestClient(newFixtureServer(t, body))
			_, err := client.Grants(context.Background(), Query{})
			var e *errs.Error
			if !errors.As(err, &e) || e.Type != errs.TypeUpstreamUnavailable {
				t.Fatalf("error = %v, want upstream_unavailable", err)
			}
		})
	}
}

// TestGrantsNotJSONIsNotCached: once the API recovers, the next query of the
// same process reads it instead of the rejection page.
func TestGrantsNotJSONIsNotCached(t *testing.T) {
	srv := newFixtureServer(t, fixtureBytes(t, "robots.txt"))
	client := newTestClient(srv)
	if _, err := client.Grants(context.Background(), Query{}); err == nil {
		t.Fatal("the rejection page was served as data")
	}
	srv.servePage("0", []byte(`{"content":[],"last":true}`))
	if _, err := client.Grants(context.Background(), Query{}); err != nil {
		t.Errorf("Grants after the recovery: %v", err)
	}
}

// TestClientIdentifiesItself: the requests carry the User-Agent of
// internal/httpx (P-06: our own client, never a fake browser).
func TestClientIdentifiesItself(t *testing.T) {
	srv := newFixtureServer(t, []byte(alicanteSearch))
	srv.servePage("1", []byte(`{"content":[],"last":true}`))
	srv.serveDetail("948001", []byte(alicanteDetail))
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{
		TestMode: true,
		Version:  "0.1-test",
		Cache:    httpx.NewCache(nil),
		Sleep:    func(context.Context, time.Duration) error { return nil },
	}))
	if _, err := client.Grants(context.Background(), Query{}); err != nil {
		t.Fatalf("Grants: %v", err)
	}
	if want := "alicante-cli/0.1-test (+https://github.com/aam9063/alicante-cli)"; srv.lastAgent != want {
		t.Errorf("User-Agent %q, want %q", srv.lastAgent, want)
	}
}

// TestTTLDocumented: the source keeps its answers 6 h, the window of
// docs/ARRANQUE.md §7.2 for subvenciones.
func TestTTLDocumented(t *testing.T) {
	if TTL != 6*time.Hour {
		t.Errorf("TTL %v, want the 6 h of §7.2", TTL)
	}
}

// TestPortalURLIsThePortalRoute (S6): the URL of a convocatoria is the page
// of the portal itself, built from the code the source publishes.
func TestPortalURLIsThePortalRoute(t *testing.T) {
	if got, want := PortalURL("948274"), "https://www.infosubvenciones.es/bdnstrans/GE/es/convocatorias/948274"; got != want {
		t.Errorf("PortalURL %q, want %q", got, want)
	}
}

// TestDetailURLCarriesTheCode: the detail endpoint answers to numConv, the
// way the captured requests dispatch.
func TestDetailURLCarriesTheCode(t *testing.T) {
	c := NewWithClient(DefaultBase, nil)
	want := DefaultBase + DetailPath + "?numConv=948274&vpd=GE"
	if got := c.detailURL("948274"); got != want {
		t.Errorf("detailURL %q, want %q", got, want)
	}
}
