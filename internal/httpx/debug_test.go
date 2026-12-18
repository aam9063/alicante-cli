package httpx

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// The debug log of AGENTS.md §2 (DEUDA-01 S1): with ALICANTE_DEBUG=1 the
// client explains its requests and its cache decisions on stderr, and with
// the variable unset it writes nothing at all. The URLs travel redacted
// (no userinfo, the P-07 query values masked) and the body or the headers
// of a request never travel (the body of a write carries the data of the
// person).

// captureDebugStderr swaps the process stderr for a pipe, runs the given
// function and returns what stderr received.
func captureDebugStderr(t *testing.T, run func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	old := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = old }()
	run()
	_ = w.Close()
	out, _ := io.ReadAll(r)
	return string(out)
}

// fixedClockAt is a clock that answers one fixed moment (the client takes
// an explicit clock; the debug durations read it too).
type fixedClockAt struct{ base time.Time }

func (f fixedClockAt) Now() time.Time { return f.base }

// TestFetchDebugLinesForRequestAndCache: one polite GET against a loopback
// double produces the request-start line, the cache-miss line, the HTTP
// status line and the store line on stderr, and the second read is served
// from the cache with its own line. Nothing of the debug goes to stdout
// (the client has no stdout at all), and the P-07 query values stay masked.
func TestFetchDebugLinesForRequestAndCache(t *testing.T) {
	var gotQuery string
	mux := http.NewServeMux()
	mux.HandleFunc("/datos", func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte("contenido de la página"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_DEBUG", "1")

	c := New(Options{Version: "test", Cache: NewCache(nil), Clock: fixedClockAt{base: time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)}})
	var stderr string
	stderr = captureDebugStderr(t, func() {
		if _, err := c.Fetch(context.Background(), Request{
			Source: "prueba",
			URL:    srv.URL + "/datos?documentoIdentidad=00000000T",
			TTL:    time.Hour,
		}); err != nil {
			t.Errorf("first fetch: %v", err)
		}
	})
	for _, want := range []string{
		"debug: httpx: GET " + srv.URL + "/datos?documentoIdentidad=%5B%5BDATO_OCULTO%5D%5D: sin respuesta en caché",
		"debug: httpx: GET " + srv.URL + "/datos?documentoIdentidad=%5B%5BDATO_OCULTO%5D%5D: petición (intento)",
		"debug: httpx: GET " + srv.URL + "/datos?documentoIdentidad=%5B%5BDATO_OCULTO%5D%5D: HTTP 200",
		"guardada en caché (TTL 1h0m0s)",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr %q does not carry %q", stderr, want)
		}
	}
	if strings.Contains(stderr, "00000000T") {
		t.Errorf("stderr %q carries the raw P-07 query value", stderr)
	}
	// Second read: the cache serves it.
	stderr = captureDebugStderr(t, func() {
		if _, err := c.Fetch(context.Background(), Request{
			Source: "prueba",
			URL:    srv.URL + "/datos?documentoIdentidad=00000000T",
			TTL:    time.Hour,
		}); err != nil {
			t.Errorf("second fetch: %v", err)
		}
	})
	if !strings.Contains(stderr, "la caché sirve la respuesta") {
		t.Errorf("second read stderr %q does not say the cache served it", stderr)
	}
	if strings.Contains(stderr, "petición (intento)") {
		t.Errorf("second read dialed the network: stderr %q", stderr)
	}
	if gotQuery != "documentoIdentidad=00000000T" {
		t.Errorf("the double saw query %q: the debug redaction must never change the request", gotQuery)
	}
}

// TestFetchDebugOfflineDecision pins the offline line: --offline with
// nothing cached says the cache has nothing, without any socket opened.
func TestFetchDebugOfflineDecision(t *testing.T) {
	t.Setenv("ALICANTE_DEBUG", "1")
	c := New(Options{Version: "test", Cache: NewCache(nil), Clock: fixedClockAt{base: time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)}})
	stderr := captureDebugStderr(t, func() {
		_, err := c.Fetch(context.Background(), Request{
			Source:  "prueba",
			URL:     "http://127.0.0.1:1/datos",
			TTL:     time.Hour,
			Offline: true,
		})
		if err == nil {
			t.Error("offline without cache answered without error")
		}
	})
	if !strings.Contains(stderr, "modo sin red: la caché no tiene nada que servir") {
		t.Errorf("stderr %q does not carry the offline decision", stderr)
	}
	if strings.Contains(stderr, "petición (intento)") {
		t.Errorf("an offline fetch opened a socket: stderr %q", stderr)
	}
}

// TestFetchWithoutDebugWritesNothing: with the variable unset the client
// writes no debug byte, so today's stderr stays byte for byte.
func TestFetchWithoutDebugWritesNothing(t *testing.T) {
	os.Unsetenv("ALICANTE_DEBUG")
	mux := http.NewServeMux()
	mux.HandleFunc("/datos", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("contenido"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := New(Options{Version: "test", Cache: NewCache(nil), Clock: fixedClockAt{base: time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)}})
	stderr := captureDebugStderr(t, func() {
		if _, err := c.Fetch(context.Background(), Request{
			Source: "prueba",
			URL:    srv.URL + "/datos",
			TTL:    time.Hour,
		}); err != nil {
			t.Errorf("fetch: %v", err)
		}
	})
	if stderr != "" {
		t.Errorf("stderr = %q with the variable off, want nothing", stderr)
	}
}
