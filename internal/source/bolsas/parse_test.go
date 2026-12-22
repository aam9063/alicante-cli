package bolsas

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// listingFixture loads the committed capture of the bolsa listing (SPIKE-04
// §6): one active bolsa at the capture date, no pagination.
func listingFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "oposiciones", "bolsas", "bolsas.listado.main.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// withoutCard removes the one card of the capture, leaving the page the
// source serves when no bolsa is active: the empty listing of S8.
func withoutCard(t *testing.T, body []byte) []byte {
	t.Helper()
	s := string(body)
	start := strings.Index(s, `<div class="convocatoria`)
	if start < 0 {
		t.Fatal("the capture does not carry the card container")
	}
	stop := strings.Index(s[start:], "</a>")
	if stop < 0 {
		t.Fatal("the capture does not close the card container")
	}
	// The card container closes one div after the link.
	stop += start + len("</a>")
	tail := strings.Index(s[stop:], "</div>")
	if tail < 0 {
		t.Fatal("the capture does not close the card div")
	}
	stop += tail + len("</div>")
	return []byte(s[:start] + s[stop:])
}

// TestParseListingNormalizesTheCard reads the one card of the capture and
// checks every normalized field against the source text (SPIKE-04 §6): the
// identity is the (anyo, nconv, idconv) triple of the card link, the cards
// of this source carry no «Plazas» span, so Seats stays unset.
func TestParseListingNormalizesTheCard(t *testing.T) {
	calls, err := parseListing(listingFixture(t), madrid(2026, 12, 10), ListURL)
	if err != nil {
		t.Fatalf("parseListing: %v", err)
	}
	if len(calls) != 1 {
		t.Fatalf("got %d calls, want the 1 bolsa of the capture", len(calls))
	}
	j := calls[0]
	if j.Base.ID != "2026/501/1" {
		t.Errorf("id %q, want 2026/501/1 (nconv starts at 501 in the bolsas series)", j.Base.ID)
	}
	if j.Base.Source != SourceID {
		t.Errorf("source %q, want %q", j.Base.Source, SourceID)
	}
	if j.Base.SourceURL != ListURL {
		t.Errorf("source_url %q, want %q", j.Base.SourceURL, ListURL)
	}
	if j.Year != 2026 || j.NConv == nil || *j.NConv != "501" || j.IDConv == nil || *j.IDConv != "1" {
		t.Errorf("identity %+v, want the 2026/501/1 triple", j)
	}
	if j.Title != "Técnico de Gestión Cultural" {
		t.Errorf("title %q, want the h3 text with its accents", j.Title)
	}
	if j.Group == nil || *j.Group != "A2" {
		t.Errorf("group %+v, want A2", j.Group)
	}
	if j.Shift == nil || *j.Shift != model.ShiftLibre {
		t.Errorf("shift %+v, want libre", j.Shift)
	}
	if j.Access == nil || *j.Access != model.AccessOposicion {
		t.Errorf("access %+v, want oposicion", j.Access)
	}
	if j.Status != model.JobCallStateFinPlazoInstancias {
		t.Errorf("status %q, want fin_plazo_instancias", j.Status)
	}
	if j.Seats != nil {
		t.Errorf("seats %+v, want unset: the cards of the bolsas listing carry no «Plazas» span", j.Seats)
	}
	if !j.RetrievedAt.Equal(madrid(2026, 12, 10)) {
		t.Errorf("retrieved_at %v, want the stamp of the reading", j.RetrievedAt)
	}
}

// TestParseListingEmptyIsValid: a page with the container and no cards is
// the listing the source serves when no bolsa is active: an empty list, not
// a shape error (S8).
func TestParseListingEmptyIsValid(t *testing.T) {
	body := withoutCard(t, listingFixture(t))
	calls, err := parseListing(body, madrid(2026, 12, 10), ListURL)
	if err != nil {
		t.Fatalf("parseListing of an empty listing: %v", err)
	}
	if len(calls) != 0 {
		t.Fatalf("got %d calls, want an empty listing", len(calls))
	}
}

