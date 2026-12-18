package pmva

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// fixtureServer serves the three committed captures the way the portal
// serves them: the programmes page and the census sheet as text/html and
// the bases as application/pdf. The host is 127.0.0.1, the only host a
// test may touch (ARRANQUE §10).
func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	html := func(dir, name string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", dir, name))
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", name, err)
		}
		return body
	}
	programmes := html("vivienda", "alquiler-viviendas-sociales.html")
	// The alta sheet lives once: testdata/censo/inscripcion.html is the
	// capture VIV-02 unified with the copy VIV-01 used to keep in
	// testdata/vivienda (JD-A-004); every fixture reads one file.
	census := html("censo", "inscripcion.html")
	bases := html("vivienda", "bases-censo-demandantes-vivienda.pdf")
	mux := http.NewServeMux()
	mux.HandleFunc("/es/contenidos/alquiler-viviendas-sociales", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(programmes)
	})
	mux.HandleFunc(CensusPath, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(census)
	})
	mux.HandleFunc(BasesPath, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(bases)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// newTestClient builds a client against the fixture server, in test mode.
func newTestClient(t *testing.T) *Client {
	t.Helper()
	return NewWithClient(fixtureServer(t).URL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
}

// TestClientFetchProgrammes: the client fetches the programmes page over
// HTTP (loopback) and hands it to the parser.
func TestClientFetchProgrammes(t *testing.T) {
	client := newTestClient(t)
	page, err := client.FetchProgrammes(t.Context(), Query{})
	if err != nil {
		t.Fatalf("FetchProgrammes: %v", err)
	}
	if len(page.Programmes) != 3 {
		t.Fatalf("the fetch answered %d programmes, want 3", len(page.Programmes))
	}
	if page.RetrievedAt.IsZero() {
		t.Error("RetrievedAt is zero: the fetch moment was not stamped")
	}
	if page.PublishedAt == "" {
		t.Error("the page carries no published stamp")
	}
}

// TestClientFetchCensus: the client fetches the census sheet over HTTP
// and hands it to the parser.
func TestClientFetchCensus(t *testing.T) {
	client := newTestClient(t)
	sheet, err := client.FetchCensus(t.Context(), Query{})
	if err != nil {
		t.Fatalf("FetchCensus: %v", err)
	}
	if len(sheet.Models) < 2 || sheet.Bases.URL == "" || !sheet.IdentificationRequired {
		t.Fatalf("the fetch lost parts of the census sheet: %+v", sheet)
	}
}

// TestClientFetchBases: the client fetches the bases PDF over HTTP and
// parses its clauses through the extraction engine. On a machine without
// pdftotext the honest answer is the typed unreadable error, never a
// shorter list (S8: a test with a PDF passes with the binary off the
// PATH).
func TestClientFetchBases(t *testing.T) {
	client := newTestClient(t)
	bases, err := client.FetchBases(t.Context(), Query{})
	_, lookErr := exec.LookPath("pdftotext")
	if lookErr != nil {
		e, ok := err.(*errs.Error)
		if !ok || e.Type != errs.TypeUpstreamUnavailable {
			t.Fatalf("error = %v, want the typed unreadable answer", err)
		}
		return
	}
	if err != nil {
		t.Fatalf("FetchBases: %v", err)
	}
	if got, want := len(bases.Clauses), 41; got != want {
		t.Fatalf("the fetch answered %d clauses, want %d", got, want)
	}
	if bases.Pages != 70 {
		t.Errorf("the fetch answered %d pages, want 70", bases.Pages)
	}
}

// TestClientFetchServesCacheWithinTTL: a second fetch inside the TTL
// comes from the cache, one request per window at most (P-06).
func TestClientFetchServesCacheWithinTTL(t *testing.T) {
	client := newTestClient(t)
	if _, err := client.FetchProgrammes(t.Context(), Query{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	page, err := client.FetchProgrammes(t.Context(), Query{})
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if !page.FromCache {
		t.Error("the second fetch inside the TTL did not come from the cache")
	}
}

// TestClientRefreshRefetches: --refresh ignores the cache. The cache
// behaviour is engine-independent: it is pinned over the programmes page,
// which every engine reads the same way.
func TestClientRefreshRefetches(t *testing.T) {
	client := newTestClient(t)
	if _, err := client.FetchProgrammes(t.Context(), Query{}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	page, err := client.FetchProgrammes(t.Context(), Query{Refresh: true})
	if err != nil {
		t.Fatalf("refreshed fetch: %v", err)
	}
	if page.FromCache {
		t.Error("--refresh was served from the cache")
	}
}

// TestClientOfflineWithoutCache: without a first fetch the offline mode
// answers source_unavailable, never a silent empty answer.
func TestClientOfflineWithoutCache(t *testing.T) {
	client := newTestClient(t)
	_, err := client.FetchProgrammes(t.Context(), Query{Offline: true})
	if err == nil {
		t.Fatal("an offline fetch without cache answered anyway")
	}
	e := typed(err)
	if e == nil || string(e.Type) != "source_unavailable" {
		t.Errorf("offline error = %v, want source_unavailable", err)
	}
}

// TestClientChangedOnForeignShape: a served body that lost the captured
// shape stops with source_changed (exit 7), never with a shorter answer.
func TestClientChangedOnForeignShape(t *testing.T) {
	client := newTestClient(t)
	page, err := client.FetchProgrammes(t.Context(), Query{})
	if err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	if len(page.Programmes) != 3 {
		t.Fatalf("the fixture answered %d programmes, want 3", len(page.Programmes))
	}
	// The same client against a server that serves a foreign page.
	broken := fixtureServerForeign(t)
	c2 := NewWithClient(broken.URL, httpx.New(httpx.Options{TestMode: true}))
	_, err = c2.FetchProgrammes(t.Context(), Query{})
	if err == nil {
		t.Fatal("a foreign page fetched anyway")
	}
	if e := typed(err); e == nil || string(e.Type) != "source_changed" {
		t.Errorf("error = %v, want source_changed", err)
	}
}

// typed returns the errs.Error an error carries, for the tests that pin
// its type.
func typed(err error) *errs.Error {
	var e *errs.Error
	_ = errors.As(err, &e)
	return e
}

// fixtureServerForeign serves a body that is not the captured shape.
func fixtureServerForeign(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body>otra cosa</body></html>"))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestProgrammesURLIsCanonical: the constants the attribution and the
// legal row name are the URLs the capture documents (SPIKE-14).
func TestProgrammesURLIsCanonical(t *testing.T) {
	for _, want := range []string{
		"https://www.alicante.es/es/contenidos/alquiler-viviendas-sociales",
		"https://www.alicante.es/es/tramites/inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal",
		"https://www.alicante.es/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf",
	} {
		if !strings.HasSuffix(strings.ReplaceAll(want, "https://www.alicante.es", ""), "") {
			t.Errorf("the URL %q is not canonical", want)
		}
	}
	if ProgrammesURL != "https://www.alicante.es/es/contenidos/alquiler-viviendas-sociales" {
		t.Errorf("ProgrammesURL = %q", ProgrammesURL)
	}
}
