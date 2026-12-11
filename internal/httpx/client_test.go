package httpx_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/httpx"
)

// fakeClock is a controlled clock for deterministic TTL and freshness tests.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// sleepRecorder collects the backoff waits the client asks for.
type sleepRecorder struct {
	mu    sync.Mutex
	waits []time.Duration
}

func (r *sleepRecorder) Sleep(ctx context.Context, d time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.waits = append(r.waits, d)
	return nil
}

func (r *sleepRecorder) recorded() []time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]time.Duration(nil), r.waits...)
}

// gatedSleep blocks in Sleep until the gate is opened, so a test can act
// (cancel a context) while the client is waiting out its backoff.
type gatedSleep struct {
	entered chan struct{}
	gate    chan struct{}
}

func (g *gatedSleep) Sleep(ctx context.Context, d time.Duration) error {
	g.entered <- struct{}{}
	select {
	case <-g.gate:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func newTestClient(t *testing.T, opts httpx.Options) (*httpx.Client, *fakeClock, *sleepRecorder) {
	t.Helper()
	clock := newFakeClock()
	rec := &sleepRecorder{}
	opts.Clock = clock
	opts.Sleep = rec.Sleep
	return httpx.New(opts), clock, rec
}

func hitCounter() (*int32, http.HandlerFunc) {
	var hits int32
	return &hits, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		fmt.Fprint(w, "ok")
	}
}

func wantHTTPError(t *testing.T, err error, wantType string, wantExit int) *httpx.Error {
	t.Helper()
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	var hxErr *httpx.Error
	if !errors.As(err, &hxErr) {
		t.Fatalf("want *httpx.Error, got %T: %v", err, err)
	}
	if hxErr.Type != wantType {
		t.Errorf("error type = %q, want %q (err: %v)", hxErr.Type, wantType, err)
	}
	if hxErr.ExitCode != wantExit {
		t.Errorf("exit code = %d, want %d", hxErr.ExitCode, wantExit)
	}
	return hxErr
}

// T1: the client identifies itself with its own User-Agent, never as a browser.
func TestUserAgent(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{Version: "0.1.0"})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	want := "alicante-cli/0.1.0 (+https://github.com/aam9063/alicante-cli)"
	if got != want {
		t.Errorf("User-Agent = %q, want %q", got, want)
	}
}

// T1: without an explicit version the UA still carries a version token.
func TestUserAgentDefaultVersion(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{})
	if _, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL}); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if !strings.HasPrefix(got, "alicante-cli/") || !strings.Contains(got, "(+https://github.com/aam9063/alicante-cli)") {
		t.Errorf("User-Agent = %q, want the alicante-cli form with the repo link", got)
	}
}

// T1: Fetch rejects requests without source or URL.
func TestFetchRejectsIncompleteRequest(t *testing.T) {
	c, _, _ := newTestClient(t, httpx.Options{})
	if _, err := c.Fetch(context.Background(), httpx.Request{URL: "http://127.0.0.1/x"}); err == nil {
		t.Error("want an error when Source is empty")
	}
	if _, err := c.Fetch(context.Background(), httpx.Request{Source: "test"}); err == nil {
		t.Error("want an error when URL is empty")
	}
}

// T2: 5xx responses are retried with a growing wait, at most MaxRetries times.
func TestRetryOn5xxWithGrowingWait(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls <= 2 {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, "boom")
			return
		}
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()

	c, _, rec := newTestClient(t, httpx.Options{MaxRetries: 3, BaseWait: 100 * time.Millisecond})
	res, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if calls != 3 {
		t.Errorf("server calls = %d, want 3 (two 5xx then success)", calls)
	}
	waits := rec.recorded()
	if len(waits) != 2 {
		t.Fatalf("recorded waits = %v, want 2", waits)
	}
	if waits[0] != 100*time.Millisecond || waits[1] != 200*time.Millisecond {
		t.Errorf("waits = %v, want growing [100ms 200ms]", waits)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want 200", res.StatusCode)
	}
}

