package oposiciones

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

// listingFixture loads the committed capture of the complete listing (126
// cards, no pagination, SPIKE-04 §2): the only body the tests read, never
// the network.
func listingFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "oposiciones", "listado", "oposiciones.listado.main.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// sourceEntry is one extracted entry of testdata/oposiciones/listado/
// oposiciones.listado.entries.json, the ground truth the spike left behind.
// Its values are the source's own Spanish text, verbatim.
type sourceEntry struct {
	Header string `json:"header"`
	Year   int    `json:"year"`
	NConv  string `json:"nconv"`
	IDConv string `json:"idconv"`
	Title  string `json:"title"`
	Group  string `json:"group"`
	Shift  string `json:"shift"`
	Seats  string `json:"seats"`
	Access string `json:"access"`
	Status string `json:"status"`
}

// entriesFixture loads the 126 entries the spike extracted from the same
// capture, so the parser is checked against an independent extraction, not
// against itself.
func entriesFixture(t *testing.T) []sourceEntry {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "oposiciones", "listado", "oposiciones.listado.entries.json"))
	if err != nil {
		t.Fatalf("reading the spike entries: %v", err)
	}
	var entries []sourceEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		t.Fatalf("decoding the spike entries: %v", err)
	}
	return entries
}

// madrid stamps the retrieved_at of every test, in the zone the source
// publishes.
func madrid(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.FixedZone("CET", 3600))
}

// TestExtractCardsAgreesWithTheSpikeEntries compares the raw extraction of
// the capture with the 126 entries the spike left in
// testdata/oposiciones/listado/oposiciones.listado.entries.json, field by
// field and in document order: two independent readings of the same bytes
// must agree about every card (SPIKE-04 §6).
func TestExtractCardsAgreesWithTheSpikeEntries(t *testing.T) {
	entries := entriesFixture(t)
	cards, err := extractCards(listingFixture(t))
	if err != nil {
		t.Fatalf("extractCards: %v", err)
	}
	if len(cards) != len(entries) {
		t.Fatalf("extracted %d cards, the spike entries hold %d", len(cards), len(entries))
	}
	for i, card := range cards {
		want := entries[i]
		if card.year != want.Year {
			t.Errorf("card %d: year %d, want %d", i, card.year, want.Year)
		}
		if card.nconv != want.NConv {
			t.Errorf("card %d: nconv %q, want %q", i, card.nconv, want.NConv)
		}
		if card.idconv != want.IDConv {
			t.Errorf("card %d: idconv %q, want %q", i, card.idconv, want.IDConv)
		}
		if card.title != want.Title {
			t.Errorf("card %d: title %q, want %q", i, card.title, want.Title)
		}
		if card.group != want.Group {
			t.Errorf("card %d: group %q, want %q", i, card.group, want.Group)
		}
		if card.shift != want.Shift {
			t.Errorf("card %d: shift %q, want %q", i, card.shift, want.Shift)
		}
		if card.seats != want.Seats {
			t.Errorf("card %d: seats %q, want %q", i, card.seats, want.Seats)
		}
		if card.access != want.Access {
			t.Errorf("card %d: access %q, want %q", i, card.access, want.Access)
		}
		if card.status != want.Status {
			t.Errorf("card %d: status %q, want %q", i, card.status, want.Status)
		}
	}
}

// TestParseListingCountsMatchTheSpike pins the year counts the spike
// observed (SPIKE-04 §2: 2019:1 · 2021:6 · 2022:45 · 2023:8 · 2024:29 ·
// 2025:37, no 2020).
func TestParseListingCountsMatchTheSpike(t *testing.T) {
	calls, err := parseListing(listingFixture(t), madrid(2026, 12, 10), ListURL)
	if err != nil {
		t.Fatalf("parseListing: %v", err)
	}
	if len(calls) != 126 {
		t.Fatalf("parsed %d calls, want 126", len(calls))
	}
	byYear := map[int]int{}
	for _, j := range calls {
		byYear[j.Year]++
	}
	for year, want := range map[int]int{2019: 1, 2021: 6, 2022: 45, 2023: 8, 2024: 29, 2025: 37} {
		if byYear[year] != want {
			t.Errorf("year %d holds %d calls, want %d", year, byYear[year], want)
		}
	}
	if byYear[2020] != 0 {
		t.Errorf("year 2020 holds %d calls, want 0 (the year does not exist in the list)", byYear[2020])
	}
}

