package httpx_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aam9063/alicante-cli/internal/httpx"
)

// The write tests cover the minimal POST support of CITA-03: one method on
// Request, one body, and the three invariants the parent fixed — the GET
// behaviour cannot change, a write is never cached, and a write is never
// retried (P-06/P-11: never two bookings). Every server here is loopback.

// postRecorder records what the fake server received: method, path, body and
// the headers alicante-cli must keep sending.
type postRecorder struct {
	hits        int32
	method      string
	path        string
	body        string
	contentType string
	userAgent   string
	respond     int
}

func (r *postRecorder) handler() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&r.hits, 1)
		body := make([]byte, req.ContentLength)
		_, _ = req.Body.Read(body)
		r.method = req.Method
		r.path = req.URL.Path
		r.body = string(body)
		r.contentType = req.Header.Get("Content-Type")
		r.userAgent = req.Header.Get("User-Agent")
		if r.respond == 0 {
			r.respond = http.StatusOK
		}
		w.WriteHeader(r.respond)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}
}

func postClient(t *testing.T) *httpx.Client {
	t.Helper()
	return httpx.New(httpx.Options{Version: "test", Cache: httpx.NewCache(nil)})
}

// TestPostSendsBodyAndKeepsTheGETHeaders: a write carries its JSON body and
// the same honest User-Agent every read carries (P-06); nothing else changes.
func TestPostSendsBodyAndKeepsTheGETHeaders(t *testing.T) {
	rec := &postRecorder{}
	srv := httptest.NewServer(rec.handler())
	t.Cleanup(srv.Close)

	c := postClient(t)
	res, err := c.Fetch(context.Background(), httpx.Request{
		Source:       "cita",
		URL:          srv.URL + "/crear-cita-previa",
		Method:       http.MethodPost,
		Body:         []byte(`{"idServicio":"R"}`),
		ContentType:  "application/json",
		AllowedHosts: allowedLoopback(t, srv),
	})
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	if string(res.Body) != `{"ok":true}` {
		t.Errorf("POST body = %q", res.Body)
	}
	if rec.hits != 1 {
		t.Errorf("the fake server received %d requests, want exactly 1", rec.hits)
	}
	if rec.method != http.MethodPost {
		t.Errorf("the server saw method %q, want POST", rec.method)
	}
	if rec.body != `{"idServicio":"R"}` {
		t.Errorf("the server saw body %q", rec.body)
	}
	if rec.contentType != "application/json" {
		t.Errorf("the server saw Content-Type %q, want application/json", rec.contentType)
	}
	if !strings.HasPrefix(rec.userAgent, "alicante-cli/") {
		t.Errorf("the server saw User-Agent %q, want the alicante-cli one (P-06)", rec.userAgent)
	}
}

// TestPostIsNeverRetried: a write has no retry budget (P-06/P-11: never two
// bookings): a 5xx answers once and the client stops, with the classified
// error naming one attempt.
func TestPostIsNeverRetried(t *testing.T) {
	rec := &postRecorder{respond: http.StatusInternalServerError}
	srv := httptest.NewServer(rec.handler())
	t.Cleanup(srv.Close)

	c, _, sleep := newTestClient(t, httpx.Options{Cache: httpx.NewCache(nil)})
	_, err := c.Fetch(context.Background(), httpx.Request{
		Source:       "cita",
		URL:          srv.URL + "/crear-cita-previa",
		Method:       http.MethodPost,
		Body:         []byte(`{"idServicio":"R"}`),
		AllowedHosts: allowedLoopback(t, srv),
	})
	hxErr := wantHTTPError(t, err, httpx.ErrTypeUpstreamUnavailable, 5)
	if hxErr.Attempts != 1 {
		t.Errorf("attempts = %d, want 1: a write is never retried (P-06)", hxErr.Attempts)
	}
	if rec.hits != 1 {
		t.Errorf("the fake server received %d requests, want exactly 1", rec.hits)
	}
	if waits := sleep.recorded(); len(waits) != 0 {
		t.Errorf("a write waited between retries: %v", waits)
	}
}

