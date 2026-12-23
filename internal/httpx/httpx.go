package httpx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/output"
)

// Defaults for Options zero values.
const (
	defaultTimeout  = 30 * time.Second
	defaultMaxRetry = 3
	defaultBaseWait = 500 * time.Millisecond
)

// repoURL is the contact address of the operator inside the User-Agent.
const repoURL = "+https://github.com/aam9063/alicante-cli"

// user-agent prefix demanded by ARRANQUE §3 P-06: our own client, never a
// fake browser.
const userAgentPrefix = "alicante-cli/"

// testModeHost is the only host a test run may dial (ARRANQUE §10: no PR test
// touches the network).
const testModeHost = "127.0.0.1"

// maxRedirects caps the redirect chain of one attempt, like the default of
// net/http. Passing the cap hands back the last redirect response instead of
// inventing a new failure kind.
const maxRedirects = 10

// allowedMethods are the two methods a Request may carry (CITA-03: the reads
// the sources already do, and the single write the citaprevia API needs).
var allowedMethods = map[string]bool{
	http.MethodGet:  true,
	http.MethodPost: true,
}

// Request describes one polite request against a source: a GET read (the
// default) or, since CITA-03, a POST write.
type Request struct {
	// Source is the cache namespace: the source identifier of ARRANQUE §2
	// (for example "edictos" or "cita"). It is required.
	Source string
	// URL is the document to fetch.
	URL string
	// Method is the HTTP method: empty means GET (every read of every
	// source). Only GET and POST are accepted (CITA-03: the only write the
	// citaprevia API needs). Everything the GET path guarantees — the
	// User-Agent, the allowlist, the test-mode guard, the per-host slot —
	// applies to a POST unchanged; a POST is never cached and never retried
	// (P-06/P-11: never two bookings).
	Method string
	// Body is the optional request body of a POST. It is required with a
	// POST and forbidden with a GET.
	Body []byte
	// ContentType is the Content-Type header of Body, sent only when a body
	// is set. Defaults to no header (a GET); the citaprevia writes set
	// "application/json".
	ContentType string
	// Headers are extra request headers, applied after the User-Agent and the
	// Content-Type so a source can negotiate a representation (the open-data
	// API of the BOE answers JSON only when the request asks for it). They are
	// only ever set by the source packages of this repository: a caller never
	// brings a header from outside.
	Headers map[string]string
	// TTL is the cache freshness window of this source (ARRANQUE §7.2). Zero
	// disables caching for this request: nothing is stored, and under
	// --offline it fails with source_unavailable because there is nothing to
	// serve. A non-GET request is never cached, whatever its TTL.
	TTL time.Duration
	// Cacheable, when set, answers whether a 2xx body is data of the source.
	// A body it rejects (an error page served with a 200) is returned to the
	// caller but never stored, so the next request asks the source again.
	Cacheable func(body []byte) bool
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
	// AllowedHosts is the opt-in allowlist of this request: when it is not
	// empty, only the hosts named here are fetched — in the initial URL and
	// in every redirect hop — and anything else is refused before a socket
	// is opened, whatever the mode (test or production). An entry is a
	// hostname ("www.alicante.es", any port of that host) or hostname:port
	// ("127.0.0.1:8080", one port only). Empty disables the allowlist.
	AllowedHosts []string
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
	// Timeout is the per-attempt timeout handed to http.Client; it covers one
	// attempt including its redirect chain, not the whole Fetch. The worst
	// case of one Fetch is therefore 1 + MaxRetries attempts, each up to
	// Timeout, plus the growing backoff waits in between:
	// (1 + MaxRetries) * Timeout + BaseWait * (2^MaxRetries - 1).
	// Defaults to 30s.
	Timeout time.Duration
	// MaxRetries is the retry budget for 5xx and dropped connections
	// (ARRANQUE §3 P-06: three at most). Defaults to 3; values above 3 are
	// clamped to 3.
	MaxRetries int
	// BaseWait is the first backoff wait; it doubles on every retry.
	// Defaults to 500ms.
	BaseWait time.Duration
	// Clock is the explicit time dependency. Defaults to the system clock.
	Clock Clock
	// Sleep pauses between retries. It receives the request context and
	// returns context.Canceled (or the context error) when the caller stops
	// the fetch during the wait; the client then aborts without retrying.
	// Defaults to a timer wait that ends early on cancellation. Tests inject
	// a recorder instead of waiting.
	Sleep func(ctx context.Context, d time.Duration) error
	// TestMode refuses any host other than 127.0.0.1 — in the initial URL and
	// in every redirect hop — before dialling. It is also active
	// automatically whenever the code runs under `go test`.
	TestMode bool
	// Cache is the per-source cache. A nil cache disables caching.
	Cache *Cache
}

