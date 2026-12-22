package boe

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

// catalogRequests and sumarioRequests count the requests the fixture server
// served, split by the path each one asked, so the tests observe the one
// request per window politeness (P-06).
type countingServer struct {
	url           string
	sumario       atomic.Int64
	catalog       atomic.Int64
	sumarioBody   []byte
	sumarioStatus int
	catalogBody   []byte
	catalogStatus int
}

// newCountingServer serves the committed captures over 127.0.0.1: the only
// host a test may touch (ARRANQUE §10). The paths follow the documented
// endpoints; anything else answers 404.
func newCountingServer(t *testing.T) *countingServer {
	t.Helper()
	s := &countingServer{
		sumarioBody:   rawSumarioFixture(t),
		sumarioStatus: http.StatusOK,
		catalogBody:   departamentosFixture(t),
		catalogStatus: http.StatusOK,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/datosabiertos/api/datos-auxiliares/departamentos", func(w http.ResponseWriter, _ *http.Request) {
		s.catalog.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(s.catalogStatus)
		_, _ = w.Write(s.catalogBody)
	})
	mux.HandleFunc("/datosabiertos/api/boe/sumario/", func(w http.ResponseWriter, _ *http.Request) {
		s.sumario.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(s.sumarioStatus)
		_, _ = w.Write(s.sumarioBody)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	s.url = srv.URL
	return s
}

// newTestClient builds a client pointed at the fixture server with a fresh
// in-process cache.
func newTestClient(srv *countingServer) *Client {
	return NewWithClient(srv.url, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil), Sleep: func(context.Context, time.Duration) error { return nil }}))
}

// TestAnnouncementsReadsCaptureAndCatalogue: one polite day walk answers the
// day's catalogue-gated announcements of the Ayuntamiento.
func TestAnnouncementsReadsCaptureAndCatalogue(t *testing.T) {
	srv := newCountingServer(t)
	client := newTestClient(srv)
	day, err := client.Announcements(context.Background(), "20261014", Query{})
	if err != nil {
		t.Fatalf("Announcements: %v", err)
	}
	if day.Date != "20261014" {
		t.Errorf("Date %q, want 20261014", day.Date)
	}
	if day.Number != "255" {
		t.Errorf("Number %q, want 255", day.Number)
	}
	if day.Total != 128 {
		t.Errorf("Total %d, want 128", day.Total)
	}
	if len(day.Items) != 1 || day.Items[0].ID != "BOE-A-2026-21368" {
		t.Fatalf("items %+v, want only BOE-A-2026-21368", day.Items)
	}
	if day.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the fetch moment was not stamped")
	}
	if day.FromCache {
		t.Error("a first fetch cannot come from the cache")
	}
}

// TestAnnouncementsCachesDayAndCatalogue: the second call inside the TTL
// window makes no request at all — the day and the catalogue come from the
// in-process cache (P-06, S7: nothing persists beyond the process).
func TestAnnouncementsCachesDayAndCatalogue(t *testing.T) {
	srv := newCountingServer(t)
	client := newTestClient(srv)
	if _, err := client.Announcements(context.Background(), "20261014", Query{}); err != nil {
		t.Fatalf("first Announcements: %v", err)
	}
	day, err := client.Announcements(context.Background(), "20261014", Query{})
	if err != nil {
		t.Fatalf("second Announcements: %v", err)
	}
	if !day.FromCache {
		t.Error("the second fetch did not come from the cache")
	}
	if got := srv.sumario.Load(); got != 1 {
		t.Errorf("sumario requests %d, want 1", got)
	}
	if got := srv.catalog.Load(); got != 1 {
		t.Errorf("catalogue requests %d, want 1", got)
	}
}

// TestAnnouncementsRefreshRefetches: --refresh ignores the cache for both
// the day and the catalogue.
func TestAnnouncementsRefreshRefetches(t *testing.T) {
	srv := newCountingServer(t)
	client := newTestClient(srv)
	if _, err := client.Announcements(context.Background(), "20261014", Query{}); err != nil {
		t.Fatalf("first Announcements: %v", err)
	}
	if _, err := client.Announcements(context.Background(), "20261014", Query{Refresh: true}); err != nil {
		t.Fatalf("refreshed Announcements: %v", err)
	}
	if got := srv.sumario.Load(); got != 2 {
		t.Errorf("sumario requests %d, want 2", got)
	}
	if got := srv.catalog.Load(); got != 2 {
		t.Errorf("catalogue requests %d, want 2", got)
	}
}

