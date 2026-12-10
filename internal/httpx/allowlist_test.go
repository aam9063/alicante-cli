package httpx_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/aam9063/alicante-cli/internal/httpx"
)

// loopbackPort returns the port of a loopback httptest server: the part of
// its address an allowlist entry can pin (two loopback servers share the
// 127.0.0.1 hostname but not the port).
func loopbackPort(t *testing.T, rawURL string) string {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parsing %s: %v", rawURL, err)
	}
	if u.Port() == "" {
		t.Fatalf("%s carries no port", rawURL)
	}
	return u.Port()
}

// redirectServer serves a redirect to to for every request and counts the
// requests it receives, so a test can prove a redirect was offered and the
// refused hop was never dialed.
func redirectServer(t *testing.T, to string) (*httptest.Server, *int32) {
	t.Helper()
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		http.Redirect(w, r, to, http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

// BLOCKER (SEDE-03): the allowlist must hold in production mode, not only
// under `go test`. TestMode stays false and every server here is 127.0.0.1,
// the one host the test-mode guard accepts, so the refusal below can only
// come from Request.AllowedHosts: an initial URL outside the list is refused
// before a socket is opened.
func TestRequestAllowedHostsRefusesTheInitialURL(t *testing.T) {
	allowed, allowedHits := redirectServer(t, "http://127.0.0.1:1/never")
	foreign, foreignHits := redirectServer(t, "http://127.0.0.1:1/never")

	c, _, _ := newTestClient(t, httpx.Options{})
	_, err := c.Fetch(context.Background(), httpx.Request{
		Source:       "test",
		URL:          foreign.URL,
		AllowedHosts: []string{"127.0.0.1:" + loopbackPort(t, allowed.URL)},
	})
	wantHTTPError(t, err, httpx.ErrTypeOutsideSede, 2)
	if got := atomic.LoadInt32(foreignHits); got != 0 {
		t.Errorf("the refused host was dialed %d times, want 0 sockets", got)
	}
	if got := atomic.LoadInt32(allowedHits); got != 0 {
		t.Errorf("the allowed host was dialed %d times, want 0 (nothing was fetched)", got)
	}
}

// BLOCKER (SEDE-03): a redirect hop outside the allowlist is refused before
// its socket is opened, in production mode too (same setup as above: the hop
// host is 127.0.0.1, so the test-mode guard stays silent and only the
// allowlist can refuse it).
func TestRequestAllowedHostsRefusesTheRedirectHop(t *testing.T) {
	hop, hopHits := redirectServer(t, "http://127.0.0.1:1/never")
	start, startHits := redirectServer(t, hop.URL)

	c, _, _ := newTestClient(t, httpx.Options{})
	_, err := c.Fetch(context.Background(), httpx.Request{
		Source:       "test",
		URL:          start.URL,
		AllowedHosts: []string{"127.0.0.1:" + loopbackPort(t, start.URL)},
	})
	wantHTTPError(t, err, httpx.ErrTypeOutsideSede, 2)
	if got := atomic.LoadInt32(startHits); got != 1 {
		t.Errorf("the allowed start host was hit %d times, want 1", got)
	}
	if got := atomic.LoadInt32(hopHits); got != 0 {
		t.Errorf("the refused hop was dialed %d times, want 0 sockets", got)
	}
}

// BLOCKER (SEDE-03): a redirect hop inside the allowlist is followed like
// any other, so the allowlist only cuts what it does not name.
func TestRequestAllowedHostsFollowsItsOwnRedirects(t *testing.T) {
	var hits int32
	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		if r.URL.Path == "/" {
			http.Redirect(w, r, srvURL+"/destino", http.StatusFound)
			return
		}
		fmt.Fprint(w, "ok")
	}))
	srvURL = srv.URL
	t.Cleanup(srv.Close)

	c, _, _ := newTestClient(t, httpx.Options{})
	res, err := c.Fetch(context.Background(), httpx.Request{
		Source:       "test",
		URL:          srv.URL,
		AllowedHosts: []string{"127.0.0.1:" + loopbackPort(t, srv.URL)},
	})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if string(res.Body) != "ok" {
		t.Errorf("Body = %q, want the body behind the redirect", res.Body)
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Errorf("server hits = %d, want 2 (start and its own redirect)", got)
	}
}

// BLOCKER (SEDE-03): an entry without port is a hostname entry: it matches
// any port of that host, the shape the sources use ("www.alicante.es").
func TestRequestAllowedHostsHostnameEntryMatchesAnyPort(t *testing.T) {
	hits, handler := hitCounter()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	c, _, _ := newTestClient(t, httpx.Options{})
	if _, err := c.Fetch(context.Background(), httpx.Request{
		Source:       "test",
		URL:          srv.URL,
		AllowedHosts: []string{"127.0.0.1"},
	}); err != nil {
		t.Fatalf("Fetch with the hostname entry: %v", err)
	}
	if got := atomic.LoadInt32(hits); got != 1 {
		t.Errorf("server hits = %d, want 1", got)
	}
}
