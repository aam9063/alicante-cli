// Package httpx is the only package in the module that speaks HTTP
// (ARRANQUE §8.2): a single polite client with its own User-Agent, per-source
// caching with TTL, retries only for 5xx and dropped connections, and one
// request at a time per host.
package httpx

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"
)

// Defaults for Options zero values.
const (
	defaultTimeout   = 30 * time.Second
	defaultMaxRetry  = 3
	defaultBaseWait  = 500 * time.Millisecond
	defaultUserAgent = "alicante-cli/dev (+https://github.com/aam9063/alicante-cli)"
)

// repoURL is the contact address of the operator inside the User-Agent.
const repoURL = "+https://github.com/aam9063/alicante-cli"

// user-agent prefix demanded by ARRANQUE §3 P-06: our own client, never a
// fake browser.
const userAgentPrefix = "alicante-cli/"

// testModeHost is the only host a test run may dial (ARRANQUE §10: no PR test
// touches the network).
const testModeHost = "127.0.0.1"

// Request describes one polite GET against a source.
type Request struct {
	// Source is the cache namespace: the source identifier of ARRANQUE §2
	// (for example "edictos" or "cita"). It is required.
	Source string
	// URL is the document to fetch.
	URL string
	// TTL is the cache freshness window of this source (ARRANQUE §7.2). Zero
	// disables caching for this request.
	TTL time.Duration
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Result is the outcome of a fetch together with the freshness data the
// response envelope needs (ARRANQUE §3 P-08: retrieved_at, age_seconds,
// stale).
type Result struct {
	// Body is the response body. Callers must not mutate it.
	Body []byte
	// ContentType is the response Content-Type header.
	ContentType string
	// StatusCode is the HTTP status of the response.
	StatusCode int
	// URL is the URL the body came from.
	URL string
	// RetrievedAt is when the data was obtained from the source.
	RetrievedAt time.Time
	// AgeSeconds is how old the data is relative to the request time.
	AgeSeconds int
	// Stale says the data is past its TTL and is being served anyway.
	Stale bool
	// FromCache says the body was served from the cache, not the network.
	FromCache bool
}

// Options configures the client. Zero values take the defaults documented on
// each field.
type Options struct {
	// Version goes into the User-Agent. Defaults to "dev".
	Version string
	// Timeout is the per-request timeout, including retries. Defaults to 30s.
	Timeout time.Duration
	// MaxRetries is the retry budget for 5xx and dropped connections
	// (ARRANQUE §3 P-06: three at most). Defaults to 3.
	MaxRetries int
	// BaseWait is the first backoff wait; it doubles on every retry.
	// Defaults to 500ms.
	BaseWait time.Duration
	// Clock is the explicit time dependency. Defaults to the system clock.
	Clock Clock
	// Sleep pauses between retries. Defaults to time.Sleep; tests inject a
	// recorder instead of waiting.
	Sleep func(time.Duration)
	// TestMode refuses any host other than 127.0.0.1 before dialling. It is
	// also active automatically whenever the code runs under `go test`.
	TestMode bool
	// Cache is the per-source cache. A nil cache disables caching.
	Cache *Cache
}

// Client is the common HTTP client of every source package.
type Client struct {
	httpClient *http.Client
	clock      Clock
	sleep      func(time.Duration)
	userAgent  string
	maxRetries int
	baseWait   time.Duration
	cache      *Cache
	testMode   bool

	mu    sync.Mutex
	slots map[string]chan struct{}
}

// New builds a client with the given options.
func New(opts Options) *Client {
	version := opts.Version
	if version == "" {
		version = "dev"
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	maxRetries := opts.MaxRetries
	if maxRetries <= 0 {
		maxRetries = defaultMaxRetry
	}
	baseWait := opts.BaseWait
	if baseWait <= 0 {
		baseWait = defaultBaseWait
	}
	sleep := opts.Sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	return &Client{
		httpClient: &http.Client{Timeout: timeout},
		clock:      normalizeClock(opts.Clock),
		sleep:      sleep,
		userAgent:  userAgentPrefix + version + " (" + repoURL + ")",
		maxRetries: maxRetries,
		baseWait:   baseWait,
		cache:      opts.Cache,
		testMode:   opts.TestMode,
		slots:      make(map[string]chan struct{}),
	}
}

// Fetch performs one polite GET and returns the body with its freshness data.
// Non-2xx statuses other than the classified ones (403, 429, 5xx, anti-bot
// pages) come back as a Result with their status code so the source package
// decides what they mean for its own contract (for example code 7 when a
// known URL now answers 404).
func (c *Client) Fetch(ctx context.Context, req Request) (Result, error) {
	if req.Source == "" {
		return Result{}, fmt.Errorf("httpx: falta el identificador de la fuente")
	}
	if req.URL == "" {
		return Result{}, fmt.Errorf("httpx: falta la URL para la fuente %s", req.Source)
	}
	now := c.clock.Now()

	if req.Offline {
		return c.fetchOffline(req, now)
	}
	if !req.Refresh && req.TTL > 0 && c.cache != nil {
		if res, ok := c.cache.get(req.Source, req.URL, req.TTL, now); ok {
			return res, nil
		}
	}

	res, err := c.doWithRetries(ctx, req)
	if err != nil {
		return Result{}, err
	}
	if req.TTL > 0 && c.cache != nil {
		c.cache.set(req.Source, req.URL, res)
	}
	return res, nil
}

// fetchOffline serves the cache without touching the network: stale data with
// the stale flag set, or a source_unavailable error (exit code 6) when there
// is nothing cached.
func (c *Client) fetchOffline(req Request, now time.Time) (Result, error) {
	if c.cache != nil {
		if res, ok := c.cache.peek(req.Source, req.URL, req.TTL, now); ok {
			return res, nil
		}
	}
	return Result{}, &Error{
		Type:     ErrTypeSourceUnavailable,
		ExitCode: exitCodeNetwork,
		URL:      req.URL,
		Attempts: 0,
		Err:      nil,
	}
}

// doWithRetries runs the attempt loop: at most MaxRetries retries, only for
// 5xx and dropped connections, with a growing wait between attempts.
func (c *Client) doWithRetries(ctx context.Context, req Request) (Result, error) {
	hostname, authority, err := hostParts(req.URL)
	if err != nil {
		return Result{}, err
	}
	if err := c.checkTestMode(hostname); err != nil {
		return Result{}, err
	}

	attempts := 1 + c.maxRetries
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			c.sleep(c.baseWait << (attempt - 1))
		}
		res, err := c.doOnce(ctx, req, authority)
		if err == nil {
			return res, nil
		}
		if !retriable(err) {
			return Result{}, err
		}
		lastErr = err
	}
	if hxErr, ok := lastErr.(*Error); ok {
		hxErr.Attempts = attempts
	}
	return Result{}, lastErr
}

