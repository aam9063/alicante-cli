package app

import (
	"context"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/aire"
)

// AirSource is the fetch interface of the air quality dataset the use case
// needs; the real implementation lives in internal/source/aire.
type AirSource interface {
	Fetch(ctx context.Context, q aire.Query) (aire.Feed, error)
}

// airBaseURLEnv is the environment variable the fetch harness uses to point
// the aire source at a local fixture server (AGENTS.md §2: `make e2e`).
const airBaseURLEnv = "ALICANTE_BASE_URL_AIRE"

// airAttribution says who publishes the data (ENV-01 S3): the open data
// portal of the Generalitat Valenciana carries the RVVCCA network, and it
// declares the CC-BY licence of the dataset. The municipal page of the
// Ayuntamiento (SRC-AIRE-M) only describes the service: it publishes no
// readings, and meta.attribution names the real publisher.
const airAttribution = "Portal de datos abiertos de la Generalitat Valenciana (dadesobertes.gva.es): red de vigilancia y control de la contaminación atmosférica (RVVCCA)"

// airLicense is the licence the portal itself declares for the dataset (S3).
const airLicense = "CC-BY"

// AirQuery is the query of the `air` command (ENV-01, §5.2). The row has no
// subcommands: --station is its own flag, the common policy flags its rest.
type AirQuery struct {
	// Station asks one single station, by code (03014006) or by the name
	// the source publishes (S4). Empty serves every Alicante station.
	Station string
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// AirResult holds the readings with their response meta (§6.1).
type AirResult struct {
	Readings []AirReading
	Meta     output.Meta
}

// AirReading is one hourly reading of one parameter at one Alicante
// station, exactly as the portal publishes it (ENV-01 S4/S5): value, unit,
// date, hour and colour band as published, the hour in solar time. Nothing
// is computed, converted or normalized (P-04).
type AirReading struct {
	// ID is the deterministic identity of the reading: station code,
	// parameter, date and hour of the file.
	ID string `json:"id"`
	// Source, SourceURL, RetrievedAt are the base fields every normalized
	// object carries (ARRANQUE §4).
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	StationCode string    `json:"station_code"`
	StationName string    `json:"station_name"`
	// ParameterID is the identifier the source publishes (CO, NO2, PM10,
	// Temp., ...), ParameterDescription its description.
	ParameterID          string `json:"parameter_id"`
	ParameterDescription string `json:"parameter_description"`
	// Value is the published token, kept as text so no float formatting
	// can rewrite it (P-04).
	Value string `json:"value"`
	// Unit is the published unit, byte for byte: the source spells the
	// same unit in several ways across the file (ug/m3, µg/m³, C, ºC, ...)
	// and normalizing it would be inventing (P-04).
	Unit  string `json:"unit"`
	Date  string `json:"date"`
	Time  string `json:"time"`
	Color string `json:"color"`
}

// mapAirReading carries one normalized reading of the source onto the
// entity of the answer: a field-for-field copy, because the reading is
// published and nothing here may be enriched or guessed in (P-04).
func mapAirReading(src aire.Reading) AirReading {
	return AirReading{
		ID:                   src.ID,
		Source:               src.Source,
		SourceURL:            src.SourceURL,
		RetrievedAt:          src.RetrievedAt,
		StationCode:          src.Station.Code,
		StationName:          src.Station.Name,
		ParameterID:          src.Parameter.ID,
		ParameterDescription: src.Parameter.Description,
		Value:                src.Value,
		Unit:                 src.Unit,
		Date:                 src.Date,
		Time:                 src.Time,
		Color:                src.Color,
	}
}

// WithAirSource replaces the air dataset source (tests).
func WithAirSource(s AirSource) Option {
	return func(a *App) { a.air = s }
}

// Air answers `air` (ENV-01): one polite fetch of the dataset (P-06), the
// --station filter applied over the stations the source serves, and the
// meta block with source, licence, freshness and notice (P-05, P-08). An
// empty result after filtering is a success with its meta, never an error.
func (a *App) Air(ctx context.Context, q AirQuery) (AirResult, error) {
	feed, err := a.air.Fetch(ctx, aire.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return AirResult{}, err
	}
	served := make([]AirReading, 0, len(feed.Readings))
	if q.Station != "" {
		code, station, err := airStationCode(feed.Stations, q.Station)
		if err != nil {
			return AirResult{}, err
		}
		for _, r := range feed.Readings {
			if r.Station.Code == code {
				served = append(served, mapAirReading(r))
			}
		}
		meta := output.Meta{
			Source:      aire.SourceID,
			SourceURL:   aire.DataURL,
			RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
			Stale:       feed.Stale,
			License:     licensePtr(),
			Attribution: airAttribution,
			Notice:      airNotice(q, feed, served, &station),
		}
		meta = meta.WithAge(a.now())
		return AirResult{Readings: served, Meta: meta}, nil
	}
	for _, r := range feed.Readings {
		served = append(served, mapAirReading(r))
	}
	meta := output.Meta{
		Source:      aire.SourceID,
		SourceURL:   aire.DataURL,
		RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
		Stale:       feed.Stale,
		License:     licensePtr(),
		Attribution: airAttribution,
		Notice:      airNotice(q, feed, served, nil),
	}
	meta = meta.WithAge(a.now())
	return AirResult{Readings: served, Meta: meta}, nil
}

// licensePtr is the CC-BY licence of the dataset, addressed once.
func licensePtr() *string {
	license := airLicense
	return &license
}

// airStationCode resolves --station against the stations the source serves:
// an exact code wins; otherwise the text matches the published name,
// insensitive to case, and it must match exactly one (S4: una sola
// estación). Zero or several matches are usage errors, never a guess
// (P-04).
func airStationCode(stations []aire.Station, query string) (string, aire.Station, error) {
	asked := strings.TrimSpace(query)
	for _, s := range stations {
		if strings.EqualFold(s.Code, asked) {
			return s.Code, s, nil
		}
	}
	var matched []aire.Station
	for _, s := range stations {
		if strings.Contains(strings.ToLower(s.Name), strings.ToLower(asked)) {
			matched = append(matched, s)
		}
	}
	switch len(matched) {
	case 1:
		return matched[0].Code, matched[0], nil
	case 0:
		return "", aire.Station{}, errs.Newf(errs.TypeUsage,
			"Ninguna estación de Alicante de las que la fuente sirve coincide con «%s»: usa el código (por ejemplo 03014006) o el nombre que publica la red.", asked)
	default:
		codes := make([]string, 0, len(matched))
		for _, s := range matched {
			codes = append(codes, s.Code)
		}
		return "", aire.Station{}, errs.Newf(errs.TypeUsage,
			"El texto «%s» coincide con varias estaciones (%s): pide una sola, por su código.", asked, strings.Join(codes, ", "))
	}
}

// airNotice composes the notice of the response (ENV-01 S3/S5): the data is
// provisional until the Control Centre validates it, the hour is solar, and
// the window of dates served is said; with --station, the station asked and
// whether the served window carried any reading for it.
func airNotice(q AirQuery, feed aire.Feed, served []AirReading, station *aire.Station) *string {
	var parts []string
	parts = append(parts, "Las lecturas son datos provisionales: el Centro de Control de la red los valida más tarde.")
	parts = append(parts, "La hora es la solar que publica la fuente (hh:mm), no se convierte a la hora local.")
	if len(served) > 0 {
		// The dates are dd/mm/yyyy strings: comparing them as strings orders by
		// day, not by time, and a window that crosses a month or a year came out
		// inverted (review JD-A-001). The day is parsed before comparing; a value
		// that cannot be read keeps the moment it was already seen.
		first, last := served[0], served[0]
		firstDay, lastDay := airDay(served[0].Date), airDay(served[0].Date)
		for _, r := range served {
			day := airDay(r.Date)
			if day.Before(firstDay) {
				first, firstDay = r, day
			}
			if day.After(lastDay) {
				last, lastDay = r, day
			}
		}
		if first.Date == last.Date {
			parts = append(parts, "Las lecturas servidas son de la fecha que publica la fuente ("+first.Date+").")
		} else {
			parts = append(parts, "Las lecturas servidas van del "+first.Date+" al "+last.Date+" según la fecha que publica la fuente.")
		}
	}
	if station != nil {
		parts = append(parts, "Estación pedida: "+station.Name+" ("+station.Code+").")
		if len(served) == 0 {
			parts = append(parts, "La estación coincide, pero la ventana servida no trae ninguna lectura con dato para ella.")
		}
	}
	notice := strings.Join(parts, " ")
	return &notice
}

// airDay reads the dd/mm/yyyy day the source publishes; a value it cannot read
// is the zero instant, which never wins the comparison.
func airDay(raw string) time.Time {
	t, err := time.Parse("02/01/2006", raw)
	if err != nil {
		return time.Time{}
	}
	return t
}
