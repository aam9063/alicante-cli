package app

import (
	"context"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/agua"
)

// This file holds the use case of the `water` row (DIA-04, T3): the official
// channel of the programmed water cuts the concession holder publishes
// (EXT-AGUA). The page publishes no cut, no street, no date and no hour, so
// the answer is an honest handoff (DIA-04 S7): the ArcGIS dashboard the page
// links, the emergency phone the page publishes, and a notice that says what
// the page does not publish. Nothing is invented, and nothing is ever sent
// to the concession holder (AGENTS.md §5.1).

// aguaBaseURLEnv is the environment variable the fetch harness uses to point
// the agua source at a local fixture server (AGENTS.md §2: `make e2e`).
const aguaBaseURLEnv = "ALICANTE_BASE_URL_AGUA"

// waterSubcommand is the only subcommand the row has (ARRANQUE §5.1:
// `water outages`).
const waterSubcommand = "outages"

// waterAttribution says who publishes the answer: the concession holder, an
// external source (ENV-02 pattern), not the Ayuntamiento.
const waterAttribution = "Aguas de Alicante"

// waterStreetRefusal is the refusal of --street (DIA-04 L4): the page
// publishes no cut per street, so the filter is refused instead of served
// as if it had been applied, and the message points at the map and the
// emergency phone.
const waterStreetRefusal = "La concesionaria no publica cortes por calle en esta página: no hay ninguna lista de cortes con calle, fecha u hora que filtrar, así que este comando no simula el filtro. El detalle lo publica ella en el mapa de cortes que enlaza la página www.aguasdealicante.es/cortes-programados, y las averías e incidencias se comunican al teléfono de averías, disponible las 24 h, que la misma página publica."

// WaterSource is the fetch interface of the cuts page the use case needs;
// the real implementation lives in internal/source/agua.
type WaterSource interface {
	Fetch(ctx context.Context, q agua.Query) (agua.Page, error)
}

// WaterQuery is the query of the `water` command (§5.1, §5.2).
type WaterQuery struct {
	// Subcommand is the row's subcommand (`outages`); a missing or unknown
	// one is a usage error, never an answer by default.
	Subcommand string
	// Street is the --street flag: the page publishes no cut per street, so
	// a value is refused with an explanation, never silently ignored (L4).
	Street string
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// WaterOutage is the single data item of the answer: the handoff of the
// official channel, with the published fields next to it so every consumer
// can read what the page itself publishes (P-04).
type WaterOutage struct {
	ID          string    `json:"id"`
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	Kind        string    `json:"kind"`
	// MapURL is the dashboard link the button publishes, as published.
	MapURL string `json:"map_url"`
	// Phone is the emergency phone as the page publishes it, verbatim.
	Phone string `json:"phone"`
	// Intro is the introductory text of the page, as the page writes it.
	Intro   string         `json:"intro"`
	Handoff output.Handoff `json:"handoff"`
}

// WaterResult holds the answer with its response meta (§6.1).
type WaterResult struct {
	Outage WaterOutage
	Meta   output.Meta
}

// WithAguaSource replaces the agua source (tests).
func WithAguaSource(s WaterSource) Option {
	return func(a *App) { a.agua = s }
}

// Water answers `water outages` (DIA-04): one polite fetch of the page
// (P-06), the handoff of the published channel, and the meta block with
// source, freshness and notice (P-05, P-08). A refused query (missing or
// unknown subcommand, --street) never reaches the source.
func (a *App) Water(ctx context.Context, q WaterQuery) (WaterResult, error) {
	if q.Subcommand == "" {
		return WaterResult{}, errs.New(errs.TypeUsage, "Falta el subcomando: `alicante water outages` (atajo `agua cortes`).")
	}
	if q.Subcommand != waterSubcommand {
		return WaterResult{}, errs.Newf(errs.TypeUsage, "Subcomando desconocido: «%s». El único subcomando de `water` es `outages`.", q.Subcommand)
	}
	if strings.TrimSpace(q.Street) != "" {
		return WaterResult{}, errs.New(errs.TypeUsage, waterStreetRefusal)
	}
	page, err := a.agua.Fetch(ctx, agua.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return WaterResult{}, err
	}
	outage := WaterOutage{
		ID:          "water-outages-handoff",
		Source:      agua.SourceID,
		SourceURL:   agua.PageURL,
		RetrievedAt: page.RetrievedAt,
		Kind:        "handoff",
		MapURL:      page.DashboardURL,
		Phone:       page.Phone,
		Intro:       page.Intro,
		Handoff: output.NewHandoff(page.DashboardURL, waterInstructions(page.Phone),
			[]string{"web", "phone"}, output.LevelHigh, output.ClaveUnknown),
	}
	notice := waterNotice(page)
	meta := output.Meta{
		Source:      agua.SourceID,
		SourceURL:   agua.PageURL,
		RetrievedAt: page.RetrievedAt.Format(time.RFC3339),
		Stale:       page.Stale,
		Attribution: waterAttribution,
		Notice:      &notice,
	}
	meta = meta.WithAge(a.now())
	return WaterResult{Outage: outage, Meta: meta}, nil
}

// waterInstructions is the instruction of the handoff: the official channel,
// the emergency phone as the page publishes it, and the one thing this
// program never does named (P-03).
func waterInstructions(phone string) string {
	return "La concesionaria no publica en esa página ningún corte por calle, fecha ni hora: el detalle vive en el mapa de cortes programados que la propia página enlaza, y ábrelo tú. Para averías e incidencias, el teléfono de averías disponible las 24 h, los 365 días del año: " + phone + ". Este programa no envía nada y no consulta el mapa por ti."
}

// waterNotice composes the notice of the response (S3): the absences of the
// source are part of the answer — no street, no date, no hour —, the detail
// is named where it lives (the ArcGIS dashboard the page links, another host
// this program does not consume), the published phone is named for what it
// is, and the commitments page is named as a different page.
func waterNotice(page agua.Page) string {
	return "La página de cortes programados de la concesionaria no publica ninguna lista de cortes por calle, fecha u hora: no hay tabla, ni lista, ni RSS, ni JSON. El detalle por calle lo publica ella en su dashboard de ArcGIS (" + page.DashboardURL + "), enlazado desde la propia página, y este programa no lo consulta: es otro host sin una fuente declarada. El teléfono publicado es el de averías e incidencias, disponible las 24 h los 365 días del año. Los compromisos de servicio de la concesionaria están en otra página."
}