// TestAnnouncementsOfflineWithoutCache: with nothing cached, --offline
// answers source_unavailable (exit 6), never the network.
func TestAnnouncementsOfflineWithoutCache(t *testing.T) {
	srv := newCountingServer(t)
	client := newTestClient(srv)
	_, err := client.Announcements(context.Background(), "20261014", Query{Offline: true})
	if err == nil {
		t.Fatal("offline without cache answered without error")
	}
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeSourceUnavailable {
		t.Fatalf("error type %v, want source_unavailable", err)
	}
}

// TestAnnouncementsDayDownIsUpstreamUnavailable: a 5xx from the API classifies
// as upstream_unavailable (exit 5, S11).
func TestAnnouncementsDayDownIsUpstreamUnavailable(t *testing.T) {
	srv := newCountingServer(t)
	srv.sumarioStatus = http.StatusInternalServerError
	client := newTestClient(srv)
	_, err := client.Announcements(context.Background(), "20261014", Query{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("error type %v, want upstream_unavailable", err)
	}
}

// TestAnnouncementsUnknownDayIsSourceChanged: a 404 without the documented
// body means the API no longer answers as documented: source_changed with
// the pre-filled issue link (exit 7, S11).
func TestAnnouncementsUnknownDayIsSourceChanged(t *testing.T) {
	srv := newCountingServer(t)
	srv.sumarioStatus = http.StatusNotFound
	client := newTestClient(srv)
	_, err := client.Announcements(context.Background(), "20261014", Query{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error type %v, want source_changed", err)
	}
	if !strings.Contains(e.Message, "issues/new") {
		t.Errorf("message %q does not carry the pre-filled issue link", e.Message)
	}
}

// boeNotFoundFixture reads one captured 404 answer of the API.
func boeNotFoundFixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "publicaciones", "boe", name))
	if err != nil {
		t.Fatalf("reading the capture: %v", err)
	}
	return body
}

// TestAnnouncementsDayWithoutSumario: a day without BOE (a Sunday) answers a
// 404 whose body says the requested information does not exist. It is a day
// without publication, never a changed source (PUB-07).
func TestAnnouncementsDayWithoutSumario(t *testing.T) {
	srv := newCountingServer(t)
	srv.sumarioStatus = http.StatusNotFound
	srv.sumarioBody = boeNotFoundFixture(t, "sumario20261220.404.xml")
	day, err := newTestClient(srv).Announcements(context.Background(), "20261220", Query{})
	if err != nil {
		t.Fatalf("a day without BOE failed: %v", err)
	}
	if !day.NoPublication {
		t.Error("NoPublication = false, want true for a day without sumario")
	}
	if len(day.Items) != 0 || day.Total != 0 {
		t.Errorf("a day without sumario carries %d items of %d", len(day.Items), day.Total)
	}
	if day.Date != "20261220" {
		t.Errorf("Date = %q, want the day asked", day.Date)
	}
	if day.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the answer lost the stamp of its fetch (P-08)")
	}
}

// TestAnnouncementsOtherNotFoundIsSourceChanged: only the documented body is
// a day without sumario; every other 404 is a route that changed (exit 7).
func TestAnnouncementsOtherNotFoundIsSourceChanged(t *testing.T) {
	missing := string(boeNotFoundFixture(t, "sumario20261220.404.xml"))
	bodies := map[string]string{
		"unknown operation":  string(boeNotFoundFixture(t, "operacion-inexistente.404.xml")),
		"html page":          "<html><body>La información solicitada no existe</body></html>",
		"empty body":         "",
		"other status code":  strings.Replace(missing, "<code>404</code>", "<code>400</code>", 1),
		"carries some data":  strings.Replace(missing, "<data/>", "<data><sumario/></data>", 1),
		"truncated document": missing[:len(missing)/2],
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			srv := newCountingServer(t)
			srv.sumarioStatus = http.StatusNotFound
			srv.sumarioBody = []byte(body)
			_, err := newTestClient(srv).Announcements(context.Background(), "20261220", Query{})
			e, ok := err.(*errs.Error)
			if !ok || e.Type != errs.TypeSourceChanged {
				t.Fatalf("error %v, want source_changed", err)
			}
		})
	}
}