// TestHeaderNeverFeedsTheCard pins the known trap (SPIKE-04 §5, legal row of
// SRC-OPO): the section headers do not match their entries, are truncated at
// 60 characters, and must never decide shift, group or title of a card. The
// parser must not even keep them.
func TestHeaderNeverFeedsTheCard(t *testing.T) {
	calls, err := parseListing(listingFixture(t), madrid(2026, 12, 10), ListURL)
	if err != nil {
		t.Fatalf("parseListing: %v", err)
	}
	byTriple := map[string]model.JobCall{}
	for _, j := range calls {
		byTriple[j.Base.ID] = j
	}

	// Trap 2 of the spike: the header «OF COND MECANICO,DELINEANTE,APAREJADOR
	// Y VARIOS PROM.INTERNA» names PROM.INTERNA, but the Aparejador/a card
	// under it is shift libre, access oposicion. Only the card decides.
	aparejador, ok := byTriple["2024/27/25"]
	if !ok {
		t.Fatal("the Aparejador/a card 2024/27/25 is missing")
	}
	if aparejador.Title != "Aparejador/a" {
		t.Errorf("Aparejador/a title %q, want the card title, not the header", aparejador.Title)
	}
	if aparejador.Shift == nil || *aparejador.Shift != model.ShiftLibre {
		t.Errorf("Aparejador/a shift %v, want libre: the header said PROM.INTERNA and lied", aparejador.Shift)
	}
	if aparejador.Access == nil || *aparejador.Access != model.AccessOposicion {
		t.Errorf("Aparejador/a access %v, want oposicion", aparejador.Access)
	}

	// Trap 1 of the spike: the header «PSICOLOGO/A,MONITOR DEPORTIVO C2,...»
	// announces the Monitor Deportivo, but the Monitor/A Deportivo C2 card
	// sits under another header with its own turno Estabilización.
	monitor, ok := byTriple["2022/45/33"]
	if !ok {
		t.Fatal("the Monitor/A Deportivo card 2022/45/33 is missing")
	}
	if monitor.Title != "MONITOR/A DEPORTIVO - C2" {
		t.Errorf("monitor title %q, want the card title", monitor.Title)
	}
	if monitor.Shift == nil || *monitor.Shift != model.ShiftEstabilizacion {
		t.Errorf("monitor shift %v, want estabilizacion: the header that announces it is not its own", monitor.Shift)
	}

	// The headers are truncated at 60 characters («...TELECOMUNICACIONE»
	// without the final S). No truncated header text may leak into any title.
	for _, j := range calls {
		if strings.Contains(j.Title, "TELECOMUNICACIONE ") || strings.HasSuffix(j.Title, "TELECOMUNICACIONE") {
			t.Errorf("call %s carries the truncated header text %q as a title", j.Base.ID, j.Title)
		}
	}
	if _, ok := byTriple["2025/37/32"]; !ok {
		t.Error("the Ingeniero de Telecomunicaciones card 2025/37/32 is missing")
	}
}

