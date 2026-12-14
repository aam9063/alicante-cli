package app

import (
	"context"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/perdidos"
)

// This file holds the use case of the `lost-found` row (alias
// `objetos-perdidos`, DIA-06): what the contenidos page of the Policía
// Local publishes in text about the lost-property office — the procedure
// one paragraph per published paragraph, the attention hours and the
// office — plus the fact that the page announces an online query portal.
// The announcement is a fact about the page («la página anuncia que…»),
// never the availability of the query: today there is no online lost-
// property query, and the notice says so instead of inventing it (L5,
// P-04). The page publishes no phone of its own for the office and no
// fees; the notice carries those absences too (L5). The presentation
// layer never talks to internal/source/perdidos (AGENTS.md §5.1).

// LostFoundSource is the fetch interface of the contenidos page the use
// case needs; the real implementation lives in internal/source/perdidos.
type LostFoundSource interface {
	Fetch(ctx context.Context, q perdidos.Query) (perdidos.Page, error)
}

// perdidosBaseURLEnv is the environment variable the fetch harness uses to
// point the perdidos source at a local fixture server (AGENTS.md §2:
// `make e2e`).
const perdidosBaseURLEnv = "ALICANTE_BASE_URL_PERDIDOS"

// The notices of the answer (P-05): what the page does not publish is
// said, never guessed in (P-04).
var (
	// LostFoundOnlineAnnouncedNotice: the page announces the online query
	// portal as a fact, and today no such query exists (L5).
	LostFoundOnlineAnnouncedNotice = "La página anuncia que «en breve» dispondrá de un portal en línea para realizar consultas: hoy no existe ninguna consulta de objetos perdidos en línea, y este comando no la simula."

	// LostFoundOnlineUnpublishedNotice is the other honest branch: the page
	// publishes no announcement at all, which can be the day the service
	// arrives. It is not the same as a page that says the query does not
	// exist, and the vigilance of the online service is what watches it.
	LostFoundOnlineUnpublishedNotice = "La página no publica ya su anuncio del portal de consultas en línea: puede que el servicio haya llegado o que la página lo haya reescrito. Este comando no lo supone en ningún caso, y la vigilancia `service-online` es la que avisa del cambio."
	// LostFoundAbsencesNotice: no phone of its own for the office, no fees
	// (L5).
	LostFoundAbsencesNotice = "La página no publica un teléfono propio de la oficina ni tasas."
)

// LostFoundQuery is the query of the `lost-found` command (§5.1, §5.2).
// The row is a single answer: the common flags that filter or cap a
// listing cannot change it, and the CLI refuses them instead of silently
// ignoring them.
type LostFoundQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// LostFoundAnswer is the single data item of the answer: the procedure,
// the hours and the office as the page publishes them, plus the fact that
// the page announces the online portal.
type LostFoundAnswer struct {
	ID          string    `json:"id"`
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	// Kind discriminates the item: the procedure of one office.
	Kind string `json:"kind"`
	// Title is the h1 of the page, verbatim.
	Title string `json:"title"`
	// Procedure is the procedure as the page publishes it, one item per
	// published paragraph, verbatim.
	Procedure []string `json:"procedure"`
	// Hours are the attention hours as the page publishes them, verbatim.
	Hours []string `json:"hours"`
	// Office is the office line of the page, verbatim.
	Office string `json:"office"`
	// OnlineQueryAnnounced is the fact that the page announces an online
	// query portal: a fact about the page, never the availability of the
	// query (L5).
	OnlineQueryAnnounced *bool `json:"online_query_announced"`
}

// LostFoundResult holds the answer with its response meta (§6.1).
type LostFoundResult struct {
	Answer LostFoundAnswer
	Meta   output.Meta
}

// WithLostFoundSource replaces the lost-property page source (tests).
func WithLostFoundSource(s LostFoundSource) Option {
	return func(a *App) { a.perdidos = s }
}

// LostFound answers the `lost-found` row (DIA-06): one polite fetch of the
// page (P-06) and the meta block with source, freshness and notice (P-05,
// P-08).
func (a *App) LostFound(ctx context.Context, q LostFoundQuery) (LostFoundResult, error) {
	if a.perdidos == nil {
		return LostFoundResult{}, errs.New(errs.TypeInternal, "Falta la fuente de la página de objetos perdidos: no se puede responder.")
	}
	page, err := a.perdidos.Fetch(ctx, perdidos.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return LostFoundResult{}, err
	}
	answer := LostFoundAnswer{
		ID:                   "lost-found-policia-local",
		Source:               perdidos.SourceID,
		SourceURL:            perdidos.PageURL,
		RetrievedAt:          page.RetrievedAt,
		Kind:                 "procedimiento",
		Title:                page.Title,
		Procedure:            page.Procedure,
		Hours:                page.Hours,
		Office:               page.Office,
		OnlineQueryAnnounced: page.OnlineQueryAnnounced,
	}
	parts := []string{LostFoundAbsencesNotice}
	switch {
	case page.OnlineQueryAnnounced != nil && *page.OnlineQueryAnnounced:
		parts = append(parts, LostFoundOnlineAnnouncedNotice)
	case page.OnlineQueryAnnounced == nil:
		parts = append(parts, LostFoundOnlineUnpublishedNotice)
	}
	notice := strings.Join(parts, " ")
	meta := output.Meta{
		Source:      perdidos.SourceID,
		SourceURL:   perdidos.PageURL,
		RetrievedAt: page.RetrievedAt.Format(time.RFC3339),
		Stale:       page.Stale,
		Attribution: attribution,
		Notice:      &notice,
	}
	if page.PublishedAt != "" {
		published := page.PublishedAt
		meta.PublishedAt = &published
	}
	meta = meta.WithAge(a.now())
	return LostFoundResult{Answer: answer, Meta: meta}, nil
}
