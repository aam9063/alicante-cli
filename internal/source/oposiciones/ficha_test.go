package oposiciones

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
)

// fichaFixture loads one committed ficha capture of testdata/oposiciones.
func fichaFixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "oposiciones", "ficha", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// fichaServer serves one ficha capture the way w3.alicante.es serves it,
// whatever the path: the host is 127.0.0.1, the only host a test may touch
// (ARRANQUE §10).
func fichaServer(t *testing.T, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// newFichaClient builds a test client over a loopback server.
func newFichaClient(t *testing.T, body []byte) *Client {
	t.Helper()
	return NewWithClient(fichaServer(t, body).URL+"/", httpx.New(httpx.Options{TestMode: true}))
}

// fichaCase is one capture and the state its «Fase actual» maps onto (S4:
// the eight states of the closed vocabulary, one capture each).
var fichaCases = []struct {
	file   string
	status string
}{
	{"oposicion.2025.n18.id37.main.html", model.JobCallStatePublicacionBases},
	{"oposicion.2025.n29.id22.main.html", model.JobCallStatePlazoInstancias},
	{"oposicion.2025.n6.id11.main.html", model.JobCallStateFinPlazoInstancias},
	{"oposicion.2025.n10.id20.main.html", model.JobCallStateListasProvisionales},
	{"oposicion.2024.n37.id32.main.html", model.JobCallStateListasDefinitivas},
	{"oposicion.2024.n35.id31.main.html", model.JobCallStateFechaPrimerExamen},
	{"oposicion.2024.n3.id14.main.html", model.JobCallStateCalificacionOposicion},
	{"oposicion.2024.n4.id14.main.html", model.JobCallStateCalificacionGlobal},
}

// TestClientFetchFichaReadsEveryObservedState: the eight committed fichas,
// one per state of the closed vocabulary, all map onto the model token of
// their «Fase actual» (S4, T1).
func TestClientFetchFichaReadsEveryObservedState(t *testing.T) {
	for _, tc := range fichaCases {
		client := newFichaClient(t, fichaFixture(t, tc.file))
		ficha, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2025, NConv: "18", IDConv: "37"})
		if err != nil {
			t.Fatalf("FetchFicha(%s): %v", tc.file, err)
		}
		if ficha.Status != tc.status {
			t.Errorf("%s: status %q, want %q", tc.file, ficha.Status, tc.status)
		}
		if ficha.RetrievedAt.IsZero() {
			t.Errorf("%s: RetrievedAt is zero: the fetch moment was not stamped", tc.file)
		}
		if len(ficha.Documents) == 0 {
			t.Errorf("%s: no documents were read from the ficha", tc.file)
		}
	}
}

// TestClientFetchFichaDocumentsAreTheFichaLinks: the documents of the
// Intendente ficha are its publication links (BOP, DOGV) and its bases,
// resolved against the canonical site, in document order, without
// duplicates (S6).
func TestClientFetchFichaDocumentsAreTheFichaLinks(t *testing.T) {
	client := newFichaClient(t, fichaFixture(t, "oposicion.2025.n18.id37.main.html"))
	ficha, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2025, NConv: "18", IDConv: "37"})
	if err != nil {
		t.Fatalf("FetchFicha: %v", err)
	}
	want := []string{
		"https://www.dip-alicante.es/bop2/pdftotal/2026/09/03_167/bop.pdf",
		"http://www.dogv.gva.es/datos/2026/11/05/pdf/docv_10487.pdf",
		"https://w3.alicante.es/rrhh/oposiciones/bases.php?anyo=2025&idconv=37&nconv=18&tipo=g&numero=1&idioma=es",
		"https://w3.alicante.es/rrhh/oposiciones/bases.php?anyo=2025&idconv=37&nconv=18&tipo=e&numero=2&idioma=es",
		"https://w3.alicante.es/rrhh/oposiciones/bases.php?anyo=2025&idconv=37&nconv=18&tipo=e&numero=3&idioma=es",
	}
	if len(ficha.Documents) != len(want) {
		t.Fatalf("got %d documents, want %d: %+v", len(ficha.Documents), len(want), ficha.Documents)
	}
	for i, url := range want {
		if ficha.Documents[i].URL == nil || *ficha.Documents[i].URL != url {
			t.Errorf("document %d = %v, want %s", i, ficha.Documents[i].URL, url)
		}
	}
	if ficha.Documents[0].Title != "B.O.P. nº 167 (03/09/2026)" {
		t.Errorf("first document title %q is not the decoded link text", ficha.Documents[0].Title)
	}
	if ficha.Documents[2].Title != "BASES GENÉRICAS" {
		t.Errorf("third document title %q, want the bases link text", ficha.Documents[2].Title)
	}
}