// TestAnnouncementsCatalogueDown: the catalogue is part of the emisor
// criterion (S5), so its failure fails the day with the API's own error.
func TestAnnouncementsCatalogueDown(t *testing.T) {
	srv := newCountingServer(t)
	srv.catalogStatus = http.StatusInternalServerError
	client := newTestClient(srv)
	_, err := client.Announcements(context.Background(), "20261014", Query{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("error type %v, want upstream_unavailable", err)
	}
}

// TestAnnouncementsCatalogueShapeChanged: a catalogue that stopped answering
// as documented is a shape change (exit 7).
func TestAnnouncementsCatalogueShapeChanged(t *testing.T) {
	srv := newCountingServer(t)
	srv.catalogBody = []byte(`<html>not json</html>`)
	client := newTestClient(srv)
	_, err := client.Announcements(context.Background(), "20261014", Query{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error type %v, want source_changed", err)
	}
}

// TestAnnouncementsRejectsMalformedDate: the day argument is the AAAAMMDD of
// the API; anything else never reaches the wire.
func TestAnnouncementsRejectsMalformedDate(t *testing.T) {
	srv := newCountingServer(t)
	client := newTestClient(srv)
	if _, err := client.Announcements(context.Background(), "2026-10-14", Query{}); err == nil {
		t.Fatal("a dotted date reached the source")
	} else if e, ok := err.(*errs.Error); !ok || e.Type != errs.TypeUsage {
		t.Fatalf("error type %v, want usage", err)
	}
}

// TestSourceURL pins the canonical identity the attribution and the legal
// row name (P-05).
func TestSourceURL(t *testing.T) {
	srv := newCountingServer(t)
	client := newTestClient(srv)
	if got := client.SourceURL(); got != SumarioURL {
		t.Errorf("SourceURL %q, want %q", got, SumarioURL)
	}
}

// TestTTLsDocumented pins the cache windows the feature map documents: the
// sumario follows ARRANQUE §7.2 (boletines, 6 h) and the catalogue is a
// stable auxiliary table (24 h), both inside the process (S7).
func TestTTLsDocumented(t *testing.T) {
	if TTL != 6*time.Hour {
		t.Errorf("TTL = %v, want 6h", TTL)
	}
	if catalogTTL != 24*time.Hour {
		t.Errorf("catalogTTL = %v, want 24h", catalogTTL)
	}
}

// The captures the tests need exist where the docs say (guard against a
// silent path break).
func TestCapturesPresent(t *testing.T) {
	for _, name := range []string{"sumario20261014.raw.json", "sumario20261014.json", "sumario20261014.xml", "departamentos.json", "api.txt", "aviso_legal.txt", "robots.txt", "sumario20261208.json", "sumario20261209.json"} {
		if _, err := os.Stat(filepath.Join("..", "..", "..", "testdata", "publicaciones", "boe", name)); err != nil {
			t.Errorf("capture %s is missing: %v", name, err)
		}
	}
}

// TestClientAsksTheAPIForJSON: the open-data API negotiates the representation
// with the request, and what it answers without accepting JSON is not settled
// by the captures of SPIKE-05. The client asks for it, and a server that only
// answers JSON proves the header arrives.
func TestClientAsksTheAPIForJSON(t *testing.T) {
	var asked string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.Header.Get("Accept")
		if asked != "application/json" {
			w.WriteHeader(http.StatusNotAcceptable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		body := committedSumario(t)
		if strings.Contains(r.URL.Path, "departamentos") {
			body = committedCatalog(t)
		}
		w.Write(body)
	}))
	defer srv.Close()
	c := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil), Sleep: func(context.Context, time.Duration) error { return nil }}))
	if _, err := c.Announcements(context.Background(), "20261014", Query{}); err != nil {
		t.Fatalf("Announcements without asking for JSON: %v (server saw Accept %q)", err, asked)
	}
}

// committedSumario is the committed capture of the API: the only raw sumario the
// repository has (SPIKE-05, 2026-10-14).
// committedCatalog is the catalogue the API itself serves (SPIKE-05).
func committedCatalog(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "publicaciones", "boe", "departamentos.json"))
	if err != nil {
		t.Fatalf("reading the departamentos capture: %v", err)
	}
	return body
}

func committedSumario(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "publicaciones", "boe", "sumario20261014.raw.json"))
	if err != nil {
		t.Fatalf("reading the raw sumario capture: %v", err)
	}
	return body
}