// T2: after exhausting the retries a 5xx is classified for exit code 5.
func Test5xxExhaustedRetries(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		handler(w, r)
	}))
	defer srv.Close()

	c, _, rec := newTestClient(t, httpx.Options{MaxRetries: 3, BaseWait: 10 * time.Millisecond})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	hxErr := wantHTTPError(t, err, httpx.ErrTypeUpstreamUnavailable, 5)
	if atomic.LoadInt32(hits) != 4 {
		t.Errorf("server hits = %d, want 4 (first try + 3 retries)", atomic.LoadInt32(hits))
	}
	if len(rec.recorded()) != 3 {
		t.Errorf("recorded waits = %v, want 3", rec.recorded())
	}
	if hxErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode = %d, want 500", hxErr.StatusCode)
	}
}

// T2: a dropped connection is retried before giving up.
func TestRetryOnDroppedConnection(t *testing.T) {
	hits, handler := hitCounter()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler(w, r)
		calls++
		if calls == 1 {
			// Abort the connection without a response: the client sees a
			// dropped connection, not a status code.
			panic(http.ErrAbortHandler)
		}
	}))
	defer srv.Close()

	c, _, rec := newTestClient(t, httpx.Options{MaxRetries: 3, BaseWait: 10 * time.Millisecond})
	res, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if got := atomic.LoadInt32(hits); got != 2 {
		t.Errorf("server hits = %d, want 2 (drop then success)", got)
	}
	if len(rec.recorded()) != 1 {
		t.Errorf("recorded waits = %v, want 1", rec.recorded())
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want 200", res.StatusCode)
	}
}

// T2: a connection that never comes back is classified for exit code 6.
func TestDroppedConnectionExhaustedRetries(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	}))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{MaxRetries: 2, BaseWait: 10 * time.Millisecond})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	wantHTTPError(t, err, httpx.ErrTypeNetwork, 6)
}

// T2: 403 is never retried and is classified for exit code 5.
func TestNoRetryOn403(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		handler(w, r)
	}))
	defer srv.Close()

	c, _, rec := newTestClient(t, httpx.Options{MaxRetries: 3, BaseWait: 10 * time.Millisecond})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	hxErr := wantHTTPError(t, err, httpx.ErrTypeBlocked, 5)
	if atomic.LoadInt32(hits) != 1 {
		t.Errorf("server hits = %d, want 1 (403 is never retried)", atomic.LoadInt32(hits))
	}
	if len(rec.recorded()) != 0 {
		t.Errorf("recorded waits = %v, want none", rec.recorded())
	}
	if hxErr.StatusCode != http.StatusForbidden {
		t.Errorf("StatusCode = %d, want 403", hxErr.StatusCode)
	}
}

// T2: 429 is never retried and is classified for exit code 5.
func TestNoRetryOn429(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		handler(w, r)
	}))
	defer srv.Close()

	c, _, rec := newTestClient(t, httpx.Options{MaxRetries: 3, BaseWait: 10 * time.Millisecond})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	hxErr := wantHTTPError(t, err, httpx.ErrTypeRateLimited, 5)
	if atomic.LoadInt32(hits) != 1 {
		t.Errorf("server hits = %d, want 1 (429 is never retried)", atomic.LoadInt32(hits))
	}
	if len(rec.recorded()) != 0 {
		t.Errorf("recorded waits = %v, want none", rec.recorded())
	}
	if hxErr.StatusCode != http.StatusTooManyRequests {
		t.Errorf("StatusCode = %d, want 429", hxErr.StatusCode)
	}
}