// TestClientFetchFichaNeverServesNameLists: the pages of admitted and
// excluded candidates carry names and documents of people, and the legal row
// of SRC-OPO forbids this package from serving them. The ficha links them,
// and the document list must never carry them (S6, P-07).
func TestClientFetchFichaNeverServesNameLists(t *testing.T) {
	for _, tc := range fichaCases {
		client := newFichaClient(t, fichaFixture(t, tc.file))
		ficha, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2024, NConv: "3", IDConv: "14"})
		if err != nil {
			t.Fatalf("FetchFicha(%s): %v", tc.file, err)
		}
		for _, doc := range ficha.Documents {
			u := ""
			if doc.URL != nil {
				u = *doc.URL
			}
			for _, banned := range []string{"lista_prov", "lista_def", "notas_oposicion", "notas_meritos", "tribunal.php", "instancias/"} {
				if strings.Contains(u, banned) {
					t.Errorf("%s: document %q names a page of people (%s)", tc.file, u, banned)
				}
			}
		}
	}
}

// TestClientFetchFichaServesCacheWithinTTL: a second fetch inside the
// one-hour TTL of the source comes from the cache, one request per window
// at most (P-06).
func TestClientFetchFichaServesCacheWithinTTL(t *testing.T) {
	client := NewWithClient(fichaServer(t, fichaFixture(t, "oposicion.2025.n18.id37.main.html")).URL+"/",
		httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	if _, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2025, NConv: "18", IDConv: "37"}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	ficha, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2025, NConv: "18", IDConv: "37"})
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if !ficha.FromCache {
		t.Error("the second fetch inside the TTL did not come from the cache")
	}
}

// TestClientFetchFichaRefreshRefetches: --refresh ignores the cache.
func TestClientFetchFichaRefreshRefetches(t *testing.T) {
	client := NewWithClient(fichaServer(t, fichaFixture(t, "oposicion.2025.n18.id37.main.html")).URL+"/",
		httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	if _, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2025, NConv: "18", IDConv: "37"}); err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	ficha, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2025, NConv: "18", IDConv: "37", Refresh: true})
	if err != nil {
		t.Fatalf("refresh fetch: %v", err)
	}
	if ficha.FromCache {
		t.Error("--refresh was served from the cache")
	}
}

// TestClientFetchFichaOfflineWithoutCacheFails: --offline with nothing
// cached fails with the source_unavailable type, exit code 6.
func TestClientFetchFichaOfflineWithoutCacheFails(t *testing.T) {
	client := newFichaClient(t, fichaFixture(t, "oposicion.2025.n18.id37.main.html"))
	_, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2025, NConv: "18", IDConv: "37", Offline: true})
	assertErrs(t, err, errs.TypeSourceUnavailable)
}

// TestClientFetchFichaMapsMissingFicha: a 404 of the ficha URL means the web
// changed: the source_changed type, exit code 7.
func TestClientFetchFichaMapsMissingFicha(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL+"/", httpx.New(httpx.Options{TestMode: true}))
	_, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2025, NConv: "18", IDConv: "37"})
	assertErrs(t, err, errs.TypeSourceChanged)
}

