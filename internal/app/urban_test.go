package app

// This file pins the use case of the `urban` row (URB-01): the contents page
// of the municipal urban planning regulations mapped onto the Regulation
// vocabulary of ARRANQUE §4, and the ficha of one urban norm reusing the
// ficha answer the normativa package already parses (T2). The presentation
// layer never talks to internal/source/normativa (AGENTS §5.1).

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/normativa"
)

// fakeUrbanSource replaces the normativa client in the urban use case tests.
type fakeUrbanSource struct {
	listing  normativa.UrbanListing
	ficha    normativa.Ficha
	listErr  error
	fichaErr error
}

func (f *fakeUrbanSource) FetchUrbanList(context.Context, normativa.UrbanQuery) (normativa.UrbanListing, error) {
	return f.listing, f.listErr
}

func (f *fakeUrbanSource) FetchFicha(context.Context, normativa.FichaQuery) (normativa.Ficha, error) {
	return f.ficha, f.fichaErr
}

// urbanApp wires the fake over a fixed clock, so the freshness of the meta
// is deterministic.
func urbanApp(t *testing.T, fake *fakeUrbanSource) *App {
	t.Helper()
	return New("0.1.0", WithClock(func() time.Time {
		return time.Date(2026, 12, 11, 9, 0, 0, 0, time.FixedZone("CET", 3600))
	}), WithUrbanSource(fake))
}

// urbanListing builds a listing of the three sections the capture carries,
// with the retrieved moment of the fetch.
func urbanListing() normativa.UrbanListing {
	ret := time.Date(2026, 12, 11, 8, 0, 0, 0, time.FixedZone("CET", 3600))
	return normativa.UrbanListing{
		SourceURL: normativa.UrbanListURL,
		Entries: []normativa.UrbanEntry{
			{
				Section: "Ordenanzas",
				Title:   "Ordenanza reguladora de instalaciones publicitarias.",
				Slug:    "ordenanza-municipal-reguladora-instalaciones-publicitarias",
				URL:     "https://www.alicante.es/es/normativa/ordenanza-municipal-reguladora-instalaciones-publicitarias",
				Note:    "BOP nº 157, de 18 de agosto de 2008.",
			},
			{
				Section: "Instrucciones",
				Title:   "Instrucción 1/2021. Modificación proyectos con licencia",
				Slug:    "instruccion-12021-modificacion-proyectos-licencia",
				URL:     "/es/normativa/instruccion-12021-modificacion-proyectos-licencia",
				Note:    "BOP nº 30, de 15 de febrero de 2021.",
			},
			{
				Section: "Criterios interpretativos",
				Title:   `Criterio de interpretación sobre "Áreas de normativa anterior"`,
				Slug:    "criterio-interpretacion-referente-areas-normativa-anterior",
				URL:     "/es/normativa/criterio-interpretacion-referente-areas-normativa-anterior",
				Note:    "Expediente URCI2024000001",
			},
		},
		RetrievedAt: ret,
	}
}