// TestPostIsNeverCached: a write is never stored in the cache and never
// served from it, even when the request carries a TTL (the parent rule: a
// non-GET request is never cached).
func TestPostIsNeverCached(t *testing.T) {
	rec := &postRecorder{}
	srv := httptest.NewServer(rec.handler())
	t.Cleanup(srv.Close)

	c := postClient(t)
	req := httpx.Request{
		Source:       "cita",
		URL:          srv.URL + "/crear-cita-previa",
		Method:       http.MethodPost,
		Body:         []byte(`{"idServicio":"R"}`),
		TTL:          24 * 3600 * 1e9, // a TTL a GET would cache under
		AllowedHosts: allowedLoopback(t, srv),
	}
	if _, err := c.Fetch(context.Background(), req); err != nil {
		t.Fatalf("first POST: %v", err)
	}
	if _, err := c.Fetch(context.Background(), req); err != nil {
		t.Fatalf("second POST: %v", err)
	}
	if rec.hits != 2 {
		t.Errorf("the fake server received %d requests, want 2: the second POST must not be served from the cache", rec.hits)
	}
}

// TestOfflineRefusesWrites: --offline never sends: a write asked in offline
// mode is refused before any socket, whatever the cache holds.
func TestOfflineRefusesWrites(t *testing.T) {
	rec := &postRecorder{}
	srv := httptest.NewServer(rec.handler())
	t.Cleanup(srv.Close)

	c := postClient(t)
	_, err := c.Fetch(context.Background(), httpx.Request{
		Source:       "cita",
		URL:          srv.URL + "/crear-cita-previa",
		Method:       http.MethodPost,
		Body:         []byte(`{"idServicio":"R"}`),
		Offline:      true,
		AllowedHosts: allowedLoopback(t, srv),
	})
	if err == nil {
		t.Fatal("a write in offline mode must be refused")
	}
	if rec.hits != 0 {
		t.Errorf("the fake server received %d requests, want 0", rec.hits)
	}
}

// TestWriteValidation: the request shape is checked before anything is sent:
// only GET and POST exist, a POST needs a body and a GET cannot carry one.
func TestWriteValidation(t *testing.T) {
	c := postClient(t)
	for _, tc := range []struct {
		name string
		req  httpx.Request
	}{
		{name: "post without body", req: httpx.Request{Source: "cita", URL: "http://127.0.0.1:1/", Method: http.MethodPost}},
		{name: "get with body", req: httpx.Request{Source: "cita", URL: "http://127.0.0.1:1/", Body: []byte(`{}`)}},
		{name: "method other than get or post", req: httpx.Request{Source: "cita", URL: "http://127.0.0.1:1/", Method: http.MethodPut, Body: []byte(`{}`)}},
	} {
		if _, err := c.Fetch(context.Background(), tc.req); err == nil {
			t.Errorf("%s: want an error", tc.name)
		}
	}
}

// TestPostAllowlistStillApplies: the allowlist of the request covers the
// writes the same way it covers the reads: a POST to a host outside the
// allowlist is refused before a socket is opened (L3).
func TestPostAllowlistStillApplies(t *testing.T) {
	rec := &postRecorder{}
	srv := httptest.NewServer(rec.handler())
	t.Cleanup(srv.Close)

	c := postClient(t)
	_, err := c.Fetch(context.Background(), httpx.Request{
		Source:       "cita",
		URL:          srv.URL + "/crear-cita-previa",
		Method:       http.MethodPost,
		Body:         []byte(`{"idServicio":"R"}`),
		AllowedHosts: []string{"citaprevia.alicante.es"},
	})
	wantHTTPError(t, err, httpx.ErrTypeOutsideSede, 2)
	if rec.hits != 0 {
		t.Errorf("the fake server received %d requests, want 0: the refusal happens before the socket", rec.hits)
	}
}

