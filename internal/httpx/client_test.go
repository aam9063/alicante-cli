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

func (r *sleepRecorder) Sleep(d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.waits = append(r.waits, d)
}

func (r *sleepRecorder) recorded() []time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]time.Duration(nil), r.waits...)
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

// T2: an anti-bot page (200 with challenge markers) is never retried and is
// classified for exit code 5.
func TestNoRetryOnAntiBotPage(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

// T1: only one request at a time per host.
func TestOneRequestAtATimePerHost(t *testing.T) {
	var active, maxActive int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur := atomic.AddInt32(&active, 1)
		for {
			m := atomic.LoadInt32(&maxActive)
			if cur <= m || atomic.CompareAndSwapInt32(&maxActive, m, cur) {
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
		atomic.AddInt32(&active, -1)
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()

	c, _, _ := newTestClient(t, httpx.Options{})
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: srv.URL}); err != nil {
				t.Errorf("Fetch: %v", err)
			}
		}()
	}
	wg.Wait()
	if got := atomic.LoadInt32(&maxActive); got != 1 {
		t.Errorf("max concurrent requests on one host = %d, want 1", got)
	}
}

// T1: different hosts are not serialized against each other.
func TestDifferentHostsRunInParallel(t *testing.T) {
	var active, maxActive int32
	handler := func(w http.ResponseWriter, r *http.Request) {
		cur := atomic.AddInt32(&active, 1)
		for {
			m := atomic.LoadInt32(&maxActive)
			if cur <= m || atomic.CompareAndSwapInt32(&maxActive, m, cur) {
				break
			}
		}
		time.Sleep(200 * time.Millisecond)
		atomic.AddInt32(&active, -1)
		fmt.Fprint(w, "ok")
	}
	srvA := httptest.NewServer(http.HandlerFunc(handler))
	defer srvA.Close()
	srvB := httptest.NewServer(http.HandlerFunc(handler))
	defer srvB.Close()

	c, _, _ := newTestClient(t, httpx.Options{})
	var wg sync.WaitGroup
	for _, url := range []string{srvA.URL, srvB.URL} {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			if _, err := c.Fetch(context.Background(), httpx.Request{Source: "test", URL: u}); err != nil {
				t.Errorf("Fetch %s: %v", u, err)
			}
		}(url)
	}
	wg.Wait()
	if got := atomic.LoadInt32(&maxActive); got != 2 {
		t.Errorf("max concurrent requests across two hosts = %d, want 2", got)
	}
}
