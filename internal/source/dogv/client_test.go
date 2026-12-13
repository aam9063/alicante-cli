package dogv

import (
	"context"
	"encoding/json"
	"errors"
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

// dayFixtureBytes loads the committed day capture (api_dogv_date.json, the
// same body api_latest.json answers for /dogv/latest).
func dayFixtureBytes(t *testing.T) []byte {
	t.Helper()
	return fixtureBytes(t, "api_dogv_date.json")
}

// withAlicante derives, from the committed capture, the same day with one
// disposition carrying the emisor the catalogue serves: the capture of
// 2026-12-10 carries no Ayuntamiento de Alicante announcement, so the
// positive case of the criterion exists only as this derived fixture (only
// the organismo field of the Patronato Municipal entry changes; every other
// byte stays the capture's).
func withAlicante(t *testing.T, body []byte) []byte {
	t.Helper()
	derived, err := deriveEmisor(body, "2026/36524", "Ayuntamiento de Alicante")
	if err != nil {
		t.Fatalf("deriving the fixture: %v", err)
	}
	return derived
}

// deriveEmisor re-marshals one day body with the organismo of the named
// codigoInsercion replaced: the only field the derived fixture changes.
func deriveEmisor(body []byte, codigoInsercion, organismo string) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, err
	}
	disposiciones, ok := doc["disposiciones"].([]any)
	if !ok {
		return nil, errors.New("the capture carries no disposiciones array")
	}
	found := false
	for _, e := range disposiciones {
		d, ok := e.(map[string]any)
		if !ok {
			continue
		}
		if d["codigoInsercion"] == codigoInsercion {
			d["organismo"] = organismo
			found = true
		}
	}
	if !found {
		return nil, errors.New("codigoInsercion not found in the capture")
	}
	return json.Marshal(doc)
}

// countingServer serves the DOGV API shape over 127.0.0.1: the only host a
// test may dial (ARRANQUE §10). The day endpoint answers the body the test
// chooses for any date, and refuses any request whose query misses the
// documented parameters, so the tests observe the request the source sends.
type countingServer struct {
	url      string
	day      atomic.Int64
	dayBody  []byte
	dayState int
}

// newCountingServer serves the committed capture on every /dogv call.
func newCountingServer(t *testing.T, body []byte) *countingServer {
	t.Helper()
	s := &countingServer{dayBody: body, dayState: http.StatusOK}
	mux := http.NewServeMux()
	mux.HandleFunc("/dogv-portal/dogv", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("lang") != "es" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if d := r.URL.Query().Get("date"); d == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		s.day.Add(1)
		w.Header().Set("Content-Type", "application/json;charset=UTF-8")
		w.WriteHeader(s.dayState)
		_, _ = w.Write(s.dayBody)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	s.url = srv.URL
	return s
}

// newTestClient builds a client pointed at the fixture server with a fresh
// in-process cache and no sleeps between retries.
func newTestClient(srv *countingServer) *Client {
	return NewWithClient(srv.url, httpx.New(httpx.Options{
		TestMode: true,
		Cache:    httpx.NewCache(nil),
		Sleep:    func(context.Context, time.Duration) error { return nil },
	}))
}

// TestAnnouncementsReadsTheCapture: the committed day (2026-12-10) carries
// 62 dispositions and none of the Ayuntamiento de Alicante: the answer is
// the empty list with the day's counts, never an error (S5).
func TestAnnouncementsReadsTheCapture(t *testing.T) {
	srv := newCountingServer(t, dayFixtureBytes(t))
	client := newTestClient(srv)
	day, err := client.Announcements(context.Background(), "2026-12-10", Query{})
	if err != nil {
		t.Fatalf("Announcements: %v", err)
	}
	if day.Date != "2026-12-10" {
		t.Errorf("Date %q, want 2026-12-10", day.Date)
	}
	if day.Number != "10511" {
		t.Errorf("Number %q, want 10511", day.Number)
	}
	if day.Total != 62 {
		t.Errorf("Total %d, want 62", day.Total)
	}
	if len(day.Items) != 0 {
		t.Errorf("items %+v, want none: the capture day carries no Ayuntamiento announcement", day.Items)
	}
	if day.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the fetch moment was not stamped")
	}
	if day.FromCache {
		t.Error("a first fetch cannot come from the cache")
	}
}