// T2: an anti-bot page is never retried and is classified for exit code 5.
// The body marker counts only with the corroborating header of the challenge
// infrastructure: a bare substring in a normal page is not a challenge.
func TestNoRetryOnAntiBotPage(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Server", "cloudflare")
		handler(w, r)
		fmt.Fprint(w, "<html><body>Attention Required! Please solve the captcha to continue.</body></html>")
	}))
	defer srv.Close()

	c, _, rec := newTestClient(t, httpx.Options{MaxRetries: 3, BaseWait: 10 * time.Millisecond})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	hxErr := wantHTTPError(t, err, httpx.ErrTypeBlocked, 5)
	if atomic.LoadInt32(hits) != 1 {
		t.Errorf("server hits = %d, want 1 (anti-bot pages are never retried)", atomic.LoadInt32(hits))
	}
	if len(rec.recorded()) != 0 {
		t.Errorf("recorded waits = %v, want none", rec.recorded())
	}
	if hxErr.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want 200 (the page pretends to be fine)", hxErr.StatusCode)
	}
}

// T1: a 200 body that is not an anti-bot page comes back untouched.
func TestNormal200Body(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		fmt.Fprint(w, `{"hola":"mundo"}`)
	}))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{})
	res, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if string(res.Body) != `{"hola":"mundo"}` {
		t.Errorf("Body = %q", res.Body)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want 200", res.StatusCode)
	}
	if res.ContentType != "application/json; charset=utf-8" {
		t.Errorf("ContentType = %q", res.ContentType)
	}
}

// BLOCKER (ARRANQUE §10): the test-mode guard must revalidate every redirect
// hop. A 302 to a host other than 127.0.0.1 must be refused before a socket
// is opened, never dialed.
func TestTestModeRefusesRedirectToNonLocalHost(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		http.Redirect(w, r, "http://localhost:1/x", http.StatusFound)
	}))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{TestMode: true})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	if err == nil {
		t.Fatal("want an error for a redirect hop to a non-127.0.0.1 host in test mode")
	}
	var hxErr *httpx.Error
	if !errors.As(err, &hxErr) {
		t.Fatalf("want a classified *httpx.Error, got %T: %v", err, err)
	}
	if hxErr.Type != httpx.ErrTypeTestRefused {
		t.Fatalf("error type = %q (%v), want %q: the redirect hop was dialed instead of refused", hxErr.Type, err, httpx.ErrTypeTestRefused)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Errorf("server hits = %d, want 1 (the redirect hop must never be dialed)", got)
	}
}

// MAJOR 1 (P-06: three retries at most): a larger MaxRetries is clamped to 3,
// so the number of attempts never exceeds 4 and the backoff shift never
// overflows.
func TestMaxRetriesClampedToThree(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		handler(w, r)
	}))
	defer srv.Close()

	c, _, rec := newTestClient(t, httpx.Options{MaxRetries: 10, BaseWait: time.Millisecond})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	hxErr := wantHTTPError(t, err, httpx.ErrTypeUpstreamUnavailable, 5)
	if got := atomic.LoadInt32(hits); got != 4 {
		t.Errorf("server hits = %d, want 4 (first try + at most 3 retries)", got)
	}
	if got := len(rec.recorded()); got != 3 {
		t.Errorf("recorded waits = %d, want 3", got)
	}
	if hxErr.Attempts != 4 {
		t.Errorf("Attempts = %d, want 4", hxErr.Attempts)
	}
}

// MAJOR 2: the error message never carries the userinfo of the URL; the raw
// URL stays only in the structured field.
func TestErrorRedactsUserinfo(t *testing.T) {
	raw := "http://juan:contrasena123@127.0.0.1:1/x?token=abc123"
	c, _, _ := newTestClient(t, httpx.Options{TestMode: true})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: raw})
	if err == nil {
		t.Fatal("want the connection error of the closed port")
	}
	msg := err.Error()
	if strings.Contains(msg, "contrasena123") || strings.Contains(msg, "juan") {
		t.Errorf("the error message leaks the userinfo: %q", msg)
	}
	var hxErr *httpx.Error
	if !errors.As(err, &hxErr) {
		t.Fatalf("want a classified *httpx.Error, got %T: %v", err, err)
	}
	if hxErr.URL != raw {
		t.Errorf("structured Error.URL = %q, want the raw URL %q", hxErr.URL, raw)
	}
	// The query string is kept: it is part of the request identity and the
	// sources of this CLI never carry credentials in it (docs/sources.md).
	if !strings.Contains(msg, "token=abc123") {
		t.Errorf("the error message dropped the query string: %q", msg)
	}
}

