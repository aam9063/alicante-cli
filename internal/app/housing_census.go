package app

// This file holds the use case of the census row of the housing family
// (`housing census`, VIV-02): the five trámite procedures of the censo de
// demandantes of the Patronato — alta, renovación, modificación de datos,
// baja de la persona and baja de toda la unidad convivencial — as the
// five sheets of SRC-PMVA publish them (the captures of
// testdata/censo/), the handoff of the presentation (the published
// channels, and the direct URL of the identification tramitador each
// sheet links as data for the person to identify with certificate or
// Cl@ve and continue on their own — the program never calls it, never
// fills the application and never presents it) and the renewal reminder:
// arithmetic over the two-year validity rule the renovation sheet
// publishes, computed only when the person passes the date they
// registered. That date is used for the arithmetic of the one answer and
// is never stored, written, logged or cached anywhere: it lives only in
// the query struct for this one call, and no store of the app is touched
// by this use case. The census publishes no expediente state, the
// submission needs identification on the published channels, and the
// eligibility is the Patronato's decision (S2, S3): meta.notice says all
// three.

import (
	"context"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/pmva"
)

// The notices of the census answer (P-05): what the sheets do not
// publish is said, never guessed in (S2, S4, P-04), and the eligibility
// is never decided here.
var (
	// HousingCensusNotice: what the census does not publish, how the
	// submission really works and who decides the eligibility.
	HousingCensusNotice = "El censo no publica el estado del expediente de ninguna persona: lo que el Patronato resuelve sobre cada inscripción no sale en estas páginas. La presentación del trámite pide identificación (Cl@ve o certificado digital) y se hace en los canales que las fichas publican, no aquí: este comando no llama al tramitador, no rellena la solicitud y no presenta nada; el enlace directo del tramitador que publica cada ficha viaja en handoff.url para que la persona se identifique con certificado o Cl@ve y siga por su cuenta. La elegibilidad la decide el Patronato: este comando solo sirve lo que las fichas publican."
	// HousingCensusHandoffNotice: the handoff sentence every step
	// carries, pointing at the published channels the sheets write in
	// their own object and observations lines and at the direct link of
	// the tramitador the sheet publishes.
	HousingCensusHandoffNotice = "Este trámite se presenta en los canales que su ficha publica: Sede Electrónica con identificación, las oficinas del Patronato (previa cita) o las oficinas de Correos. Este comando no llama al tramitador, no rellena la solicitud y no presenta nada: la identificación y la firma son de la persona, y el enlace directo del tramitador que publica la ficha viaja en este handoff para que la persona se identifique con certificado o Cl@ve y siga por su cuenta. La forma de presentación publicada, tal cual la escribe la ficha, está en las líneas de objeto y observaciones."
)

// HousingCensusLinkInstruction is the short instruction the renders print
// under the direct URL of the tramitador the sheet publishes: the person
// identifies with certificate or Cl@ve and continues on their own, and
// the program calls nothing, fills nothing and presents nothing.
const HousingCensusLinkInstruction = "Ábrelo tú en el navegador: te identificas con certificado o Cl@ve y sigues por tu cuenta. El programa no llama al tramitador, no rellena la solicitud y no presenta nada."

// housingCensusDateLayout is the only date layout the renewal reminder
// accepts: the AAAA-MM-DD the --inscription-date flag documents.
const housingCensusDateLayout = "2006-01-02"

// housingCensusValidityYears is the validity the published rule states:
// two years from the alta. The reminder arithmetic uses only this
// constant because the rule itself says so, and it is checked against the
// published line the answer carries (the reminder is never served
// without that published rule).
const housingCensusValidityYears = 2

// HousingCensusQuery is the query of `housing census` (§5.1, §5.2). It
// asks for no personal data beyond the optional date of the reminder,
// and the date is never stored: it is used for the arithmetic of this
// one answer and dropped with it (S3).
type HousingCensusQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
	// InscriptionDate is the date the person registered (--inscription-
	// date AAAA-MM-DD), for the renewal reminder. Empty means no date:
	// the reminder states the published rule without computing a date
	// for anyone.
	InscriptionDate string
}

// HousingCensusHandoff is the handoff of one census step: how the sheet
// says the trámite is presented. The published channels themselves are
// the object and observations lines the sheet writes; this block reports
// the identification and certificate requirements the presentation block
// publishes, where the sheet names, and the direct URL of the
// identification tramitador the sheet links (URL): that link is data for
// the person to identify with certificate or Cl@ve and continue on their
// own — the program never calls it, never fills the application and never
// presents it.
type HousingCensusHandoff struct {
	// Notice is the handoff sentence of the step.
	Notice string `json:"notice"`
	// IdentificationRequired reports that the presentation block of the
	// sheet links an identification tramitador (Cl@ve).
	IdentificationRequired bool `json:"identification_required"`
	// WithCertificate reports that the sheet marks the electronic
	// presentation with a digital certificate.
	WithCertificate bool `json:"with_certificate"`
	// URL is the direct URL of the identification tramitador the sheet
	// links in its presentation block, verbatim; absent when the sheet
	// links none. The program never calls it: it is given so the person
	// identifies with certificate or Cl@ve and continues on their own.
	URL string `json:"url,omitempty"`
	// Place is the presentation place the sheet publishes
	// (field-tramite-lugarpresentacion); the five captures carry it
	// empty, so it stays empty until the portal publishes it.
	Place []string `json:"place"`
}