// TestStatusVocabularyIsTheClosedListOfTheSource pins the eight states the
// source publishes, misspelling included (SPIKE-04 §4), and their normalized
// tokens (ARRANQUE §4).
func TestStatusVocabularyIsTheClosedListOfTheSource(t *testing.T) {
	for raw, want := range map[string]string{
		"Publicación bases":      model.JobCallStatePublicacionBases,
		"Plazo instancias":       model.JobCallStatePlazoInstancias,
		"Fin plazo instancias":   model.JobCallStateFinPlazoInstancias,
		"Listas provisionales":   model.JobCallStateListasProvisionales,
		"Listas definitivas":     model.JobCallStateListasDefinitivas,
		"Fecha primer exámen":    model.JobCallStateFechaPrimerExamen,
		"Calificación oposición": model.JobCallStateCalificacionOposicion,
		"Calificación global":    model.JobCallStateCalificacionGlobal,
	} {
		got, err := mapStatus(raw)
		if err != nil {
			t.Errorf("mapStatus(%q): %v", raw, err)
			continue
		}
		if got != want {
			t.Errorf("mapStatus(%q) = %q, want %q", raw, got, want)
		}
	}
	if _, err := mapStatus("Fase inventada"); err == nil {
		t.Error("mapStatus accepted a state the source never publishes")
	}
}

// TestStatusVocabularyIsExhaustiveInTheCapture: every card of the capture
// maps without error, so the table covers every value the source really
// publishes (the misspelling «exámen» included: 38 cards carry it).
func TestStatusVocabularyIsExhaustiveInTheCapture(t *testing.T) {
	calls, err := parseListing(listingFixture(t), madrid(2026, 12, 10), ListURL)
	if err != nil {
		t.Fatalf("parseListing: %v", err)
	}
	counts := map[string]int{}
	for _, j := range calls {
		counts[j.Status]++
	}
	for token, want := range map[string]int{
		model.JobCallStatePublicacionBases:      8,
		model.JobCallStatePlazoInstancias:       12,
		model.JobCallStateFinPlazoInstancias:    7,
		model.JobCallStateListasProvisionales:   12,
		model.JobCallStateListasDefinitivas:     43,
		model.JobCallStateFechaPrimerExamen:     38,
		model.JobCallStateCalificacionOposicion: 5,
		model.JobCallStateCalificacionGlobal:    1,
	} {
		if counts[token] != want {
			t.Errorf("status %q holds %d calls, want %d", token, counts[token], want)
		}
	}
}

// TestShiftVocabularyIsTheClosedListOfTheSource pins the seven shifts the
// source publishes, compounds included (SPIKE-04 §7), and their normalized
// tokens.
func TestShiftVocabularyIsTheClosedListOfTheSource(t *testing.T) {
	for raw, want := range map[string]model.JobCallShift{
		"Libre":                          model.ShiftLibre,
		"Libre-diversidad funcional":     model.ShiftLibreDiversidadFuncional,
		"Promoción Interna":              model.ShiftPromocionInterna,
		"Promoción Interadministrativa":  model.ShiftPromocionInteradministrativa,
		"Movilidad":                      model.ShiftMovilidad,
		"Estabilización":                 model.ShiftEstabilizacion,
		"Estabilización-diver.funcional": model.ShiftEstabilizacionDiversidadFuncional,
	} {
		got, err := mapShift(raw)
		if err != nil {
			t.Errorf("mapShift(%q): %v", raw, err)
			continue
		}
		if got != want {
			t.Errorf("mapShift(%q) = %q, want %q", raw, got, want)
		}
	}
	if _, err := mapShift("Turno inventado"); err == nil {
		t.Error("mapShift accepted a shift the source never publishes")
	}
}

// TestShiftVocabularyIsExhaustiveInTheCapture: every compound of the capture
// maps, with the counts the spike observed.
func TestShiftVocabularyIsExhaustiveInTheCapture(t *testing.T) {
	calls, err := parseListing(listingFixture(t), madrid(2026, 12, 10), ListURL)
	if err != nil {
		t.Fatalf("parseListing: %v", err)
	}
	counts := map[model.JobCallShift]int{}
	for _, j := range calls {
		if j.Shift == nil {
			t.Errorf("call %s has no shift", j.Base.ID)
			continue
		}
		counts[*j.Shift]++
	}
	for shift, want := range map[model.JobCallShift]int{
		model.ShiftLibre:                             35,
		model.ShiftEstabilizacion:                    33,
		model.ShiftPromocionInterna:                  28,
		model.ShiftLibreDiversidadFuncional:          11,
		model.ShiftEstabilizacionDiversidadFuncional: 9,
		model.ShiftPromocionInteradministrativa:      5,
		model.ShiftMovilidad:                         5,
	} {
		if counts[shift] != want {
			t.Errorf("shift %q holds %d calls, want %d", shift, counts[shift], want)
		}
	}
}