// MAJOR 3 (P-06: one request at a time per host): the slot is keyed by
// hostname, so two ports of the same server share it and never run in
// parallel. Deterministic: the gate channel, not time.Sleep, decides when
// each handler may finish.
func TestSameHostnameAcrossPortsSharesOneSlot(t *testing.T) {
	// The handlers announce which server they serve, so the test never
	// assumes which fetch wins the race for the slot.
	started := make(chan string, 4)
	releaseA := make(chan struct{})
	releaseB := make(chan struct{})
	srvA := httptest.NewServer(labelledHandler(started, "A", releaseA))
	srvB := httptest.NewServer(labelledHandler(started, "B", releaseB))
	defer srvA.Close()
	defer srvB.Close()
	defer close(releaseA)
	defer close(releaseB)

	c, _, _ := newTestClient(t, httpx.Options{})
	doneA := fetchAsync(t, c, srvA.URL)
	doneB := fetchAsync(t, c, srvB.URL)

	first := <-started // the first request entered its handler
	secondEntered := ""
	select {
	case s := <-started:
		secondEntered = s
	case <-time.After(200 * time.Millisecond):
	}
	if secondEntered != "" {
		t.Fatalf("request %s entered while request %s was still in flight: the slot must be keyed by hostname, not by host:port", secondEntered, first)
	}
	release := releaseA
	if first == "B" {
		release = releaseB
	}
	release <- struct{}{}
	second := <-started
	want := "B"
	if first == "B" {
		want = "A"
	}
	if second != want {
		t.Fatalf("expected %s to enter the handler next, got %s", want, second)
	}
	rel := releaseA
	if second == "B" {
		rel = releaseB
	}
	rel <- struct{}{}
	if err := <-doneA; err != nil {
		t.Errorf("fetch A: %v", err)
	}
	if err := <-doneB; err != nil {
		t.Errorf("fetch B: %v", err)
	}
}

func gatedHandler(started chan<- struct{}, release <-chan struct{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
		fmt.Fprint(w, "ok")
	}
}

// labelledHandler is gatedHandler for two servers that share one started
// channel: it announces which server served the request.
func labelledHandler(started chan<- string, label string, release <-chan struct{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		started <- label
		<-release
		fmt.Fprint(w, "ok")
	}
}

func fetchAsync(t *testing.T, c *httpx.Client, rawURL string) <-chan error {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: rawURL})
		done <- err
	}()
	return done
}

// MINOR 6: a canceled context is classified on its own and never retried.
func TestCanceledContextIsNotRetried(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		handler(w, r)
	}))
	defer srv.Close()

	gate := make(chan struct{})
	rec := &gatedSleep{entered: make(chan struct{}, 4), gate: gate}
	clock := newFakeClock()
	c := httpx.New(httpx.Options{Clock: clock, Sleep: rec.Sleep, MaxRetries: 3, BaseWait: time.Millisecond})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		_, err := c.Fetch(ctx, httpx.Request{Source: "test", URL: srv.URL})
		done <- err
	}()
	<-rec.entered // the first 500 was served and the client is waiting out the backoff
	cancel()
	close(gate)

	err := <-done
	var hxErr *httpx.Error
	if !errors.As(err, &hxErr) {
		t.Fatalf("want a classified *httpx.Error, got %T: %v", err, err)
	}
	if hxErr.Type != httpx.ErrTypeCanceled {
		t.Errorf("error type = %q (%v), want %q: a canceled context is not a network error and must not be retried", hxErr.Type, err, httpx.ErrTypeCanceled)
	}
	if got := atomic.LoadInt32(hits); got != 1 {
		t.Errorf("server hits = %d, want 1 (a canceled context is never retried)", got)
	}
}

