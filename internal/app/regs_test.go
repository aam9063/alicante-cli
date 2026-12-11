package app

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/normativa"
)

// fakeRegs answers a fixed listing and remembers the query it was asked, so
// the use case tests pin the fetch policy the app requests.
type fakeRegs struct {
	listing normativa.Listing
	last    normativa.Query
	fetches int
	err     error
	// drafts is the answer of the iniciativas listing (NORM-05) and
	// draftsLast the query it was asked with.
	drafts     normativa.DraftsListing
	draftsLast normativa.DraftsQuery
	draftsErr  error
}

func (f *fakeRegs) FetchList(_ context.Context, q normativa.Query) (normativa.Listing, error) {
	f.last = q
	f.fetches++
	if f.err != nil {
		return normativa.Listing{}, f.err
	}
	return f.listing, nil
}

// FetchDrafts answers the iniciativas listing of NORM-05, with the fetch
// policy the use case asked for.
func (f *fakeRegs) FetchDrafts(_ context.Context, q normativa.DraftsQuery) (normativa.DraftsListing, error) {
	f.draftsLast = q
	if f.draftsErr != nil {
		return normativa.DraftsListing{}, f.draftsErr
	}
	return f.drafts, nil
}

// taxonomyRow is one row of the S6 mapping table as the portal publishes it.
type taxonomyRow struct {
	kind0   string
	kind1   string
	kind    model.RegulationKind
	subkind string
}

// taxonomyRows is the closed set the capture carries (SPIKE-03 §2), one row
// per test of the mapping table.
var taxonomyRows = []taxonomyRow{
	{"Ordenanzas fiscales", "Impuestos", model.KindOrdenanzaFiscal, "impuesto"},
	{"Ordenanzas fiscales", "Tasas", model.KindOrdenanzaFiscal, "tasa"},
	{"Ordenanzas fiscales", "Precios públicos", model.KindOrdenanzaFiscal, "precio_publico"},
	{"Ordenanzas fiscales", "Contribuciones especiales", model.KindOrdenanzaFiscal, "contribucion_especial"},
	{"Ordenanzas reguladoras", "", model.KindOrdenanza, ""},
	{"Reglamentos", "", model.KindReglamento, ""},
	{"Estatutos", "", model.KindEstatutos, ""},
	{"Decretos y acuerdos", "", model.KindDecreto, ""},
	{"Instrucciones", "", model.KindInstruccion, ""},
	{"Otra normativa", "", model.KindOtra, ""},
}

// entryOf builds one listing entry of the capture for a taxonomy row.
func entryOf(row taxonomyRow, id int) normativa.ListEntry {
	return normativa.ListEntry{
		ID:      "normativa-" + itoa(id),
		Group:   row.kind0,
		Type:    row.kind0,
		Subtype: row.kind1,
		Slug:    "norma-" + itoa(id),
		Title:   "Norma de prueba",
		URL:     normativa.IndexURL + "/norma-" + itoa(id),
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func regsFixture() normativa.Listing {
	entries := make([]normativa.ListEntry, 0, len(taxonomyRows))
	for i, row := range taxonomyRows {
		entries = append(entries, entryOf(row, 90+i))
	}
	return normativa.Listing{
		SourceURL:   normativa.IndexURL,
		Entries:     entries,
		RetrievedAt: time.Date(2026, 12, 11, 8, 0, 0, 0, model.Madrid()),
	}
}

func newRegsApp(t *testing.T, listing normativa.Listing) (*App, *fakeRegs) {
	t.Helper()
	fake := &fakeRegs{listing: listing}
	a := &App{regs: fake, now: func() time.Time { return time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid()) }}
	return a, fake
}

func asErrs(t *testing.T, err error) *errs.Error {
	t.Helper()
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("%v is not a typed error", err)
	}
	return e
}

