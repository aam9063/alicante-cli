package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/farmacias"
)

// PharmaciesSource is the fetch interface of the COF guard API the use case
// needs; the real implementation lives in internal/source/farmacias.
type PharmaciesSource interface {
	Duties(ctx context.Context, q farmacias.DutyQuery) (farmacias.Roster, error)
	ResolveZone(ctx context.Context, zone string, q farmacias.Query) (farmacias.Zone, error)
}

// farmaciasBaseEnv is the environment variable the fetch harness uses to
// point the farmacias source at a local fixture server (AGENTS.md §2).
const farmaciasBaseEnv = "ALICANTE_BASE_URL_FARMACIAS"

// farmaciasAttribution is the attribution of the source: a corporate body of
// public law, not the Ayuntamiento (docs/legal.md, EXT-FARMA).
const farmaciasAttribution = "Colegio Oficial de Farmacéuticos de Alicante"

// farmaciasDutyNotice is the meta notice of every answer with data: the
// shift rule the source publishes (SPIKE-12), useful to read the from/to
// fields, which repeat the same wall-clock time.
var farmaciasDutyNotice = "El turno de guardia empieza y acaba a las 09:30 y dura 24 horas; algunas localidades publican su propio cambio de turno."

// farmaciasDegradedNotice is the notice of the degraded answer (S4): with no
// fresh data, the telephone of the Colegio, captured from its own page.
var farmaciasDegradedNotice = fmt.Sprintf(
	"Sin datos frescos de farmacias de guardia: llama al Colegio Oficial de Farmacéuticos de Alicante (%s) o consulta %s.",
	farmacias.COFPhone, farmacias.SourceURL)

// PharmaciesQuery is the query of the `pharmacies` command (§5.1, §5.2).
type PharmaciesQuery struct {
	// Now is --now: the shift running at the moment of the call. It is the
	// default of the row (§5.1); Date set excludes it.
	Now bool
	// Date is --date: an explicit day of the roster in ISO.
	Date *model.Date
	// Zone is --zone: a locality of the catalogue or a postal code; empty
	// means the default of the ARRANQUE (Alicante/Alacant).
	Zone string
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// PharmaciesResult holds the duties with their response meta (§6.1).
type PharmaciesResult struct {
	Duties []model.PharmacyDuty
	// Zone is the zone the answer names (the locality or the postal code).
	Zone string
	Meta output.Meta
}

// WithFarmaciasSource replaces the farmacias source (tests).
func WithFarmaciasSource(s PharmaciesSource) Option {
	return func(a *App) { a.farmacias = s }
}

// shiftDayOf returns the day of the shift running at now: the shift starts
// at 09:30 (Europe/Madrid, the change of turn the rosters publish), so
// before 09:30 the running shift is the one of the previous day (SPIKE-12).
func shiftDayOf(now time.Time) model.Date {
	madrid := now.In(model.Madrid())
	if madrid.Hour() > farmacias.ShiftChangeHour ||
		(madrid.Hour() == farmacias.ShiftChangeHour && madrid.Minute() >= farmacias.ShiftChangeMinute) {
		y, m, d := madrid.Date()
		return model.NewDate(y, m, d)
	}
	prev := madrid.AddDate(0, 0, -1)
	y, m, d := prev.Date()
	return model.NewDate(y, m, d)
}

// shiftStart returns the instant the shift of the given day begins.
func shiftStart(day model.Date) time.Time {
	y, m, d := day.Time().Date()
	return time.Date(y, m, d, farmacias.ShiftChangeHour, farmacias.ShiftChangeMinute, 0, 0, model.Madrid())
}

// degradableFarmaciasError reports whether a fetch failure is answered with
// the degradation of S4 (telephone of the Colegio, meta.stale true, exit 0)
// instead of an error: everything that means "no fresh data right now". A
// reshaped source (source_changed) or a misused command keeps failing, and a
// cancelled call belongs to the caller.
func degradableFarmaciasError(err error) bool {
	var e *errs.Error
	if !errors.As(err, &e) {
		return false
	}
	switch e.Type {
	case errs.TypeNetwork, errs.TypeSourceUnavailable, errs.TypeUpstreamUnavailable,
		errs.TypeBlocked, errs.TypeRateLimited:
		return true
	default:
		return false
	}
}

// Pharmacies answers the guard rosters of one day and one zone: one polite
// fetch of the catalogue (only when the zone needs resolving) and one of the
// roster (P-06), the freshness rule of S4 enforced on top, and the meta
// block with source, freshness and cache state (P-05, P-08).
//
// The freshness rule (AGENTS.md §5.1): the now answer never serves a cache
// of another shift or older than farmacias.DutyMaxAge; the source client
// already expires its cache at the change of turn, and this check is the
// second guard: data fetched before the shift began, or past the 6 h cap,
// degrades the answer to the telephone of the Colegio with meta.stale true,
// never to a roster that is not running anymore. An explicit --date asks for
// the roster of that exact day, which the cache keys by day, so the window
// check does not apply to it: the flag is only false for it.
func (a *App) Pharmacies(ctx context.Context, q PharmaciesQuery) (PharmaciesResult, error) {
	if q.Now && q.Date != nil {
		return PharmaciesResult{}, errs.New(errs.TypeUsage, "Las opciones --now y --date son excluyentes: elige una de las dos.")
	}
	now := a.now()
	zone, err := a.farmacias.ResolveZone(ctx, q.Zone, farmacias.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return PharmaciesResult{}, err
	}
	var day model.Date
	if q.Date != nil {
		day = *q.Date
	} else {
		day = shiftDayOf(now)
	}
	roster, err := a.farmacias.Duties(ctx, farmacias.DutyQuery{
		Date:       day,
		Zone:       zone.Label,
		Locality:   zone.Locality,
		PostalCode: zone.PostalCode,
		Refresh:    q.Refresh,
		Offline:    q.Offline,
	})
	if err != nil {
		if degradableFarmaciasError(err) {
			return degradedPharmacies(zone.Label, now), nil
		}
		return PharmaciesResult{}, err
	}
	if q.Date == nil {
		start := shiftStart(day)
		if roster.RetrievedAt.Before(start) || now.Sub(roster.RetrievedAt) > farmacias.DutyMaxAge {
			return degradedPharmacies(zone.Label, now), nil
		}
	}
	return PharmaciesResult{
		Duties: roster.Duties,
		Zone:   zone.Label,
		Meta: output.Meta{
			Source:      farmacias.SourceID,
			SourceURL:   farmacias.SourceURL,
			RetrievedAt: roster.RetrievedAt.Format(time.RFC3339),
			Stale:       roster.Stale,
			Attribution: farmaciasAttribution,
			Notice:      &farmaciasDutyNotice,
		}.WithAge(now),
	}, nil
}

// degradedPharmacies builds the answer of S4 for "no fresh data": no duties
// (a roster of another shift is never served), stale true and the telephone
// of the Colegio in the notice. The retrieved_at of the envelope is the
// moment of the answer, because there is no data to attribute it to.
func degradedPharmacies(zone string, now time.Time) PharmaciesResult {
	return PharmaciesResult{
		Zone: zone,
		Meta: output.Meta{
			Source:      farmacias.SourceID,
			SourceURL:   farmacias.SourceURL,
			RetrievedAt: now.Format(time.RFC3339),
			Stale:       true,
			Attribution: farmaciasAttribution,
			Notice:      &farmaciasDegradedNotice,
		}.WithAge(now),
	}
}
