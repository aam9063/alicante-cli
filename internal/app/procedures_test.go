package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/tramites"
)

// stubTramites is a fixed answer of the tramites source, so the use-case
// tests never touch the network (ARRANQUE §10).
type stubTramites struct {
	cat   tramites.Catalog
	sheet tramites.Sheet
	err   error

	catalogCalls int
	sheetCalls   int
	gotSheet     []tramites.Entry
	gotQuery     tramites.Query
}

func (s *stubTramites) Catalog(_ context.Context, q tramites.Query) (tramites.Catalog, error) {
	s.catalogCalls++
	s.gotQuery = q
	if s.err != nil {
		return tramites.Catalog{}, s.err
	}
	return s.cat, nil
}

func (s *stubTramites) Sheet(_ context.Context, e tramites.Entry, q tramites.Query) (tramites.Sheet, error) {
	s.sheetCalls++
	s.gotSheet = append(s.gotSheet, e)
	if s.err != nil {
		return tramites.Sheet{}, s.err
	}
	return s.sheet, nil
}

// madrid builds Madrid times without depending on the machine zone.
func tramitesMadrid(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 12, 48, 0, 0, time.FixedZone("CET", 3600))
}

// sampleEntries mirrors three facts of the committed catalog capture: a
// Drupal ficha link, a direct tramitador link (Urbanismo) and a second ficha.
func sampleEntries() []tramites.Entry {
	return []tramites.Entry{
		{ID: "44953", Title: "Realización de trámites con IMPULSALICANTE Agencia Local de Desarrollo", Area: "Agencia Local de Desarrollo", URL: "https://www.alicante.es/es/node/44953"},
		{ID: "1793", Title: "Altas y modificaciones en el Padrón Municipal de Habitantes", Area: "Padrón de habitantes", URL: "https://www.alicante.es/es/node/1793"},
		{ID: "1747", Title: "Certificado de empadronamiento", Area: "Padrón de habitantes", URL: "https://www.alicante.es/es/node/1747"},
		{ID: "https://bpm.alicante.es/OAC/TramitadorExt.jsp?useClave=true&texpcod=URBA&idioma=es", Title: "Trámites Concejalía de Urbanismo", Area: "Urbanismo", URL: "https://bpm.alicante.es/OAC/TramitadorExt.jsp?useClave=true&texpcod=URBA&idioma=es", Tramitador: true},
	}
}

func sampleCatalog() tramites.Catalog {
	return tramites.Catalog{
		Entries:     sampleEntries(),
		URL:         tramites.CatalogURL,
		RetrievedAt: tramitesMadrid(2026, 12, 10),
	}
}

// sampleSheet mirrors the observed facts of the empadronamiento ficha,
// including the texpcod=ES03 the capture carries (task log L5).
func sampleSheet() tramites.Sheet {
	description := "Inscripción en el Padrón Municipal de Habitantes, y cambios de domicilio de personas ya empadronadas en Alicante."
	online := "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES03&useClave=true"
	cert := true
	return tramites.Sheet{
		Title:        "Altas y cambios de domicilio en el Padrón Municipal de Habitantes",
		URL:          "https://www.alicante.es/es/tramites/altas-y-cambios-domicilio-padron-municipal-habitantes",
		Description:  &description,
		Documents:    []model.DocumentRef{{Title: "D.N.I., Pasaporte o Permiso de Conducir"}},
		Places:       []string{"Oficina de Atención Ciudadana (OAC) 'Séneca'", "Oficina de Atención Ciudadana (OAC) 'Labradores'"},
		OnlineURL:    &online,
		CertRequired: &cert,
		Tramitador:   true,
		RetrievedAt:  tramitesMadrid(2026, 12, 10),
	}
}

func newTramitesApp(t *testing.T, s *stubTramites, now time.Time) *App {
	t.Helper()
	return New("0.1.0",
		WithClock(func() time.Time { return now }),
		WithProceduresSource(s),
	)
}

