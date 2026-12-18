package app

// This file holds the use case of the `urban` row (URB-01): the contents
// page of the municipal urban planning regulations (SRC-URB) mapped onto the
// Regulation vocabulary of ARRANQUE §4, and the ficha of one urban norm
// reusing the ficha answer the normativa package already parses for regs
// (T2). The presentation layer never talks to internal/source/normativa
// (AGENTS §5.1).

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/normativa"
)

// UrbanSource is the fetch interface the urban use case needs; the real
// implementation is the normativa client, which serves both pages of the
// row: the contents page of SRC-URB and the ficha of each norm.
type UrbanSource interface {
	FetchUrbanList(ctx context.Context, q normativa.UrbanQuery) (normativa.UrbanListing, error)
	FetchFicha(ctx context.Context, q normativa.FichaQuery) (normativa.Ficha, error)
}

// UrbanNotice is the P-05 warning every response of the row carries: the
// contents page and the fichas give the type and the PDF, but never the BOP.
const UrbanNotice = "La referencia de publicación (BOP) no sale del listado ni de la ficha urbanística: la versión oficial de cada norma es la publicada en el boletín."

// urbanNotice is UrbanNotice addressed once, for the meta pointer.
var urbanNotice = UrbanNotice

// urbanSectionTable maps the h2 sections of the contents page (the grouping
// the portal itself publishes, SPIKE-URB-PROY §2) onto the kinds of the §4
// vocabulary. The table is closed: a section outside it is a changed web
// (the caller stops with source_changed), never a guess (P-04). The mapping
// is the coarse one the page gives: the Ordenanzas block mixes reguladoras
// and fiscales, and the exact two-level Tipo comes from the ficha (T2).
var urbanSectionTable = map[string]model.RegulationKind{
	"Ordenanzas":                model.KindOrdenanza,
	"Instrucciones":             model.KindInstruccion,
	"Criterios interpretativos": model.KindCriterioUrb,
}

// urbanKinds are the valid values of --kind: the kinds of the §4 vocabulary
// this source answers. The rest of the vocabulary belongs to `regs` and
// never matches a row of this listing.
var urbanKinds = map[model.RegulationKind]bool{
	model.KindOrdenanza:   true,
	model.KindInstruccion: true,
	model.KindCriterioUrb: true,
}

// urbanIDPrefix is the prefix of the stable id of an urban norm: the slug
// the contents page itself gives (the listing carries no node ids, and the
// node ids of the fichas belong to the whole portal, so the slug is the id
// this row can answer without inventing one, P-04).
const urbanIDPrefix = "urban-"

// UrbanQuery is the query of the `urban` command (T3).
type UrbanQuery struct {
	// Kind is one kind of the §4 vocabulary the listing answers; empty means
	// every kind.
	Kind string
	// Grep is a plain-text filter over the title, never a regex (§5.2).
	Grep string
	// Limit caps the number of norms returned (§5.2); zero means no cap.
	Limit int
	// Refresh is the cache policy flag (§5.2). The row has no --offline:
	// the cache of the listing lives inside the process and the CLI refuses
	// the flag before it gets here.
	Refresh bool
}

// UrbanResult holds the norms with their response meta (§6.1).
type UrbanResult struct {
	Norms []model.Regulation
	// Notes carry the plain-text annotation the contents page writes after
	// each link (the BOP reference, the entry into force sentence, the URCI
	// expediente), keyed by the norm id. The §4 contract has no field for
	// it, so it travels beside the rows and the readable output shows it;
	// putting it in the JSON needs a schema change of its own.
	Notes map[string]string
	Meta  output.Meta
}

// WithUrbanSource replaces the urban source (tests).
func WithUrbanSource(s UrbanSource) Option {
	return func(a *App) { a.urban = s }
}

