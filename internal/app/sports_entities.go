package app

// The use case of `sports entities` (DEP-06): the bureaucracy of the clubs,
// centres and associations — the season reservations, the events, the
// campus and the subsidies — out of the listing of trámites of the
// Concejalía, the hub of subsidies and the bases of the season reservations
// 2026/2027. Every entry carries its link, its plazo text and the dates the
// source publishes; the status of an application, the adjudications and the
// resolutions are not published and the answer says so (P-04). Presenting a
// trámite is a handoff: this program never files anything (S3).

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	depweb "github.com/aam9063/alicante-cli/internal/source/dep-web"
)

// SportsEntitiesQuery is the query of `sports entities`.
type SportsEntitiesQuery struct {
	// Section is reservations, events, campus or grants; empty means all.
	Section string
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// SportsEntityEntry is one trámite of the entities: its title, its link,
// the plazo text the listing writes and the dates it means.
type SportsEntityEntry struct {
	ID      string   `json:"id"`
	Section string   `json:"section"`
	Kind    string   `json:"kind"`
	Title   string   `json:"title"`
	URL     string   `json:"url"`
	Plazo   *string  `json:"plazo"`
	From    *string  `json:"from"`
	To      *string  `json:"to"`
	For     []string `json:"for"`
}

// SportsEntityBases is the cover of the bases PDF: its title, the season and
// the index of sections, verbatim, with the link to the file.
type SportsEntityBases struct {
	Title    string   `json:"title"`
	Season   *string  `json:"season"`
	Sections []string `json:"sections"`
	PDFURL   string   `json:"pdf_url"`
}

// SportsEntityGrant is one subsidy line of the hub.
type SportsEntityGrant struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// SportsEntityHub is the hub of subsidies: its heading and its lines.
type SportsEntityHub struct {
	Title  string              `json:"title"`
	URL    string              `json:"url"`
	Grants []SportsEntityGrant `json:"grants"`
}

// SportsEntitiesItem is the item of the answer.
type SportsEntitiesItem struct {
	ID      string              `json:"id"`
	Source  string              `json:"source"`
	Entries []SportsEntityEntry `json:"entries"`
	Bases   *SportsEntityBases  `json:"bases"`
	Hub     *SportsEntityHub    `json:"hub"`
}

// SportsEntitiesResult is the answer of `sports entities`.
type SportsEntitiesResult struct {
	Item SportsEntitiesItem
	Meta output.Meta
}

// sportsEntitiesSections are the four sections the row names.
var sportsEntitiesSections = []string{"reservations", "events", "campus", "grants"}

// sportsEntitiesNotice and its companions.
const (
	sportsEntitiesNotice   = "Los plazos y los enlaces salen del listado de trámites de la Concejalía de Deportes, del hub de subvenciones y de las bases de reservas de la temporada (2026/2027). La fuente no publica el estado de una solicitud, las adjudicaciones ni un listado de resoluciones. La presentación de cada trámite es un handoff: la hace la entidad en la sede, este programa no presenta nada."
	sportsEntitiesFilter   = "La fuente no ofrece filtrado en el origen: la sección se aplica sobre las filas leídas del listado."
	sportsEntitiesDegraded = "El lector de este entorno no ha podido leer la maqueta de este documento; se enlaza sin servir su contenido:"
)

// sportsEntitiesSectionKnown answers whether the section is one of the four.
func sportsEntitiesSectionKnown(section string) bool {
	for _, s := range sportsEntitiesSections {
		if s == section {
			return true
		}
	}
	return false
}

// classifySportsEntity assigns a trámite row to its section by the words the
// title carries (the campus row names «reservas» too, so campus comes first).
func classifySportsEntity(title string) string {
	folded := foldSportsText(title)
	switch {
	case strings.Contains(folded, "campus"):
		return "campus"
	case strings.Contains(folded, "evento"):
		return "events"
	case strings.Contains(folded, "subvencion") || strings.Contains(folded, "ayudas"):
		return "grants"
	case strings.Contains(folded, "reserva"):
		return "reservations"
	default:
		return ""
	}
}

// SportsEntities answers `sports entities` (DEP-06).
func (a *App) SportsEntities(ctx context.Context, q SportsEntitiesQuery) (SportsEntitiesResult, error) {
	if q.Section != "" && !sportsEntitiesSectionKnown(q.Section) {
		return SportsEntitiesResult{}, errs.New(errs.TypeUsage, "La sección de `sports entities` debe ser una de: "+strings.Join(sportsEntitiesSections, ", ")+".")
	}
	query := depweb.Query{Refresh: q.Refresh, Offline: q.Offline}
	src := newSportsSource(a.version)
	rows, retrievedAt, stale, err := src.FetchTramitesRows(ctx, query)
	if err != nil {
		return SportsEntitiesResult{}, err
	}
	item := SportsEntitiesItem{
		ID:      "entidades-deportes",
		Source:  depweb.SourceID,
		Entries: []SportsEntityEntry{},
	}
	notices := []string{sportsEntitiesNotice}
	otherCount := 0
	for _, row := range rows {
		section := classifySportsEntity(row.Title)
		if section == "" {
			otherCount++
			continue
		}
		if q.Section != "" && section != q.Section {
			continue
		}
		item.Entries = append(item.Entries, SportsEntityEntry{
			ID:      "tramite-" + calendarSlug(row.Title),
			Section: section,
			Kind:    "tramite",
			Title:   row.Title,
			URL:     row.URL,
			Plazo:   optionalOf(row.Plazo),
			From:    optionalOf(row.From),
			To:      optionalOf(row.To),
			For:     nonNilAudience(row.For),
		})
	}
	if otherCount > 0 {
		notices = append(notices, fmt.Sprintf("El listado publica además %d trámites que no son de estas cuatro secciones (inscripción escolar, gestiones online, bonificaciones, devolución, facturas, alta de usuario): no se sirven aquí.", otherCount))
	}
	// The bases of the season reservations and the hub of subsidies are read
	// when their section is asked (or when the whole row is asked).
	if q.Section == "" || q.Section == "reservations" {
		bases, berr := src.FetchBasesReservas(ctx, query)
		switch {
		case berr != nil:
			// The listing already came: a document that fails is reported
			// with its link, never by throwing away the rows read (P-04).
			notices = append(notices, sportsEntitiesDegraded+" "+depweb.BasesReservasURL)
		case bases.Degraded:
			notices = append(notices, sportsEntitiesDegraded+" "+bases.PDFURL)
		default:
			item.Bases = &SportsEntityBases{
				Title:    bases.Title,
				Season:   optionalOf(bases.Season),
				Sections: nonNilLines(bases.Sections),
				PDFURL:   bases.PDFURL,
			}
		}
	}
	if q.Section == "" || q.Section == "grants" {
		hub, herr := src.FetchSubvencionesHub(ctx, query)
		switch {
		case herr != nil, hub.Degraded:
			notices = append(notices, sportsEntitiesDegraded+" "+depweb.SubvencionesHubURL)
		default:
			grants := make([]SportsEntityGrant, 0, len(hub.Grants))
			for _, g := range hub.Grants {
				grants = append(grants, SportsEntityGrant{Label: g.Label, URL: g.URL})
			}
			item.Hub = &SportsEntityHub{Title: hub.Title, URL: hub.PageURL, Grants: grants}
		}
	}
	if q.Section != "" {
		notices = append(notices, sportsEntitiesFilter)
	}
	meta := output.Meta{
		Source:      depweb.SourceID,
		SourceURL:   depweb.TramitesURL,
		RetrievedAt: retrievedAt.Format(time.RFC3339),
		Stale:       stale,
		Attribution: sportsAttribution,
	}
	joined := strings.Join(notices, " ")
	meta.Notice = &joined
	meta = meta.WithAge(a.now())
	return SportsEntitiesResult{Item: item, Meta: meta}, nil
}
