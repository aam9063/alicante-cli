package tramites

import (
	"context"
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

// recordingServer serves fixed bodies for every path and records each request
// path it receives, so a test can prove exactly what was asked of it.
type recordingServer struct {
	srv    *httptest.Server
	mu     sync.Mutex
	paths  []string
	bodies map[string][]byte
	status map[string]int
}

func newRecordingServer(t *testing.T, bodies map[string][]byte, status map[string]int) *recordingServer {
	t.Helper()
	r := &recordingServer{bodies: bodies, status: status}
	r.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.mu.Lock()
		r.paths = append(r.paths, req.URL.Path)
		body, ok := r.bodies[req.URL.Path]
		st, sok := r.status[req.URL.Path]
		r.mu.Unlock()
		if !ok {
			if sok && st != 0 {
				w.WriteHeader(st)
				return
			}
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(r.srv.Close)
	return r
}

func (r *recordingServer) received() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.paths...)
}

// tramitesServers builds the two loopback servers the vertical slice needs:
// one for the catalog of the sede and one for the fichas of the portal
// (ARRANQUE §10: tests serve the committed captures, no network).
func tramitesServers(t *testing.T) (*recordingServer, *recordingServer) {
	t.Helper()
	catalog, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", "servicios.html"))
	if err != nil {
		t.Fatalf("reading the catalog capture: %v", err)
	}
	sheet, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", "ficha-tramite-empadronamiento.html"))
	if err != nil {
		t.Fatalf("reading the sheet capture: %v", err)
	}
	catSrv := newRecordingServer(t, map[string][]byte{"/": catalog}, nil)
	portalSrv := newRecordingServer(t, map[string][]byte{"/es/node/1793": sheet}, nil)
	return catSrv, portalSrv
}

// TestClientCatalogFetchesAndCaches: one polite fetch serves the second call
// inside the TTL window (P-06), and the entries arrive grouped by epigrafe.
func TestClientCatalogFetchesAndCaches(t *testing.T) {
	catSrv, _ := tramitesServers(t)
	c := NewClient(catSrv.srv.URL, catSrv.srv.URL, "test")
	ctx := context.Background()
	first, err := c.Catalog(ctx, Query{})
	if err != nil {
		t.Fatalf("first Catalog: %v", err)
	}
	if len(first.Entries) != 17 {
		t.Errorf("first fetch carried %d entries, want 17", len(first.Entries))
	}
	if first.URL != CatalogURL {
		t.Errorf("catalog url %q, want the canonical %q for attribution (P-05)", first.URL, CatalogURL)
	}
	second, err := c.Catalog(ctx, Query{})
	if err != nil {
		t.Fatalf("second Catalog: %v", err)
	}
	if !second.FromCache {
		t.Error("the second call within the TTL must come from the in-process cache (P-06)")
	}
	if got := catSrv.received(); len(got) != 1 {
		t.Errorf("the catalog was hit %d times, want 1: %v", len(got), got)
	}
}

// TestClientSheetFetchesTheFicha: show asks the portal for the node of the
// entry and reads the Drupal sheet.
func TestClientSheetFetchesTheFicha(t *testing.T) {
	_, portalSrv := tramitesServers(t)
	c := NewClient(portalSrv.srv.URL, portalSrv.srv.URL, "test")
	entry := Entry{ID: "1793", Title: "Altas y modificaciones en el Padrón Municipal de Habitantes", Area: "Padrón de habitantes", URL: "https://www.alicante.es/es/node/1793"}
	sheet, err := c.Sheet(context.Background(), entry, Query{})
	if err != nil {
		t.Fatalf("Sheet: %v", err)
	}
	if sheet.Title != "Altas y cambios de domicilio en el Padrón Municipal de Habitantes" {
		t.Errorf("sheet title %q", sheet.Title)
	}
	if got := portalSrv.received(); len(got) != 1 || got[0] != "/es/node/1793" {
		t.Errorf("the portal saw %v, want exactly one request for /es/node/1793", got)
	}
}

