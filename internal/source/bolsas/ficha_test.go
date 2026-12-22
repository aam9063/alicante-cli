package bolsas

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
)

// fichaFixture loads one committed capture of a bolsa ficha (SPIKE-04 §6).
func fichaFixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "oposiciones", "bolsas", name))
	if err != nil {
		t.Fatalf("reading the committed ficha capture %s: %v", name, err)
	}
	return body
}

// fichaServer serves the ficha capture over loopback.
func fichaServer(t *testing.T, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// newFichaClient builds a client pointed at the server directory, the way a
// fixture harness points the source at loopback.
func newFichaClient(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	return NewWithClient(srv.URL+"/", httpx.New(httpx.Options{TestMode: true}))
}

// TestFichaURLMatchesTheCaptureLink: the canonical URL of a ficha is the
// same pattern the listing card links carry, with the bolsa series
// (`bolsa.php`, nconv from 501) (SPIKE-04 §6).
func TestFichaURLMatchesTheCaptureLink(t *testing.T) {
	want := "https://w3.alicante.es/rrhh/bolsas/bolsa.php?anyo=2026&nconv=501&idconv=1"
	if got := FichaURL(2026, "501", "1"); got != want {
		t.Errorf("FichaURL %q, want %q", got, want)
	}
}

// TestFetchFichaParsesTheCapture: the ficha of the capture answers with its
// «Fase actual» state and its five bases links, deduplicated, decoded and in
// document order.
func TestFetchFichaParsesTheCapture(t *testing.T) {
	client := newFichaClient(t, fichaServer(t, fichaFixture(t, "bolsa.2026.n501.id1.main.html")))
	ficha, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2026, NConv: "501", IDConv: "1"})
	if err != nil {
		t.Fatalf("FetchFicha: %v", err)
	}
	if ficha.Status != model.JobCallStateFinPlazoInstancias {
		t.Errorf("status %q, want fin_plazo_instancias", ficha.Status)
	}
	want := []string{
		"https://w3.alicante.es/rrhh/bolsas/bases.php?anyo=2026&idconv=1&nconv=501&tipo=g&numero=2&idioma=es",
		"https://w3.alicante.es/rrhh/bolsas/bases.php?anyo=2026&idconv=1&nconv=501&tipo=g&numero=4&idioma=es",
		"https://w3.alicante.es/rrhh/bolsas/bases.php?anyo=2026&idconv=1&nconv=501&tipo=g&numero=5&idioma=es",
		"https://w3.alicante.es/rrhh/bolsas/bases.php?anyo=2026&idconv=1&nconv=501&tipo=g&numero=6&idioma=es",
		"https://w3.alicante.es/rrhh/bolsas/bases.php?anyo=2026&idconv=1&nconv=501&tipo=e&numero=1&idioma=es",
	}
	if len(ficha.Documents) != len(want) {
		t.Fatalf("got %d documents, want %d: %+v", len(ficha.Documents), len(want), ficha.Documents)
	}
	for i, url := range want {
		if ficha.Documents[i].URL == nil || *ficha.Documents[i].URL != url {
			t.Errorf("document %d = %v, want %s", i, ficha.Documents[i].URL, url)
		}
	}
	if ficha.Documents[0].Title != "RECTIFICACION 9-02-2021 BASES NORMAS BOLSAS EMPLEO TEMPORAL" {
		t.Errorf("first document title %q is not the decoded link text", ficha.Documents[0].Title)
	}
	if ficha.Documents[4].Title != "BASES ESPECÍFICAS (..) TÉCNICO MEDIO CULTURA" {
		t.Errorf("last document title %q is not the decoded link text", ficha.Documents[4].Title)
	}
}

// TestFetchFichaNeverServesNameLists pins S4: the pages of admitted and
// excluded candidates of a bolsa carry names and documents of people, and
// this package never serves them. A document link that names one of those
// pages is dropped, whatever its extension (they are excluded by name, not
// by shape).
func TestFetchFichaNeverServesNameLists(t *testing.T) {
	base := fichaFixture(t, "bolsa.2026.n501.id1.main.html")
	// A ficha that also links a list of admitted candidates (as a page and
	// as a PDF: the shape is not the guard) keeps serving only its bases.
	injected := strings.Replace(string(base),
		`</div>
  </div>`,
		`</div>
  </div>
        <a href="lista_prov.php?anyo=2026&idconv=1&nconv=501" class="doc_lista" target="_blank">Listas provisionales</a></li>
        <a href="lista_admitidos.pdf" class="doc_lista" target="_blank">Lista de admitidos</a></li>`,
		1)
	client := newFichaClient(t, fichaServer(t, []byte(injected)))
	ficha, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2026, NConv: "501", IDConv: "1"})
	if err != nil {
		t.Fatalf("FetchFicha: %v", err)
	}
	if len(ficha.Documents) != 5 {
		t.Fatalf("got %d documents, want the 5 bases, not the lists of people: %+v", len(ficha.Documents), ficha.Documents)
	}
	for _, doc := range ficha.Documents {
		u := ""
		if doc.URL != nil {
			u = *doc.URL
		}
		for _, banned := range []string{"lista_", "listado", "notas_", "tribunal", "instancia"} {
			if strings.Contains(u, banned) {
				t.Errorf("document %q names a page of people (%s)", u, banned)
			}
		}
	}
}