// TestRegsMapsEveryTaxonomyRowOntoTheVocabulary: each row of the explicit
// table maps the two-level Tipo of the portal onto the kind/subkind
// vocabulary of ARRANQUE §4 (S6), and a test per row pins it.
func TestRegsMapsEveryTaxonomyRowOntoTheVocabulary(t *testing.T) {
	for _, row := range taxonomyRows {
		t.Run(row.kind0+"_"+row.kind1, func(t *testing.T) {
			listing := normativa.Listing{SourceURL: normativa.IndexURL, Entries: []normativa.ListEntry{entryOf(row, 92)}}
			a, _ := newRegsApp(t, listing)
			res, err := a.Regs(context.Background(), RegsQuery{})
			if err != nil {
				t.Fatalf("Regs: %v", err)
			}
			if len(res.Norms) != 1 {
				t.Fatalf("got %d norms, want 1", len(res.Norms))
			}
			n := res.Norms[0]
			if n.Kind != row.kind {
				t.Errorf("kind %q, want %q", n.Kind, row.kind)
			}
			switch {
			case row.subkind == "" && n.Subkind != nil:
				t.Errorf("subkind %q, want none", *n.Subkind)
			case row.subkind != "" && (n.Subkind == nil || *n.Subkind != row.subkind):
				t.Errorf("subkind %v, want %q", n.Subkind, row.subkind)
			}
			// S5: the bulletin only lives inside the PDF, so every norm the
			// listing answers carries no publication reference and is marked
			// unverified (P-05), and the fields the listing cannot answer
			// stay explicitly absent (P-04).
			if n.Bulletin != nil {
				t.Errorf("bulletin %+v, want nil: the listing does not know it (S5)", n.Bulletin)
			}
			if n.ApprovedAt != nil || n.InForceFrom != nil || n.PDFURL != nil || n.SHA256 != nil {
				t.Errorf("the listing invented data it does not carry: %+v", n)
			}
			if !n.UnverifiedPublication() {
				t.Error("the norm is not marked unverified (P-05)")
			}
		})
	}
}

// TestRegsRejectsAnUnknownTaxonomyRow: a Tipo outside the table is a changed
// taxonomy, typed as source_changed (exit 7), never a guess (P-04).
func TestRegsRejectsAnUnknownTaxonomyRow(t *testing.T) {
	row := taxonomyRow{kind0: "Directivos", kind1: "Otros", kind: model.KindOtra}
	listing := normativa.Listing{SourceURL: normativa.IndexURL, Entries: []normativa.ListEntry{entryOf(row, 92)}}
	a, _ := newRegsApp(t, listing)
	_, err := a.Regs(context.Background(), RegsQuery{})
	e := asErrs(t, err)
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
	if errs.ExitCode(e.Type) != 7 {
		t.Errorf("exit code %d, want 7", errs.ExitCode(e.Type))
	}
	if !strings.Contains(e.Detail, "Directivos") {
		t.Errorf("detail %q does not name the unknown type", e.Detail)
	}
}

// TestRegsAnswersTheListingWithItsMeta: the norms keep the page order and
// the meta carries the source, the canonical URL of the page, the retrieval
// instant and the attribution (P-05, P-08).
func TestRegsAnswersTheListingWithItsMeta(t *testing.T) {
	a, _ := newRegsApp(t, regsFixture())
	res, err := a.Regs(context.Background(), RegsQuery{})
	if err != nil {
		t.Fatalf("Regs: %v", err)
	}
	if len(res.Norms) != len(taxonomyRows) {
		t.Fatalf("got %d norms, want %d", len(res.Norms), len(taxonomyRows))
	}
	if res.Norms[0].Base.ID != "normativa-90" {
		t.Errorf("first id %q, want normativa-90 (the page order is kept)", res.Norms[0].Base.ID)
	}
	if res.Meta.Source != normativa.SourceID || res.Meta.SourceURL != normativa.IndexURL {
		t.Errorf("meta source %s/%s", res.Meta.Source, res.Meta.SourceURL)
	}
	if res.Meta.RetrievedAt != "2026-12-11T08:00:00+01:00" {
		t.Errorf("meta retrieved_at %q", res.Meta.RetrievedAt)
	}
	if res.Meta.Attribution != attribution {
		t.Errorf("meta attribution %q", res.Meta.Attribution)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "boletín") {
		t.Errorf("meta notice %v must carry the P-05 warning about the official version", res.Meta.Notice)
	}
}

// TestRegsAreaFilterAsksTheAreaPage: --area asks one area listing; the norms
// it answers are stamped with the area they came from and the meta names
// that page.
func TestRegsAreaFilterAsksTheAreaPage(t *testing.T) {
	listing := regsFixture()
	listing.Area = "hacienda"
	listing.SourceURL = normativa.IndexURL + "/hacienda"
	a, fake := newRegsApp(t, listing)
	res, err := a.Regs(context.Background(), RegsQuery{Area: "hacienda"})
	if err != nil {
		t.Fatalf("Regs: %v", err)
	}
	if fake.last.Area != "hacienda" {
		t.Errorf("the source was asked area %q, want hacienda", fake.last.Area)
	}
	if res.Meta.SourceURL != normativa.IndexURL+"/hacienda" {
		t.Errorf("meta source url %q, want the area page", res.Meta.SourceURL)
	}
	for _, n := range res.Norms {
		if n.Area == nil || *n.Area != "hacienda" {
			t.Errorf("norm %s carries area %v, want hacienda", n.Base.ID, n.Area)
		}
	}
}