// TestAccessVocabularyIsTheClosedListOfTheSource pins the three access types
// and their trivial mapping.
func TestAccessVocabularyIsTheClosedListOfTheSource(t *testing.T) {
	for raw, want := range map[string]model.JobCallAccess{
		"Oposición":          model.AccessOposicion,
		"Concurso":           model.AccessConcurso,
		"Concurso-Oposición": model.AccessConcursoOposicion,
	} {
		got, err := mapAccess(raw)
		if err != nil {
			t.Errorf("mapAccess(%q): %v", raw, err)
			continue
		}
		if got != want {
			t.Errorf("mapAccess(%q) = %q, want %q", raw, got, want)
		}
	}
	if _, err := mapAccess("Acceso inventado"); err == nil {
		t.Error("mapAccess accepted an access the source never publishes")
	}
}

// TestGroupVocabularyIsTheCapturedSet: the groups pass through untouched
// (A1, A2, B, C1, C2, OAP, SPIKE-04 §7) and the capture holds exactly those.
func TestGroupVocabularyIsTheCapturedSet(t *testing.T) {
	calls, err := parseListing(listingFixture(t), madrid(2026, 12, 10), ListURL)
	if err != nil {
		t.Fatalf("parseListing: %v", err)
	}
	counts := map[string]int{}
	for _, j := range calls {
		if j.Group == nil {
			t.Errorf("call %s has no group", j.Base.ID)
			continue
		}
		counts[*j.Group]++
	}
	for group, want := range map[string]int{"A1": 16, "A2": 34, "B": 13, "C1": 19, "C2": 39, "OAP": 5} {
		if counts[group] != want {
			t.Errorf("group %s holds %d calls, want %d", group, counts[group], want)
		}
	}
}

// TestIdentityIsTheTripleAnyoNconvIdconv pins the identity of the listing
// (SPIKE-04 §2, T3): idconv is reused across years and even within one year,
// so only the triple (anyo, nconv, idconv) names a call. Two calls of
// different years with the same idconv must not collide, and the same holds
// for two calls of the same year with the same idconv.
func TestIdentityIsTheTripleAnyoNconvIdconv(t *testing.T) {
	calls, err := parseListing(listingFixture(t), madrid(2026, 12, 10), ListURL)
	if err != nil {
		t.Fatalf("parseListing: %v", err)
	}
	byTriple := map[string]model.JobCall{}
	for _, j := range calls {
		byTriple[j.Base.ID] = j
	}

	// idconv 11 in 2025 (nconv 5) and in 2021 (nconv 1): different calls.
	sanidad := byTriple["2025/5/11"]
	if sanidad.Title != "Técnico Auxiliar en Sanidad Ambiental" {
		t.Errorf("2025/5/11 is %q, want the Técnico Auxiliar en Sanidad Ambiental card", sanidad.Title)
	}
	deportivas := byTriple["2021/1/11"]
	if deportivas.Title != "AUXILIAR ACTIVIDADES DEPORTIVAS Y SOCORR - AUXILIAR DE ACTIVIDADES DEPORTIVAS Y SOCORRISMO" {
		t.Errorf("2021/1/11 is %q, want the Auxiliar Actividades Deportivas card", deportivas.Title)
	}
	if sanidad.Base.ID == deportivas.Base.ID {
		t.Errorf("two calls of different years with the same idconv share the id %q (T3)", sanidad.Base.ID)
	}

	// idconv 11 in 2025 twice more (nconv 6 and 7): the year alone is not
	// the identity either.
	jardines := byTriple["2025/7/11"]
	electricista := byTriple["2025/6/11"]
	if jardines.Base.ID == electricista.Base.ID {
		t.Errorf("two calls of the same year with the same idconv share the id %q (T3)", jardines.Base.ID)
	}

	// The whole capture holds 126 distinct triples.
	if len(byTriple) != len(calls) {
		t.Errorf("the capture holds %d calls but only %d distinct identities", len(calls), len(byTriple))
	}
}

