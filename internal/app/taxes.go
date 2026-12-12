package app

import (
	"context"
	"fmt"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/tributos"
)

// TaxesSource is the fetch interface of the calendar of the contribuyente
// the use case needs; the real implementation lives in
// internal/source/tributos.
type TaxesSource interface {
	Fetch(ctx context.Context, q tributos.Query) (tributos.Calendar, error)
}

// tributosBaseEnv is the environment variable the fetch harness uses to
// point the tributos source at a local fixture server (AGENTS.md §2).
const tributosBaseEnv = "ALICANTE_BASE_URL_TRIBUTOS"

// taxesNoticeFmt is the meta notice of every `taxes calendar` answer: the
// calendar recurs «de cada año» and the page publishes no year label, so the
// year the served dates carry is named, and the published transfer rule is
// quoted as a note — this command never computes a deadline and never
// shifts a date for a holiday; PLZ-01 owns every computation.
const taxesNoticeFmt = "El calendario se publica recurrente («de cada año»): las fechas se sirven con el año %d. Regla publicada por la fuente: %s Este comando no computa vencimientos ni traslada fechas por festivos; eso lo hace `deadline` (PLZ-01)."

// WithTaxesSource replaces the tributos source (tests).
func WithTaxesSource(s TaxesSource) Option {
	return func(a *App) { a.taxes = s }
}

// TaxesQuery is the query of the `taxes calendar` command (§5.1, §5.2).
type TaxesQuery struct {
	// Year is --year: the year the published day/month periods carry. Zero
	// means the current year of the consultation. The page publishes a
	// recurring calendar with no year label, so any year is a year the
	// calendar covers.
	Year int
	// Grep is a plain-text filter over the tax name, never a regex (§5.2).
	Grep string
	// Limit caps the number of periods returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// TaxesResult holds the periods of the calendar with their response meta
// (§6.1).
type TaxesResult struct {
	Periods []model.TaxPeriod
	Meta    output.Meta
}

// TaxesCalendar lists the voluntary collection periods the calendar of the
// contribuyente publishes: one polite fetch (P-06), the periods filtered by
// the query, and the meta block with source, freshness and cache state
// (P-05, P-08). An empty result after filtering is a success, never an
// error; the dates are served as the source publishes them, stamped with
// the year asked for, and never computed or shifted (S5, PLZ-01).
func (a *App) TaxesCalendar(ctx context.Context, q TaxesQuery) (TaxesResult, error) {
	if q.Year < 0 || q.Year > 2999 {
		return TaxesResult{}, errs.Newf(errs.TypeUsage,
			"La opción --year espera un año de cuatro cifras (AAAA): %d no lo es.",
			q.Year)
	}
	cal, err := a.taxes.Fetch(ctx, tributos.Query{Year: q.Year, Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return TaxesResult{}, err
	}
	periods := make([]model.TaxPeriod, 0, len(cal.Periods))
	for _, p := range cal.Periods {
		if !containsFold(p.Tax, q.Grep) {
			continue
		}
		periods = append(periods, model.TaxPeriod{
			Base: model.Base{
				ID:          p.ID,
				Source:      tributos.SourceID,
				SourceURL:   tributos.CalendarURL,
				RetrievedAt: cal.RetrievedAt,
			},
			Tax:             p.Tax,
			From:            p.From,
			To:              p.To,
			DirectDebitDate: p.DirectDebitDate,
		})
		if q.Limit > 0 && len(periods) >= q.Limit {
			break
		}
	}
	meta := output.Meta{
		Source:      tributos.SourceID,
		SourceURL:   tributos.CalendarURL,
		RetrievedAt: cal.RetrievedAt.Format(time.RFC3339),
		Stale:       cal.Stale,
		Attribution: attribution,
		Notice:      taxesNotice(cal),
	}
	if cal.UpdatedAt != nil {
		published := cal.UpdatedAt.Format(time.RFC3339)
		meta.PublishedAt = &published
	}
	return TaxesResult{Periods: periods, Meta: meta.WithAge(a.now())}, nil
}

// taxesNotice builds the meta notice of the answer: the year the recurring
// dates carry and the transfer rule as the page publishes it. The rule
// travels as a note; no date is ever shifted by this use case (S5).
func taxesNotice(cal tributos.Calendar) *string {
	rule := cal.Rule
	if rule == "" {
		rule = "la página no lleva la regla de traslado al día hábil posterior."
	}
	n := fmt.Sprintf(taxesNoticeFmt, cal.Year, rule)
	return &n
}