// TestRegsWithoutAreaFilterLeavesTheAreaAbsent: the front listing does not
// say what area a norm belongs to, so the field stays absent (P-04: never
// invented).
func TestRegsWithoutAreaFilterLeavesTheAreaAbsent(t *testing.T) {
	a, _ := newRegsApp(t, regsFixture())
	res, err := a.Regs(context.Background(), RegsQuery{})
	if err != nil {
		t.Fatalf("Regs: %v", err)
	}
	for _, n := range res.Norms {
		if n.Area != nil {
			t.Errorf("norm %s carries area %q without an area filter", n.Base.ID, *n.Area)
		}
	}
}

// TestRegsValidatesTheAreaAgainstTheDocumentedFilters: the portal documents
// twenty area filters (S3); an unknown slug is a usage error and no fetch
// happens.
func TestRegsValidatesTheAreaAgainstTheDocumentedFilters(t *testing.T) {
	a, fake := newRegsApp(t, regsFixture())
	_, err := a.Regs(context.Background(), RegsQuery{Area: "zona-que-no-existe"})
	e := asErrs(t, err)
	if e.Type != errs.TypeUsage {
		t.Errorf("error type %q, want usage", e.Type)
	}
	for _, area := range []string{"hacienda", "urbanismo-y-vivienda", "el-ayuntamiento", "la-ciudad"} {
		if !strings.Contains(e.Message, area) {
			t.Errorf("the usage error does not name the valid filter %q: %s", area, e.Message)
		}
	}
	if fake.fetches != 0 {
		t.Error("an invalid area must not reach the source")
	}
}

// TestRegsKindFilter: --kind keeps only the norms of that kind, and an
// unknown kind is a usage error that names the vocabulary of §4.
func TestRegsKindFilter(t *testing.T) {
	a, _ := newRegsApp(t, regsFixture())
	res, err := a.Regs(context.Background(), RegsQuery{Kind: "ordenanza_fiscal"})
	if err != nil {
		t.Fatalf("Regs: %v", err)
	}
	if len(res.Norms) != 4 {
		t.Fatalf("got %d norms, want the 4 ordenanzas fiscales of the fixture", len(res.Norms))
	}
	for _, n := range res.Norms {
		if n.Kind != model.KindOrdenanzaFiscal {
			t.Errorf("norm %s has kind %q, want ordenanza_fiscal", n.Base.ID, n.Kind)
		}
	}
}

// TestRegsRejectsAnUnknownKind: --kind outside the vocabulary of §4 is a
// usage error that names the valid kinds.
func TestRegsRejectsAnUnknownKind(t *testing.T) {
	a, fake := newRegsApp(t, regsFixture())
	_, err := a.Regs(context.Background(), RegsQuery{Kind: "directivo"})
	e := asErrs(t, err)
	if e.Type != errs.TypeUsage {
		t.Errorf("error type %q, want usage", e.Type)
	}
	for _, k := range []string{"ordenanza_fiscal", "ordenanza", "reglamento", "estatutos", "instruccion", "criterio_urbanistico", "decreto", "otra"} {
		if !strings.Contains(e.Message, k) {
			t.Errorf("the usage error does not name the kind %q: %s", k, e.Message)
		}
	}
	if fake.fetches != 0 {
		t.Error("an invalid kind must not reach the source")
	}
}

// TestRegsYearFilterMatchesOnlyNormsTheSourceDated: --year can only match
// norms the source gave a date for; a norm without any date never matches,
// so the filter never invents data (P-04).
func TestRegsYearFilterMatchesOnlyNormsTheSourceDated(t *testing.T) {
	approved := model.NewDate(2025, 3, 1)
	inForce := model.NewDate(2026, 1, 1)
	dated := model.Regulation{Base: model.Base{ID: "dated"}, Title: "Dated", Kind: model.KindOrdenanza, ApprovedAt: &approved}
	inForceNorm := model.Regulation{Base: model.Base{ID: "in-force"}, Title: "In force", Kind: model.KindOrdenanza, InForceFrom: &inForce}
	undated := model.Regulation{Base: model.Base{ID: "undated"}, Title: "Undated", Kind: model.KindOrdenanza}
	got := filterRegs([]model.Regulation{dated, inForceNorm, undated}, RegsQuery{Year: 2025})
	if len(got) != 1 || got[0].Base.ID != "dated" {
		t.Errorf("--year 2025 answered %v, want only the norm approved in 2025", got)
	}
	got = filterRegs([]model.Regulation{dated, inForceNorm, undated}, RegsQuery{Year: 2026})
	if len(got) != 1 || got[0].Base.ID != "in-force" {
		t.Errorf("--year 2026 answered %v, want only the norm in force from 2026", got)
	}
}

