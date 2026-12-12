package app

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/bdns"
)

// This file holds the use case of the `grants` row (SUBV-01): the
// convocatorias of the Ayuntamiento de Alicante in the BDNS API. The
// presentation layer never talks to the source packages (AGENTS.md §5.1),
// and the use case keeps nothing beyond the returned structs: no database,
// no persistent cache — the cache of the source is the in-process one of
// 6 h, docs/ARRANQUE.md §7.2.

// GrantsSource is the fetch interface of the BDNS API the use case needs;
// the real implementation lives in internal/source/bdns.
type GrantsSource interface {
	Grants(ctx context.Context, q bdns.Query) (bdns.Feed, error)
}

// bdnsBaseURLEnv is the environment variable the fetch harness uses to point
// the BDNS source at a local fixture server (AGENTS.md §2: `make e2e`).
const bdnsBaseURLEnv = "ALICANTE_BASE_URL_BDNS"

// bdnsAttribution is the citation the reuse conditions of the SNPSAP
// prescribe, verbatim (docs/legal.md EXT-BDNS, aviso legal read in origin
// the 2026-12-12: «Origen de los datos: Intervención General de la
// Administración del Estado»).
const bdnsAttribution = "Origen de los datos: Intervención General de la Administración del Estado"

// bdnsReadNoticeOnePage and bdnsReadNoticeTwoPages say what the answer read:
// the bounded pages of the search, the most recent ones. The API reports
// tens of thousands of pages; the command reads at most two and never walks
// the rest (P-06: no crawling).
const (
	bdnsReadNoticeOnePage  = "Se leyó la primera página de la búsqueda de convocatorias (la más reciente)."
	bdnsReadNoticeTwoPages = "Se leyeron las dos primeras páginas de la búsqueda de convocatorias (las más recientes)."
)

// bdnsNoticeBase is the part of meta.notice the reuse conditions demand on
// every answer: the dynamic-data warning the API itself stamps in every
// response (advertencia), in the words of the aviso legal.
const bdnsNoticeBase = "Fuente de los datos: Base de Datos Nacional de Subvenciones (SNPSAP). El API advierte que la información es dinámica: los datos pueden corregirse, modificarse o eliminarse después de su extracción."