// TestClientFourZeroFourIsSourceChanged: a known URL answering 404 means the
// web changed its shape (§6.3, code 7), never a silent empty result.
func TestClientFourZeroFourIsSourceChanged(t *testing.T) {
	dead := newRecordingServer(t, nil, map[string]int{"/": http.StatusNotFound, "/es/node/1793": http.StatusNotFound})
	c := NewClient(dead.srv.URL, dead.srv.URL, "test")
	_, err := c.Catalog(context.Background(), Query{})
	if !errors.As(err, new(*errs.Error)) {
		t.Fatalf("Catalog: %v is not a typed error", err)
	}
	var e *errs.Error
	_ = errors.As(err, &e)
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("catalog 404: error type %q, want source_changed", e.Type)
	}
	_, err = c.Sheet(context.Background(), Entry{ID: "1793"}, Query{})
	if !errors.As(err, new(*errs.Error)) {
		t.Fatalf("Sheet: %v is not a typed error", err)
	}
	_ = errors.As(err, &e)
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("sheet 404: error type %q, want source_changed", e.Type)
	}
}

// TestTTLIsTheCatalogDayWindow pins the cache window the feature map
// documents for this source: 24 hours.
func TestTTLIsTheCatalogDayWindow(t *testing.T) {
	if TTL != 24*time.Hour {
		t.Errorf("TTL %v, want 24h (docs/feature-map.md: caché 24 h)", TTL)
	}
}

// TestNoRequestEverGoesToTheTramitador is the T6 rule as an executable proof:
// the vertical slice asks the source package for the catalog and the ficha,
// and nothing else. Every request the loopback servers see is one of those
// two, and the httpx test-mode guard would refuse any fetch of the real
// tramitador host before a socket is opened. The code classifies tramitador
// links to build the handoff (host equality in parse.go); it never opens one:
// the identification and the signature belong to the person (P-10, L3).
func TestNoRequestEverGoesToTheTramitador(t *testing.T) {
	catSrv, portalSrv := tramitesServers(t)
	c := NewClient(catSrv.srv.URL, portalSrv.srv.URL, "test")
	ctx := context.Background()
	if _, err := c.Catalog(ctx, Query{}); err != nil {
		t.Fatalf("Catalog: %v", err)
	}
	entry := Entry{ID: "1793", URL: "https://www.alicante.es/es/node/1793"}
	if _, err := c.Sheet(ctx, entry, Query{}); err != nil {
		t.Fatalf("Sheet: %v", err)
	}
	for _, path := range catSrv.received() {
		if path != "/" {
			t.Errorf("unexpected request to the catalog host: %s", path)
		}
	}
	for _, path := range portalSrv.received() {
		if path != "/es/node/1793" {
			t.Errorf("unexpected request to the portal host: %s", path)
		}
	}

	// The guard itself: in tests, any dial to the real tramitador host is
	// refused before it happens (httpx test mode, ARRANQUE §10). If any code
	// path of this slice ever tried to open the tramitador, the suite would
	// fail here instead of touching the third party.
	hc := httpx.New(httpx.Options{Version: "test"})
	_, err := hc.Fetch(ctx, httpx.Request{Source: "guard", URL: "https://bpm.alicante.es/OAC/TramitadorExt.jsp?texpcod=ES03"})
	if !errors.As(err, new(*httpx.Error)) {
		t.Fatalf("the guard let a request to the tramitador through: %v", err)
	}
	var hxErr *httpx.Error
	_ = errors.As(err, &hxErr)
	if hxErr.Type != httpx.ErrTypeTestRefused {
		t.Errorf("guard error type %q, want test_refused", hxErr.Type)
	}
}

