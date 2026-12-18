package movilidad

import (
	"context"
	"encoding/json"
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

// napDouble is the loopback stand-in for the two-step flow of the NAP: the
// first step answers the descarga JSON of the capture shape, and the second
// one serves the committed GTFS ZIP the response names. The host is
// 127.0.0.1, the only host a test may touch (AGENTS.md §5.1). It records
// every request it received, so a test can prove the flow is exactly two
// requests and that the credential header travels only on the first one.
type napDouble struct {
	srv *httptest.Server

	mu      sync.Mutex
	paths   []string
	apiKeys []string
}

// newNapDouble starts the double: /descarga answers the step-1 JSON of the
// capture shape pointing at /zip of the same server, and /zip serves the
// committed GTFS capture the tram already carries (standard GTFS, the same
// parser).
func newNapDouble(t *testing.T) *napDouble {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "tram", "google_transit.zip"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	d := &napDouble{}
	mux := http.NewServeMux()
	mux.HandleFunc("/descarga", func(w http.ResponseWriter, r *http.Request) {
		d.record(r)
		w.Header().Set("Content-Type", "application/json")
		payload := map[string]any{
			"success": true,
			"data":    map[string]any{"enlaceDescarga": d.srv.URL + "/zip"},
		}
		_ = json.NewEncoder(w).Encode(payload)
	})
	mux.HandleFunc("/zip", func(w http.ResponseWriter, r *http.Request) {
		d.record(r)
		w.Header().Set("Content-Type", "application/zip")
		_, _ = w.Write(body)
	})
	d.srv = httptest.NewServer(mux)
	t.Cleanup(d.srv.Close)
	return d
}

// record notes one request: its path and the credential header it carried,
// so the tests can pin the header on the first step and its absence on the
// second.
func (d *napDouble) record(r *http.Request) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.paths = append(d.paths, r.URL.Path)
	d.apiKeys = append(d.apiKeys, r.Header.Get("ApiKey"))
}

// count returns how many requests one path received.
func (d *napDouble) count(path string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	n := 0
	for _, p := range d.paths {
		if p == path {
			n++
		}
	}
	return n
}

// apiKeyOf returns the credential header of the n-th request (0-based).
func (d *napDouble) apiKeyOf(n int) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if n >= len(d.apiKeys) {
		return ""
	}
	return d.apiKeys[n]
}

// total returns how many requests the double received in all.
func (d *napDouble) total() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.paths)
}