// GrantsQuery is the query of the `grants` command (§5.1, §5.2).
type GrantsQuery struct {
	// Open is --open: only the convocatorias whose plazo de solicitud, as
	// the source publishes it, covers today. A convocatoria whose window
	// the source does not publish cannot prove it is open: it stays out
	// and meta.notice says so, instead of inventing an opening date (S6,
	// P-04).
	Open bool
	// Limit caps the number of grants returned (§5.2); zero means no cap
	// beyond the bounded page read of the source.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// GrantsResult holds the grants with their response meta (§6.1). The entity
// the presentation layer renders is Grant (below), not the source's own
// struct: cli, mcp and tui only talk to internal/app (AGENTS §5.1).
type GrantsResult struct {
	Grants []Grant
	Meta   output.Meta
}

// Grant is one convocatoria of the Ayuntamiento de Alicante and its
// organismos as the `grants` command serves it (SUBV-01 S6): what the
// source publishes — the BDNS code, the title, the órgano fields the emisor
// criterion matched, the fechaRecepcion, and, when the detail publishes
// them, the presupuesto, the window of solicitud and the tipos de
// beneficiario. Nothing is computed or guessed in (P-04): a field the
// source does not publish stays null, and the URL is the page of the
// convocatoria in the SNPSAP portal itself.
type Grant struct {
	// ID is the numeric id the search row publishes.
	ID string `json:"id"`
	// Source, SourceURL, RetrievedAt are the base fields every normalized
	// object carries (ARRANQUE §4).
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	// BDNSCode is the BDNS code of the convocatoria.
	BDNSCode string `json:"bdns_code"`
	// Title is the descripcion, byte for byte what the source publishes.
	Title string `json:"title"`
	// Organ is the órgano the source publishes (nivel3): the value the
	// emisor criterion matched (S5).
	Organ string `json:"organ"`
	// Municipality is the municipio the source publishes (nivel2): the
	// other half of the emisor criterion (S5).
	Municipality string `json:"municipality"`
	// ReceivedAt is the fechaRecepcion, byte for byte what the source
	// publishes.
	ReceivedAt string `json:"received_at"`
	// Budget is the presupuestoTotal as published, null when the source
	// publishes none.
	Budget *float64 `json:"budget"`
	// OpenFrom and OpenTo are the window of solicitud as published, null
	// when the source publishes none.
	OpenFrom *string `json:"open_from"`
	OpenTo   *string `json:"open_to"`
	// Beneficiaries are the tipos de beneficiario as published, null when
	// the source publishes none.
	Beneficiaries []string `json:"beneficiaries"`
	// URL is the page of the convocatoria in the SNPSAP portal, where the
	// anuncio and the extracto are published.
	URL string `json:"url"`
}

// mapGrant carries one normalized convocatoria of the source onto the
// entity of the answer: a field-for-field copy, because the source already
// normalizes what S6 needs and nothing here may be enriched or guessed in
// (P-04).
func mapGrant(src bdns.Grant) Grant {
	return Grant{
		ID:            src.ID,
		Source:        src.Source,
		SourceURL:     src.SourceURL,
		RetrievedAt:   src.RetrievedAt,
		BDNSCode:      src.BDNSCode,
		Title:         src.Title,
		Organ:         src.Organ,
		Municipality:  src.Municipality,
		ReceivedAt:    src.ReceivedAt,
		Budget:        src.Budget,
		OpenFrom:      src.OpenFrom,
		OpenTo:        src.OpenTo,
		Beneficiaries: src.Beneficiaries,
		URL:           src.URL,
	}
}

// WithGrantsSource replaces the BDNS source (tests).
func WithGrantsSource(s GrantsSource) Option {
	return func(a *App) { a.grants = s }
}

// Grants answers `grants` (SUBV-01): the bounded read of the source (the
// pages already filtered by the emisor criterion, S5), the query filters
// applied over what was read, and the meta block with source, freshness and
// notice (P-05, P-08). An empty result after filtering is a success with
// its meta, never an error (S7).
func (a *App) Grants(ctx context.Context, q GrantsQuery) (GrantsResult, error) {
	if q.Limit < 0 {
		return GrantsResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	feed, err := a.grants.Grants(ctx, bdns.Query{Refresh: q.Refresh, Offline: q.Offline, Limit: q.Limit})
	if err != nil {
		return GrantsResult{}, err
	}
	grants := make([]Grant, 0, len(feed.Grants))
	for _, src := range feed.Grants {
		grants = append(grants, mapGrant(src))
	}
	opened, undated := []Grant{}, 0
	if q.Open {
		today := calendarDay(a.now())
		for _, g := range grants {
			open, decidable := windowCovers(today, g)
			if open {
				opened = append(opened, g)
			} else if !decidable {
				undated++
			}
		}
		grants = opened
	}
	meta := output.Meta{
		Source:      bdns.SourceID,
		SourceURL:   bdns.SourceURL,
		RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
		Stale:       feed.Stale,
		Attribution: bdnsAttribution,
		Notice:      grantsNotice(q, feed, len(grants), undated),
	}
	meta = meta.WithAge(a.now())
	return GrantsResult{Grants: grants, Meta: meta}, nil
}

// windowCovers reports whether the plazo de solicitud the source publishes
// covers the day asked, and whether the source publishes enough of it to
// decide. The rule uses only the published fields: a convocatoria without
// fechaFinSolicitud is never proven open (undecidable), a convocatoria
// whose published start is still to come is not open yet, and a convocatoria
// whose published end has passed is closed. No start date is invented when
// the source publishes none (S6, P-04).
func windowCovers(day string, g Grant) (open, decidable bool) {
	if g.OpenTo == nil {
		return false, false
	}
	if g.OpenFrom != nil && *g.OpenFrom > day {
		return false, true
	}
	return *g.OpenTo >= day, true
}

// calendarDay renders an instant as the AAAA-MM-DD day it is in Madrid, the
// zone the readable output uses (ARRANQUE §4), to compare against the plain
// days the source publishes.
func calendarDay(now time.Time) string {
	return now.In(model.Madrid()).Format(dateDayLayout)
}

// dateDayLayout is the ISO day form of the published dates.
const dateDayLayout = "2006-01-02"

// grantsNotice composes the notice of the response: what was read (the
// bounded pages), the filters applied over what was read when any was
// asked — including the convocatorias whose window the source does not
// publish, which --open leaves out instead of inventing an opening date —
// and the dynamic-data warning the reuse conditions demand (S6, P-05).
func grantsNotice(q GrantsQuery, feed bdns.Feed, served, undated int) *string {
	var parts []string
	if feed.PagesRead == 2 {
		parts = append(parts, bdnsReadNoticeTwoPages)
	} else {
		parts = append(parts, bdnsReadNoticeOnePage)
	}
	if q.Limit > 0 && served == q.Limit {
		parts = append(parts, "El límite pedido se alcanzó (--limit "+strconv.Itoa(q.Limit)+"): la lectura se paró ahí.")
	}
	var filters []string
	if q.Open {
		filters = append(filters, "solo las convocatorias cuyo plazo de solicitud publicado cubre hoy")
		if undated > 0 {
			filters = append(filters, "la fuente no publica el plazo de solicitud de "+strconv.Itoa(undated)+" convocatorias leídas: se dejan fuera y no se asume ninguna apertura")
		}
	}
	if len(filters) > 0 {
		parts = append(parts, "Filtros aplicados sobre lo leído ("+strconv.Itoa(feed.Total)+" convocatorias de las páginas): "+strings.Join(filters, "; ")+".")
	}
	parts = append(parts, bdnsNoticeBase)
	notice := strings.Join(parts, " ")
	return &notice
}