// TestParseListingFillsTheBase pins the attribution of every call (P-05):
// source SRC-OPO, the canonical list URL and the retrieval instant.
func TestParseListingFillsTheBase(t *testing.T) {
	retrieved := madrid(2026, 12, 10)
	calls, err := parseListing(listingFixture(t), retrieved, ListURL)
	if err != nil {
		t.Fatalf("parseListing: %v", err)
	}
	j := calls[0]
	if j.Source != SourceID {
		t.Errorf("source %q, want %q", j.Source, SourceID)
	}
	if j.SourceURL != ListURL {
		t.Errorf("source_url %q, want %q", j.SourceURL, ListURL)
	}
	if !j.RetrievedAt.Equal(retrieved) {
		t.Errorf("retrieved_at %v, want %v", j.RetrievedAt, retrieved)
	}
	if j.ID == "" {
		t.Error("the call has no id")
	}
}

// TestParseListingStopsWhenTheShapeChanges: a card without its labelled
// fields, without the triple link or with an unreadable seats count stops
// the parse with source_changed (exit code 7), never a guessed value (P-04).
func TestParseListingStopsWhenTheShapeChanges(t *testing.T) {
	body := listingFixture(t)
	cases := []struct {
		name, needle, replace string
	}{
		{"missing link triple", `href="oposicion.php?anyo=2025&nconv=18&idconv=37"`, `href="oposicion.php?anyo=2025&nconv=18"`},
		{"empty status", "<strong>Estado:</strong> Publicación bases", "<strong>Estado:</strong>"},
		{"unreadable seats", "<strong>Plazas:</strong> 2", "<strong>Plazas:</strong> muchas"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mutated := strings.Replace(string(body), tc.needle, tc.replace, 1)
			if mutated == string(body) {
				t.Fatalf("the mutation %q did not change the fixture", tc.name)
			}
			_, err := parseListing([]byte(mutated), madrid(2026, 12, 10), ListURL)
			if err == nil {
				t.Fatalf("the mutated listing (%s) parsed without error, want source_changed", tc.name)
			}
			assertErrs(t, err, errs.TypeSourceChanged)
		})
	}
}

// TestParseListingStopsWhenACardLosesItsContainer pins the invariant of the
// review round of OPO-01 (MAJOR): cardSplit splits the body only on the
// container class of the card. If one card's opening tag stops matching,
// its content merges into the previous segment, the broken card never
// becomes a segment, and the split alone would return N-1 calls with exit
// 0. The listing carries exactly one link triple per card, so the parse
// counts the link triples of the whole body and aborts with source_changed
// when the total does not equal the number of cards: the drift fails
// loudly, it never shortens the list in silence.
func TestParseListingStopsWhenACardLosesItsContainer(t *testing.T) {
	needle := `<div class="convocatoria container">`
	mutated := strings.Replace(string(listingFixture(t)), needle, `<div class="call container">`, 1)
	if mutated == string(listingFixture(t)) {
		t.Fatal("the mutation did not change the fixture")
	}
	calls, err := parseListing([]byte(mutated), madrid(2026, 12, 10), ListURL)
	if err == nil {
		t.Fatalf("the listing with a broken card container parsed %d calls without error, want source_changed (never N-1 calls and exit 0)", len(calls))
	}
	assertErrs(t, err, errs.TypeSourceChanged)
}

