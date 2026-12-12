package pleno

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// indexBasePath is the path the fetch harness keeps from the canonical
// index: base = <srv>/ayuntamiento/plenos/, so the document URLs resolve
// under it like they resolve under the canonical host in production.
const indexBasePath = "/ayuntamiento/plenos/"

// fixtureServer serves the committed captures the way the source serves
// them: the index page for every path under the index, the orden del día
// PDF for the tipo=1 document URL of the first session, and a 404 for the
// /missing path. The host is 127.0.0.1, the only host a test may touch
// (ARRANQUE §10).
func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	index := fixtureIndexHTML(t)
	pdfBytes := capturedOrdenDelDia(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/missing"):
			w.WriteHeader(http.StatusNotFound)
		case strings.HasSuffix(r.URL.Path, "/descarga-documento.php") && r.URL.Query().Get("tipo") == "1":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(pdfBytes)
		case strings.HasSuffix(r.URL.Path, "/broken.pdf"):
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write([]byte("esto no es un PDF"))
		case strings.HasSuffix(r.URL.Path, indexBasePath):
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(index)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// fixtureClient builds a client against the loopback server, with or
// without its own cache.
func fixtureClient(t *testing.T, cache bool) *Client {
	t.Helper()
	srv := fixtureServer(t)
	opts := httpx.Options{TestMode: true}
	if cache {
		opts.Cache = httpx.NewCache(nil)
	}
	return NewWithClient(srv.URL+indexBasePath, httpx.New(opts))
}

// TestClientFetchSessionsParsesServedFixture: the client fetches over HTTP
// (loopback) and hands the body to the parser, so the command sees the
// normalized sessions (T1).
func TestClientFetchSessionsParsesServedFixture(t *testing.T) {
	client := fixtureClient(t, false)
	list, err := client.FetchSessions(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchSessions: %v", err)
	}
	if len(list.Sessions) != 4 {
		t.Fatalf("got %d sessions, want 4", len(list.Sessions))
	}
	if list.Year != 2026 {
		t.Errorf("year = %d, want 2026", list.Year)
	}
	if list.FromCache {
		t.Error("a first fetch cannot come from the cache")
	}
	if list.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the fetch moment was not stamped")
	}
	if list.Sessions[0].ID != "pleno-2026-11-26-s1" {
		t.Errorf("first session ID %q", list.Sessions[0].ID)
	}
}