// TestUrbanListsTheSection: the listing maps onto the §4 vocabulary in page
// order, with the ficha URL of each row as its source_url, without an area,
// without a PDF and marked unverified (P-05), because the contents page
// gives no bulletin (T3, S6).
func TestUrbanListsTheSection(t *testing.T) {
	a := urbanApp(t, &fakeUrbanSource{listing: urbanListing()})
	res, err := a.Urban(context.Background(), UrbanQuery{})
	if err != nil {
		t.Fatalf("Urban: %v", err)
	}
	if len(res.Norms) != 3 {
		t.Fatalf("got %d norms, want 3", len(res.Norms))
	}
	kinds := []model.RegulationKind{model.KindOrdenanza, model.KindInstruccion, model.KindCriterioUrb}
	for i, norm := range res.Norms {
		entry := urbanListing().Entries[i]
		if norm.ID != "urban-"+entry.Slug {
			t.Errorf("norm %d id %q, want urban-%s", i, norm.ID, entry.Slug)
		}
		if norm.Title != entry.Title {
			t.Errorf("norm %d title %q, want %q", i, norm.Title, entry.Title)
		}
		if norm.Kind != kinds[i] {
			t.Errorf("norm %d kind %q, want %q (the section of the page)", i, norm.Kind, kinds[i])
		}
		if norm.Base.Source != normativa.UrbanSourceID {
			t.Errorf("norm %d source %q, want %s", i, norm.Base.Source, normativa.UrbanSourceID)
		}
		if norm.Base.SourceURL != entry.URL {
			t.Errorf("norm %d source_url %q, want the ficha link %q the page gives", i, norm.Base.SourceURL, entry.URL)
		}
		if norm.Area != nil {
			t.Errorf("norm %d carries area %q without the page giving one", i, *norm.Area)
		}
		if norm.PDFURL != nil {
			t.Errorf("norm %d carries pdf_url %q without the page giving one", i, *norm.PDFURL)
		}
		if norm.Bulletin != nil {
			t.Errorf("norm %d carries a bulletin the page never gives", i)
		}
		if !norm.UnverifiedPublication() {
			t.Errorf("norm %d is not marked unverified_publication (P-05)", i)
		}
	}
	if res.Meta.Source != normativa.UrbanSourceID {
		t.Errorf("meta source %q, want %s", res.Meta.Source, normativa.UrbanSourceID)
	}
	if res.Meta.SourceURL != normativa.UrbanListURL {
		t.Errorf("meta source_url %q, want %s", res.Meta.SourceURL, normativa.UrbanListURL)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "boletín") {
		t.Errorf("the meta must carry the P-05 notice of the row: %v", res.Meta.Notice)
	}
}

// TestUrbanKindFilter: --kind keeps the rows of that type; an unknown kind
// and a negative limit are usage errors (T3).
func TestUrbanKindFilter(t *testing.T) {
	a := urbanApp(t, &fakeUrbanSource{listing: urbanListing()})
	res, err := a.Urban(context.Background(), UrbanQuery{Kind: string(model.KindInstruccion)})
	if err != nil {
		t.Fatalf("Urban: %v", err)
	}
	if len(res.Norms) != 1 || res.Norms[0].Kind != model.KindInstruccion {
		t.Fatalf("got %+v, want the one instrucción", res.Norms)
	}
	for _, q := range []UrbanQuery{{Kind: "ordenanza_fiscal"}, {Kind: "reglamento"}, {Limit: -1}} {
		_, err := a.Urban(context.Background(), q)
		var e *errs.Error
		if !errors.As(err, &e) || e.Type != errs.TypeUsage {
			t.Fatalf("Urban(%+v) = %v, want a usage error", q, err)
		}
	}
}

// TestUrbanStopsWhenTheSourceChanged: a listing that no longer parses stops
// the use case with the same error, never a shorter list (P-04).
func TestUrbanStopsWhenTheSourceChanged(t *testing.T) {
	changed := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado.")
	a := urbanApp(t, &fakeUrbanSource{listErr: changed})
	_, err := a.Urban(context.Background(), UrbanQuery{})
	if !errors.Is(err, changed) {
		t.Fatalf("Urban = %v, want the source_changed error through", err)
	}
}

// TestUrbanWithoutSourceIsAnInternalFailure: a composition root that did not
// wire the source answers the internal failure instead of panicking.
func TestUrbanWithoutSourceIsAnInternalFailure(t *testing.T) {
	a := &App{}
	_, err := a.Urban(context.Background(), UrbanQuery{})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeInternal {
		t.Fatalf("Urban = %v, want an internal failure", err)
	}
}

