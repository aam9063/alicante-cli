package app

import (
	"context"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/equip"
	"github.com/aam9063/alicante-cli/internal/source/grua"
)

// This file holds the use case of the `towing` row (alias `grua`, DIA-06):
// what the trámite sheet of the depot withdrawal publishes in text — where
// the depot is, the fees cited line by line with their remission to the
// fiscal ordinance, the documentation and the annex links — plus the
// depot's schedule read through the local `places` index (DIA-06 L4): the
// schedule and the depot's own address come with their source and their
// date, and when the facility is not in the index the notice says so
// instead of inventing an hour. There is no online lookup by plate: the
// project's inventory records that the Ayuntamiento announced such a
// platform, and the sheets captured on 2026-12-13 do not publish that
// announcement, so the notice says the absence without attributing the
// wording to a page that does not carry it (JD-A-005, L5, P-04); the
// service-online vigilance watches for it. The presentation layer never
// talks to internal/source/grua or internal/source/equip (AGENTS.md §5.1).

// TowingSource is the fetch interface of the trámite sheet the use case
// needs; the real implementation lives in internal/source/grua.
type TowingSource interface {
	Fetch(ctx context.Context, q grua.Query) (grua.Sheet, error)
}

// gruaBaseURLEnv is the environment variable the fetch harness uses to
// point the grua source at a local fixture server (AGENTS.md §2:
// `make e2e`).
const gruaBaseURLEnv = "ALICANTE_BASE_URL_GRUA"

// towingDepotSlug is the facility sheet of the depot in the local index:
// the equipamiento ficha the sheet itself points at as the place of the
// procedure (field-tramite-lugarpresentacion), the sheet whose
// «Horario» field the `places` index carries.
const towingDepotSlug = "deposito-municipal-vehiculos-babel"

// The notices of the answer (P-05): what the source does not publish is
// said, never guessed in (P-04).
var (
	// TowingNoOnlineLookupNotice: there is no lookup by plate (L5), and
	// the captured sheets publish no announcement of one (JD-A-005).
	TowingNoOnlineLookupNotice = "No hay consulta por matrícula en línea: el inventario del proyecto registra que el Ayuntamiento anunció una plataforma para esa consulta, pero las fichas capturadas el 2026-12-13 no publican ese anuncio; este comando no consulta ningún vehículo por matrícula, y la vigilancia service-online vigila cuándo aparezca."
	// TowingFeesNotice: the fees are the sheet's own, cited verbatim, and
	// the fiscal ordinance governs (L3).
	TowingFeesNotice = "Las tasas son las que la propia ficha publica, citadas línea a línea: este comando no calcula importes ni elige «según el caso», y manda la ordenanza fiscal a la que la propia ficha remite."
	// TowingDepotScheduleNotice: the schedule lives in the depot's own
	// facility sheet, read from the local `places` index (L4).
	TowingDepotScheduleNotice = "El horario del depósito no lo publica la ficha de trámite: sale de la ficha de equipamiento del depósito que lleva el índice local de `places`, con su fuente y su fecha."
	// TowingDepotMissingNotice: the facility is not in the local index, so
	// no hour is served (L4).
	TowingDepotMissingNotice = "El índice local de equipamientos no tiene todavía la ficha del depósito municipal: no se sirve ningún horario porque no se inventa; ejecuta `places sync` para llenar el índice."
	// TowingIndexUnavailableNotice: the local index could not be opened, so
	// no schedule can be resolved; the trámite answer itself stays.
	TowingIndexUnavailableNotice = "El índice local de equipamientos no está disponible ahora mismo: no se puede servir el horario del depósito."
)

// TowingQuery is the query of the `towing` command (§5.1, §5.2). The row
// is a single answer: the common flags that filter or cap a listing
// cannot change it, and the CLI refuses them instead of silently ignoring
// them.
type TowingQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// TowingFeeGroup is one group of published fees with the heading the sheet
// itself writes for it. Every line is the sheet's own text, verbatim: the
// fees are cited, never computed (L3, P-04).
type TowingFeeGroup struct {
	// Heading is the group's own heading, verbatim.
	Heading string `json:"heading"`
	// Lines are the published fee lines of the group, verbatim.
	Lines []string `json:"lines"`
}

// TowingAnnex is one published annex link of the sheet (the PDF of the
// withdrawal authorisation), as the sheet writes it.
type TowingAnnex struct {
	// Label is the anchor text of the link, verbatim.
	Label string `json:"label"`
	// URL is the link target exactly as the sheet publishes it.
	URL string `json:"url"`
}

// TowingDepot is the depot as the local `places` index serves it (DIA-06
// L4): the schedule and the address with their own source (SRC-EQUIP) and
// their date. Nothing is computed here: the fields are the stored row.
type TowingDepot struct {
	// ID is the slug of the facility sheet in the index.
	ID string `json:"id"`
	// Source and SourceURL are the depot's own source (SRC-EQUIP).
	Source    string `json:"source"`
	SourceURL string `json:"source_url"`
	// Name is the title the facility sheet publishes.
	Name string `json:"name"`
	// Address is the address the facility sheet renders; null when it
	// publishes none (P-04).
	Address *string `json:"address"`
	// Phones are the contact phones of the facility sheet.
	Phones []string `json:"phones"`
	// Schedule is the opening hours as the sheet writes them, verbatim.
	Schedule []string `json:"schedule"`
	// IndexedAt is the date the index was synced for this row; null when
	// the stored row carries no readable stamp (JD-A-002).
	IndexedAt *string `json:"indexed_at"`
}