// TestRegsYearOnAListingWithoutDatesIsHonest: the listing of the portal
// carries no publication date (S5), so --year answers an empty list and the
// meta says why, instead of looking like an empty source.
func TestRegsYearOnAListingWithoutDatesIsHonest(t *testing.T) {
	a, _ := newRegsApp(t, regsFixture())
	res, err := a.Regs(context.Background(), RegsQuery{Year: 2025})
	if err != nil {
		t.Fatalf("Regs: %v", err)
	}
	if len(res.Norms) != 0 {
		t.Fatalf("got %d norms, want none: the listing carries no dates", len(res.Norms))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "--year") {
		t.Errorf("meta notice %v must say why --year cannot filter yet", res.Meta.Notice)
	}
}

// TestRegsRejectsANegativeYear: --year is a year of the source or nothing.
func TestRegsRejectsANegativeYear(t *testing.T) {
	a, fake := newRegsApp(t, regsFixture())
	_, err := a.Regs(context.Background(), RegsQuery{Year: -7})
	e := asErrs(t, err)
	if e.Type != errs.TypeUsage {
		t.Errorf("error type %q, want usage", e.Type)
	}
	if fake.fetches != 0 {
		t.Error("an invalid year must not reach the source")
	}
}

// TestRegsGrepFiltersByTitle: --grep is a plain-text contains over the
// title, never a regex (§5.2).
func TestRegsGrepFiltersByTitle(t *testing.T) {
	listing := regsFixture()
	listing.Entries[0].Title = "Impuesto sobre bienes inmuebles"
	a, _ := newRegsApp(t, listing)
	res, err := a.Regs(context.Background(), RegsQuery{Grep: "IMPUESTO SOBRE BIENES"})
	if err != nil {
		t.Fatalf("Regs: %v", err)
	}
	if len(res.Norms) != 1 || res.Norms[0].Title != "Impuesto sobre bienes inmuebles" {
		t.Errorf("--grep answered %d norms, want the one whose title contains it", len(res.Norms))
	}
}

// TestRegsLimitCapsTheListing: --limit caps the results in page order; zero
// means no cap.
func TestRegsLimitCapsTheListing(t *testing.T) {
	a, _ := newRegsApp(t, regsFixture())
	res, err := a.Regs(context.Background(), RegsQuery{Limit: 3})
	if err != nil {
		t.Fatalf("Regs: %v", err)
	}
	if len(res.Norms) != 3 || res.Norms[0].Base.ID != "normativa-90" {
		t.Errorf("--limit 3 answered %d norms (first %s), want the first 3 in page order", len(res.Norms), res.Norms[0].Base.ID)
	}
}

// TestRegsRejectsANegativeLimit: the common --limit never goes negative.
func TestRegsRejectsANegativeLimit(t *testing.T) {
	a, _ := newRegsApp(t, regsFixture())
	_, err := a.Regs(context.Background(), RegsQuery{Limit: -1})
	if e := asErrs(t, err); e.Type != errs.TypeUsage {
		t.Errorf("error type %q, want usage", e.Type)
	}
}

// TestRegsPassesTheFetchPolicyFlags: --refresh and --offline reach the
// source (§5.2), which answers honestly from its cache.
func TestRegsPassesTheFetchPolicyFlags(t *testing.T) {
	a, fake := newRegsApp(t, regsFixture())
	if _, err := a.Regs(context.Background(), RegsQuery{Refresh: true, Offline: true}); err != nil {
		t.Fatalf("Regs: %v", err)
	}
	if !fake.last.Refresh || !fake.last.Offline {
		t.Errorf("the source was asked %+v, want refresh and offline", fake.last)
	}
}

// TestRegsAnswersASourceErrorAsItIs: the typed failures of the source (a
// blocked host, a network outage) keep their type: the use case does not
// degrade them.
func TestRegsAnswersASourceErrorAsItIs(t *testing.T) {
	a, _ := newRegsApp(t, normativa.Listing{})
	a.regs.(*fakeRegs).err = errs.New(errs.TypeBlocked, "El portal bloqueó la consulta del listado de normativa.")
	_, err := a.Regs(context.Background(), RegsQuery{})
	if e := asErrs(t, err); e.Type != errs.TypeBlocked {
		t.Errorf("error type %q, want blocked", e.Type)
	}
}

// draftEntryOf builds one iniciativa of the fake listing: its title, its
// sections and the phases the portal gave it, in page order.
func draftEntryOf(title string, phases ...normativa.DraftPhase) normativa.DraftEntry {
	return normativa.DraftEntry{
		SectionH2: "Normas Municipales en tramitación",
		SectionH3: "Ordenanzas, Reglamentos y Normas de carácter general",
		Title:     title,
		Phases:    phases,
	}
}

