package sede

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// carpetaCaptureBytes loads the committed capture of the carpeta ciudadana
// landing (SPIKE-02 §6, full page of 2026-12-10): the only shape the parser
// is allowed to know.
func carpetaCaptureBytes(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", "carpeta-ciudadana.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// pageContents are the four contents the landing enumerates, verbatim
// of the page (SPIKE-02 §6, S6). The order is the page's own.
var pageContents = []string{
	"Tributos municipales",
	"Datos de empadronamiento",
	"Multas de tráfico",
	"Expedientes municipales y registro municipal de entrada y salida",
}

// TestParseCarpetaCapture parses the committed capture: the entry link the
// page offers for identification, resolved to its absolute URL, and the four
// contents the page lists, each with its literal text (T1, S5, S6).
func TestParseCarpetaCapture(t *testing.T) {
	accessURL, contents, err := parseCarpeta(carpetaCaptureBytes(t), retrieved, CarpetaURL)
	if err != nil {
		t.Fatalf("parseCarpeta: %v", err)
	}
	if want := "https://sedeelectronica.alicante.es/carpeta-ciudadana/identifica-clave.php"; accessURL != want {
		t.Errorf("access URL %q, want %q: the entry link of the landing is identifica-clave.php under the landing itself", accessURL, want)
	}
	if len(contents) != len(pageContents) {
		t.Fatalf("got %d contents %v, want the %d the page lists", len(contents), contents, len(pageContents))
	}
	for i, want := range pageContents {
		if contents[i] != want {
			t.Errorf("content %d = %q, want the verbatim text %q", i, contents[i], want)
		}
	}
}

// TestParseCarpetaNeverReturnsAnEmptyListAsSuccess is the failure direction
// of T1: a page whose list is missing or unreadable stops with source_changed
// (exit 7); it never answers an empty list, which an agent would read as «the
// carpeta has no contents».
func TestParseCarpetaNeverReturnsAnEmptyListAsSuccess(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{"no list at all", "<html><body><h1>Carpeta Ciudadana</h1></body></html>"},
		{"list with other contents", "<html><body><h3>¿Qué es la Carpeta Ciudadana?</h3><ul><li>Otra cosa.</li></ul><a href=\"identifica-clave.php\">Acceder a la Carpeta Ciudadana</a></body></html>"},
		{"one content missing", "<html><body><h3>¿Qué es la Carpeta Ciudadana?</h3><ul><li>Tributos municipales.</li><li>Datos de empadronamiento.</li><li>Multas de tráfico.</li></ul></body></html>"},
		{"no access link", "<html><body><h3>¿Qué es la Carpeta Ciudadana?</h3><ul><li>Tributos municipales.</li><li>Datos de empadronamiento.</li><li>Multas de tráfico.</li><li>Expedientes municipales y registro municipal de entrada y salida.</li></ul></body></html>"},
	} {
		_, _, err := parseCarpeta([]byte(tc.body), retrieved, CarpetaURL)
		if err == nil {
			t.Errorf("%s: parseCarpeta returned no error, want source_changed", tc.name)
			continue
		}
		var e *errs.Error
		if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
			t.Errorf("%s: error %v is not source_changed", tc.name, err)
		}
	}
}

// TestCarpetaFetchNeverFollowsIdentification is the hard rule of L3 through
// a fake server: the client reads the public landing and nothing else. Any
// request for the identification page (identifica-clave.php) fails the test,
// and the entry link still travels in the answer as data for the person.
func TestCarpetaFetchNeverFollowsIdentification(t *testing.T) {
	body := carpetaCaptureBytes(t)
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if strings.Contains(r.URL.Path, "identifica") {
			t.Errorf("the client requested the identification page %q: the landing is the only page this source reads (L3)", r.URL.Path)
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	c := NewClient(srv.URL, "0.1.0")
	carpeta, err := c.FetchCarpeta(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchCarpeta: %v", err)
	}
	if len(paths) != 1 {
		t.Fatalf("the client made %d requests (%v), want exactly one: the landing (P-06)", len(paths), paths)
	}
	if want := "https://sedeelectronica.alicante.es/carpeta-ciudadana/identifica-clave.php"; carpeta.AccessURL != want {
		t.Errorf("access URL %q, want %q", carpeta.AccessURL, want)
	}
	if len(carpeta.Contents) != 4 {
		t.Errorf("got %d contents, want the 4 the capture lists", len(carpeta.Contents))
	}
}

// TestCarpetaFetchSourceChanged: a landing without the expected list is the
// typed source_changed failure (exit 7), never an empty success (T1).
func TestCarpetaFetchSourceChanged(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body>moved</body></html>"))
	}))
	t.Cleanup(srv.Close)

	c := NewClient(srv.URL, "0.1.0")
	_, err := c.FetchCarpeta(context.Background(), Query{})
	if err == nil {
		t.Fatal("FetchCarpeta succeeded on a page without the expected list")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error %v is not source_changed", err)
	}
	if code := errs.ExitCode(e.Type); code != 7 {
		t.Errorf("exit code of source_changed = %d, want 7", code)
	}
}

// TestCarpetaFetchURLPointsAtTheLanding: with the default base the client
// fetches the canonical landing URL of SPIKE-02 §6 (the one after the 301),
// not the calendar page of the same source.
func TestCarpetaFetchURLPointsAtTheLanding(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write(carpetaCaptureBytes(t))
	}))
	t.Cleanup(srv.Close)

	c := NewClient(srv.URL, "0.1.0")
	if _, err := c.FetchCarpeta(context.Background(), Query{}); err != nil {
		t.Fatalf("FetchCarpeta: %v", err)
	}
	if !strings.HasSuffix(gotPath, "/carpeta-ciudadana/") {
		t.Errorf("the client fetched %q, want the /carpeta-ciudadana/ landing", gotPath)
	}
}