// TestAnnouncementsAppliesTheCriterion: the derived day carries the
// catalogue's Ayuntamiento announcement and it is the only one that enters,
// with the served title byte for byte (S5, S6).
func TestAnnouncementsAppliesTheCriterion(t *testing.T) {
	srv := newCountingServer(t, withAlicante(t, dayFixtureBytes(t)))
	client := newTestClient(srv)
	day, err := client.Announcements(context.Background(), "2026-12-10", Query{})
	if err != nil {
		t.Fatalf("Announcements: %v", err)
	}
	if day.Total != 62 {
		t.Errorf("Total %d, want the 62 dispositions the day carried", day.Total)
	}
	if len(day.Items) != 1 || day.Items[0].ID != "2026/36524" {
		t.Fatalf("items %+v, want only 2026/36524", day.Items)
	}
	if !strings.Contains(day.Items[0].Title, "plaza de cocinero o cocinera") {
		t.Errorf("Title %q is not the served title", day.Items[0].Title)
	}
	if day.Items[0].Issuer != "Ayuntamiento de Alicante" {
		t.Errorf("Issuer %q, want the catalogue name", day.Items[0].Issuer)
	}
	if !strings.Contains(day.Items[0].URL, "signatura=2026/36524") {
		t.Errorf("URL %q, want the signatura page", day.Items[0].URL)
	}
}

// TestAnnouncementsSendsDateAndLang: the request the source sends is the one
// SPIKE-05 confirmed (§4.1): GET /dogv-portal/dogv?date=YYYY-MM-DD&lang=es.
// The fixture server refuses any other query, so a silent change fails here.
func TestAnnouncementsSendsDateAndLang(t *testing.T) {
	var seen string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.URL.RawQuery
		if r.URL.Query().Get("date") != "2026-12-10" || r.URL.Query().Get("lang") != "es" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(dayFixtureBytes(t))
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil), Sleep: func(context.Context, time.Duration) error { return nil }}))
	if _, err := client.Announcements(context.Background(), "2026-12-10", Query{}); err != nil {
		t.Fatalf("Announcements: %v (query %q)", err, seen)
	}
	if seen != "date=2026-12-10&lang=es" {
		t.Errorf("query %q, want date=2026-12-10&lang=es", seen)
	}
}

// TestAnnouncementsCachesTheDay: the second call inside the TTL window makes
// no request at all — the day comes from the in-process cache (P-06, S7:
// nothing persists beyond the process).
func TestAnnouncementsCachesTheDay(t *testing.T) {
	srv := newCountingServer(t, withAlicante(t, dayFixtureBytes(t)))
	client := newTestClient(srv)
	if _, err := client.Announcements(context.Background(), "2026-12-10", Query{}); err != nil {
		t.Fatalf("first Announcements: %v", err)
	}
	day, err := client.Announcements(context.Background(), "2026-12-10", Query{})
	if err != nil {
		t.Fatalf("second Announcements: %v", err)
	}
	if !day.FromCache {
		t.Error("the second fetch did not come from the cache")
	}
	if got := srv.day.Load(); got != 1 {
		t.Errorf("day requests %d, want 1", got)
	}
}

// TestAnnouncementsRefreshRefetches: --refresh ignores the cache.
func TestAnnouncementsRefreshRefetches(t *testing.T) {
	srv := newCountingServer(t, dayFixtureBytes(t))
	client := newTestClient(srv)
	if _, err := client.Announcements(context.Background(), "2026-12-10", Query{}); err != nil {
		t.Fatalf("first Announcements: %v", err)
	}
	if _, err := client.Announcements(context.Background(), "2026-12-10", Query{Refresh: true}); err != nil {
		t.Fatalf("refreshed Announcements: %v", err)
	}
	if got := srv.day.Load(); got != 2 {
		t.Errorf("day requests %d, want 2", got)
	}
}

// TestAnnouncementsOfflineWithoutCache: with nothing cached, --offline
// answers source_unavailable (exit 6), never the network.
func TestAnnouncementsOfflineWithoutCache(t *testing.T) {
	srv := newCountingServer(t, dayFixtureBytes(t))
	client := newTestClient(srv)
	_, err := client.Announcements(context.Background(), "2026-12-10", Query{Offline: true})
	if err == nil {
		t.Fatal("offline without cache answered without error")
	}
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeSourceUnavailable {
		t.Fatalf("error type %v, want source_unavailable", err)
	}
}