func draftPhaseOf(class, text, linkURL, linkText string) normativa.DraftPhase {
	p := normativa.DraftPhase{Class: class, Text: text}
	if linkURL != "" {
		p.LinkURL = linkURL
		p.LinkText = linkText
	}
	p.Date = draftDay(text)
	return p
}

// draftDay parses the first dd/mm/yyyy of a phase text the way the parser
// does, so the fixtures answer the days the capture carries.
func draftDay(text string) *model.Date {
	m := regexp.MustCompile(`([0-9]{1,2})/([0-9]{1,2})/([0-9]{4})`).FindStringSubmatch(text)
	if m == nil {
		return nil
	}
	d, _ := strconv.Atoi(m[1])
	mo, _ := strconv.Atoi(m[2])
	y, _ := strconv.Atoi(m[3])
	date := model.NewDate(y, time.Month(mo), d)
	return &date
}

// draftFixture mirrors the three initiatives in tramitación of the capture
// plus one approved with its publication, so the mapping tests answer the
// real shapes (SPIKE-URB-PROY §4).
func draftFixture() normativa.DraftsListing {
	return normativa.DraftsListing{
		SourceURL:   normativa.DraftsURL,
		Entries:     []normativa.DraftEntry{mercadosDraft(), aldesDraft(), aprobadoDraft()},
		RetrievedAt: time.Date(2026, 12, 11, 8, 0, 0, 0, model.Madrid()),
	}
}

// mercadosDraft is the Mercados shape: aprobación inicial and exposición
// pública, still in tramitación.
func mercadosDraft() normativa.DraftEntry {
	return draftEntryOf("Modificación de la Ordenanza Municipal de Mercados de Alicante",
		draftPhaseOf("aprobacion_inicial", "Aprobación inicial en Pleno de 24/09/2026", "/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=24/09/2026&sesion=1", "24/09/2026"),
		draftPhaseOf("exposicion_publica", "Exposición pública en el B.O.P. nº 191 (07/10/2026)", "http://www.dip-alicante.es/bop2/pdftotal/2026/10/07_191/2026_007526.pdf", "B.O.P. nº 191 (07/10/2026)"),
	)
}

// aldesDraft is the ALDES shape: the «no hubo alegaciones» definitive
// approval whose sentence carries the day but no link.
func aldesDraft() normativa.DraftEntry {
	return draftEntryOf("Modificación de los Estatutos de la Agencia Local de Desarrollo Económico y Social de Alicante",
		draftPhaseOf("aprobacion_inicial", "Aprobación inicial en Pleno de 26/03/2026", "/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=26/03/2026&sesion=1", "26/03/2026"),
		draftPhaseOf("exposicion_publica", "Exposición pública en el B.O.P. nº 67 (10/04/2026)", "http://www.dip-alicante.es/bop2/pdftotal/2026/04/10_67/2026_002378.pdf", "B.O.P. nº 67 (10/04/2026)"),
		draftPhaseOf("aprobacion_definitiva", "Aprobación definitiva / Dación de cuenta al Pleno: No hubo alegaciones. Se da cuenta al pleno de 26/11/2026", "", ""),
	)
}

// aprobadoDraft is an approved and published initiative: the publication of
// the final text is the last phase the portal carries.
func aprobadoDraft() normativa.DraftEntry {
	return normativa.DraftEntry{
		SectionH2: "Normas Municipales aprobadas",
		SectionH3: "Ordenanzas, Reglamentos y Normas de carácter general",
		Title:     "Ordenanza Municipal sobre Tenencia, Bienestar y Protección de los Animales",
		Phases: []normativa.DraftPhase{
			draftPhaseOf("aprobacion_inicial", "Aprobación inicial en Pleno de 28/11/2019", "/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=28/11/2019&sesion=1", "28/11/2019"),
			draftPhaseOf("exposicion_publica", "Exposición pública en el B.O.P. nº 240 (18/12/2019)", "http://www.dip-alicante.es/bop2/pdftotal/2019/12/18_240/2019_013152.pdf", "B.O.P. nº 240 (18/12/2019)"),
			draftPhaseOf("aprobacion_definitiva", "Aprobación definitiva / Dación de cuenta al Pleno: 27/02/2020", "https://w3.alicante.es/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=27/02/2020&sesion=1", "27/02/2020"),
			draftPhaseOf("publicacion_bop", "Publicación texto definitivo en el B.O.P. n 54 (18/03/2020)", "http://www.dip-alicante.es/bop2/pdftotal/2020/03/18_54/2020_002736.pdf", "B.O.P. n 54 (18/03/2020)"),
		},
	}
}

