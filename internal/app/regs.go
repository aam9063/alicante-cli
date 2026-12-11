package app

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

// This file holds the use case of the normativa listing (NORM-01): the rows
// of the front page or of one area filter, mapped onto the Regulation
// vocabulary of ARRANQUE §4 and filtered by the query. The presentation
// layer never talks to internal/source/normativa (AGENTS.md §5.1).

// RegsSource is the fetch interface of the normativa listing the use case
// needs; the real implementation lives in internal/source/normativa.
type RegsSource interface {
	FetchList(ctx context.Context, q normativa.Query) (normativa.Listing, error)
}

// regsBaseEnv is the environment variable the fetch harness uses to point
// the normativa source at a local fixture server (AGENTS.md §2: `make e2e`).
const regsBaseEnv = "ALICANTE_BASE_URL_NORMATIVA"

// RegsQuery is the query of the `regs list` command (§5.1, §5.2).
type RegsQuery struct {
	// Area is the slug of one area filter of the portal (S3); empty means
	// the front listing.
	Area string
	// Kind is one kind of the Regulation vocabulary of §4 (S6); empty means
	// every kind.
	Kind string
	// Year filters by a year the source gave (approved_at or in_force_from).
	// The listing of the portal carries no dates, so a year that matches
	// nothing answers empty with a notice instead of inventing one (P-04).
	// Zero means no filter; a negative year is a usage error.
	Year int
	// Grep is a plain-text filter over the title, never a regex (§5.2).
	Grep string
	// Limit caps the number of norms returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// RegsResult holds the norms with their response meta (§6.1).
type RegsResult struct {
	Norms []model.Regulation
	Meta  output.Meta
}

// WithRegsSource replaces the normativa source (tests).
func WithRegsSource(s RegsSource) Option {
	return func(a *App) { a.regs = s }
}

// regsKindKey is one row of the explicit mapping table: the two-level Tipo
// taxonomy of the portal (SPIKE-03 §2).
type regsKindKey struct {
	kind0 string
	kind1 string
}

// regsKindRow is the Regulation vocabulary row a taxonomy maps onto (S6).
type regsKindRow struct {
	kind    model.RegulationKind
	subkind string
}

// regsKindTable maps the two-level Tipo of the portal onto the kind/subkind
// vocabulary of ARRANQUE §4 (S6). The table is closed: a taxonomy row
// outside it is a changed web (the caller stops with source_changed), never
// a guess (P-04).
var regsKindTable = map[regsKindKey]regsKindRow{
	{"Ordenanzas fiscales", "Impuestos"}:                 {model.KindOrdenanzaFiscal, "impuesto"},
	{"Ordenanzas fiscales", "Tasas"}:                     {model.KindOrdenanzaFiscal, "tasa"},
	{"Ordenanzas fiscales", "Precios públicos"}:          {model.KindOrdenanzaFiscal, "precio_publico"},
	{"Ordenanzas fiscales", "Contribuciones especiales"}: {model.KindOrdenanzaFiscal, "contribucion_especial"},
	{"Ordenanzas reguladoras", ""}:                       {model.KindOrdenanza, ""},
	{"Reglamentos", ""}:                                  {model.KindReglamento, ""},
	{"Estatutos", ""}:                                    {model.KindEstatutos, ""},
	{"Decretos y acuerdos", ""}:                          {model.KindDecreto, ""},
	{"Instrucciones", ""}:                                {model.KindInstruccion, ""},
	{"Otra normativa", ""}:                               {model.KindOtra, ""},
}

// regsKinds are the valid values of --kind: the kinds of the §4 vocabulary
// the source can answer. criterio_urbanístico belongs to SRC-URB, so it is
// accepted as a filter (it is a kind of §4) but this source never produces
// it.
var regsKinds = map[model.RegulationKind]bool{
	model.KindOrdenanzaFiscal: true,
	model.KindOrdenanza:       true,
	model.KindReglamento:      true,
	model.KindEstatutos:       true,
	model.KindInstruccion:     true,
	model.KindCriterioUrb:     true,
	model.KindDecreto:         true,
	model.KindOtra:            true,
}

// RegsNotice is the P-05 warning every response carries while the bulletin
// reference of a norm only lives inside its PDF (S5, NORM-02/NORM-03).
const RegsNotice = "La referencia de publicación (BOP) todavía no se verifica desde el listado: la versión oficial de cada norma es la publicada en el boletín."

// regsNotice is the P-05 warning every response carries, addressed once for
// the meta pointer.
const regsNotice = RegsNotice

// regsYearNotice is the honest sentence about --year while the listing
// carries no dates (P-04).
const regsYearNotice = "El listado del portal no lleva la fecha de publicación de las normas, así que --year todavía no puede filtrar: la referencia del BOP llega con el PDF."

// Regs lists the municipal regulations: one polite fetch of the listing the
// query asks for (the front page or one area), the norms mapped onto the §4
// vocabulary and filtered, with the meta block of source, freshness and the
// P-05 warning (S1, S6, S7).
func (a *App) Regs(ctx context.Context, q RegsQuery) (RegsResult, error) {
	if a.regs == nil {
		return RegsResult{}, errNoRegsSource()
	}
	if q.Area != "" && !validRegsArea(q.Area) {
		return RegsResult{}, errs.Newf(errs.TypeUsage, "El filtro --area %q no es una de las áreas del listado de normativa: las áreas documentadas son %s.", q.Area, strings.Join(normativa.Areas, ", "))
	}
	if q.Kind != "" && !regsKinds[model.RegulationKind(q.Kind)] {
		return RegsResult{}, errs.Newf(errs.TypeUsage, "El filtro --kind %q no es un tipo de la norma: los tipos válidos son ordenanza_fiscal, ordenanza, reglamento, estatutos, instruccion, criterio_urbanistico, decreto y otra.", q.Kind)
	}
	if q.Year < 0 {
		return RegsResult{}, errs.New(errs.TypeUsage, "La opción --year no admite números negativos: usa un año (por ejemplo --year 2025) o no filtres por año.")
	}
	if q.Limit < 0 {
		return RegsResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	listing, err := a.regs.FetchList(ctx, normativa.Query{
		Area:    q.Area,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return RegsResult{}, err
	}
	norms := make([]model.Regulation, 0, len(listing.Entries))
	for _, entry := range listing.Entries {
		n, err := regsNorm(entry, listing)
		if err != nil {
			return RegsResult{}, err
		}
		norms = append(norms, n)
	}
	notice := regsNotice
	if q.Year != 0 {
		notice = notice + " " + regsYearNotice
	}
	meta := output.Meta{
		Source:      normativa.SourceID,
		SourceURL:   listing.SourceURL,
		RetrievedAt: listing.RetrievedAt.Format(time.RFC3339),
		Stale:       listing.Stale,
		Attribution: attribution,
		Notice:      &notice,
	}
	meta = meta.WithAge(a.now())
	return RegsResult{Norms: filterRegs(norms, q), Meta: meta}, nil
}

// regsNorm maps one listing entry onto a Regulation of the §4 vocabulary
// (S6). Anything outside the mapping table stops with source_changed (P-04).
func regsNorm(entry normativa.ListEntry, listing normativa.Listing) (model.Regulation, error) {
	row, ok := regsKindTable[regsKindKey{kind0: entry.Type, kind1: entry.Subtype}]
	if !ok {
		return model.Regulation{}, regsKindChanged(entry)
	}
	norm := model.Regulation{
		Base: model.Base{
			ID:          entry.ID,
			Source:      normativa.SourceID,
			SourceURL:   listing.SourceURL,
			RetrievedAt: listing.RetrievedAt,
		},
		Title: entry.Title,
		Kind:  row.kind,
	}
	if row.subkind != "" {
		subkind := row.subkind
		norm.Subkind = &subkind
	}
	// Only the area pages say what area a norm belongs to: the front
	// listing does not, so the field stays absent there (P-04).
	if listing.Area != "" {
		area := listing.Area
		norm.Area = &area
	}
	// The bulletin reference and the approval data only live inside the PDF
	// (S5): they stay explicitly null while NORM-02/NORM-03 do not read it,
	// and the derived unverified_publication flag marks every norm (P-05).
	return norm, nil
}

// regsKindChanged is the source_changed error of an unknown taxonomy row
// (exit 7): a new Tipo in the portal is a finding for a person, never a
// guessed kind.
func regsKindChanged(entry normativa.ListEntry) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: el listado de normativa trae un tipo de norma que esta versión no conoce.")
	e.Detail = fmt.Sprintf("la fila %s (%s) lleva el tipo «%s > %s», fuera de la tabla de tipos de ARRANQUE §4", entry.ID, entry.Slug, entry.Type, entry.Subtype)
	return e
}

// filterRegs applies the query to the page order: kind, year, plain-text
// grep and then the limit.
func filterRegs(norms []model.Regulation, q RegsQuery) []model.Regulation {
	out := make([]model.Regulation, 0, len(norms))
	for _, norm := range norms {
		if q.Kind != "" && string(norm.Kind) != q.Kind {
			continue
		}
		if q.Year != 0 && !regsInYear(norm, q.Year) {
			continue
		}
		if !regsGrepMatches(norm, q.Grep) {
			continue
		}
		out = append(out, norm)
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
	}
	return out
}

// regsInYear reports whether the norm carries a date of that year: the
// approval day or the entry into force the source gave. A norm without any
// date never matches a year filter, so the filter never invents data (P-04).
func regsInYear(norm model.Regulation, year int) bool {
	if norm.ApprovedAt != nil && norm.ApprovedAt.Time().Year() == year {
		return true
	}
	return norm.InForceFrom != nil && norm.InForceFrom.Time().Year() == year
}

// regsGrepMatches is a plain-text contains over the title, insensitive to
// case; it is never a regular expression (§5.2).
func regsGrepMatches(norm model.Regulation, grep string) bool {
	if grep == "" {
		return true
	}
	return strings.Contains(strings.ToLower(norm.Title), strings.ToLower(grep))
}

// validRegsArea reports whether the slug is one of the twenty area filters
// the portal documents (S3).
func validRegsArea(area string) bool {
	for _, a := range normativa.Areas {
		if a == area {
			return true
		}
	}
	return false
}

// errNoRegsSource is the internal failure of a composition root that did
// not wire the normativa source: the use case answers it instead of
// panicking.
func errNoRegsSource() error {
	return errs.New(errs.TypeInternal, "Falta la fuente del listado de normativa: no se puede consultar.")
}