// TestAnnouncementsDownIsUpstreamUnavailable: a 5xx classifies as
// upstream_unavailable (exit 5, S11).
func TestAnnouncementsDownIsUpstreamUnavailable(t *testing.T) {
	srv := newCountingServer(t, dayFixtureBytes(t))
	srv.dayState = http.StatusInternalServerError
	client := newTestClient(srv)
	_, err := client.Announcements(context.Background(), "2026-12-10", Query{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("error type %v, want upstream_unavailable", err)
	}
}

// TestAnnouncementsUnknownDayIsSourceChanged: a non-2xx on the documented
// day endpoint means the API no longer answers as documented:
// source_changed with the pre-filled issue link (exit 7, S11).
func TestAnnouncementsUnknownDayIsSourceChanged(t *testing.T) {
	srv := newCountingServer(t, dayFixtureBytes(t))
	srv.dayState = http.StatusNotFound
	client := newTestClient(srv)
	_, err := client.Announcements(context.Background(), "2026-12-10", Query{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error type %v, want source_changed", err)
	}
	if !strings.Contains(e.Message, "issues/new") {
		t.Errorf("message %q does not carry the pre-filled issue link", e.Message)
	}
}

// TestAnnouncementsUnexpectedShapeIsSourceChanged: the flattened shapes the
// API does not serve stop with source_changed, exit 7.
func TestAnnouncementsUnexpectedShapeIsSourceChanged(t *testing.T) {
	srv := newCountingServer(t, []byte(`<html>no json</html>`))
	client := newTestClient(srv)
	_, err := client.Announcements(context.Background(), "2026-12-10", Query{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error type %v, want source_changed", err)
	}
}

// TestAnnouncementsRejectsMalformedDate: the day argument is the
// AAAA-MM-DD the documented endpoint takes; anything else never reaches the
// wire.
func TestAnnouncementsRejectsMalformedDate(t *testing.T) {
	srv := newCountingServer(t, dayFixtureBytes(t))
	client := newTestClient(srv)
	for _, bad := range []string{"20261210", "2026/12/10", "10-12-2026", "2026-13-01", ""} {
		if _, err := client.Announcements(context.Background(), bad, Query{}); err == nil {
			t.Errorf("date %q reached the source", bad)
		} else if e, ok := err.(*errs.Error); !ok || e.Type != errs.TypeUsage {
			t.Fatalf("date %q: error type %v, want usage", bad, err)
		}
	}
}

// TestSourceURLPinned pins the canonical identity the attribution and the
// legal row name (P-05).
func TestSourceURLPinned(t *testing.T) {
	srv := newCountingServer(t, dayFixtureBytes(t))
	client := newTestClient(srv)
	if got := client.SourceURL(); got != DayURL {
		t.Errorf("SourceURL %q, want %q", got, DayURL)
	}
}

// TestAnnouncementURLPinned pins the human page of one announcement: the
// signatura form of the ARRANQUE §2 row (S3).
func TestAnnouncementURLPinned(t *testing.T) {
	if got := AnnouncementURL("2026/38026"); got != "https://dogv.gva.es/es/resultat-dogv?signatura=2026/38026" {
		t.Errorf("AnnouncementURL %q, want the documented signatura page", got)
	}
}

// TestTTLDocumented pins the cache window the feature map documents: the
// DOGV follows ARRANQUE §7.2 (boletines, 6 h), inside the process (S7).
func TestTTLDocumented(t *testing.T) {
	if TTL != 6*time.Hour {
		t.Errorf("TTL = %v, want 6h", TTL)
	}
}

// TestEmisorPinnedToTheCatalogueCapture pins the emisor the catalogue of the
// API serves (S5): the committed capture api_organismos.json names
// «Ayuntamiento de Alicante» with id 8720; the criterion holds that exact
// name and nothing else.
func TestEmisorPinnedToTheCatalogueCapture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "publicaciones", "dogv", "api_organismos.json"))
	if err != nil {
		t.Fatalf("reading the catalogue capture: %v", err)
	}
	if !strings.Contains(string(body), `"Ayuntamiento de Alicante"`) || !strings.Contains(string(body), "8720") {
		t.Fatal("the catalogue capture no longer names the emisor this source filters by")
	}
	if emisorName != "Ayuntamiento de Alicante" {
		t.Errorf("emisorName %q, want the catalogue's name", emisorName)
	}
}

// TestAnnouncementsEmptyDayIsNotAChange pins PUB-06: on a day the DOGV does
// not publish (a weekend or a holiday) the API answers 200 with the whole
// document null. That is «no hay DOGV ese día», not a changed source, so the
// command must answer with the empty day instead of exit 7.
func TestAnnouncementsEmptyDayIsNotAChange(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "publicaciones", "dogv", "dia_vacio.json"))
	if err != nil {
		t.Fatalf("reading the empty-day capture: %v", err)
	}
	srv := newCountingServer(t, body)
	client := newTestClient(srv)
	day, err := client.Announcements(context.Background(), "2026-12-12", Query{})
	if err != nil {
		t.Fatalf("Announcements on a day without publication: %v", err)
	}
	if !day.NoPublication {
		t.Error("NoPublication = false, want true for the empty day")
	}
	if len(day.Items) != 0 || day.Total != 0 {
		t.Errorf("day = %+v, want no entries and no count", day)
	}
	if day.Number != "" || day.Date != "" {
		t.Errorf("day = %+v, want no number and no date: the source published none", day)
	}
}