func newDraftsApp(t *testing.T, listing normativa.DraftsListing) (*App, *fakeRegs) {
	t.Helper()
	fake := &fakeRegs{drafts: listing}
	a := &App{regs: fake, now: func() time.Time { return time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid()) }}
	return a, fake
}

// TestRegsDraftsMapsEveryPortalPhaseOntoTheVocabulary: each portal class of
// the explicit table maps onto the stage vocabulary of ARRANQUE §4 (S3), and
// a test per row pins it. The publication of the final text has no stage of
// its own in the §4 vocabulary: the table maps it onto the definitive
// approval, which it proves.
func TestRegsDraftsMapsEveryPortalPhaseOntoTheVocabulary(t *testing.T) {
	rows := []struct {
		class string
		stage model.DraftStage
	}{
		{"aprobacion_inicial", model.StageAprobacionInicial},
		{"exposicion_publica", model.StageExposicionPublica},
		{"aprobacion_definitiva", model.StageAprobacionDefinitiva},
		{"publicacion_bop", model.StageAprobacionDefinitiva},
	}
	for _, row := range rows {
		t.Run(row.class, func(t *testing.T) {
			listing := normativa.DraftsListing{
				SourceURL: normativa.DraftsURL,
				Entries: []normativa.DraftEntry{draftEntryOf("Proyecto de prueba",
					draftPhaseOf(row.class, "Fase de prueba el 01/03/2027", "http://127.0.0.1/fase", "01/03/2027")),
				},
			}
			a, _ := newDraftsApp(t, listing)
			res, err := a.RegsDrafts(context.Background(), RegsDraftsQuery{})
			if err != nil {
				t.Fatalf("RegsDrafts: %v", err)
			}
			if len(res.Drafts) != 1 {
				t.Fatalf("got %d drafts, want 1", len(res.Drafts))
			}
			if res.Drafts[0].Stage != row.stage {
				t.Errorf("stage %q, want %q", res.Drafts[0].Stage, row.stage)
			}
		})
	}
}

// TestRegsDraftsCurrentStageAndDeadline: the stage is the furthest phase the
// initiative reached and the deadline is the day the exposición pública
// sentence carries, or null when the initiative does not carry that phase
// (T2, P-04).
func TestRegsDraftsCurrentStageAndDeadline(t *testing.T) {
	a, _ := newDraftsApp(t, draftFixture())
	res, err := a.RegsDrafts(context.Background(), RegsDraftsQuery{})
	if err != nil {
		t.Fatalf("RegsDrafts: %v", err)
	}
	if len(res.Drafts) != 3 {
		t.Fatalf("got %d drafts, want 3", len(res.Drafts))
	}
	mercados := res.Drafts[0]
	if mercados.Stage != model.StageExposicionPublica {
		t.Errorf("Mercados stage %q, want exposicion_publica", mercados.Stage)
	}
	if mercados.Deadline == nil || mercados.Deadline.String() != "2026-10-07" {
		t.Errorf("Mercados deadline %v, want 2026-10-07 (the day its exposición pública carries)", mercados.Deadline)
	}
	if mercados.URL != "http://www.dip-alicante.es/bop2/pdftotal/2026/10/07_191/2026_007526.pdf" {
		t.Errorf("Mercados url %q, want the link of its current phase", mercados.URL)
	}
	aldes := res.Drafts[1]
	if aldes.Stage != model.StageAprobacionDefinitiva {
		t.Errorf("ALDES stage %q, want aprobacion_definitiva", aldes.Stage)
	}
	if aldes.URL != "http://www.dip-alicante.es/bop2/pdftotal/2026/04/10_67/2026_002378.pdf" {
		t.Errorf("ALDES url %q, want the link of the latest phase that carries one (its definitive approval carries none)", aldes.URL)
	}
	aprobado := res.Drafts[2]
	if aprobado.Stage != model.StageAprobacionDefinitiva {
		t.Errorf("approved stage %q, want aprobacion_definitiva", aprobado.Stage)
	}
	if aprobado.URL != "http://www.dip-alicante.es/bop2/pdftotal/2020/03/18_54/2020_002736.pdf" {
		t.Errorf("approved url %q, want the link of the publication of the final text", aprobado.URL)
	}
}