// MINOR 7: a legitimate page that merely mentions "captcha" is not an
// anti-bot challenge; without corroborating header evidence it is served.
func TestBareCaptchaMentionIsNotAntiBot(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler(w, r)
		fmt.Fprint(w, "<html><body>El captcha del formulario caduca a los cinco minutos.</body></html>")
	}))
	defer srv.Close()

	c, _, rec := newTestClient(t, httpx.Options{})
	res, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if got := atomic.LoadInt32(hits); got != 1 {
		t.Errorf("server hits = %d, want 1", got)
	}
	if len(rec.recorded()) != 0 {
		t.Errorf("recorded waits = %v, want none (a normal page is never blocked)", rec.recorded())
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want 200", res.StatusCode)
	}
}

// MINOR 8: the User-Agent is set on every retry attempt, not only the first.
func TestUserAgentOnEveryRetry(t *testing.T) {
	var mu sync.Mutex
	var uas []string
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		uas = append(uas, r.Header.Get("User-Agent"))
		calls++
		mu.Unlock()
		if calls < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{Version: "0.1.0", MaxRetries: 3, BaseWait: time.Millisecond})
	if _, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL}); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(uas) != 3 {
		t.Fatalf("requests seen = %d, want 3", len(uas))
	}
	want := "alicante-cli/0.1.0 (+https://github.com/aam9063/alicante-cli)"
	for i, got := range uas {
		if got != want {
			t.Errorf("User-Agent on attempt %d = %q, want %q", i+1, got, want)
		}
	}
}

// MINOR 8: the per-host slot is released after a failed attempt, so a later
// fetch against the same host is not stuck waiting forever.
func TestSlotReleasedAfterError(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	}))
	defer good.Close()

	c, _, _ := newTestClient(t, httpx.Options{MaxRetries: 1, BaseWait: time.Millisecond})
	if _, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: bad.URL}); err == nil {
		t.Fatal("want the 5xx error")
	}
	// Both servers are 127.0.0.1, so they share one hostname slot. A leaked
	// slot would block this fetch forever; the context turns it into a
	// deterministic failure.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	res, err := c.Fetch(ctx, httpx.Request{Source: "test", URL: good.URL})
	if err != nil {
		t.Fatalf("fetch after an error on the same host: %v (slot leaked?)", err)
	}
	if string(res.Body) != "ok" {
		t.Errorf("Body = %q, want %q", res.Body, "ok")
	}
}

// T1: only one request at a time per host. Deterministic: the gate channel,
// not time.Sleep, decides when each handler may finish, and the slot forces a
// strict entry order.
func TestOneRequestAtATimePerHost(t *testing.T) {
	started := make(chan struct{}, 4)
	release := make(chan struct{})
	srv := httptest.NewServer(gatedHandler(started, release))
	defer srv.Close()
	defer close(release)

	c, _, _ := newTestClient(t, httpx.Options{})
	done := make(chan error, 3)
	for i := 0; i < 3; i++ {
		go func() {
			_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
			done <- err
		}()
	}

	for i := 0; i < 3; i++ {
		<-started // request i entered the handler
		if i < 2 {
			select {
			case <-started:
				t.Fatalf("request %d entered while request %d was still in flight: the per-host slot was not held", i+2, i+1)
			case <-time.After(100 * time.Millisecond):
			}
		}
		release <- struct{}{}
	}
	for i := 0; i < 3; i++ {
		if err := <-done; err != nil {
			t.Errorf("fetch %d: %v", i, err)
		}
	}
}

// MINOR 7: the Cf-Mitigated header alone marks a challenge page, whatever the
// body says.
func TestCfMitigatedHeaderIsAntiBot(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cf-Mitigated", "challenge")
		handler(w, r)
		fmt.Fprint(w, "<html><body>hola</body></html>")
	}))
	defer srv.Close()

	c, _, rec := newTestClient(t, httpx.Options{})
	_, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL})
	hxErr := wantHTTPError(t, err, httpx.ErrTypeBlocked, 5)
	if got := atomic.LoadInt32(hits); got != 1 {
		t.Errorf("server hits = %d, want 1 (challenges are never retried)", got)
	}
	if len(rec.recorded()) != 0 {
		t.Errorf("recorded waits = %v, want none", rec.recorded())
	}
	if hxErr.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want 200 (the page pretends to be fine)", hxErr.StatusCode)
	}
}