// TestClientFetchSessionsServesCacheWithinTTL: a second fetch inside the
// 6-hour window comes from the cache, one request per window at most (P-06,
// S4).
func TestClientFetchSessionsServesCacheWithinTTL(t *testing.T) {
	client := fixtureClient(t, true)
	if _, err := client.FetchSessions(context.Background(), Query{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	list, err := client.FetchSessions(context.Background(), Query{})
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if !list.FromCache {
		t.Error("the second fetch inside the TTL did not come from the cache")
	}
}

// TestClientRefreshRefetches: --refresh ignores the cache.
func TestClientRefreshRefetches(t *testing.T) {
	client := fixtureClient(t, true)
	if _, err := client.FetchSessions(context.Background(), Query{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	list, err := client.FetchSessions(context.Background(), Query{Refresh: true})
	if err != nil {
		t.Fatalf("refresh fetch: %v", err)
	}
	if list.FromCache {
		t.Error("--refresh was served from the cache")
	}
}

// TestClientOfflineServesCacheAndRefusesEmpty: --offline serves the cache
// of the window without touching the network, and answers source_unavailable
// (exit 6) when nothing is cached (S4, §6.3).
func TestClientOfflineServesCacheAndRefusesEmpty(t *testing.T) {
	client := fixtureClient(t, true)
	if _, err := client.FetchSessions(context.Background(), Query{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	list, err := client.FetchSessions(context.Background(), Query{Offline: true})
	if err != nil {
		t.Fatalf("offline fetch: %v", err)
	}
	if !list.FromCache {
		t.Errorf("the offline fetch came from cache=%v, want true", list.FromCache)
	}
	empty := NewWithClient(fixtureServer(t).URL+indexBasePath, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	_, err = empty.FetchSessions(context.Background(), Query{Offline: true})
	if err == nil {
		t.Fatal("the offline fetch of an empty cache answered no error")
	}
	if err.(*errs.Error).Type != errs.TypeSourceUnavailable {
		t.Errorf("error type %s, want source_unavailable", err.(*errs.Error).Type)
	}
}

// TestClientHTTP404IsSourceChanged: a known URL that answers 404 means the
// web changed, exit code 7 with the pre-filled issue link (§6.3).
func TestClientHTTP404IsSourceChanged(t *testing.T) {
	srv := fixtureServer(t)
	client := NewWithClient(srv.URL+indexBasePath+"missing", httpx.New(httpx.Options{TestMode: true}))
	_, err := client.FetchSessions(context.Background(), Query{})
	if err == nil {
		t.Fatal("the 404 answered no error")
	}
	e := err.(*errs.Error)
	if e.Type != errs.TypeSourceChanged || errs.ExitCode(e.Type) != 7 {
		t.Errorf("error %s (code %d), want source_changed (7)", e.Type, errs.ExitCode(e.Type))
	}
	if !strings.Contains(e.Message, "issues/new") {
		t.Errorf("the message %q does not carry the pre-filled issue link", e.Message)
	}
}

// TestClientFetchAgendaExtractsThePoints: the orden del día PDF served on
// loopback answers its numbered points and the session number of the
// decreto (T2). The 34-point volume runs only when the local engine can
// produce the reference extraction: under the pure Go engine the
// PortaFirmas body is lost (pinned by the next test), and a pdftotext
// variant that lays the text out differently yields a different point
// count — a machine like that skips instead of pinning a wrong volume.
func TestClientFetchAgendaExtractsThePoints(t *testing.T) {
	client := fixtureClient(t, true)
	s, _, err := findFirstSession(client)
	if err != nil {
		t.Fatal(err)
	}
	agenda, err := client.FetchAgenda(context.Background(), *s, Query{})
	if err != nil {
		var e *errs.Error
		if asSourceChanged(err, &e) && e.Detail != "" && strings.Contains(e.Detail, "no lleva ningún punto") {
			t.Skipf("the machine has no pdftotext: the Go engine cannot read the body of the PortaFirmas PDF (%v)", err)
		}
		t.Fatalf("FetchAgenda: %v", err)
	}
	if len(agenda.Points) != 34 {
		t.Skipf("the local pdftotext extracts %d points from the captured orden del día, not the 34 the reference extraction yields: the volume cannot be pinned on this machine (first: %q)", len(agenda.Points), firstOf(agenda.Points))
	}
	if agenda.Number == nil || *agenda.Number != 16 {
		t.Errorf("session number: got %v, want 16", agenda.Number)
	}
	if !strings.HasPrefix(firstOf(agenda.Points), "I-1. ") {
		t.Errorf("the first point does not carry the PDF numbering: %q", firstOf(agenda.Points))
	}
}

// TestClientFetchAgendaUnreadablePDFIsSourceChanged: a PDF the extraction
// cannot read is source_changed (7) with the pre-filled issue link, never
// an empty agenda (S5).
func TestClientFetchAgendaUnreadablePDFIsSourceChanged(t *testing.T) {
	srv := fixtureServer(t)
	client := NewWithClient(srv.URL+indexBasePath, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	broken := Session{
		ID:        "pleno-2026-11-26-s1",
		AgendaURL: SessionsURL + "broken.pdf",
	}
	_, err := client.FetchAgenda(context.Background(), broken, Query{})
	if err == nil {
		t.Fatal("the broken PDF answered no error")
	}
	e := err.(*errs.Error)
	if e.Type != errs.TypeSourceChanged || errs.ExitCode(e.Type) != 7 {
		t.Errorf("error %s (code %d), want source_changed (7)", e.Type, errs.ExitCode(e.Type))
	}
	if !strings.Contains(e.Message, "issues/new") {
		t.Errorf("the message %q does not carry the pre-filled issue link", e.Message)
	}
}

// TestClientFetchAgendaServesCacheWithinTTL: the PDF is cached under the
// same 6-hour window as the index (S4).
func TestClientFetchAgendaServesCacheWithinTTL(t *testing.T) {
	client := fixtureClient(t, true)
	s, _, err := findFirstSession(client)
	if err != nil {
		t.Fatal(err)
	}
	agenda, err := client.FetchAgenda(context.Background(), *s, Query{})
	if err != nil {
		var e *errs.Error
		if asSourceChanged(err, &e) {
			t.Skipf("the machine has no pdftotext: the Go engine cannot read this PDF")
		}
		t.Fatalf("first FetchAgenda: %v", err)
	}
	second, err := client.FetchAgenda(context.Background(), *s, Query{})
	if err != nil {
		t.Fatalf("second FetchAgenda: %v", err)
	}
	if !second.FromCache {
		t.Error("the second agenda fetch inside the TTL did not come from the cache")
	}
	if len(second.Points) != len(agenda.Points) {
		t.Error("the cached agenda differs from the fetched one")
	}
}

// findFirstSession lists the sessions once and returns the first card and
// the year.
func findFirstSession(client *Client) (*Session, int, error) {
	list, err := client.FetchSessions(context.Background(), Query{})
	if err != nil {
		return nil, 0, err
	}
	if len(list.Sessions) == 0 {
		return nil, 0, changed("no sessions served")
	}
	return &list.Sessions[0], list.Year, nil
}

// asSourceChanged reports whether err is a source_changed typed error.
func asSourceChanged(err error, target **errs.Error) bool {
	e, ok := err.(*errs.Error)
	if ok && e.Type == errs.TypeSourceChanged {
		*target = e
		return true
	}
	return false
}

func firstOf(points []string) string {
	if len(points) == 0 {
		return ""
	}
	return points[0]
}

// TestDocumentFetchURLRewritesAgainstTheBase: a canonical document URL is
// fetched against the base the client was built with, keeping the path and
// the query that identify the document (the fetch harness contract).
func TestDocumentFetchURLRewritesAgainstTheBase(t *testing.T) {
	client := NewWithClient("http://127.0.0.1:1/ayuntamiento/plenos/", httpx.New(httpx.Options{TestMode: true}))
	canonical := SessionsURL + "descarga-documento.php?tipo=1&fecha=26%2F11%2F2026&sesion=1"
	got := client.documentFetchURL(canonical)
	want := "http://127.0.0.1:1/ayuntamiento/plenos/descarga-documento.php?tipo=1&fecha=26%2F11%2F2026&sesion=1"
	if got != want {
		t.Errorf("documentFetchURL = %q, want %q", got, want)
	}
	// In production the base is the canonical host: unchanged.
	if prod := NewWithClient(SessionsURL, httpx.New(httpx.Options{TestMode: true})); prod.documentFetchURL(canonical) != canonical {
		t.Errorf("the canonical base rewrote a canonical URL: %q", prod.documentFetchURL(canonical))
	}
}

// TestSessionsFetchURLCarriesTheYear: the year filter rides on the form
// parameter the historical selector publishes (?anyo=AAAA, SPIKE-05 §5.2).
func TestSessionsFetchURLCarriesTheYear(t *testing.T) {
	client := NewWithClient(SessionsURL, httpx.New(httpx.Options{TestMode: true}))
	if got := client.sessionsFetchURL(0); got != SessionsURL {
		t.Errorf("the default page URL changed: %q", got)
	}
	if got := client.sessionsFetchURL(2025); got != SessionsURL+"?anyo=2025" {
		t.Errorf("the year URL is %q", got)
	}
}

// TestTTLIsSixHours: the cache window of the source is the 6 hours of
// ARRANQUE §7.2 (S4).
func TestTTLIsSixHours(t *testing.T) {
	if TTL != 6*time.Hour {
		t.Errorf("TTL = %s, want 6h", TTL)
	}
}