// TestClientFetchFichaRejectsUnknownFase: a «Fase actual» outside the closed
// vocabulary is a shape change, never a state invented for the model (P-04).
func TestClientFetchFichaRejectsUnknownFase(t *testing.T) {
	body := []byte("<main><h2>Fase actual: Publicados los resultados de la lotería</h2></main>")
	client := newFichaClient(t, body)
	_, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2025, NConv: "18", IDConv: "37"})
	assertErrs(t, err, errs.TypeSourceChanged)
}

// TestClientFetchFichaRejectsMissingFase: a ficha without its «Fase actual»
// heading is a shape change, never a ficha with a made-up state.
func TestClientFetchFichaRejectsMissingFase(t *testing.T) {
	body := []byte("<main><div class=\"card\"><strong>Plazas:</strong> 2</div></main>")
	client := newFichaClient(t, body)
	_, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2025, NConv: "18", IDConv: "37"})
	assertErrs(t, err, errs.TypeSourceChanged)
}

// TestFichaURLIsTheCanonicalLink: the canonical ficha URL matches the link
// pattern the listing publishes and the captures were taken with (S4).
func TestFichaURLIsTheCanonicalLink(t *testing.T) {
	got := FichaURL(2025, "18", "37")
	want := "https://w3.alicante.es/rrhh/oposiciones/oposicion.php?anyo=2025&nconv=18&idconv=37"
	if got != want {
		t.Errorf("FichaURL = %q, want %q", got, want)
	}
}

// TestFichaStampsSecondPrecision: the ficha timestamp follows the same
// second precision as every other source timestamp (review SEDE-01).
func TestFichaStampsSecondPrecision(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 12, 3, 123456789, time.FixedZone("CET", 3600))
	client := NewWithClient(fichaServer(t, fichaFixture(t, "oposicion.2025.n18.id37.main.html")).URL+"/",
		httpx.New(httpx.Options{TestMode: true, Clock: nanoClock{t: now}}))
	ficha, err := client.FetchFicha(context.Background(), FichaQuery{Year: 2025, NConv: "18", IDConv: "37"})
	if err != nil {
		t.Fatalf("FetchFicha: %v", err)
	}
	if ficha.RetrievedAt.Nanosecond() != 0 {
		t.Errorf("ficha.RetrievedAt carries %d ns, want second precision", ficha.RetrievedAt.Nanosecond())
	}
}

// TestPagesOfPeopleAreNeverDocuments pins the exclusion by name and not by
// shape: a list of admitted candidates is a .php page today and could be a
// .pdf tomorrow, and neither may reach documents[] (P-07, S6).
func TestPagesOfPeopleAreNeverDocuments(t *testing.T) {
	rejected := []string{
		"lista_def.php?anyo=2024&idconv=14&nconv=3&letras=1",
		"lista_prov.php?anyo=2024&idconv=31&nconv=35",
		"lista_admitidos.pdf",
		"notas_p1.pdf",
		"tribunal/tribunal.pdf",
		"instancias/instancia_p1.php?anyo=2025&idconv=20&nconv=10",
		"listado/oposiciones.html",
	}
	for _, href := range rejected {
		if isDocumentLink(href) {
			t.Errorf("%q is served as a document and carries names or marks of candidates", href)
		}
	}
	accepted := []string{
		"bases.php?anyo=2025&idconv=37&nconv=18&tipo=e&numero=2&idioma=es",
		"https://www.dip-alicante.es/bop2/pdftotal/2026/09/03_167/bop.pdf",
		"https://www.boe.es/boe/dias/2026/09/03/",
	}
	for _, href := range accepted {
		if !isDocumentLink(href) {
			t.Errorf("%q is a document of the convocatoria and was dropped", href)
		}
	}
}