// doOnce performs a single attempt: it takes the per-host slot, does the GET,
// classifies the outcome and releases the slot.
func (c *Client) doOnce(ctx context.Context, req Request, host string) (Result, error) {
	release, err := c.acquire(ctx, host)
	if err != nil {
		return Result{}, err
	}
	defer release()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, req.URL, nil)
	if err != nil {
		return Result{}, fmt.Errorf("httpx: no se pudo preparar la petición a %s: %w", req.URL, err)
	}
	httpReq.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return Result{}, &Error{
			Type:     ErrTypeNetwork,
			ExitCode: exitCodeNetwork,
			URL:      req.URL,
			Attempts: 1,
			Err:      err,
		}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Result{}, &Error{
			Type:       ErrTypeNetwork,
			ExitCode:   exitCodeNetwork,
			URL:        req.URL,
			Attempts:   1,
			StatusCode: resp.StatusCode,
			Err:        err,
		}
	}

	switch {
	case resp.StatusCode == http.StatusForbidden:
		return Result{}, &Error{
			Type:       ErrTypeBlocked,
			ExitCode:   exitCodeUpstream,
			StatusCode: resp.StatusCode,
			URL:        req.URL,
			Attempts:   1,
		}
	case resp.StatusCode == http.StatusTooManyRequests:
		return Result{}, &Error{
			Type:       ErrTypeRateLimited,
			ExitCode:   exitCodeUpstream,
			StatusCode: resp.StatusCode,
			URL:        req.URL,
			Attempts:   1,
		}
	case resp.StatusCode >= 500:
		return Result{}, &Error{
			Type:       ErrTypeUpstreamUnavailable,
			ExitCode:   exitCodeUpstream,
			StatusCode: resp.StatusCode,
			URL:        req.URL,
			Attempts:   1,
		}
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		if isAntiBotPage(resp.Header, body) {
			return Result{}, &Error{
				Type:       ErrTypeBlocked,
				ExitCode:   exitCodeUpstream,
				StatusCode: resp.StatusCode,
				URL:        req.URL,
				Attempts:   1,
			}
		}
		return Result{
			Body:        body,
			ContentType: resp.Header.Get("Content-Type"),
			StatusCode:  resp.StatusCode,
			URL:         req.URL,
			RetrievedAt: c.clock.Now(),
		}, nil
	default:
		// Other statuses (404, 410, ...) are handed back untouched: the
		// source knows whether that status means the web changed its shape.
		return Result{
			Body:        body,
			ContentType: resp.Header.Get("Content-Type"),
			StatusCode:  resp.StatusCode,
			URL:         req.URL,
			RetrievedAt: c.clock.Now(),
		}, nil
	}
}

// checkTestMode enforces the PR-test rule (ARRANQUE §10): no test touches the
// network, so under `go test` (or with the explicit option) any host other
// than 127.0.0.1 fails before a socket is opened.
func (c *Client) checkTestMode(host string) error {
	if !c.testMode && !testing.Testing() {
		return nil
	}
	if host != testModeHost {
		return fmt.Errorf("httpx: en modo test solo se permite el host %s, no %q", testModeHost, host)
	}
	return nil
}

// acquire takes the one-request-at-a-time slot of a host. It blocks until the
// slot is free or the context is done.
func (c *Client) acquire(ctx context.Context, host string) (func(), error) {
	slot := c.slotFor(host)
	select {
	case slot <- struct{}{}:
		return func() { <-slot }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// slotFor returns the buffered channel that serializes access to a host.
func (c *Client) slotFor(host string) chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	slot, ok := c.slots[host]
	if !ok {
		slot = make(chan struct{}, 1)
		c.slots[host] = slot
	}
	return slot
}

// hostParts splits a URL into its bare hostname (for the test-mode guard)
// and its host:port authority (for the per-host slot, so two ports of the
// same host, as in test servers, do not block each other).
func hostParts(rawURL string) (string, string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", "", fmt.Errorf("httpx: URL inválida %q: %w", rawURL, err)
	}
	if u.Hostname() == "" {
		return "", "", fmt.Errorf("httpx: la URL %q no tiene host", rawURL)
	}
	return u.Hostname(), u.Host, nil
}