// BLOCKER: a redirect hop to another allowed host (127.0.0.1) is followed,
// keeps the User-Agent and keeps the test-mode guard active for later hops.
func TestRedirectHopToAllowedHostKeepsUserAgent(t *testing.T) {
	var gotUA string
	srvB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		fmt.Fprint(w, "destino")
	}))
	defer srvB.Close()
	srvA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, srvB.URL+"/destino", http.StatusFound)
	}))
	defer srvA.Close()

	c, _, _ := newTestClient(t, httpx.Options{Version: "0.1.0", TestMode: true})
	res, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srvA.URL})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if string(res.Body) != "destino" {
		t.Errorf("Body = %q, want the body of the hop", res.Body)
	}
	want := "alicante-cli/0.1.0 (+https://github.com/aam9063/alicante-cli)"
	if gotUA != want {
		t.Errorf("User-Agent on the redirect hop = %q, want %q", gotUA, want)
	}
}

// MINOR 6: the backoff wait ends early when the caller cancels the context:
// the fetch returns promptly with the cancelled classification instead of
// waiting out the backoff and reporting a network error.
func TestBackoffWaitAbortsOnContextCancel(t *testing.T) {
	hits, handler := hitCounter()
	served := make(chan struct{}, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served <- struct{}{}
		w.WriteHeader(http.StatusInternalServerError)
		handler(w, r)
	}))
	defer srv.Close()

	c := httpx.New(httpx.Options{Clock: newFakeClock(), BaseWait: 10 * time.Second})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		_, err := c.Fetch(ctx, httpx.Request{Source: "test", URL: srv.URL})
		done <- err
	}()
	<-served // the first 500 is on its way and the client is about to sleep 10s
	cancel()

	err := <-done
	hxErr := wantHTTPError(t, err, httpx.ErrTypeCanceled, 2)
	if got := atomic.LoadInt32(hits); got != 1 {
		t.Errorf("server hits = %d, want 1 (a canceled context is never retried)", got)
	}
	if hxErr.Attempts != 1 {
		t.Errorf("Attempts = %d, want 1", hxErr.Attempts)
	}
}

// MINOR 8: the per-host slot is released when a request is canceled in
// flight, so a later fetch against the same host is not stuck forever.
func TestSlotReleasedAfterCancellation(t *testing.T) {
	started := make(chan struct{}, 4)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	defer close(release)

	c, _, _ := newTestClient(t, httpx.Options{MaxRetries: 1})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := c.Fetch(ctx, httpx.Request{Source: "test", URL: srv.URL})
		done <- err
	}()
	<-started // the request holds the slot, blocked in the handler
	cancel()  // the context dies while the slot is held and the body unwritten
	err := <-done
	var hxErr *httpx.Error
	if !errors.As(err, &hxErr) || hxErr.Type != httpx.ErrTypeCanceled {
		t.Fatalf("error = %v (%T), want a cancelled *httpx.Error", err, err)
	}

	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	}))
	defer good.Close()
	wctx, wcancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer wcancel()
	if _, err := c.Fetch(wctx, httpx.Request{Source: "test", URL: good.URL}); err != nil {
		t.Fatalf("fetch after a cancellation on the same host: %v (slot leaked?)", err)
	}
}

// TestRequestHeadersAreSent: a source can ask for a representation through a
// request header (the open-data API of the BOE answers JSON only when the
// request asks for it), and the header really reaches the server.
func TestRequestHeadersAreSent(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Accept")
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{}`)
	}))
	defer srv.Close()
	c, _, _ := newTestClient(t, httpx.Options{})
	if _, err := c.Fetch(context.Background(), httpx.Request{
		Source:  "boe",
		URL:     srv.URL + "/sumario",
		Headers: map[string]string{"Accept": "application/json"},
	}); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if got != "application/json" {
		t.Errorf("the server saw Accept %q, want application/json", got)
	}
}