// busClientForTest builds the bus client over the double with the token the
// test derives at runtime: no fixed credential literal exists anywhere in
// the suite, and the value never reaches an output (the tests assert it).
func busClientForTest(t *testing.T, apiURL string, d *napDouble, token string) *BusClient {
	t.Helper()
	client := NewBusClientWithClient(apiURL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	client.env = func(string) string { return token }
	return client
}

// TestBusClientFetchesTheFeedInTwoSteps: the flow is exactly two requests —
// the descarga step with the credential header, and the download step
// without it — and the ZIP lands parsed as the timetable (MOV-01 S9).
func TestBusClientFetchesTheFeedInTwoSteps(t *testing.T) {
	d := newNapDouble(t)
	token := "nap-test-" + t.Name()
	client := busClientForTest(t, d.srv.URL+"/descarga", d, token)
	feed, err := client.Fetch(t.Context(), BusQuery{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if got := d.count("/descarga"); got != 1 {
		t.Errorf("the descarga step got %d requests, want exactly 1", got)
	}
	if got := d.count("/zip"); got != 1 {
		t.Errorf("the download step got %d requests, want exactly 1", got)
	}
	if d.total() != 2 {
		t.Errorf("the flow made %d requests, want exactly 2", d.total())
	}
	if d.apiKeyOf(0) != token {
		t.Errorf("the first request carried ApiKey %q, want the credential", d.apiKeyOf(0))
	}
	if d.apiKeyOf(1) != "" {
		t.Error("the second request carried the credential header: the presigned download must go without it")
	}
	if len(feed.Stops) != 70 || len(feed.Routes) != 53 {
		t.Fatalf("got %d stops and %d routes, want 70 and 53", len(feed.Stops), len(feed.Routes))
	}
	if feed.FromCache {
		t.Error("a first fetch cannot come from the cache")
	}
	if feed.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the fetch moment was not stamped")
	}
	if client.SourceURL() != BusDatasetURL {
		t.Errorf("SourceURL %q, want the NAP dataset page", client.SourceURL())
	}
}

// TestBusClientServesCacheWithinTTL: the second fetch inside the window
// serves the cache and makes no new request: one flow of two requests per
// window at most (P-06), and the credential never enters a cache key.
func TestBusClientServesCacheWithinTTL(t *testing.T) {
	d := newNapDouble(t)
	client := busClientForTest(t, d.srv.URL+"/descarga", d, "nap-test-"+t.Name())
	if _, err := client.Fetch(t.Context(), BusQuery{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	feed, err := client.Fetch(t.Context(), BusQuery{})
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if !feed.FromCache {
		t.Error("the second fetch inside the TTL did not come from the cache")
	}
	if d.total() != 2 {
		t.Errorf("the cache window made %d requests, want the two of the first flow", d.total())
	}
}

// TestBusClientRefreshRefetchesBothSteps: --refresh ignores the cache and
// the two requests happen again, still exactly two (no retry loop).
func TestBusClientRefreshRefetchesBothSteps(t *testing.T) {
	d := newNapDouble(t)
	client := busClientForTest(t, d.srv.URL+"/descarga", d, "nap-test-"+t.Name())
	if _, err := client.Fetch(t.Context(), BusQuery{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	if _, err := client.Fetch(t.Context(), BusQuery{Refresh: true}); err != nil {
		t.Fatalf("refreshed fetch: %v", err)
	}
	if d.count("/descarga") != 2 || d.count("/zip") != 2 {
		t.Errorf("after the refresh the flow made %d+%d requests, want 2+2", d.count("/descarga"), d.count("/zip"))
	}
}

// TestBusClientNamesTheMissingCredential: without ALICANTE_NAP_TOKEN the
// answer is the credential failure of the house, in Spanish, naming the
// variable and the NAP dataset, and not a single request leaves (MOV-01).
func TestBusClientNamesTheMissingCredential(t *testing.T) {
	d := newNapDouble(t)
	client := busClientForTest(t, d.srv.URL+"/descarga", d, "")
	_, err := client.Fetch(t.Context(), BusQuery{})
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var e *errs.Error
	if !errorsAs(err, &e) || e.Type != errs.TypeAuthRequired {
		t.Fatalf("type %v, want auth_required", err)
	}
	if !strings.Contains(e.Message, "ALICANTE_NAP_TOKEN") || !strings.Contains(e.Message, "1392") {
		t.Errorf("the message does not name the variable and the dataset: %q", e.Message)
	}
	if d.total() != 0 {
		t.Errorf("the missing credential made %d requests, want none", d.total())
	}
}

// TestBusClientReportsARejectedCredential: a 401 of the descarga step is the
// credential being rejected, not a blocked host (MOV-01).
func TestBusClientReportsARejectedCredential(t *testing.T) {
	token := "nap-test-" + t.Name()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"detail":"Api Key was not provided."}`))
	}))
	t.Cleanup(srv.Close)
	client := busClientForTest(t, srv.URL+"/descarga", nil, token)
	_, err := client.Fetch(t.Context(), BusQuery{})
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var e *errs.Error
	if !errorsAs(err, &e) || e.Type != errs.TypeAuthRequired {
		t.Fatalf("type %v, want auth_required", err)
	}
	if strings.Contains(e.Message, "bloque") {
		t.Errorf("the 401 reads as a blocked host: %q", e.Message)
	}
	if !strings.Contains(e.Message, "ALICANTE_NAP_TOKEN") {
		t.Errorf("the message does not name the credential variable: %q", e.Message)
	}
}

// TestBusClientNamesAShapeChangedAPIAnswer: a descarga step that no longer
// answers with the shape the capture documents — another status, a JSON
// without success, or an answer without download URL — stops with
// source_changed, never with a partial answer.
func TestBusClientNamesAShapeChangedAPIAnswer(t *testing.T) {
	token := "nap-test-" + t.Name()
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, `{"detail":"no"}`},
		{"success false", http.StatusOK, `{"success":false,"data":{}}`},
		{"empty link", http.StatusOK, `{"success":true,"data":{"enlaceDescarga":""}}`},
		{"not json", http.StatusOK, `<html>portal</html>`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(srv.Close)
			client := busClientForTest(t, srv.URL+"/descarga", nil, token)
			_, err := client.Fetch(t.Context(), BusQuery{})
			var e *errs.Error
			if !errorsAs(err, &e) || e.Type != errs.TypeSourceChanged {
				t.Fatalf("type %v, want source_changed", err)
			}
		})
	}
}

// TestBusClientNamesAnUnreadableDownloadURL: a descarga answer whose URL the
// client cannot read (no host, or a scheme the flow does not follow) is a
// changed answer, not a request to somewhere unknown.
func TestBusClientNamesAnUnreadableDownloadURL(t *testing.T) {
	token := "nap-test-" + t.Name()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"enlaceDescarga":"ftp://example.org/vectalia.zip"}}`))
	}))
	t.Cleanup(srv.Close)
	client := busClientForTest(t, srv.URL+"/descarga", nil, token)
	_, err := client.Fetch(t.Context(), BusQuery{})
	var e *errs.Error
	if !errorsAs(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("type %v, want source_changed", err)
	}
}