// TestUrbanShowMapsTheFicha: the ficha reuses the parser of regs (T2) and
// maps onto the §4 vocabulary: the two-level Tipo, the first Clasificación
// as the area (S7, the same convention the regs walk uses), the PDF of the
// ficha, and without a bulletin the row stays unverified (P-05). The
// service, the last-update day and the areas the §4 model has no column for
// travel in the result for the readable render.
func TestUrbanShowMapsTheFicha(t *testing.T) {
	ficha := normativa.Ficha{
		ID:         "normativa-91",
		Slug:       "impuesto-construcciones-instalaciones-y-obras",
		Title:      "Impuesto sobre construcciones, instalaciones y obras",
		Type:       "Ordenanzas fiscales",
		Subtype:    "Impuestos",
		Areas:      []normativa.FichaArea{{Slug: "hacienda", Name: "Hacienda"}, {Slug: "urbanismo-y-vivienda", Name: "Urbanismo y vivienda"}},
		Services:   []normativa.FichaService{{Name: "Secretaría General del Pleno"}},
		LastUpdate: model.NewDate(2023, 12, 22),
		PDFs:       []normativa.FichaPDF{{URL: "https://www.alicante.es/sites/default/files/documentos/202312/ordenanza-impuesto-construcciones-instalaciones-y-obras.pdf", Length: 379278}},
		SourceURL:  "https://www.alicante.es/es/normativa/impuesto-construcciones-instalaciones-y-obras",
	}
	a := urbanApp(t, &fakeUrbanSource{ficha: ficha})
	res, err := a.UrbanShow(context.Background(), UrbanShowQuery{Slug: ficha.Slug})
	if err != nil {
		t.Fatalf("UrbanShow: %v", err)
	}
	norm := res.Norm
	if norm.ID != "urban-"+ficha.Slug {
		t.Errorf("norm id %q, want urban-%s", norm.ID, ficha.Slug)
	}
	if norm.Kind != model.KindOrdenanzaFiscal || norm.Subkind == nil || *norm.Subkind != "impuesto" {
		t.Errorf("norm kind/subkind %q/%v, want ordenanza_fiscal/impuesto", norm.Kind, norm.Subkind)
	}
	if norm.Area == nil || *norm.Area != "hacienda" {
		t.Errorf("norm area %v, want the first Clasificación slug", norm.Area)
	}
	if norm.PDFURL == nil || *norm.PDFURL != ficha.PDFs[0].URL {
		t.Errorf("norm pdf_url %v, want the official PDF of the ficha", norm.PDFURL)
	}
	if norm.Bulletin != nil || !norm.UnverifiedPublication() {
		t.Error("the ficha gives no bulletin, so the norm stays unverified (P-05)")
	}
	if norm.Base.Source != normativa.UrbanSourceID || norm.Base.SourceURL != ficha.SourceURL {
		t.Errorf("norm base %q/%q, want %s and the ficha URL", norm.Base.Source, norm.Base.SourceURL, normativa.UrbanSourceID)
	}
	if len(res.Areas) != 2 || res.Areas[0] != "Hacienda" || res.Areas[1] != "Urbanismo y vivienda" {
		t.Errorf("result areas %v, want the two of the ficha", res.Areas)
	}
	if len(res.Services) != 1 || res.Services[0] != "Secretaría General del Pleno" {
		t.Errorf("result services %v, want the service of the ficha", res.Services)
	}
	if res.LastUpdate == nil || res.LastUpdate.String() != "2023-12-22" {
		t.Errorf("result last update %v, want 2023-12-22", res.LastUpdate)
	}
	if res.Meta.Source != normativa.UrbanSourceID {
		t.Errorf("meta source %q, want %s", res.Meta.Source, normativa.UrbanSourceID)
	}
}

// TestUrbanShowStopsOnAnUnknownTipo: a taxonomy row outside the closed table
// of §4 stops the use case with source_changed, never a guessed kind (P-04).
func TestUrbanShowStopsOnAnUnknownTipo(t *testing.T) {
	ficha := normativa.Ficha{
		Slug: "una-ficha", Title: "Una ficha", Type: "Novedades",
		PDFs: []normativa.FichaPDF{{URL: "https://www.alicante.es/x.pdf"}},
	}
	a := urbanApp(t, &fakeUrbanSource{ficha: ficha})
	_, err := a.UrbanShow(context.Background(), UrbanShowQuery{Slug: ficha.Slug})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("UrbanShow = %v, want source_changed", err)
	}
}

