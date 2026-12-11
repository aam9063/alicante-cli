package app

import (
	"context"
	"errors"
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
}

func (f *fakeRegs) FetchList(_ context.Context, q normativa.Query) (normativa.Listing, error) {
	f.last = q
	f.fetches++
	if f.err != nil {
		return normativa.Listing{}, f.err
	}
	return f.listing, nil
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
