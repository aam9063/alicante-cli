package app

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/eco"
)

// This file answers `recycling` (alias `reciclaje`, DIA-01): what the
// Ayuntamiento publishes in text about the ecoparque — the two locations,
// the schedule and the two waste lists — plus the handoff of the bulky
// waste (enseres) collection. The weekly ecopoint calendar is not served:
// the concession holder publishes it as a PDF that is an image, with no
// text layer to parse, and meta.notice says so with the published link (S4).
// The presentation layer never talks to the source package (AGENTS.md
// §5.1), and the use case keeps nothing beyond the returned structs.

// EcoSource is the fetch interface of the ecoparque page the use case
// needs; the real implementation lives in internal/source/eco.
type EcoSource interface {
	Fetch(ctx context.Context, q eco.Query) (eco.Page, error)
}

// ecoBaseURLEnv is the environment variable the fetch harness uses to point
// the eco source at a local fixture server (AGENTS.md §2: `make e2e`).
const ecoBaseURLEnv = "ALICANTE_BASE_URL_ECO"

// enseresSource and enseresURL are the identity of the enseres handoff: the
// channels are the official ones the source inventory documents for the
// bulky waste collection (docs/ARRANQUE.md §2.1, SRC-ENSERES [V]: teléfono
// 900 729 729, WhatsApp 670 086 411, app y web de la concesionaria). The
// request itself is a write on the concession holder's service, so this
// program only hands it over (§2.1 SRC-INC: escritura, fuera de alcance).
const (
	enseresSource = "SRC-ENSERES"
	enseresURL    = "https://tuhacesalicante.com/"
)

// enseresPhone is the collection service telephone of the concession
// holder, published in the inventory row above.
const enseresPhone = "900 729 729"

// enseresInstructions is the instruction of the handoff: the official
// channels and the published rules of the collection, with the one thing
// this program never does named (P-03).
const enseresInstructions = "La solicitud la hace la persona: en la web de la concesionaria o llamando al servicio de limpieza (" + enseresPhone + "). Todos los días salvo vísperas de festivo, dos enseres pequeños o uno grande por solicitud, junto al contenedor el día elegido. Este programa no envía nada: la solicitud es tuya (P-03)."