// Client is the common HTTP client of every source package.
type Client struct {
	transport  http.RoundTripper
	timeout    time.Duration
	clock      Clock
	sleep      func(ctx context.Context, d time.Duration) error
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
	if maxRetries > defaultMaxRetry {
		// P-06: three retries at most, whatever the caller asks for. It also
		// keeps the backoff shift within integer range.
		maxRetries = defaultMaxRetry
	}
	baseWait := opts.BaseWait
	if baseWait <= 0 {
		baseWait = defaultBaseWait
	}
	sleep := opts.Sleep
	if sleep == nil {
		sleep = waitSleep
	}
	return &Client{
		transport:  nil, // nil Transport: net/http uses http.DefaultTransport.
		timeout:    timeout,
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

// waitSleep is the default backoff wait: it ends early when the caller
// cancels the context.
func waitSleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Fetch performs one polite request and returns the body with its freshness
// data. Non-2xx statuses other than the classified ones (403, 429, 5xx,
// anti-bot pages) come back as a Result with their status code so the source
// package decides what they mean for its own contract (for example code 7
// when a known URL now answers 404).
//
// A POST write never touches the cache — nothing is stored, nothing is
// served from it — and has no retry budget (CITA-03, P-06/P-11: never two
// bookings). --offline never sends: a write asked in offline mode is
// refused before any socket.
func (c *Client) Fetch(ctx context.Context, req Request) (Result, error) {
	if req.Source == "" {
		return Result{}, fmt.Errorf("httpx: falta el identificador de la fuente")
	}
	if req.URL == "" {
		return Result{}, fmt.Errorf("httpx: falta la URL para la fuente %s", req.Source)
	}
	method := req.Method
	if method == "" {
		method = http.MethodGet
	}
	if !allowedMethods[method] {
		return Result{}, fmt.Errorf("httpx: el método %s no está permitido: solo GET y POST", method)
	}
	if method == http.MethodPost && len(req.Body) == 0 {
		return Result{}, fmt.Errorf("httpx: una petición POST necesita cuerpo")
	}
	if method == http.MethodGet && len(req.Body) > 0 {
		return Result{}, fmt.Errorf("httpx: una petición GET no lleva cuerpo")
	}
	isWrite := method != http.MethodGet
	if isWrite && req.Offline {
		return Result{}, fmt.Errorf("httpx: el modo sin red nunca envía: no se puede hacer un POST con --offline")
	}
	now := c.clock.Now()

	if req.Offline {
		_, cached := c.cachePeekForDebug(req, now)
		if cached {
			output.Debugf("httpx: %s %s: modo sin red: la caché sirve la respuesta", method, redactedURL(req.URL))
		} else {
			output.Debugf("httpx: %s %s: modo sin red: la caché no tiene nada que servir", method, redactedURL(req.URL))
		}
		return c.fetchOffline(req, now)
	}
	if !isWrite && !req.Refresh && req.TTL > 0 && c.cache != nil {
		if res, ok := c.cache.get(req.Source, req.URL, req.TTL, now); ok {
			output.Debugf("httpx: %s %s: la caché sirve la respuesta (TTL %s, sin red)", method, redactedURL(req.URL), req.TTL)
			return res, nil
		}
		output.Debugf("httpx: %s %s: sin respuesta en caché dentro de su TTL: se consulta la fuente", method, redactedURL(req.URL))
	}
	if req.Refresh {
		output.Debugf("httpx: %s %s: --refresh: se ignora la caché y se vuelve a consultar la fuente", method, redactedURL(req.URL))
	}

	res, err := c.doWithRetries(ctx, req, method, isWrite)
	if err != nil {
		return Result{}, err
	}
	// Only a 2xx body is data of the source: a 404 or a 3xx describes the
	// fetch, and caching it would let --offline serve an error page as data.
	// A write is never cached either: a booking is a new state of the
	// server, not a document of the source (CITA-03).
	if !isWrite && req.TTL > 0 && c.cache != nil && res.StatusCode >= 200 && res.StatusCode < 300 && (req.Cacheable == nil || req.Cacheable(res.Body)) {
		c.cache.set(req.Source, req.URL, res)
		output.Debugf("httpx: %s %s: respuesta HTTP %d guardada en caché (TTL %s)", method, redactedURL(req.URL), res.StatusCode, req.TTL)
	}
	return res, nil
}

// cachePeekForDebug answers whether --offline would find something in the
// cache, so the debug line can say what the decision was before fetchOffline
// makes it. It reads the same entries fetchOffline reads and changes nothing.
func (c *Client) cachePeekForDebug(req Request, now time.Time) (Result, bool) {
	if c.cache == nil {
		return Result{}, false
	}
	return c.cache.peek(req.Source, req.URL, req.TTL, now)
}

// fetchOffline serves the cache without touching the network: stale data with
// the stale flag set, or a source_unavailable error (exit code 6) when there
// is nothing cached. A request with TTL 0 never stored anything, so offline
// it always fails with source_unavailable.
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
// 5xx and dropped connections, with a growing wait between attempts. A
// canceled context aborts the loop immediately, also in the middle of a wait.
// A write has a single attempt, no backoff: never two bookings (CITA-03,
// P-06/P-11).
func (c *Client) doWithRetries(ctx context.Context, req Request, method string, isWrite bool) (Result, error) {
	hostname, hostPort, err := hostParts(req.URL)
	if err != nil {
		return Result{}, err
	}
	// The allowlist is checked before the test-mode guard on purpose: a
	// refusal it owns (outside_sede, exit 2) must not be masked by the
	// test-only guard, so its tests observe the allowlist, not the guard.
	if err := c.checkAllowedHosts(hostname, hostPort, req.AllowedHosts, req.URL); err != nil {
		return Result{}, err
	}
	if err := c.checkTestMode(hostname, req.URL); err != nil {
		return Result{}, err
	}

	attempts := 1 + c.maxRetries
	if isWrite {
		attempts = 1
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return Result{}, canceledErr(req.URL, attempt, err)
		}
		if attempt > 0 {
			if err := c.sleep(ctx, c.baseWait<<(attempt-1)); err != nil {
				return Result{}, canceledErr(req.URL, attempt, err)
			}
		}
		res, err := c.doOnce(ctx, req, method, hostname)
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

// doOnce performs a single attempt: it takes the per-host slot, does the
// request (revalidating every redirect hop), classifies the outcome and
// releases the slot.
func (c *Client) doOnce(ctx context.Context, req Request, method, hostname string) (Result, error) {
	held := &slotHold{client: c, allowed: req.AllowedHosts}
	release, err := c.acquire(ctx, hostname)
	if err != nil {
		return Result{}, canceledErr(req.URL, 1, err)
	}
	held.host = hostname
	held.release = release
	defer held.releaseSlot()
	// The debug log of the attempt (AGENTS.md §2, DEUDA-01 S1): the method,
	// the redacted URL (no userinfo, P-07 values masked) and, at the end,
	// the status and the duration of the attempt. Nothing of the request
	// body or the headers ever travels here: the body of a write carries
	// the data of the person.
	start := c.clock.Now()
	output.Debugf("httpx: %s %s: petición (intento)", method, redactedURL(req.URL))
	defer func() {
		output.Debugf("httpx: %s %s: intento terminado en %s", method, redactedURL(req.URL), c.clock.Now().Sub(start).Round(time.Millisecond))
	}()

	var reqBody io.Reader
	if len(req.Body) > 0 {
		// A fresh reader per attempt: a retry (only possible for a GET, which
		// never carries one) and the single write attempt each read the body
		// from the start.
		reqBody = bytes.NewReader(req.Body)
	}
	httpReq, err := http.NewRequestWithContext(ctx, method, req.URL, reqBody)
	if err != nil {
		return Result{}, fmt.Errorf("httpx: no se pudo preparar la petición a %s: %w", redactedURL(req.URL), err)
	}
	httpReq.Header.Set("User-Agent", c.userAgent)
	if len(req.Body) > 0 && req.ContentType != "" {
		httpReq.Header.Set("Content-Type", req.ContentType)
	}
	for name, value := range req.Headers {
		httpReq.Header.Set(name, value)
	}

	resp, err := c.attemptClient(held, method).Do(httpReq)
	if err != nil {
		return Result{}, c.classifyDoError(ctx, req.URL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		if ctx.Err() != nil {
			return Result{}, canceledErr(req.URL, 1, err)
		}
		return Result{}, &Error{
			Type:       ErrTypeNetwork,
			ExitCode:   exitCodeNetwork,
			URL:        req.URL,
			Attempts:   1,
			StatusCode: resp.StatusCode,
			Err:        err,
		}
	}
	// The status of the attempt, next to its duration (AGENTS.md §2).
	output.Debugf("httpx: %s %s: HTTP %d", method, redactedURL(req.URL), resp.StatusCode)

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
		// They are never cached (Fetch only stores 2xx).
		return Result{
			Body:        body,
			ContentType: resp.Header.Get("Content-Type"),
			StatusCode:  resp.StatusCode,
			URL:         req.URL,
			RetrievedAt: c.clock.Now(),
		}, nil
	}
}

// classifyDoError turns an error of http.Client.Do into the classified form.
// A canceled context is the caller's own decision and is never retried; a
// redirect hop refused by the test-mode guard comes already classified;
// anything else is a dropped or failed connection.
func (c *Client) classifyDoError(ctx context.Context, rawURL string, err error) error {
	if ctx.Err() != nil || errors.Is(err, context.Canceled) {
		return canceledErr(rawURL, 1, err)
	}
	var hxErr *Error
	if errors.As(err, &hxErr) {
		return hxErr
	}
	return &Error{
		Type:     ErrTypeNetwork,
		ExitCode: exitCodeNetwork,
		URL:      rawURL,
		Attempts: 1,
		Err:      err,
	}
}

// attemptClient builds the client of one attempt: it carries the per-attempt
// timeout and a redirect policy that revalidates every hop — the allowlist of
// the request, the test-mode guard of ARRANQUE §10 and the per-host slot,
// which moves along with the redirect chain.
//
// A non-GET request never follows a redirect: 307 and 308 tell net/http to
// repeat the request with the same method and body, so a redirect loop would
// put one write after another on the wire (review CITA-03, JD-B-005). The 3xx
// comes back as a Result with its status code and the source layer decides
// what it means for its own contract.
func (c *Client) attemptClient(held *slotHold, method string) *http.Client {
	return &http.Client{
		Timeout:   c.timeout,
		Transport: c.transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if method != http.MethodGet {
				return http.ErrUseLastResponse
			}
			if len(via) >= maxRedirects {
				// Keep the standard redirect cap: hand back the last
				// redirect response, which the caller reads like any other
				// non-2xx.
				return http.ErrUseLastResponse
			}
			// net/http runs CheckRedirect before it dials the hop, so a
			// host outside the allowlist is refused with no socket opened.
			host := req.URL.Hostname()
			if err := c.checkAllowedHosts(host, requestHostPort(req.URL), held.allowed, req.URL.String()); err != nil {
				return err
			}
			if err := c.checkTestMode(host, req.URL.String()); err != nil {
				return err
			}
			if err := held.swapTo(req.Context(), host); err != nil {
				return canceledErr(req.URL.String(), 1, err)
			}
			return nil
		},
	}
}

// slotHold is the per-host slot held during one attempt, including its
// redirect hops: when a hop lands on another host the slot moves with it, so
// there is never more than one request in flight per host (P-06).
type slotHold struct {
	client  *Client
	host    string
	release func()
	allowed []string
}

// swapTo releases the slot of the previous host and takes the one of the new
// hop host. A hop on the same host keeps the slot already held.
func (h *slotHold) swapTo(ctx context.Context, host string) error {
	if host == h.host {
		return nil
	}
	h.releaseSlot()
	release, err := h.client.acquire(ctx, host)
	if err != nil {
		return err
	}
	h.host = host
	h.release = release
	return nil
}

// releaseSlot frees the currently held slot, if any.
func (h *slotHold) releaseSlot() {
	if h.release != nil {
		h.release()
		h.release = nil
	}
}

// checkTestMode enforces the PR-test rule (ARRANQUE §10): no test touches the
// network, so under `go test` (or with the explicit option) any host other
// than 127.0.0.1 — in the initial URL or in a redirect hop — is refused
// before a socket is opened.
func (c *Client) checkTestMode(host, rawURL string) error {
	if !c.testMode && !testing.Testing() {
		return nil
	}
	if host != testModeHost {
		return &Error{
			Type:     ErrTypeTestRefused,
			ExitCode: exitCodeNetwork,
			URL:      rawURL,
			Attempts: 0,
		}
	}
	return nil
}

// checkAllowedHosts enforces the opt-in allowlist of the request (the L3
// rule of SEDE-03 generalized): with a non-empty list, a host outside it —
// in the initial URL or in a redirect hop — is refused before a socket is
// opened, test mode and production alike. The refusal is outside_sede, exit
// code 2: the destination is never reached. An entry is a bare hostname (any
// port of that host) or hostname:port (one port only); the request side is
// normalized by requestHostPort, so the default ports of a scheme never
// distinguish an allowed host from itself.
func (c *Client) checkAllowedHosts(hostname, hostPort string, allowed []string, rawURL string) error {
	if len(allowed) == 0 {
		return nil
	}
	for _, a := range allowed {
		if a == hostPort || a == hostname {
			return nil
		}
	}
	return &Error{
		Type:     ErrTypeOutsideSede,
		ExitCode: exitCodeOutsideSede,
		URL:      rawURL,
		Attempts: 0,
	}
}

// requestHostPort normalizes the host of a URL for the allowlist comparison:
// hostname plus port, except when the port is the scheme's default (80 or
// 443), which is dropped so "https://www.alicante.es" and
// "https://www.alicante.es:443" are the same host.
func requestHostPort(u *url.URL) string {
	host := u.Hostname()
	port := u.Port()
	if port == "" || (u.Scheme == "https" && port == "443") || (u.Scheme == "http" && port == "80") {
		return host
	}
	return host + ":" + port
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

// slotFor returns the buffered channel that serializes access to a host. The
// key is the bare hostname (P-06: one request at a time per host), so two
// ports of the same server share one slot.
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

// hostParts returns the bare hostname of the URL and its normalized
// host:port form: the keys of the test-mode guard, of the allowlist and of
// the per-host slot.
func hostParts(rawURL string) (string, string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", "", fmt.Errorf("httpx: URL inválida %s: %w", redactedURL(rawURL), err)
	}
	if u.Hostname() == "" {
		return "", "", fmt.Errorf("httpx: la URL %s no tiene host", redactedURL(rawURL))
	}
	return u.Hostname(), requestHostPort(u), nil
}