// TowingAnswer is the single data item of the answer: what the trámite
// sheet publishes, plus the depot block when the index has the facility.
type TowingAnswer struct {
	ID          string    `json:"id"`
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	// Kind discriminates the item: a trámite sheet, not a listing.
	Kind string `json:"kind"`
	// Title is the h1 of the sheet, verbatim.
	Title string `json:"title"`
	// Where is the published sentence that names the depot and its
	// address, verbatim.
	Where string `json:"where"`
	// FeesIntro is the sentence the sheet writes before its tariffs,
	// verbatim.
	FeesIntro string `json:"fees_intro"`
	// Fees are the published tariffs, grouped by the sheet's own headings,
	// every line verbatim (L3).
	Fees []TowingFeeGroup `json:"fees"`
	// Ordinance is the sheet's own remission to the fiscal ordinance,
	// verbatim.
	Ordinance string `json:"ordinance"`
	// Documentation is the list the sheet publishes in its
	// «Documentación a presentar» field, verbatim.
	Documentation []string `json:"documentation"`
	// Annexes are the published annex links of the sheet.
	Annexes []TowingAnnex `json:"annexes"`
	// Depot is the depot block from the local `places` index; null when
	// the index has no facility for the depot (P-04), which the notice
	// explains (L4).
	Depot *TowingDepot `json:"depot"`
}

// TowingResult holds the answer with its response meta (§6.1).
type TowingResult struct {
	Answer TowingAnswer
	Meta   output.Meta
}

// WithTowingSource replaces the trámite sheet source (tests).
func WithTowingSource(s TowingSource) Option {
	return func(a *App) { a.towing = s }
}

// Towing answers the `towing` row (DIA-06): one polite fetch of the trámite
// sheet (P-06), the depot's schedule read from the local `places` index
// (L4), and the meta block with source, freshness and notice (P-05, P-08).
func (a *App) Towing(ctx context.Context, q TowingQuery) (TowingResult, error) {
	if a.towing == nil {
		return TowingResult{}, errs.New(errs.TypeInternal, "Falta la fuente de la ficha de trámite de la retirada: no se puede responder.")
	}
	sheet, err := a.towing.Fetch(ctx, grua.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return TowingResult{}, err
	}
	answer := TowingAnswer{
		ID:          "towing-deposito-municipal",
		Source:      grua.SourceID,
		SourceURL:   grua.PageURL,
		RetrievedAt: sheet.RetrievedAt,
		Kind:        "tramite",
		Title:       sheet.Title,
		Where:       sheet.Where,
		FeesIntro:   sheet.FeesIntro,
		Ordinance:   sheet.Ordinance,
	}
	for _, group := range sheet.Fees {
		answer.Fees = append(answer.Fees, TowingFeeGroup{Heading: group.Heading, Lines: group.Lines})
	}
	answer.Documentation = sheet.Documentation
	for _, annex := range sheet.Annexes {
		answer.Annexes = append(answer.Annexes, TowingAnnex{Label: annex.Label, URL: annex.URL})
	}
	outcome := a.towingDepot()
	answer.Depot = outcome.depot
	notice := strings.Join([]string{
		TowingNoOnlineLookupNotice,
		TowingFeesNotice,
		outcome.sentence,
	}, " ")
	meta := output.Meta{
		Source:      grua.SourceID,
		SourceURL:   grua.PageURL,
		RetrievedAt: sheet.RetrievedAt.Format(time.RFC3339),
		Stale:       sheet.Stale,
		Attribution: attribution,
		Notice:      &notice,
	}
	if sheet.PublishedAt != "" {
		published := sheet.PublishedAt
		meta.PublishedAt = &published
	}
	meta = meta.WithAge(a.now())
	return TowingResult{Answer: answer, Meta: meta}, nil
}

// towingDepotOutcome carries what the depot lookup found, so the notice
// can say exactly what happened.
type towingDepotOutcome struct {
	depot    *TowingDepot
	sentence string
}

// towingDepot resolves the depot's facility sheet through the local
// `places` index (DIA-06 L4): the same index `places` and `street` read,
// never a duplicated parser. An index that cannot be opened does not fail
// the trámite answer: the notice says so (L4).
func (a *App) towingDepot() towingDepotOutcome {
	index, _, err := a.placesIndex()
	if err != nil {
		return towingDepotOutcome{sentence: TowingIndexUnavailableNotice}
	}
	row, found, err := index.Facility(towingDepotSlug)
	if err != nil {
		return towingDepotOutcome{sentence: TowingIndexUnavailableNotice}
	}
	if !found {
		return towingDepotOutcome{sentence: TowingDepotMissingNotice}
	}
	depot := TowingDepot{
		ID:        row.Slug,
		Source:    equip.SourceID,
		SourceURL: row.SourceURL,
		Name:      row.Title,
		Phones:    splitLines(row.Phones),
		Schedule:  splitLines(row.Schedule),
	}
	if row.Address != "" {
		address := row.Address
		depot.Address = &address
	}
	if stamp, err := time.Parse(time.RFC3339, row.RetrievedAt); err == nil {
		indexedAt := stamp.Format(time.RFC3339)
		depot.IndexedAt = &indexedAt
	}
	return towingDepotOutcome{depot: &depot, sentence: TowingDepotScheduleNotice}
}