// Urban lists the municipal urban planning regulations: one polite fetch of
// the contents page (P-06), the rows mapped onto the §4 vocabulary and
// filtered, with the meta block of source, freshness and the P-05 notice
// (T3, S6). Every row answers with the ficha URL the page gives as its
// source_url, without an area, without a PDF and marked
// unverified_publication, because the listing gives no bulletin (P-05).
func (a *App) Urban(ctx context.Context, q UrbanQuery) (UrbanResult, error) {
	if a.urban == nil {
		return UrbanResult{}, errNoUrbanSource()
	}
	if q.Kind != "" && !urbanKinds[model.RegulationKind(q.Kind)] {
		return UrbanResult{}, errs.Newf(errs.TypeUsage, "El filtro --kind %q no es un tipo que el listado urbanístico conteste: los tipos válidos son ordenanza, instruccion y criterio_urbanistico.", q.Kind)
	}
	if q.Limit < 0 {
		return UrbanResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	listing, err := a.urban.FetchUrbanList(ctx, normativa.UrbanQuery{Refresh: q.Refresh})
	if err != nil {
		return UrbanResult{}, err
	}
	norms := make([]model.Regulation, 0, len(listing.Entries))
	notes := make(map[string]string, len(listing.Entries))
	for _, entry := range listing.Entries {
		n, err := urbanNorm(entry, listing)
		if err != nil {
			return UrbanResult{}, err
		}
		norms = append(norms, n)
		if entry.Note != "" {
			notes[n.ID] = entry.Note
		}
	}
	meta := output.Meta{
		Source:      normativa.UrbanSourceID,
		SourceURL:   listing.SourceURL,
		RetrievedAt: listing.RetrievedAt.Format(time.RFC3339),
		Stale:       listing.Stale,
		Attribution: attribution,
		Notice:      &urbanNotice,
	}
	meta = meta.WithAge(a.now())
	return UrbanResult{Norms: filterUrban(norms, q), Notes: notes, Meta: meta}, nil
}

// urbanNorm maps one row of the contents page onto a Regulation of the §4
// vocabulary (T3). The kind comes from the section the row sits under
// (coarse: the Ordenanzas block mixes reguladoras and fiscales, and the
// exact two-level Tipo lives in the ficha), the source_url is the ficha
// link the row itself gives, and the bulletin reference stays null: the
// listing publishes no BOP, so the derived flag marks every norm unverified
// (P-05).
func urbanNorm(entry normativa.UrbanEntry, listing normativa.UrbanListing) (model.Regulation, error) {
	kind, ok := urbanSectionTable[entry.Section]
	if !ok {
		return model.Regulation{}, urbanSectionChanged(entry)
	}
	return model.Regulation{
		Base: model.Base{
			ID:          urbanIDPrefix + entry.Slug,
			Source:      normativa.UrbanSourceID,
			SourceURL:   entry.URL,
			RetrievedAt: listing.RetrievedAt,
		},
		Title: entry.Title,
		Kind:  kind,
	}, nil
}

// urbanSectionChanged is the source_changed error of a section outside the
// closed table (exit 7): a new block in the contents page is a finding for a
// person, never a guessed kind.
func urbanSectionChanged(entry normativa.UrbanEntry) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: el listado de normativa urbanística trae una sección que esta versión no conoce.")
	e.Detail = fmt.Sprintf("la fila %s lleva la sección «%s», fuera de las tres de la página de contenidos", entry.Slug, entry.Section)
	return e
}

// filterUrban applies the query to the page order: kind, plain-text grep and
// then the limit.
func filterUrban(norms []model.Regulation, q UrbanQuery) []model.Regulation {
	out := make([]model.Regulation, 0, len(norms))
	for _, norm := range norms {
		if q.Kind != "" && string(norm.Kind) != q.Kind {
			continue
		}
		if q.Grep != "" && !strings.Contains(strings.ToLower(norm.Title), strings.ToLower(q.Grep)) {
			continue
		}
		out = append(out, norm)
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
	}
	return out
}

// errNoUrbanSource is the internal failure of a composition root that did
// not wire the urban source: the use case answers it instead of panicking.
func errNoUrbanSource() error {
	return errs.New(errs.TypeInternal, "Falta la fuente del listado de normativa urbanística: no se puede consultar.")
}

// UrbanShowQuery is the query of `urban show SLUG` (T2).
type UrbanShowQuery struct {
	// Slug is the slug of the ficha (/es/normativa/<slug>).
	Slug string
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
}