// TestParseListingStopsWhenTheContainerDisappears: a body without the page
// container is not an empty listing, it is a different page (a redirect, an
// error page): source_changed, never a silent empty list.
func TestParseListingStopsWhenTheContainerDisappears(t *testing.T) {
	body := withoutCard(t, listingFixture(t))
	body = replaceIn(t, body, `<main class="container">`, `<section>`)
	_, err := parseListing(body, madrid(2026, 12, 10), ListURL)
	assertChanged(t, err)
}

// TestParseListingStopsOnBrokenCard: a card that lost its link triple, a
// field or its title is a shape change, never a call with invented fields
// (P-04).
func TestParseListingStopsOnBrokenCard(t *testing.T) {
	for _, tc := range []struct {
		name string
		mut  func(t *testing.T, b []byte) []byte
	}{
		{"no link", func(t *testing.T, b []byte) []byte {
			return replaceIn(t, b, `href="bolsa.php?anyo=2026&nconv=501&idconv=1"`, `href="otra.php"`)
		}},
		{"no title", func(t *testing.T, b []byte) []byte {
			return replaceIn(t, b, `Técnico de Gestión Cultural`, ``)
		}},
		{"no estado", func(t *testing.T, b []byte) []byte {
			return replaceIn(t, b, `<strong>Estado:</strong> Fin plazo instancias`, `<strong>Otro:</strong> x`)
		}},
		{"no turno", func(t *testing.T, b []byte) []byte {
			return replaceIn(t, b, `<strong>Turno:</strong> Libre`, `<strong>Otro:</strong> x`)
		}},
		{"no grupo", func(t *testing.T, b []byte) []byte {
			return replaceIn(t, b, `<strong>Grupo:</strong> A2`, `<strong>Otro:</strong> x`)
		}},
		{"no acceso", func(t *testing.T, b []byte) []byte {
			return replaceIn(t, b, `<strong>Acceso:</strong> Oposición`, `<strong>Otro:</strong> x`)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseListing(tc.mut(t, listingFixture(t)), madrid(2026, 12, 10), ListURL)
			assertChanged(t, err)
		})
	}
}

// TestParseListingCountsLinksAndCards: the split is only as good as the
// container class it matches on; the link count and the card count must
// agree, or a broken card would shorten the list silently (review round of
// OPO-01).
func TestParseListingCountsLinksAndCards(t *testing.T) {
	// A second link without its card container: the counts disagree.
	body := replaceIn(t, listingFixture(t),
		`<h2>Más información</h2>`,
		`<a href="bolsa.php?anyo=2026&nconv=502&idconv=1">x</a><h2>Más información</h2>`)
	_, err := parseListing(body, madrid(2026, 12, 10), ListURL)
	assertChanged(t, err)
}

// TestParseListingReadsTheProvisionalListsState: the capture of 2026-12-22
// publishes the only active bolsa in «Listas provisionales» (OPO-05).
func TestParseListingReadsTheProvisionalListsState(t *testing.T) {
	calls, err := parseListing(fichaFixture(t, "bolsas.listado.provisionales.main.html"), madrid(2026, 12, 22), ListURL)
	if err != nil {
		t.Fatalf("parseListing: %v", err)
	}
	if len(calls) != 1 || calls[0].ID != "2026/501/1" || calls[0].Status != model.JobCallStateListasProvisionales {
		t.Errorf("calls = %+v, want 2026/501/1 in listas_provisionales", calls)
	}
}