// HousingCensusReminder is the renewal reminder the renovación step
// carries: the published two-year rule, verbatim and cited, and — only
// when the person passed the date they registered — the date the
// validity period ends. Without a date both date fields stay empty and
// the reminder computes nothing for anyone.
type HousingCensusReminder struct {
	// Rule is the published validity sentence of the renovation sheet,
	// verbatim.
	Rule string `json:"rule"`
	// Citation names the sheet that publishes the rule.
	Citation string `json:"citation"`
	// URL is the canonical URL of that sheet.
	URL string `json:"url"`
	// InscriptionDate is the date the person passed, formatted
	// AAAA-MM-DD; empty when none was passed.
	InscriptionDate string `json:"inscription_date"`
	// ValidityUntil is the date the two years end, computed from the
	// published rule; empty when no date was passed. When the target
	// year has no such day (an alta on 29 February), the period ends on
	// the last day of that month: the end never lands after the real
	// anniversary.
	ValidityUntil string `json:"validity_until"`
	// Adjusted reports that the end date had to be adjusted: the
	// anniversary of the alta does not exist in the year the two years
	// end (an alta on 29 February of a leap year), so the period ends
	// on the last day of that month. It never travels in the JSON
	// contract — validity_until already carries the adjusted date and
	// the schema of the answer is fixed — but the readable render says
	// the adjustment in a short clause.
	Adjusted bool `json:"-"`
	// Future reports that the date the person passed is after today:
	// the arithmetic is still served — it goes over the published rule —
	// and the readable render asks the person to check the date. Like
	// Adjusted it never travels in the JSON contract; the dates of the
	// reminder carry the computed fact.
	Future bool `json:"-"`
}

// HousingCensusStep is one of the five census procedures, what its sheet
// publishes: the object and observations of the description field, the
// documentation list, the model links, the bases link when the sheet
// publishes one, and the handoff — with the direct URL of the tramitador
// the sheet links, as data for the person; the program never calls it.
type HousingCensusStep struct {
	// Kind is the kind key of the procedure: alta, renovacion,
	// modificacion, baja-persona or baja-unidad.
	Kind string `json:"kind"`
	// Title is the h1 of the sheet, verbatim.
	Title string `json:"title"`
	// Source, SourceURL and RetrievedAt are the provenance of the item
	// (P-05, P-08): the sheet of this procedure.
	Source      string `json:"source"`
	SourceURL   string `json:"source_url"`
	RetrievedAt string `json:"retrieved_at"`
	// Object and Observations are the published lines of the sheet's
	// description field, split at its «Observaciones:» apartado,
	// verbatim.
	Object       []string `json:"object"`
	Observations []string `json:"observations"`
	// Documentation is the published documentation list; empty when the
	// sheet publishes none.
	Documentation []string `json:"documentation"`
	// Models are the published model links, verbatim.
	Models []HousingLink `json:"models"`
	// Bases is the published bases link; nil when the sheet publishes
	// none.
	Bases *HousingLink `json:"bases,omitempty"`
	// Handoff is how the sheet says the trámite is presented.
	Handoff HousingCensusHandoff `json:"handoff"`
	// RenewalReminder is carried by the renovación step only.
	RenewalReminder *HousingCensusReminder `json:"renewal_reminder,omitempty"`
}

// HousingCensusResult holds the five steps with their response meta
// (§6.1).
type HousingCensusResult struct {
	Steps []HousingCensusStep
	Meta  output.Meta
}

// housingCensusValidityEnd answers the date the two-year validity ends
// for an alta on date, with the arithmetic the published rule states:
// the anniversary of the alta two years later — and, when that year has
// no such day (an alta on 29 February), the last day of that month — so
// the end never lands after the real anniversary. The bool says whether
// the day had to be adjusted.
func housingCensusValidityEnd(date time.Time) (time.Time, bool) {
	year := date.Year() + housingCensusValidityYears
	day := date.Day()
	// The last day the anniversary month has in the target year (a day
	// past it is the 29 February that year has no room for).
	last := time.Date(year, date.Month()+1, 0, 0, 0, 0, 0, date.Location()).Day()
	if day > last {
		return time.Date(year, date.Month(), last, 0, 0, 0, 0, date.Location()), true
	}
	return time.Date(year, date.Month(), day, 0, 0, 0, 0, date.Location()), false
}