// UrbanShowResult holds the ficha answer with its response meta (§6.1): the
// Regulation of the §4 vocabulary plus the ficha data the model has no
// column for (the Clasificación areas by name, the responsible service and
// the last-update day), which only the readable render shows.
type UrbanShowResult struct {
	Norm       model.Regulation
	Areas      []string
	Services   []string
	LastUpdate *model.Date
	// Description is the field-normativa-descripcion of the ficha: for the
	// interpretación criterios it repeats the URCI expediente (S3). The §4
	// model has no column for it, so only the readable render shows it.
	Description string
	Meta        output.Meta
}

// UrbanShow answers the ficha of one urban norm (T2): the same ficha the
// `regs` machinery parses, mapped onto the §4 vocabulary — the two-level
// Tipo through the closed table, the first Clasificación as the area (the
// same convention the regs walk uses, S7) and the PDF of the ficha. The
// ficha gives no bulletin either, so the derived flag marks the norm
// unverified (P-05, T4).
func (a *App) UrbanShow(ctx context.Context, q UrbanShowQuery) (UrbanShowResult, error) {
	if a.urban == nil {
		return UrbanShowResult{}, errNoUrbanSource()
	}
	if strings.TrimSpace(q.Slug) == "" {
		return UrbanShowResult{}, errs.New(errs.TypeUsage, "Indica la ficha: `alicante urbanismo show <slug>`. Ejecuta `alicante urbanismo` para ver las 33 fichas del listado.")
	}
	ficha, err := a.urban.FetchFicha(ctx, normativa.FichaQuery{Slug: q.Slug, Refresh: q.Refresh})
	if err != nil {
		return UrbanShowResult{}, err
	}
	kind, subkind, ok := normativa.RegulationKind(ficha.Type, ficha.Subtype)
	if !ok {
		return UrbanShowResult{}, urbanTipoChanged(ficha)
	}
	norm := model.Regulation{
		Base: model.Base{
			ID:          urbanIDPrefix + ficha.Slug,
			Source:      normativa.UrbanSourceID,
			SourceURL:   ficha.SourceURL,
			RetrievedAt: ficha.RetrievedAt,
		},
		Title: ficha.Title,
		Kind:  kind,
	}
	if subkind != "" {
		norm.Subkind = &subkind
	}
	if len(ficha.Areas) > 0 {
		area := ficha.Areas[0].Slug
		norm.Area = &area
	}
	if len(ficha.PDFs) > 0 {
		pdf := ficha.PDFs[0].URL
		norm.PDFURL = &pdf
	}
	areas := make([]string, 0, len(ficha.Areas))
	for _, ar := range ficha.Areas {
		areas = append(areas, ar.Name)
	}
	services := make([]string, 0, len(ficha.Services))
	for _, s := range ficha.Services {
		services = append(services, s.Name)
	}
	var lastUpdate *model.Date
	var zeroDate model.Date
	if ficha.LastUpdate != zeroDate {
		last := ficha.LastUpdate
		lastUpdate = &last
	}
	meta := output.Meta{
		Source:      normativa.UrbanSourceID,
		SourceURL:   ficha.SourceURL,
		RetrievedAt: ficha.RetrievedAt.Format(time.RFC3339),
		Stale:       ficha.Stale,
		Attribution: attribution,
		Notice:      &urbanNotice,
	}
	meta = meta.WithAge(a.now())
	return UrbanShowResult{Norm: norm, Areas: areas, Services: services, LastUpdate: lastUpdate, Description: ficha.Description, Meta: meta}, nil
}

// urbanTipoChanged is the source_changed error of a ficha taxonomy row
// outside the closed table (exit 7): a new Tipo in the portal is a finding
// for a person, never a guessed kind.
func urbanTipoChanged(ficha normativa.Ficha) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: la ficha de la norma trae un tipo que esta versión no conoce.")
	e.Detail = fmt.Sprintf("la ficha %s lleva el tipo «%s > %s», fuera de la tabla de tipos de ARRANQUE §4", ficha.Slug, ficha.Type, ficha.Subtype)
	return e
}