// TestParseListingStopsWhenTheListingRepeatsACall pins the decision of the
// review round of OPO-01 (minor 3): a call repeated twice in the listing
// aborts the whole command with source_changed (exit 7) instead of
// deduplicating in silence. This test keeps that decision pinned so a
// future change has to argue for it.
func TestParseListingStopsWhenTheListingRepeatsACall(t *testing.T) {
	body := string(listingFixture(t))
	const cardOpen = `<div class="convocatoria container">`
	first := strings.Index(body, cardOpen)
	if first < 0 {
		t.Fatal("the fixture does not hold a card container to duplicate")
	}
	next := strings.Index(body[first+1:], cardOpen)
	if next < 0 {
		t.Fatal("the fixture does not hold a second card container to bound the first card")
	}
	second := first + 1 + next
	segment := body[first:second]
	mutated := body[:second] + segment + body[second:]
	_, err := parseListing([]byte(mutated), madrid(2026, 12, 10), ListURL)
	if err == nil {
		t.Fatal("a listing with a repeated call parsed without error, want source_changed")
	}
	assertErrs(t, err, errs.TypeSourceChanged)
	var e *errs.Error
	_ = errors.As(err, &e)
	if !strings.Contains(e.Detail, "repite la convocatoria") {
		t.Errorf("the detail %q does not name the repeated call", e.Detail)
	}
}

// TestParseListingRejectsEmptyAndNonUTF8Bodies: an empty page or bytes that
// are not UTF-8 mean the web changed, they never parse into zero results.
func TestParseListingRejectsEmptyAndNonUTF8Bodies(t *testing.T) {
	for name, body := range map[string][]byte{
		"empty":     {},
		"not utf-8": {0xA4, 0xA5, 0xA6, 0xA7},
	} {
		_, err := parseListing(body, madrid(2026, 12, 10), ListURL)
		if err == nil {
			t.Fatalf("the %s body parsed without error, want source_changed", name)
		}
		assertErrs(t, err, errs.TypeSourceChanged)
	}
}

// packageDir is the directory of this test file, i.e. the package sources
// the policy scan reads.
func packageDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the package directory")
	}
	return filepath.Dir(file)
}

// exportedMethodsOf lists the exported methods of the Client via reflection.
func exportedMethodsOf(c *Client) []string {
	t := reflect.TypeOf(c)
	names := make([]string, 0, t.NumMethod())
	for i := 0; i < t.NumMethod(); i++ {
		names = append(names, t.Method(i).Name)
	}
	sort.Strings(names)
	return names
}

// TestParserNeverFetchesTheAdmittedLists pins the policy of the legal row of
// SRC-OPO (T6, S7): the lists of admitted and excluded candidates carry
// names and documents of people, so the parser does not fetch them, does not
// accept them and does not even name them. The Client must have no method
// that downloads anything but the listing, and no source file of this
// package may build the URLs of the lists.
func TestParserNeverFetchesTheAdmittedLists(t *testing.T) {
	// The exported surface of the Client: the listing fetch, the ficha
	// fetch (OPO-02, the ficha of one convocatoria is a public page) and
	// the canonical URL. A method like FetchList or FetchAdmitted would
	// show up here.
	methods := exportedMethodsOf(&Client{})
	if len(methods) != 3 {
		t.Errorf("the Client exposes %d exported methods %v, want exactly Fetch, FetchFicha and SourceURL", len(methods), methods)
	}
	for _, name := range methods {
		switch name {
		case "Fetch", "FetchFicha", "SourceURL":
		default:
			t.Errorf("the Client exposes the unexpected method %q (T6: no method fetches the lists of names)", name)
		}
	}

	// No file of the package names the pages of the lists: whoever adds a
	// fetch of lista_prov.php or lista_def.php fails here first.
	dir := packageDir(t)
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
		for _, forbidden := range []string{"lista_prov", "lista_def"} {
			if strings.Contains(string(body), forbidden) {
				t.Errorf("%s names %s: the lists of admitted and excluded candidates are not downloaded, not accepted and not indexed (legal row of SRC-OPO)", name, forbidden)
			}
		}
	}
}