// TestParseListingKnowsEveryState and TestParseListingKnowsEveryShift: the
// cards of the bolsas share the vocabulary of the oposiciones cards.
func TestParseListingKnowsEveryState(t *testing.T) {
	for label, want := range map[string]string{
		"Publicación bases":      model.JobCallStatePublicacionBases,
		"Plazo instancias":       model.JobCallStatePlazoInstancias,
		"Fin plazo instancias":   model.JobCallStateFinPlazoInstancias,
		"Listas provisionales":   model.JobCallStateListasProvisionales,
		"Listas definitivas":     model.JobCallStateListasDefinitivas,
		"Fecha primer exámen":    model.JobCallStateFechaPrimerExamen,
		"Calificación oposición": model.JobCallStateCalificacionOposicion,
		"Calificación global":    model.JobCallStateCalificacionGlobal,
	} {
		body := replaceIn(t, listingFixture(t), `Estado:</strong> Fin plazo instancias`, `Estado:</strong> `+label)
		calls, err := parseListing(body, madrid(2026, 12, 22), ListURL)
		if err != nil {
			t.Errorf("%q: %v", label, err)
			continue
		}
		if calls[0].Status != want {
			t.Errorf("%q = %q, want %q", label, calls[0].Status, want)
		}
	}
}

func TestParseListingKnowsEveryShift(t *testing.T) {
	for label, want := range map[string]model.JobCallShift{
		"Libre":                          model.ShiftLibre,
		"Libre-diversidad funcional":     model.ShiftLibreDiversidadFuncional,
		"Promoción Interna":              model.ShiftPromocionInterna,
		"Promoción Interadministrativa":  model.ShiftPromocionInteradministrativa,
		"Movilidad":                      model.ShiftMovilidad,
		"Estabilización":                 model.ShiftEstabilizacion,
		"Estabilización-diver.funcional": model.ShiftEstabilizacionDiversidadFuncional,
	} {
		body := replaceIn(t, listingFixture(t), `Turno:</strong> Libre`, `Turno:</strong> `+label)
		calls, err := parseListing(body, madrid(2026, 12, 22), ListURL)
		if err != nil {
			t.Errorf("%q: %v", label, err)
			continue
		}
		if calls[0].Shift == nil || *calls[0].Shift != want {
			t.Errorf("%q = %v, want %q", label, calls[0].Shift, want)
		}
	}
}

// TestParseListingUnknownStatusStops: a state label the source has never
// published is a shape change, never an invented token (P-04).
func TestParseListingUnknownStatusStops(t *testing.T) {
	body := replaceIn(t, listingFixture(t), `Estado:</strong> Fin plazo instancias`, `Estado:</strong> Fase inventada`)
	_, err := parseListing(body, madrid(2026, 12, 10), ListURL)
	assertChanged(t, err)
}

// TestParseListingUnknownShiftStops and TestParseListingUnknownAccessStops:
// the same rule for the other closed vocabularies of the card.
func TestParseListingUnknownShiftStops(t *testing.T) {
	body := replaceIn(t, listingFixture(t), `Turno:</strong> Libre`, `Turno:</strong> Nocturno`)
	_, err := parseListing(body, madrid(2026, 12, 10), ListURL)
	assertChanged(t, err)
}

func TestParseListingUnknownAccessStops(t *testing.T) {
	body := replaceIn(t, listingFixture(t), `Acceso:</strong> Oposición`, `Acceso:</strong> Concurso inventado`)
	_, err := parseListing(body, madrid(2026, 12, 10), ListURL)
	assertChanged(t, err)
}

// TestParseListingDuplicateStops: the same bolsa twice is a shape change,
// never a deduplicated list (decision of the OPO-01 review).
func TestParseListingDuplicateStops(t *testing.T) {
	body := listingFixture(t)
	card := `<div class="convocatoria container">
      <a class="row no-gutters" href="bolsa.php?anyo=2026&nconv=501&idconv=1">
    <h3 class="col-12">
        Técnico de Gestión Cultural    </h3>
      <span class="col-4"><strong>Grupo:</strong> A2 </span>
      <span class="col-8"><strong>Turno:</strong> Libre</span>
      <span class="col-12"><strong>Acceso:</strong> Oposición</span>
      <span class="col-12"><strong>Estado:</strong> Fin plazo instancias</span>
     </a>
  </div>`
	doubled := append([]byte{}, body...)
	doubled = append(doubled[:0], []byte(strings.Replace(string(body), "<h2>Más información</h2>", card+"<h2>Más información</h2>", 1))...)
	_, err := parseListing(doubled, madrid(2026, 12, 10), ListURL)
	assertChanged(t, err)
}