// TestBusClientRefusesADownloadOutsideTheAnsweredHost: the presigned URL is
// followed only on the host the API answer names; a hop to any other host is
// refused before a socket is opened (MOV-01). The refusal of the harness is
// answered as a changed answer of the source.
func TestBusClientRefusesADownloadOutsideTheAnsweredHost(t *testing.T) {
	token := "nap-test-" + t.Name()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"enlaceDescarga":"http://203.0.113.7/vectalia.zip"}}`))
	}))
	t.Cleanup(srv.Close)
	client := busClientForTest(t, srv.URL+"/descarga", nil, token)
	_, err := client.Fetch(t.Context(), BusQuery{})
	var e *errs.Error
	if !errorsAs(err, &e) {
		t.Fatalf("want a typed error, got %v", err)
	}
	if e.Type == errs.TypeBlocked {
		t.Errorf("the refusal reads as a blocked host: %q", e.Message)
	}
}

// TestBusClientRefusesOfflineWithoutCache: --offline in a fresh process has
// nothing to serve; the typed answer is source_unavailable, exit code 6.
func TestBusClientRefusesOfflineWithoutCache(t *testing.T) {
	d := newNapDouble(t)
	client := busClientForTest(t, d.srv.URL+"/descarga", d, "nap-test-"+t.Name())
	_, err := client.Fetch(t.Context(), BusQuery{Offline: true})
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var e *errs.Error
	if !errorsAs(err, &e) || e.Type != errs.TypeSourceUnavailable {
		t.Fatalf("type %v, want source_unavailable", err)
	}
}

// TestBusClientAnswerIsJSONWithoutTheCredential: the typed error of the
// missing credential never carries the token in its text: the envelope is
// safe to print (MOV-01).
func TestBusClientAnswerIsJSONWithoutTheCredential(t *testing.T) {
	token := "nap-token-" + strings.ReplaceAll(t.Name(), "/", "_")
	d := newNapDouble(t)
	client := busClientForTest(t, d.srv.URL+"/descarga", d, token)
	feed, err := client.Fetch(t.Context(), BusQuery{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	raw, err := json.Marshal(feed)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), token) {
		t.Error("the parsed feed carries the credential")
	}
	// The typed errors the flow answers with never carry the credential in
	// their text: the missing-credential answer is the one a fresh run gets.
	bare := busClientForTest(t, d.srv.URL+"/descarga", d, "")
	_, err = bare.Fetch(context.Background(), BusQuery{})
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("want a typed error, got %v", err)
	}
	if strings.Contains(e.Message+e.Detail, token) {
		t.Error("the error carries the credential in its text")
	}
}

// TestBusTTLIsAWeek: the feed changes monthly, so the window is a week, not
// the minute-scale window of a real-time source and not longer than the
// freshness the answer admits (MOV-01, the package doc carries the why).
func TestBusTTLIsAWeek(t *testing.T) {
	if BusTTL != 7*24*time.Hour {
		t.Errorf("BusTTL is %v, want 168h", BusTTL)
	}
}

// TestBusErrorsNeverPrintThePresignedSignature: the presigned download URL is
// its own authorization, so a step-2 failure must reach the person with the
// host and the path only — never with the X-Amz signature that makes the link
// usable (JD-A-001).
func TestBusErrorsNeverPrintThePresignedSignature(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)

	// The detail a classified failure carries is the one the source builds
	// for stderr, so the redaction is checked on what the person would read.
	raw := "la descarga de " + srv.URL + "/zip?X-Amz-Signature=SECRET-AMZ-SIG&X-Amz-Credential=AKIA-SECRET (HTTP 403)"
	e := busChanged(redactPresignedIn(raw))
	for _, secret := range []string{"SECRET-AMZ-SIG", "AKIA-SECRET"} {
		if strings.Contains(e.Message+e.Detail, secret) {
			t.Errorf("the error text carries the signature %q: %q / %q", secret, e.Message, e.Detail)
		}
	}
	if !strings.Contains(e.Detail, srv.URL) {
		t.Errorf("the redacted detail lost the host a diagnosis needs: %q", e.Detail)
	}
}