// housingCensusReminderDates reads the date the person passed and does
// the arithmetic the published rule states: the two years end on the
// anniversary of the alta — the last day of the month when that year
// has no such day. An invalid date is the house's usage error (exit 2);
// no date at all answers empty dates and no error. The parsed date is
// formatted back to AAAA-MM-DD, so the reminder carries what the person
// meant and nothing else. A date after now is still served — the
// arithmetic goes over the published rule — and reported as future.
func housingCensusReminderDates(query string, now time.Time) (inscription, expiry string, adjusted, future bool, err error) {
	if query == "" {
		return "", "", false, false, nil
	}
	date, err := time.Parse(housingCensusDateLayout, query)
	if err != nil {
		return "", "", false, false, errs.Newf(errs.TypeUsage, "La opción --inscription-date pide una fecha AAAA-MM-DD válida: %q no lo es. La fecha solo se usa para la aritmética del recordatorio de renovación y nunca se guarda.", query)
	}
	end, adjusted := housingCensusValidityEnd(date)
	return date.Format(housingCensusDateLayout), end.Format(housingCensusDateLayout), adjusted, date.After(now), nil
}

// HousingCensus answers the five trámite procedures of the censo
// (S1): one polite fetch per sheet (P-06), every step with what its
// sheet publishes, the handoff of the presentation, and the renewal
// reminder built on the published two-year rule. One sheet that fails
// stops the whole answer; nothing here touches a store and nothing
// stores the date the person passed (S3).
func (a *App) HousingCensus(ctx context.Context, q HousingCensusQuery) (HousingCensusResult, error) {
	if a.housing == nil {
		return HousingCensusResult{}, errs.New(errs.TypeInternal, "Falta la fuente de los documentos de vivienda: no se puede responder.")
	}
	inscription, expiry, adjusted, future, err := housingCensusReminderDates(q.InscriptionDate, a.now())
	if err != nil {
		return HousingCensusResult{}, err
	}
	procedures, err := a.housing.FetchCensusProcedures(ctx, pmva.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return HousingCensusResult{}, err
	}
	steps := make([]HousingCensusStep, 0, len(procedures))
	metaRetrieved := time.Time{}
	metaStale := false
	var metaPublished string
	for i, procedure := range procedures {
		steps = append(steps, housingCensusStepOf(procedure, inscription, expiry, adjusted, future))
		if procedure.RetrievedAt.After(metaRetrieved) {
			metaRetrieved = procedure.RetrievedAt
		}
		if procedure.Stale {
			// The meta of the answer is stale when any sheet it carries
			// is: freshness cannot be made to lie by averaging.
			metaStale = true
		}
		if i == 0 {
			// The alta sheet is the anchor of the answer: its published
			// stamp is the published_at of the meta.
			metaPublished = procedure.PublishedAt
		}
	}
	meta := output.Meta{
		Source:      pmva.SourceID,
		SourceURL:   pmva.CensusURL,
		RetrievedAt: metaRetrieved.Format(time.RFC3339),
		Stale:       metaStale,
		Attribution: attribution,
		Notice:      &HousingCensusNotice,
	}
	if metaPublished != "" {
		meta.PublishedAt = &metaPublished
	}
	meta = meta.WithAge(a.now())
	return HousingCensusResult{Steps: steps, Meta: meta}, nil
}

// housingCensusStepOf maps one parsed sheet onto the answer item: what
// the sheet publishes, verbatim, plus the handoff and — for the
// renovación step — the reminder with the published rule and the
// arithmetic dates the person asked for, with the adjustment and future
// flags the arithmetic and the clock computed.
func housingCensusStepOf(p pmva.CensusProcedure, inscription, expiry string, adjusted, future bool) HousingCensusStep {
	models := make([]HousingLink, 0, len(p.Models))
	for _, m := range p.Models {
		models = append(models, HousingLink{Label: m.Label, URL: m.URL})
	}
	place := p.Place
	if place == nil {
		place = []string{}
	}
	documentation := p.Documentation
	if documentation == nil {
		documentation = []string{}
	}
	step := HousingCensusStep{
		Kind:          string(p.Kind),
		Title:         p.Title,
		Source:        pmva.SourceID,
		SourceURL:     pmva.CensusProcedureURL(p.Kind),
		RetrievedAt:   p.RetrievedAt.Format(time.RFC3339),
		Object:        p.Object,
		Observations:  p.Observations,
		Documentation: documentation,
		Models:        models,
		Handoff: HousingCensusHandoff{
			Notice:                 HousingCensusHandoffNotice,
			IdentificationRequired: p.IdentificationRequired,
			WithCertificate:        p.WithCertificate,
			URL:                    p.TramitadorURL,
			Place:                  place,
		},
	}
	if p.Bases != nil {
		step.Bases = &HousingLink{Label: p.Bases.Label, URL: p.Bases.URL}
	}
	if p.Kind == pmva.CensusRenovacion {
		step.RenewalReminder = &HousingCensusReminder{
			Rule:            p.ValidityRule,
			Citation:        "Ficha de trámite «" + p.Title + "» del Ayuntamiento (SRC-PMVA)",
			URL:             pmva.CensusProcedureURL(p.Kind),
			InscriptionDate: inscription,
			ValidityUntil:   expiry,
			Adjusted:        adjusted,
			Future:          future,
		}
	}
	return step
}