// TestParseListingCarriesNoPeople pins S4: a bolsa is a list of people, and
// this command serves convocatorias. The parsed entity must carry no field
// that could hold a person: its JSON keys are exactly the convocatoria
// keys of the model, never a name, a document id or a score of anyone.
func TestParseListingCarriesNoPeople(t *testing.T) {
	calls, err := parseListing(listingFixture(t), madrid(2026, 12, 10), ListURL)
	if err != nil {
		t.Fatalf("parseListing: %v", err)
	}
	b, err := json.Marshal(calls[0])
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(b, &keys); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, k := range []string{"id", "source", "source_url", "retrieved_at", "year", "nconv", "idconv", "title", "group", "shift", "seats", "access", "status", "status_history", "documents"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("the convocatoria JSON misses the model key %q", k)
		}
	}
	for k := range keys {
		if _, ok := map[string]bool{"id": true, "source": true, "source_url": true, "retrieved_at": true, "year": true, "nconv": true, "idconv": true, "title": true, "group": true, "shift": true, "seats": true, "access": true, "status": true, "status_history": true, "documents": true}[k]; !ok {
			t.Errorf("the convocatoria JSON carries the unexpected key %q (S4: a bolsa is a list of people, this command serves convocatorias)", k)
		}
	}
}

// TestParserNeverFetchesTheAdmittedLists pins the policy the bolsas source
// inherits from SRC-OPO (S4, P-07): the lists of admitted and excluded
// candidates of a bolsa carry names and documents of people, so the Client
// exposes exactly three methods — the listing fetch, the ficha fetch and
// the canonical URL — and no source file of this package names the pages of
// the lists.
func TestParserNeverFetchesTheAdmittedLists(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the package directory")
	}
	dir := filepath.Dir(file)
	methods := exportedMethodsOf(&Client{})
	if !reflect.DeepEqual(methods, []string{"Fetch", "FetchFicha", "SourceURL"}) {
		t.Errorf("the Client exposes %v, want exactly Fetch, FetchFicha and SourceURL", methods)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("reading %s: %v", name, err)
		}
		for _, forbidden := range []string{"lista_prov", "lista_def", "lista_admitidos", "notas_oposicion", "notas_meritos"} {
			if strings.Contains(string(body), forbidden) {
				t.Errorf("%s names %s: the lists of people of a bolsa are never downloaded, accepted or served (S4, P-07)", name, forbidden)
			}
		}
	}
}

// exportedMethodsOf lists the exported methods of the Client via reflection.
func exportedMethodsOf(c *Client) []string {
	typ := reflect.TypeOf(c)
	names := make([]string, 0, typ.NumMethod())
	for i := 0; i < typ.NumMethod(); i++ {
		names = append(names, typ.Method(i).Name)
	}
	sort.Strings(names)
	return names
}

// madrid stamps the retrieved_at of every test, in the zone the source
// publishes.
func madrid(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.FixedZone("CET", 3600))
}

// assertChanged checks that err is the typed source_changed failure (exit
// code 7): a shape change stops the parse, it never invents data.
func assertChanged(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected a source_changed error, got nil")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not a typed error", err, err)
	}
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}

// replaceIn swaps the first occurrence of old with new in the capture.
func replaceIn(t *testing.T, body []byte, old, new string) []byte {
	t.Helper()
	s := string(body)
	i := strings.Index(s, old)
	if i < 0 {
		t.Fatalf("the capture does not carry %q", old)
	}
	return []byte(s[:i] + new + s[i+len(old):])
}