// TestProceduresSearchReturnsCatalogWithMeta: the use case hands over the
// procedures of the catalog with the meta block of §6.1 (P-05, P-08).
func TestProceduresSearchReturnsCatalogWithMeta(t *testing.T) {
	s := &stubTramites{cat: sampleCatalog()}
	a := newTramitesApp(t, s, tramitesMadrid(2026, 12, 10).Add(30*time.Second))
	res, err := a.Procedures(context.Background(), ProceduresQuery{})
	if err != nil {
		t.Fatalf("Procedures: %v", err)
	}
	if len(res.Procedures) != 4 {
		t.Fatalf("got %d procedures, want 4", len(res.Procedures))
	}
	if res.Meta.Source != tramites.SourceID {
		t.Errorf("meta source %q, want %q", res.Meta.Source, tramites.SourceID)
	}
	if res.Meta.SourceURL != tramites.CatalogURL {
		t.Errorf("meta source_url %q, want the canonical catalog %q", res.Meta.SourceURL, tramites.CatalogURL)
	}
	if want := tramitesMadrid(2026, 12, 10).Format(time.RFC3339); res.Meta.RetrievedAt != want {
		t.Errorf("meta retrieved_at %q, want %q", res.Meta.RetrievedAt, want)
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 30 {
		t.Errorf("meta age %v, want 30", res.Meta.AgeSeconds)
	}
	if res.Meta.Attribution != "Ayuntamiento de Alicante" {
		t.Errorf("meta attribution %q (P-05)", res.Meta.Attribution)
	}
	first := res.Procedures[0]
	if first.Base.ID != "44953" || first.Base.Source != tramites.SourceID {
		t.Errorf("first procedure base %+v", first.Base)
	}
	if first.Area == nil || *first.Area != "Agencia Local de Desarrollo" {
		t.Errorf("first procedure area %v, want the epigrafe name", first.Area)
	}
	// A Drupal ficha link is not an online link: the ficha is the one that
	// may carry the tramitador, so the catalog row stays null (P-04).
	if first.OnlineURL != nil || first.Auth != nil || first.Handoff != nil {
		t.Errorf("catalog ficha row carries online data %v / %v / %v it does not have", first.OnlineURL, first.Auth, first.Handoff)
	}
	if first.Title != "Realización de trámites con IMPULSALICANTE Agencia Local de Desarrollo" {
		t.Errorf("first title %q", first.Title)
	}
}

// TestProceduresSearchTramitadorRowCarriesHandoff: the catalog itself links
// directly to the tramitador for Urbanismo, so that row is online with the
// handoff of §6.4, built from what the page shows and never by opening it.
func TestProceduresSearchTramitadorRowCarriesHandoff(t *testing.T) {
	s := &stubTramites{cat: sampleCatalog()}
	a := newTramitesApp(t, s, tramitesMadrid(2026, 12, 10))
	res, err := a.Procedures(context.Background(), ProceduresQuery{})
	if err != nil {
		t.Fatalf("Procedures: %v", err)
	}
	var urb model.Procedure
	for _, p := range res.Procedures {
		if p.Handoff != nil {
			if urb.Handoff != nil {
				t.Fatal("more than one handoff in the catalog rows")
			}
			urb = p
		}
	}
	if urb.Handoff == nil {
		t.Fatal("the direct tramitador row carries no handoff")
	}
	if urb.OnlineURL == nil || !strings.Contains(*urb.OnlineURL, "texpcod=URBA") {
		t.Errorf("online url %v, want the observed URBA link", urb.OnlineURL)
	}
	if urb.Auth == nil || *urb.Auth != model.AuthClave {
		t.Errorf("auth %v, want clave (the tramitador link carries useClave=true)", urb.Auth)
	}
	checkTramitadorHandoff(t, *urb.Handoff, *urb.OnlineURL)
}

// checkTramitadorHandoff pins the handoff of §6.4 as this task derives it:
// both identification methods, the verbatim instructions, high level, the
// Cl@ve state unknown (this program never checks it) and no checked_at.
func checkTramitadorHandoff(t *testing.T, h output.Handoff, url string) {
	t.Helper()
	if !h.Required || h.Level != output.LevelHigh {
		t.Errorf("handoff required %v level %q, want true/high", h.Required, h.Level)
	}
	if len(h.Methods) != 2 || h.Methods[0] != output.MethodClave || h.Methods[1] != output.MethodCertificate {
		t.Errorf("handoff methods %v, want [clave certificate] (SPIKE-02: Cl@ve o certificado)", h.Methods)
	}
	if h.URL != url {
		t.Errorf("handoff url %q, want the observed online link %q", h.URL, url)
	}
	if h.Instructions != "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti." {
		t.Errorf("handoff instructions %q are not the verbatim text of §6.4", h.Instructions)
	}
	if h.ClaveStatus != output.ClaveUnknown {
		t.Errorf("clave status %q, want unknown: this program never checks Cl@ve", h.ClaveStatus)
	}
	if h.CheckedAt != nil {
		t.Errorf("checked_at %v, want nil: nothing was checked", h.CheckedAt)
	}
}

// TestProceduresSearchFiltersByArea: --area filters by the epigrafe name,
// insensitive to case and never guessed from the title.
func TestProceduresSearchFiltersByArea(t *testing.T) {
	s := &stubTramites{cat: sampleCatalog()}
	a := newTramitesApp(t, s, tramitesMadrid(2026, 12, 10))
	res, err := a.Procedures(context.Background(), ProceduresQuery{Area: "padrón"})
	if err != nil {
		t.Fatalf("Procedures: %v", err)
	}
	if len(res.Procedures) != 2 {
		t.Fatalf("--area padrón got %d procedures, want 2", len(res.Procedures))
	}
	for _, p := range res.Procedures {
		if *p.Area != "Padrón de habitantes" {
			t.Errorf("area %q leaked through the --area filter", *p.Area)
		}
	}
}

// TestProceduresSearchFiltersByText: the positional TEXT of §5.1 is a plain
// case-insensitive contains over the title, never a regex (§5.2).
func TestProceduresSearchFiltersByText(t *testing.T) {
	s := &stubTramites{cat: sampleCatalog()}
	a := newTramitesApp(t, s, tramitesMadrid(2026, 12, 10))
	res, err := a.Procedures(context.Background(), ProceduresQuery{Text: "EMPADRONAMIENTO"})
	if err != nil {
		t.Fatalf("Procedures: %v", err)
	}
	if len(res.Procedures) != 1 || res.Procedures[0].Title != "Certificado de empadronamiento" {
		t.Fatalf("text filter got %v", res.Procedures)
	}
	res, err = a.Procedures(context.Background(), ProceduresQuery{Text: "l.*s"})
	if err != nil {
		t.Fatalf("regex-like text: %v", err)
	}
	if len(res.Procedures) != 0 {
		t.Errorf("the text filter behaved as a regex: got %d", len(res.Procedures))
	}
}

// TestProceduresSearchLimitAndPolicyFlags: --limit caps the result and the
// fetch policy flags reach the source (§5.2).
func TestProceduresSearchLimitAndPolicyFlags(t *testing.T) {
	s := &stubTramites{cat: sampleCatalog()}
	a := newTramitesApp(t, s, tramitesMadrid(2026, 12, 10))
	res, err := a.Procedures(context.Background(), ProceduresQuery{Limit: 2})
	if err != nil {
		t.Fatalf("Procedures: %v", err)
	}
	if len(res.Procedures) != 2 {
		t.Fatalf("limit 2 got %d procedures", len(res.Procedures))
	}
	if _, err := a.Procedures(context.Background(), ProceduresQuery{Refresh: true, Offline: true}); err != nil {
		t.Fatalf("policy flags: %v", err)
	}
	if !s.gotQuery.Refresh || !s.gotQuery.Offline {
		t.Errorf("query %+v did not carry --refresh and --offline", s.gotQuery)
	}
}

// TestProcedureShowMergesCatalogAndSheet: the area comes from the catalog
// grouping, the sheet gives title, description, documents, places and the
// online link, and the handoff follows what the ficha shows.
func TestProcedureShowMergesCatalogAndSheet(t *testing.T) {
	s := &stubTramites{cat: sampleCatalog(), sheet: sampleSheet()}
	a := newTramitesApp(t, s, tramitesMadrid(2026, 12, 10))
	res, err := a.Procedure(context.Background(), ProcedureQuery{ID: "1793"})
	if err != nil {
		t.Fatalf("Procedure: %v", err)
	}
	p := res.Procedure
	if p.Base.ID != "1793" || p.Base.Source != tramites.SourceID {
		t.Errorf("base %+v", p.Base)
	}
	if p.Base.SourceURL != sampleSheet().URL {
		t.Errorf("base source_url %q, want the canonical ficha address (P-05)", p.Base.SourceURL)
	}
	if p.Title != "Altas y cambios de domicilio en el Padrón Municipal de Habitantes" {
		t.Errorf("title %q, want the title of the ficha", p.Title)
	}
	if p.Area == nil || *p.Area != "Padrón de habitantes" {
		t.Errorf("area %v, want the epigrafe of the catalog", p.Area)
	}
	if p.Description == nil || !strings.Contains(*p.Description, "Inscripción en el Padrón") {
		t.Errorf("description %v", p.Description)
	}
	if len(p.Documents) != 1 || len(p.Places) != 2 {
		t.Errorf("documents %d, places %d", len(p.Documents), len(p.Places))
	}
	if p.OnlineURL == nil || !strings.Contains(*p.OnlineURL, "texpcod=ES03") {
		t.Errorf("online url %v, want the observed ES03 link (L5)", p.OnlineURL)
	}
	if p.Auth == nil || *p.Auth != model.AuthClave {
		t.Errorf("auth %v, want clave", p.Auth)
	}
	if p.Handoff == nil {
		t.Fatal("a tramitador ficha must carry the handoff of §6.4")
	}
	checkTramitadorHandoff(t, *p.Handoff, *p.OnlineURL)
	if res.Meta.SourceURL != sampleSheet().URL {
		t.Errorf("meta source_url %q, want the ficha address", res.Meta.SourceURL)
	}
	if len(s.gotSheet) != 1 || s.gotSheet[0].ID != "1793" {
		t.Errorf("the sheet was asked for %+v", s.gotSheet)
	}
}

// TestProcedureShowWithoutOnlineLink: what the ficha does not give stays
// null, and no online link means auth none and no handoff (T3).
func TestProcedureShowWithoutOnlineLink(t *testing.T) {
	sheet := sampleSheet()
	sheet.OnlineURL = nil
	sheet.Tramitador = false
	sheet.CertRequired = nil
	s := &stubTramites{cat: sampleCatalog(), sheet: sheet}
	a := newTramitesApp(t, s, tramitesMadrid(2026, 12, 10))
	res, err := a.Procedure(context.Background(), ProcedureQuery{ID: "1793"})
	if err != nil {
		t.Fatalf("Procedure: %v", err)
	}
	if res.Procedure.OnlineURL != nil {
		t.Errorf("online url %v, want nil", res.Procedure.OnlineURL)
	}
	if res.Procedure.Auth == nil || *res.Procedure.Auth != model.AuthNone {
		t.Errorf("auth %v, want none (T3: no link, none and no handoff)", res.Procedure.Auth)
	}
	if res.Procedure.Handoff != nil {
		t.Errorf("handoff %v, want nil: no link means no handoff", res.Procedure.Handoff)
	}
}

// TestProcedureShowCertificateOnlyOnline: an online link that is not the
// tramitador of the sede keeps no handoff; the certificate field of the
// ficha is the observed auth (P-04).
func TestProcedureShowCertificateOnlyOnline(t *testing.T) {
	sheet := sampleSheet()
	other := "https://citaprevia.alicante.es"
	sheet.OnlineURL = &other
	sheet.Tramitador = false
	s := &stubTramites{cat: sampleCatalog(), sheet: sheet}
	a := newTramitesApp(t, s, tramitesMadrid(2026, 12, 10))
	res, err := a.Procedure(context.Background(), ProcedureQuery{ID: "1793"})
	if err != nil {
		t.Fatalf("Procedure: %v", err)
	}
	if res.Procedure.Auth == nil || *res.Procedure.Auth != model.AuthCertificate {
		t.Errorf("auth %v, want certificate (con-certificado says Sí)", res.Procedure.Auth)
	}
	if res.Procedure.Handoff != nil {
		t.Errorf("handoff %v, want nil: the link is not the tramitador of the sede", res.Procedure.Handoff)
	}
}

// TestProcedureShowNotFound: an id outside the catalog is a typed not_found
// (exit code 4), never an invented procedure.
func TestProcedureShowNotFound(t *testing.T) {
	s := &stubTramites{cat: sampleCatalog()}
	a := newTramitesApp(t, s, tramitesMadrid(2026, 12, 10))
	_, err := a.Procedure(context.Background(), ProcedureQuery{ID: "999999"})
	if !errors.As(err, new(*errs.Error)) {
		t.Fatalf("Procedure: %v is not a typed error", err)
	}
	var e *errs.Error
	_ = errors.As(err, &e)
	if e.Type != errs.TypeNotFound {
		t.Errorf("error type %q, want not_found", e.Type)
	}
}

// TestProcedureShowNeedsAnID: an empty id is a usage error.
func TestProcedureShowNeedsAnID(t *testing.T) {
	s := &stubTramites{cat: sampleCatalog()}
	a := newTramitesApp(t, s, tramitesMadrid(2026, 12, 10))
	_, err := a.Procedure(context.Background(), ProcedureQuery{})
	if !errors.As(err, new(*errs.Error)) {
		t.Fatalf("Procedure: %v is not a typed error", err)
	}
	var e *errs.Error
	_ = errors.As(err, &e)
	if e.Type != errs.TypeUsage {
		t.Errorf("error type %q, want usage", e.Type)
	}
}

// TestProcedureShowNeverAsksForMoreThanCatalogAndSheet is the use-case half
// of T6: building the handoff of the tramitador costs exactly two source
// calls, the catalog and the ficha. Nothing in the use case asks for a
// tramitador page, because nothing in it knows how to (L3, P-10).
func TestProcedureShowNeverAsksForMoreThanCatalogAndSheet(t *testing.T) {
	s := &stubTramites{cat: sampleCatalog(), sheet: sampleSheet()}
	a := newTramitesApp(t, s, tramitesMadrid(2026, 12, 10))
	if _, err := a.Procedure(context.Background(), ProcedureQuery{ID: "1793"}); err != nil {
		t.Fatalf("Procedure: %v", err)
	}
	if s.catalogCalls != 1 || s.sheetCalls != 1 {
		t.Errorf("source calls: catalog %d, sheet %d, want exactly one of each", s.catalogCalls, s.sheetCalls)
	}
}

// TestProcedureShowTramitadorEntryIsCatalogOnly: a direct tramitador row of
// the catalog is never fetched (L3): the source answers with what the catalog
// row gives, the use case dates it with the catalog fetch and builds the
// handoff of §6.4 from the row. Nothing here opens the tramitador.
func TestProcedureShowTramitadorEntryIsCatalogOnly(t *testing.T) {
	urb := sampleEntries()[3]
	// The stub sheet is the derived sheet the source returns for this row:
	// what the catalog row gives (its title, its link, its tramitador class)
	// and nothing fetched, so a zero RetrievedAt.
	online := urb.URL
	s := &stubTramites{
		cat:   sampleCatalog(),
		sheet: tramites.Sheet{Title: urb.Title, URL: urb.URL, OnlineURL: &online, Tramitador: true},
	}
	a := newTramitesApp(t, s, tramitesMadrid(2026, 12, 10).Add(30*time.Second))
	res, err := a.Procedure(context.Background(), ProcedureQuery{ID: urb.ID})
	if err != nil {
		t.Fatalf("Procedure on the tramitador row: %v", err)
	}
	if s.catalogCalls != 1 || s.sheetCalls != 1 {
		t.Errorf("source calls: catalog %d, sheet %d, want exactly one of each (the row is found in the catalog, its ficha is not fetched)", s.catalogCalls, s.sheetCalls)
	}
	if res.Procedure.OnlineURL == nil || *res.Procedure.OnlineURL != urb.URL {
		t.Errorf("online url %v, want the link of the catalog row", res.Procedure.OnlineURL)
	}
	if res.Procedure.Auth == nil || *res.Procedure.Auth != model.AuthClave {
		t.Errorf("auth %v, want clave for a tramitador row", res.Procedure.Auth)
	}
	if res.Procedure.Handoff == nil {
		t.Fatal("the tramitador row must carry the handoff of §6.4")
	}
	checkTramitadorHandoff(t, *res.Procedure.Handoff, urb.URL)
	want := tramitesMadrid(2026, 12, 10).Format(time.RFC3339)
	if res.Meta.RetrievedAt != want {
		t.Errorf("meta retrieved_at %q, want the catalog fetch time %q: a row the ficha never asked for is dated by the catalog", res.Meta.RetrievedAt, want)
	}
	if !res.Procedure.Base.RetrievedAt.Equal(tramitesMadrid(2026, 12, 10)) {
		t.Errorf("base retrieved_at %v, want the catalog fetch time", res.Procedure.Base.RetrievedAt)
	}
}

// TestNoCodeOpensTheTramitador is the T6 scan over the two implementation
// packages: no non-test file names the tramitador pages, so no code path of
// the vertical slice can open one; the tramitador URL only travels as data
// the source parsed from the captures.
func TestNoCodeOpensTheTramitador(t *testing.T) {
	forbidden := []string{"TramitadorExt", "SegExpStandalone", "OAC/"}
	for _, root := range []string{".", filepath.Join("..", "source", "tramites")} {
		files, err := filepath.Glob(filepath.Join(root, "*.go"))
		if err != nil {
			t.Fatalf("listing %s: %v", root, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			body, err := os.ReadFile(f)
			if err != nil {
				t.Fatalf("reading %s: %v", f, err)
			}
			for _, needle := range forbidden {
				if strings.Contains(string(body), needle) {
					t.Errorf("%s mentions %q: no code may name or open a tramitador page (T6)", f, needle)
				}
			}
		}
	}
}