// TestRegsDraftsDeadlineWithoutExposicion: an initiative without the
// exposición pública phase answers deadline null, never an invented day
// (P-04).
func TestRegsDraftsDeadlineWithoutExposicion(t *testing.T) {
	listing := normativa.DraftsListing{
		SourceURL: normativa.DraftsURL,
		Entries: []normativa.DraftEntry{draftEntryOf("Derogación de una ordenanza fiscal",
			draftPhaseOf("aprobacion_inicial", "Aprobación inicial en Pleno de 30/07/2026", "/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=30/07/2026&sesion=1", "30/07/2026"),
			draftPhaseOf("aprobacion_definitiva", "Aprobación definitiva / Dación de cuenta al Pleno: 29/10/2026", "/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=29/10/2026&sesion=1", "29/10/2026"),
			draftPhaseOf("publicacion_bop", "Publicación texto definitivo en el B.O.P. n 207 (30/10/2026)", "http://www.dip-alicante.es/bop2/pdftotal/2026/10/30_207/2026_x.pdf", "B.O.P. n 207 (30/10/2026)"),
		)},
	}
	a, _ := newDraftsApp(t, listing)
	res, err := a.RegsDrafts(context.Background(), RegsDraftsQuery{})
	if err != nil {
		t.Fatalf("RegsDrafts: %v", err)
	}
	if res.Drafts[0].Deadline != nil {
		t.Errorf("deadline %+v, want nil: the initiative carries no exposición pública", res.Drafts[0].Deadline)
	}
}

// TestRegsDraftsKeepsThePageOrderAndTheBaseFields: every draft keeps the id
// derived from its title, the source of the row and the canonical URL of the
// listing (P-05).
func TestRegsDraftsKeepsThePageOrderAndTheBaseFields(t *testing.T) {
	a, _ := newDraftsApp(t, draftFixture())
	res, err := a.RegsDrafts(context.Background(), RegsDraftsQuery{})
	if err != nil {
		t.Fatalf("RegsDrafts: %v", err)
	}
	if res.Drafts[0].Base.ID != "proyecto-modificacion-de-la-ordenanza-municipal-de-mercados-de-alicante-2026-09-24" {
		t.Errorf("id %q, want the slug of the title the source gives", res.Drafts[0].Base.ID)
	}
	if res.Drafts[0].Base.Source != normativa.DraftsSourceID || res.Drafts[0].Base.SourceURL != normativa.DraftsURL {
		t.Errorf("base source %s/%s", res.Drafts[0].Base.Source, res.Drafts[0].Base.SourceURL)
	}
	if res.Drafts[0].Base.RetrievedAt != res.Drafts[2].Base.RetrievedAt {
		t.Error("the drafts lost the retrieval instant of the listing")
	}
}

// TestRegsDraftsAnswersTheListingWithItsMeta: the meta carries SRC-PROY, the
// canonical URL of the listing and the honest notice about the days the
// source publishes (P-05, P-08).
func TestRegsDraftsAnswersTheListingWithItsMeta(t *testing.T) {
	a, _ := newDraftsApp(t, draftFixture())
	res, err := a.RegsDrafts(context.Background(), RegsDraftsQuery{})
	if err != nil {
		t.Fatalf("RegsDrafts: %v", err)
	}
	if res.Meta.Source != normativa.DraftsSourceID || res.Meta.SourceURL != normativa.DraftsURL {
		t.Errorf("meta source %s/%s", res.Meta.Source, res.Meta.SourceURL)
	}
	if res.Meta.RetrievedAt != "2026-12-11T08:00:00+01:00" {
		t.Errorf("meta retrieved_at %q", res.Meta.RetrievedAt)
	}
	if res.Meta.Attribution != attribution {
		t.Errorf("meta attribution %q", res.Meta.Attribution)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "boletín") {
		t.Errorf("meta notice %v must carry the P-05 warning about the official version", res.Meta.Notice)
	}
}

// TestRegsDraftsPassesTheFetchPolicyFlags: --refresh and --offline reach the
// source (§5.2).
func TestRegsDraftsPassesTheFetchPolicyFlags(t *testing.T) {
	a, fake := newDraftsApp(t, draftFixture())
	if _, err := a.RegsDrafts(context.Background(), RegsDraftsQuery{Refresh: true, Offline: true}); err != nil {
		t.Fatalf("RegsDrafts: %v", err)
	}
	if !fake.draftsLast.Refresh || !fake.draftsLast.Offline {
		t.Errorf("the source was asked %+v, want refresh and offline", fake.draftsLast)
	}
}

// TestRegsDraftsRejectsAnUnknownPhaseClass: a phase the table does not name
// is a changed web, typed source_changed (exit 7), never a guess (T2, P-04).
func TestRegsDraftsRejectsAnUnknownPhaseClass(t *testing.T) {
	listing := normativa.DraftsListing{
		SourceURL: normativa.DraftsURL,
		Entries: []normativa.DraftEntry{draftEntryOf("Proyecto con una fase nueva",
			draftPhaseOf("consulta_publica", "Consulta pública hasta el 01/03/2027", "/consulta/1", "01/03/2027")),
		},
	}
	a, _ := newDraftsApp(t, listing)
	_, err := a.RegsDrafts(context.Background(), RegsDraftsQuery{})
	e := asErrs(t, err)
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
	if errs.ExitCode(e.Type) != 7 {
		t.Errorf("exit code %d, want 7", errs.ExitCode(e.Type))
	}
	if !strings.Contains(e.Detail, "consulta_publica") {
		t.Errorf("detail %q does not name the unknown phase", e.Detail)
	}
}