// TestUrbanShowNeedsASlug: a fetch without a slug is a usage error, and a
// ficha failure of the source goes through unchanged.
func TestUrbanShowNeedsASlug(t *testing.T) {
	a := urbanApp(t, &fakeUrbanSource{fichaErr: errs.New(errs.TypeSourceChanged, "cambio")})
	if _, err := a.UrbanShow(context.Background(), UrbanShowQuery{}); !isUsage(err) {
		t.Fatalf("UrbanShow without slug = %v, want a usage error", err)
	}
	if _, err := a.UrbanShow(context.Background(), UrbanShowQuery{Slug: "cualquiera"}); !isSourceChanged(err) {
		t.Fatalf("UrbanShow = %v, want the source error through", err)
	}
}

func isUsage(err error) bool {
	var e *errs.Error
	return errors.As(err, &e) && e.Type == errs.TypeUsage
}

func isSourceChanged(err error) bool {
	var e *errs.Error
	return errors.As(err, &e) && e.Type == errs.TypeSourceChanged
}

// TestUrbanShowResultCarriesTheEnvelopeBasics: the meta of the ficha answer
// names the ficha as its source and carries the P-05 notice.
func TestUrbanShowResultCarriesTheEnvelopeBasics(t *testing.T) {
	ficha := normativa.Ficha{
		Slug: "bases-rehabilitacion-del-patrimonio-edilicio", Title: "Bases", Type: "Otra normativa",
		PDFs:      []normativa.FichaPDF{{URL: "https://www.alicante.es/x.pdf"}},
		SourceURL: "https://www.alicante.es/es/normativa/bases-rehabilitacion-del-patrimonio-edilicio",
	}
	a := urbanApp(t, &fakeUrbanSource{ficha: ficha})
	res, err := a.UrbanShow(context.Background(), UrbanShowQuery{Slug: ficha.Slug})
	if err != nil {
		t.Fatalf("UrbanShow: %v", err)
	}
	if res.Meta.SourceURL != ficha.SourceURL {
		t.Errorf("meta source_url %q, want the ficha URL", res.Meta.SourceURL)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "boletín") {
		t.Errorf("the meta must carry the P-05 notice: %v", res.Meta.Notice)
	}
	if res.Norm.Kind != model.KindOtra {
		t.Errorf("norm kind %q, want otra", res.Norm.Kind)
	}
	if res.Description != "" {
		t.Errorf("result description %q, want empty (the ficha carries none)", res.Description)
	}
	var _ output.Meta = res.Meta
}

// TestUrbanShowCarriesTheDescription: the description field of the ficha
// (the URCI expediente of the criterios, S3) travels in the result for the
// readable render.
func TestUrbanShowCarriesTheDescription(t *testing.T) {
	ficha := normativa.Ficha{
		Slug: "criterio-interpretacion-referente-areas-normativa-anterior", Title: "Criterio", Type: "Instrucciones",
		Description: "Expediente URCI2024000001",
		PDFs:        []normativa.FichaPDF{{URL: "https://www.alicante.es/x.pdf"}},
		SourceURL:   "https://www.alicante.es/es/normativa/criterio-interpretacion-referente-areas-normativa-anterior",
	}
	a := urbanApp(t, &fakeUrbanSource{ficha: ficha})
	res, err := a.UrbanShow(context.Background(), UrbanShowQuery{Slug: ficha.Slug})
	if err != nil {
		t.Fatalf("UrbanShow: %v", err)
	}
	if res.Description != "Expediente URCI2024000001" {
		t.Errorf("result description %q, want the expediente of the ficha", res.Description)
	}
}
