package app

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/playas"
)

// This file answers `beaches` (alias `playas`, ENV-02): the daily state of
// the Alicante beaches the concession holder of the municipal water service
// publishes on the idrometeo.es platform. The presentation layer never talks
// to the source package (AGENTS.md §5.1), and the use case keeps nothing
// beyond the returned structs: no database, no persistent cache — the cache
// of the source is the in-process one of 1 h.

// PlayasSource is the fetch interface of the beach platform the use case
// needs; the real implementation lives in internal/source/playas.
type PlayasSource interface {
	Fetch(ctx context.Context, q playas.Query) (playas.Feed, error)
}

// playasBaseURLEnv is the environment variable the fetch harness uses to
// point the playas source at a local fixture server (AGENTS.md §2: `make
// e2e`).
const playasBaseURLEnv = "ALICANTE_BASE_URL_PLAYAS"

// playasAttribution says who publishes the data (ENV-02 S7): the concession
// holder of the municipal water service, on the platform it operates. The
// Ayuntamiento publishes none of it, and meta.attribution says so.
const playasAttribution = "Estado de playas: la concesionaria del servicio de agua de Alicante en la plataforma idrometeo.es"

// BeachesQuery is the query of the `beaches` command (§5.1, §5.2). The row
// has no subcommands: the common flags of §5.2 are its whole surface.
type BeachesQuery struct {
	// Grep is a plain-text filter over the beach name, never a regex (§5.2).
	Grep string
	// Limit caps the number of beaches returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// BeachesResult holds the beaches with their response meta (§6.1).
type BeachesResult struct {
	Beaches []Beach
	Meta    output.Meta
}

// Beach is one beach and its daily state as the `beaches` command serves it
// (ENV-02): what the platform publishes — the identity of the collection,
// the blue flag and the UltimaPublicacion block — and nothing computed or
// guessed in (P-04): a field the platform does not publish stays null, and
// the absence is said in meta.notice (S5). The operator block of the source
// (UsuarioPublica) is never served (P-07).
type Beach struct {
	// ID is the Id of the feature the collection publishes.
	ID string `json:"id"`
	// Source, SourceURL, RetrievedAt are the base fields every normalized
	// object carries (ARRANQUE §4).
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	// Name is the Nombre the collection publishes, byte for byte (P-04).
	Name string `json:"name"`
	// BlueFlag is the BanderaAzul of the collection, as published.
	BlueFlag bool `json:"blue_flag"`
	// Flag is the bathing flag of UltimaPublicacion (Banyo): the colour the
	// platform publishes through its ICON_BANYO integers (1 verde, 2
	// amarilla, 3 roja, infoplayas.js), or null when it is not published
	// (out of season, S5).
	Flag *string `json:"flag"`
	// WaterQuality is CalidadAgua.Descripcion, the last water report.
	WaterQuality *string `json:"water_quality"`
	// WaterTemp, TempMax and TempMin are the temperatures of the state.
	WaterTemp *float64 `json:"water_temp"`
	TempMax   *float64 `json:"temp_max"`
	TempMin   *float64 `json:"temp_min"`
	// Weather, WindDirection, WindForce and Humidity are the weather read
	// the platform publishes.
	Weather       *string  `json:"weather"`
	WindDirection *string  `json:"wind_direction"`
	WindForce     *float64 `json:"wind_force"`
	Humidity      *float64 `json:"humidity"`
	// UVIndex is RadiacionUltravioleta.Descripcion.
	UVIndex *string `json:"uv_index"`
	// Jellyfish is PeligroMedusas, when the platform publishes one.
	Jellyfish *string `json:"jellyfish"`
	// PH is NivelPH of the last analysis; null when not published (S5).
	PH *float64 `json:"ph"`
	// AnalysisDate is FechaAnalitica, the stamp of the last water analysis.
	AnalysisDate *string `json:"analysis_date"`
	// Recommendation is RecomendacionIndicacion, byte for byte (P-04).
	Recommendation *string `json:"recommendation"`
	// PublishedAt is the FechaRegistro instant of the state, the publication
	// stamp the platform carries (P-08); null when the beach carries no
	// state.
	PublishedAt *string `json:"published_at"`
}

// mapBeach carries one normalized beach of the source onto the entity of the
// answer: a field-for-field copy, because the source already normalizes what
// the answer needs and nothing here may be enriched or guessed in (P-04).
func mapBeach(src playas.Beach) Beach {
	b := Beach{
		ID:          src.ID,
		Source:      src.Source,
		SourceURL:   src.SourceURL,
		RetrievedAt: src.RetrievedAt,
		Name:        src.Name,
		BlueFlag:    src.BlueFlag,
	}
	if src.State != nil {
		s := src.State
		b.Flag = s.Flag
		b.WaterQuality = s.Quality
		b.WaterTemp = s.WaterTemp
		b.TempMax = s.TempMax
		b.TempMin = s.TempMin
		b.Weather = s.Weather
		b.WindDirection = s.WindDirection
		b.WindForce = s.WindForce
		b.Humidity = s.Humidity
		b.UVIndex = s.UVIndex
		b.Jellyfish = s.Jellyfish
		b.PH = s.PH
		b.AnalysisDate = s.AnalysisDate
		b.Recommendation = s.Recommendation
		if s.PublishedAt != nil {
			published := s.PublishedAt.Format(time.RFC3339)
			b.PublishedAt = &published
		}
	}
	return b
}

// WithPlayasSource replaces the beach platform source (tests).
func WithPlayasSource(s PlayasSource) Option {
	return func(a *App) { a.playas = s }
}

// Beaches answers `beaches` (ENV-02): one polite fetch of the platform
// (P-06), the query filters applied over what was read, and the meta block
// with source, freshness and notice (P-05, P-08). An empty result after
// filtering is a success with its meta, never an error.
func (a *App) Beaches(ctx context.Context, q BeachesQuery) (BeachesResult, error) {
	if q.Limit < 0 {
		return BeachesResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	feed, err := a.playas.Fetch(ctx, playas.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return BeachesResult{}, err
	}
	beaches := make([]Beach, 0, len(feed.Beaches))
	for _, src := range feed.Beaches {
		if !beachGrepMatches(src.Name, q.Grep) {
			continue
		}
		beaches = append(beaches, mapBeach(src))
		if q.Limit > 0 && len(beaches) >= q.Limit {
			break
		}
	}
	meta := output.Meta{
		Source:      playas.SourceID,
		SourceURL:   playas.ServiceURL,
		RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
		Stale:       feed.Stale,
		Attribution: playasAttribution,
		Notice:      beachesNotice(q, feed, beaches),
	}
	if feed.Publication != nil {
		published := feed.Publication.Format(time.RFC3339)
		meta.PublishedAt = &published
	}
	meta = meta.WithAge(a.now())
	return BeachesResult{Beaches: beaches, Meta: meta}, nil
}

// beachGrepMatches is a plain-text contains over the beach name, insensitive
// to case; it is never a regular expression (§5.2).
func beachGrepMatches(name, grep string) bool {
	if grep == "" {
		return true
	}
	return strings.Contains(strings.ToLower(name), strings.ToLower(grep))
}

// beachesNotice composes the notice of the response (ENV-02 S5): what the
// platform does not publish is said there — the bathing flag and the pH per
// beach served, the occupancy for the whole source (SPIKE-07: the state
// carries no occupancy block at all) — with the publication instant the
// source does bring (FechaRegistro, P-08), plus the filters applied over
// what was read. The notice is always present: the absences of this source
// are part of the answer.
func beachesNotice(q BeachesQuery, feed playas.Feed, served []Beach) *string {
	var parts []string
	if feed.Publication != nil {
		parts = append(parts, "Estado publicado por la plataforma el "+feed.Publication.Format("2006-01-02 15:04")+" (hora de Madrid).")
	}
	noFlag := 0
	noPH := 0
	for _, b := range served {
		if b.Flag == nil {
			noFlag++
		}
		if b.PH == nil {
			noPH++
		}
	}
	if len(served) > 0 {
		if noFlag == len(served) {
			// Neutral on purpose: the platform does not say why a field is
			// missing, and this program does not guess the reason (S5, P-04).
			// Saying «fuera de temporada» would be inventing a cause in August,
			// when a publication stop looks exactly the same on the wire.
			parts = append(parts, "La plataforma no publica ahora mismo la bandera de baño de ninguna playa leída.")
		} else if noFlag > 0 {
			parts = append(parts, "La plataforma no publica la bandera de baño de "+strconv.Itoa(noFlag)+" de las playas servidas.")
		}
		if noPH == len(served) {
			parts = append(parts, "La plataforma no publica el pH de ninguna playa leída.")
		} else if noPH > 0 {
			parts = append(parts, "La plataforma no publica el pH de "+strconv.Itoa(noPH)+" de las playas servidas.")
		}
	}
	// The occupancy is a structural absence of the source (SPIKE-07: the
	// state carries no occupancy block), not a per-beach gap: always said.
	parts = append(parts, "La plataforma no publica ocupación ni aforo de las playas.")
	if q.Grep != "" {
		parts = append(parts, "Filtro aplicado sobre lo leído: texto «"+q.Grep+"» en el nombre.")
	}
	if q.Limit > 0 && len(served) == q.Limit {
		parts = append(parts, "El límite pedido se alcanzó (--limit "+strconv.Itoa(q.Limit)+"): la lectura se paró ahí.")
	}
	notice := strings.Join(parts, " ")
	return &notice
}