// TestClientSheetOutsideEntryIsNotFetched is the L3 rule for the entries the
// catalog gives directly: a row whose id is not a node id and whose link does
// not live inside the hosts this client reads (the tramitador row of
// Urbanismo) is never fetched. Sheet returns what the catalog already gives
// — its title, its link and its tramitador class — and the servers of the
// test see zero requests for the ficha.
func TestClientSheetOutsideEntryIsNotFetched(t *testing.T) {
	catSrv, portalSrv := tramitesServers(t)
	c := NewClient(catSrv.srv.URL, portalSrv.srv.URL, "test")
	ctx := context.Background()
	cat, err := c.Catalog(ctx, Query{})
	if err != nil {
		t.Fatalf("Catalog: %v", err)
	}
	var urb Entry
	for _, e := range cat.Entries {
		if e.Tramitador {
			urb = e
			break
		}
	}
	if urb.ID == "" || urb.URL == "" {
		t.Fatal("the catalog capture carries no tramitador entry")
	}
	sheet, err := c.Sheet(ctx, urb, Query{})
	if err != nil {
		var e *errs.Error
		if errors.As(err, &e) {
			t.Fatalf("Sheet of the tramitador entry: %v (detail: %s)", err, e.Detail)
		}
		t.Fatalf("Sheet of the tramitador entry: %v", err)
	}
	if sheet.Title != urb.Title {
		t.Errorf("sheet title %q, want the title of the catalog row %q", sheet.Title, urb.Title)
	}
	if sheet.URL != urb.URL {
		t.Errorf("sheet url %q, want the link of the catalog row %q", sheet.URL, urb.URL)
	}
	if sheet.OnlineURL == nil || *sheet.OnlineURL != urb.URL {
		t.Errorf("sheet online url %v, want the link of the catalog row", sheet.OnlineURL)
	}
	if !sheet.Tramitador {
		t.Error("the tramitador row must come back classified as tramitador")
	}
	if got := portalSrv.received(); len(got) != 0 {
		t.Errorf("the ficha of a row outside the portal was fetched: the servers saw %v", got)
	}
	if got := catSrv.received(); len(got) != 1 {
		t.Errorf("the catalog was hit %d times, want only the lookup itself: %v", len(got), got)
	}
}

// TestClientSheetRedirectToTheTramitadorIsRefused is the L3 rule for the
// redirects: a ficha answering 301 towards the tramitador host fails with the
// typed outside_sede error (exit code 2) and opens no socket to it. The
// loopback server records the hits: exactly one, the ficha request itself.
func TestClientSheetRedirectToTheTramitadorIsRefused(t *testing.T) {
	var mu sync.Mutex
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		if req.URL.Path == "/es/node/1793" {
			http.Redirect(w, req, "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES03&useClave=true", http.StatusMovedPermanently)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, srv.URL, "test")
	_, err := c.Sheet(context.Background(), Entry{ID: "1793"}, Query{})
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("Sheet: %v is not a typed error", err)
	}
	if e.Type != errs.TypeOutsideSede {
		t.Errorf("error type %q, want outside_sede: the redirect hop towards the tramitador was followed instead of refused (detail: %s)", e.Type, e.Detail)
	}
	if errs.ExitCode(e.Type) != 2 {
		t.Errorf("exit code %d, want 2 (outside_sede, ARRANQUE §6.3)", errs.ExitCode(e.Type))
	}
	if e != nil {
		t.Logf("typed error: %v (detail: %s)", e, e.Detail)
	}
	mu.Lock()
	defer mu.Unlock()
	if hits != 1 {
		t.Errorf("the loopback server saw %d requests, want 1 (the ficha; the refused hop opens no socket)", hits)
	}
}

// TestNoCodeNamesTheTramitadorPages is the static half of T6: no non-test
// source file of this package or of internal/app mentions the tramitador
// pages (TramitadorExt, SegExpStandalone), and the only tramitador host in
// code is the classification constant of parse.go, which compares, never
// opens. The tramitador address exists in the output as data parsed from the
// captures, never as a URL the program builds or visits.
func TestNoCodeNamesTheTramitadorPages(t *testing.T) {
	forbidden := []string{"TramitadorExt", "SegExpStandalone", "OAC/"}
	roots := []string{".", filepath.Join("..", "..", "app")}
	for _, root := range roots {
		files, err := filepath.Glob(filepath.Join(root, "*.go"))
		if err != nil {
			t.Fatalf("listing %s: %v", root, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			body, err := os.ReadFile(f)
			if err != nil {
				t.Fatalf("reading %s: %v", f, err)
			}
			for _, needle := range forbidden {
				if strings.Contains(string(body), needle) {
					t.Errorf("%s mentions %q: the code must never name, build or open a tramitador page", f, needle)
				}
			}
			if strings.Contains(string(body), "bpm.alicante.es") && filepath.Base(f) != "parse.go" && filepath.Base(f) != "doc.go" {
				t.Errorf("%s names the tramitador host outside the classification of parse.go", f)
			}
		}
	}
}