// TestPostNeverFollowsRedirects (review CITA-03, JD-B-005): a 307/308 tells
// net/http to repeat the request with the same method and body, so a redirect
// loop would put one POST after another on the wire (ten were observed once).
// A write never follows a redirect: the 3xx comes back as a Result with its
// status code, and the source layer classifies what it means.
func TestPostNeverFollowsRedirects(t *testing.T) {
	var posts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&posts, 1)
		w.Header().Set("Location", "/crear-cita-previa")
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	t.Cleanup(srv.Close)

	c := postClient(t)
	res, err := c.Fetch(context.Background(), httpx.Request{
		Source:       "cita",
		URL:          srv.URL + "/crear-cita-previa",
		Method:       http.MethodPost,
		Body:         []byte(`{"idServicio":"R"}`),
		AllowedHosts: allowedLoopback(t, srv),
	})
	if err != nil {
		t.Fatalf("POST against a 307: %v", err)
	}
	if res.StatusCode != http.StatusTemporaryRedirect {
		t.Errorf("status = %d, want the 307 handed back for the source layer to classify", res.StatusCode)
	}
	if posts != 1 {
		t.Errorf("the fake server received %d POSTs, want exactly 1: a write never follows a redirect", posts)
	}
}

// TestGetWithoutBodyStillWorks pins the GET behaviour the write support must
// not change: no body on the wire, the same request the sources have always
// sent.
func TestGetWithoutBodyStillWorks(t *testing.T) {
	rec := &postRecorder{}
	srv := httptest.NewServer(rec.handler())
	t.Cleanup(srv.Close)

	c := postClient(t)
	if _, err := c.Fetch(context.Background(), httpx.Request{
		Source:       "cita",
		URL:          srv.URL + "/servicio",
		AllowedHosts: allowedLoopback(t, srv),
	}); err != nil {
		t.Fatalf("GET: %v", err)
	}
	if rec.method != http.MethodGet || rec.body != "" {
		t.Errorf("a plain GET changed: method %q body %q", rec.method, rec.body)
	}
}

// TestErrorRedactsSensitiveQueryParameters: the consulta URL of the citaprevia
// API carries the document of the person in its query, and the classified
// errors carry their URL: the document can never reach stderr through an
// error detail (P-07, CITA-03). The rendered text masks the value and keeps
// the parameter name; the structured URL field stays raw by documented
// contract (it is never rendered by the CLI).
func TestErrorRedactsSensitiveQueryParameters(t *testing.T) {
	c := postClient(t)
	_, err := c.Fetch(context.Background(), httpx.Request{
		Source: "cita",
		URL:    "http://127.0.0.1:1/consultar-cita-previa?codigoCita=X&tipoDocumento=1&documentoIdentidad=12345678Z",
	})
	if err == nil {
		t.Fatal("want an error")
	}
	var hxErr *httpx.Error
	if !errors.As(err, &hxErr) {
		t.Fatalf("want *httpx.Error, got %T: %v", err, err)
	}
	text := hxErr.Error()
	if strings.Contains(text, "12345678Z") {
		t.Errorf("the error carries the document in clear: %q", text)
	}
	if !strings.Contains(text, "documentoIdentidad=%5B%5BDATO_OCULTO%5D%5D") {
		t.Errorf("the error should keep the parameter name visible: %q", text)
	}
	if !strings.Contains(hxErr.URL, "documentoIdentidad=12345678Z") {
		t.Errorf("the structured URL field should keep the raw URL by contract: %q", hxErr.URL)
	}
}

// allowedLoopback returns the host:port entry the allowlist needs to reach a
// loopback fixture server.
func allowedLoopback(t *testing.T, srv *httptest.Server) []string {
	t.Helper()
	host := strings.TrimPrefix(srv.URL, "http://")
	return []string{host}
}