// RecyclingQuery is the query of the `recycling` command (§5.1, §5.2). The
// row has no subcommands: the common flags of §5.2 are its whole surface.
type RecyclingQuery struct {
	// Grep is a plain-text filter over the location, the hours and the
	// published waste items, never a regex (§5.2).
	Grep string
	// Limit caps the number of ecoparque locations returned (§5.2); zero
	// means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// RecyclingResult holds the answer of the use case: the published ecoparque
// locations, the enseres handoff, and the response meta (§6.1).
type RecyclingResult struct {
	Parks   []EcoPark
	Enseres EcoEnseres
	Meta    output.Meta
}

// EcoPark is one ecoparque location as the `recycling` command serves it
// (DIA-01): what the page publishes in text about it and nothing computed
// or guessed in (P-04). The two waste lists are shared by both locations:
// the page publishes them once for the service, and each served location
// carries them so every item explains itself.
type EcoPark struct {
	ID          string    `json:"id"`
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	// Kind discriminates the items of the answer: ecoparque here.
	Kind string `json:"kind"`
	// Location is the place the schedule sentence names, verbatim.
	Location string `json:"location"`
	// Hours is the published schedule fragment, verbatim.
	Hours string `json:"hours"`
	// AcceptedNonHazardous and AcceptedHazardous are the two published
	// lists, item by item as the page writes them (P-04).
	AcceptedNonHazardous []string `json:"accepted_non_hazardous"`
	AcceptedHazardous    []string `json:"accepted_hazardous"`
}

// EcoEnseres is the bulky waste handoff as the command serves it (S5): the
// official channels as data, never an action the program takes (P-03).
type EcoEnseres struct {
	ID          string         `json:"id"`
	Source      string         `json:"source"`
	SourceURL   string         `json:"source_url"`
	RetrievedAt time.Time      `json:"retrieved_at"`
	Kind        string         `json:"kind"`
	Handoff     output.Handoff `json:"handoff"`
}

// mapPark carries one published location onto the entity of the answer:
// the source stamps the identity, the identifier is derived from the
// location, and nothing here may be enriched or guessed in (P-04).
func mapPark(src eco.Park, retrievedAt time.Time) EcoPark {
	return EcoPark{
		ID:                   parkIDApp(src.Location),
		Source:               eco.SourceID,
		SourceURL:            eco.PageURL,
		RetrievedAt:          retrievedAt,
		Kind:                 "ecoparque",
		Location:             src.Location,
		Hours:                src.Hours,
		AcceptedNonHazardous: src.NonHazardous,
		AcceptedHazardous:    src.Hazardous,
	}
}

// parkIDApp is the identifier derivation of the answer, delegated to the
// source package so there is exactly one definition of the slug (the source
// owns the published wording).
func parkIDApp(location string) string { return eco.ParkID(location) }

// WithEcoSource replaces the ecoparque page source (tests).
func WithEcoSource(s EcoSource) Option {
	return func(a *App) { a.eco = s }
}

// Recycling answers `recycling` (DIA-01): one polite fetch of the page
// (P-06), the query filters applied over what was read, the enseres
// handoff, and the meta block with source, freshness and notice (P-05,
// P-08). An empty result after filtering is a success with its meta, never
// an error.
func (a *App) Recycling(ctx context.Context, q RecyclingQuery) (RecyclingResult, error) {
	if q.Limit < 0 {
		return RecyclingResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	page, err := a.eco.Fetch(ctx, eco.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return RecyclingResult{}, err
	}
	parks := make([]EcoPark, 0, len(page.Parks))
	for _, src := range page.Parks {
		if !ecoGrepMatches(src, q.Grep) {
			continue
		}
		parks = append(parks, mapPark(src, page.RetrievedAt))
	}
	// The limit is applied after matching, so the notice only says the reading
	// stopped there when it actually cut something (review JD-A-003): with
	// --limit 1 and a single published location nothing was cut.
	truncated := false
	if q.Limit > 0 && len(parks) > q.Limit {
		parks = parks[:q.Limit]
		truncated = true
	}
	enseres := EcoEnseres{
		ID:          "enseres-handoff",
		Source:      enseresSource,
		SourceURL:   enseresURL,
		RetrievedAt: page.RetrievedAt,
		Kind:        "enseres",
		Handoff: output.NewHandoff(enseresURL, enseresInstructions,
			[]string{"web", "phone"}, output.LevelLow, output.ClaveUnknown),
	}
	meta := output.Meta{
		Source:      eco.SourceID,
		SourceURL:   eco.PageURL,
		RetrievedAt: page.RetrievedAt.Format(time.RFC3339),
		Stale:       page.Stale,
		Attribution: attribution,
		Notice:      recyclingNotice(q, page, truncated),
	}
	if page.UpdatedAt != nil {
		published := page.UpdatedAt.Format(time.RFC3339)
		meta.PublishedAt = &published
	}
	meta = meta.WithAge(a.now())
	return RecyclingResult{Parks: parks, Enseres: enseres, Meta: meta}, nil
}

// ecoGrepMatches is a plain-text contains over the location, the hours and
// the published waste items, insensitive to case; it is never a regular
// expression (§5.2).
func ecoGrepMatches(src eco.Park, grep string) bool {
	if grep == "" {
		return true
	}
	if strings.Contains(strings.ToLower(src.Location), strings.ToLower(grep)) ||
		strings.Contains(strings.ToLower(src.Hours), strings.ToLower(grep)) {
		return true
	}
	for _, item := range src.NonHazardous {
		if strings.Contains(strings.ToLower(item), strings.ToLower(grep)) {
			return true
		}
	}
	for _, item := range src.Hazardous {
		if strings.Contains(strings.ToLower(item), strings.ToLower(grep)) {
			return true
		}
	}
	return false
}

// recyclingNotice composes the notice of the response (S4): the ecopoint
// calendar is named with its cause and the published link, no day and no
// hour is invented for it, and the filters applied over what was read are
// said like in the other rows. The notice is always present: the absences
// of this source are part of the answer.
func recyclingNotice(q RecyclingQuery, page eco.Page, truncated bool) *string {
	parts := []string{
		"El calendario semanal de los ecopuntos no lo publica esta página en texto: la concesionaria de limpieza lo sirve como un PDF que es una imagen, sin capa de texto que parsear (comprobado el 2026-12-13). Localizaciones, horarios y calendario los publica ella: " + page.EcopointURL + ". No se inventa ningún día ni horario de ecopunto.",
	}
	if q.Grep != "" {
		parts = append(parts, "Filtro aplicado sobre lo leído: texto «"+q.Grep+"» en la localización, el horario o los residuos publicados.")
	}
	if truncated {
		parts = append(parts, "El límite pedido cortó la lista (--limit "+strconv.Itoa(q.Limit)+"): hay más localizaciones publicadas que las servidas.")
	}
	notice := strings.Join(parts, " ")
	return &notice
}