// TestRegsDraftsRejectsAnItemWithoutPhases: an initiative without phases
// cannot answer a stage or a url of the §4 vocabulary without inventing them
// (the schema admits no null there), so the use case stops with
// source_changed instead of guessing (T5, P-04).
func TestRegsDraftsLeavesOutAnItemWithoutPhases(t *testing.T) {
	// The §4 contract needs a stage and a link; an item that publishes
	// neither is left out with a notice that says how many, never invented
	// and never a reason to lose the rest of the listing.
	a, fake := newRegsApp(t, normativa.Listing{})
	fake.drafts = normativa.DraftsListing{
		SourceURL:   "https://w3.alicante.es/ayuntamiento/iniciativas-normativas/",
		RetrievedAt: time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid()),
		Entries: []normativa.DraftEntry{
			draftEntryOf("Con fases",
				draftPhaseOf("aprobacion_inicial", "Aprobación inicial en Pleno de 31/10/2019", "/ayuntamiento/plenos/x", "31/10/2019")),
			{SectionH2: "Normas Municipales en tramitación", Title: "Sin fases"},
		},
	}
	res, err := a.RegsDrafts(context.Background(), RegsDraftsQuery{})
	if err != nil {
		t.Fatalf("RegsDrafts: %v", err)
	}
	if len(res.Drafts) != 1 || res.Drafts[0].Title != "Con fases" {
		t.Fatalf("drafts = %+v, want only the one with phases", res.Drafts)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "1 ") {
		t.Errorf("the notice must say how many items were left out: %v", res.Meta.Notice)
	}
}

// TestRegsDraftsRejectsARowWithoutAnyLink: a row whose phases carry no link
// at all cannot answer the url of the §4 vocabulary: the parse stops with
// source_changed (T1, P-04).
func TestRegsDraftsRejectsARowWithoutAnyLink(t *testing.T) {
	listing := normativa.DraftsListing{
		SourceURL: normativa.DraftsURL,
		Entries: []normativa.DraftEntry{draftEntryOf("Proyecto sin enlaces",
			draftPhaseOf("aprobacion_inicial", "Aprobación inicial en Pleno de 24/09/2026", "", "")),
		},
	}
	a, _ := newDraftsApp(t, listing)
	_, err := a.RegsDrafts(context.Background(), RegsDraftsQuery{})
	if e := asErrs(t, err); e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}

// TestRegsDraftsRejectsADuplicateTitle: the source gives no stable id, so
// the one derived from the title must be unique inside one listing; two
// equal titles cannot be told apart and the use case stops (P-04).
func TestRegsDraftsRejectsADuplicateTitle(t *testing.T) {
	listing := normativa.DraftsListing{
		SourceURL: normativa.DraftsURL,
		Entries:   []normativa.DraftEntry{mercadosDraft(), mercadosDraft()},
	}
	a, _ := newDraftsApp(t, listing)
	_, err := a.RegsDrafts(context.Background(), RegsDraftsQuery{})
	if e := asErrs(t, err); e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}

// TestRegsDraftsAnswersASourceErrorAsItIs: the typed failures of the source
// keep their type: the use case does not degrade them.
func TestRegsDraftsAnswersASourceErrorAsItIs(t *testing.T) {
	a, _ := newDraftsApp(t, normativa.DraftsListing{})
	a.regs.(*fakeRegs).draftsErr = errs.New(errs.TypeBlocked, "El portal bloqueó la consulta de los proyectos de reglamentos.")
	_, err := a.RegsDrafts(context.Background(), RegsDraftsQuery{})
	if e := asErrs(t, err); e.Type != errs.TypeBlocked {
		t.Errorf("error type %q, want blocked", e.Type)
	}
}

// TestRegsDraftsFailsWithoutSource: a composition root that did not wire the
// source answers the honest internal failure instead of panicking.
func TestRegsDraftsFailsWithoutSource(t *testing.T) {
	a := &App{now: func() time.Time { return time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid()) }}
	_, err := a.RegsDrafts(context.Background(), RegsDraftsQuery{})
	if e := asErrs(t, err); e.Type != errs.TypeInternal {
		t.Errorf("error type %q, want internal", e.Type)
	}
}