// TestFetchFichaStopsOnMissingFase: a ficha without its «Fase actual»
// heading is a shape change, never a state invented for the model (P-04).
func TestFetchFichaStopsOnMissingFase(t *testing.T) {
	body := fichaFixture(t, "bolsa.2026.n501.id1.main.html")
	broken := strings.Replace(string(body), "Fase actual: Finalizado el plazo de presentación de instancias", "Fase actual:", 1)
	client := newFichaClient(t, fichaServer(t, []byte(broken)))
	_, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2026, NConv: "501", IDConv: "1"})
	assertChanged(t, err)
}

// TestParseFichaReadsTheProvisionalListsPhase: the ficha of 2026-12-22 is in
// its provisional lists, and the links to the lists of people stay out of the
// documents (OPO-05, S4, P-07).
func TestParseFichaReadsTheProvisionalListsPhase(t *testing.T) {
	ficha, err := parseFicha(fichaFixture(t, "bolsa.2026.n501.id1.provisionales.main.html"), madrid(2026, 12, 22), 2026, "501", "1")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if ficha.Status != model.JobCallStateListasProvisionales {
		t.Errorf("status = %q, want listas_provisionales", ficha.Status)
	}
	if len(ficha.Documents) != 5 {
		t.Errorf("documents = %d, want the five bases of the ficha", len(ficha.Documents))
	}
	for _, d := range ficha.Documents {
		if d.URL != nil && (strings.Contains(*d.URL, "lista_") || strings.Contains(*d.URL, "bpm.alicante.es") || strings.Contains(*d.URL, "instancia")) {
			t.Errorf("document %s is not a document of the bolsa", *d.URL)
		}
	}
}

// TestParseFichaKnowsEveryPhase: the eight phases of the oposiciones fichas.
func TestParseFichaKnowsEveryPhase(t *testing.T) {
	body := string(fichaFixture(t, "bolsa.2026.n501.id1.provisionales.main.html"))
	for label, want := range map[string]string{
		"Publicadas las bases de la convocatoria":           model.JobCallStatePublicacionBases,
		"Abierto el plazo de presentación de instancias":    model.JobCallStatePlazoInstancias,
		"Finalizado el plazo de presentación de instancias": model.JobCallStateFinPlazoInstancias,
		"Listas provisionales de admitidos y excluidos":     model.JobCallStateListasProvisionales,
		"Listas definitivas de admitidos y excluidos":       model.JobCallStateListasDefinitivas,
		"Lugar y fecha del primer ejercicio":                model.JobCallStateFechaPrimerExamen,
		"Lista de aprobados de la oposición":                model.JobCallStateCalificacionOposicion,
		"Calificación global de la convocatoria":            model.JobCallStateCalificacionGlobal,
	} {
		page := strings.Replace(body, "Fase actual: Listas provisionales de admitidos y excluidos", "Fase actual: "+label, 1)
		ficha, err := parseFicha([]byte(page), madrid(2026, 12, 22), 2026, "501", "1")
		if err != nil {
			t.Errorf("%q: %v", label, err)
			continue
		}
		if ficha.Status != want {
			t.Errorf("%q = %q, want %q", label, ficha.Status, want)
		}
	}
}

// TestFetchFichaStopsOnUnknownFase: a «Fase actual» label the source has
// never published stops the parse with source_changed.
func TestFetchFichaStopsOnUnknownFase(t *testing.T) {
	body := fichaFixture(t, "bolsa.2026.n501.id1.main.html")
	broken := strings.Replace(string(body),
		"Fase actual: Finalizado el plazo de presentación de instancias",
		"Fase actual: Fase inventada por la prueba", 1)
	client := newFichaClient(t, fichaServer(t, []byte(broken)))
	_, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2026, NConv: "501", IDConv: "1"})
	assertChanged(t, err)
}

// TestFetchFichaServesCacheWithinTTL: a second fetch inside the one-hour TTL
// of the source comes from the cache, one request per window at most (P-06).
func TestFetchFichaServesCacheWithinTTL(t *testing.T) {
	client := NewWithClient(fichaServer(t, fichaFixture(t, "bolsa.2026.n501.id1.main.html")).URL+"/",
		httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	if _, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2026, NConv: "501", IDConv: "1"}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	ficha, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2026, NConv: "501", IDConv: "1"})
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if !ficha.FromCache {
		t.Error("the second fetch inside the TTL did not come from the cache")
	}
}

// TestFetchFichaOfflineWithoutCacheFails: --offline with nothing cached
// fails with the source_unavailable type, exit code 6.
func TestFetchFichaOfflineWithoutCacheFails(t *testing.T) {
	client := newFichaClient(t, fichaServer(t, fichaFixture(t, "bolsa.2026.n501.id1.main.html")))
	_, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2026, NConv: "501", IDConv: "1", Offline: true})
	assertErrs(t, err, errs.TypeSourceUnavailable)
}
