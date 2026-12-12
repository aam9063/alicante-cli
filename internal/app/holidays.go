package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/sede"
)

// HolidaysSource is the fetch interface of the inhabiles page the use case
// needs; the real implementation lives in internal/source/sede.
type HolidaysSource interface {
	Fetch(ctx context.Context, q sede.Query) (sede.Calendar, error)
}

// sedeBaseEnv is the environment variable the fetch harness uses to point
// the sede source at a local fixture server (AGENTS.md §2: `make e2e`).
const sedeBaseEnv = "ALICANTE_BASE_URL_SEDE"

// HolidaysQuery is the query of the `holidays` command (§5.1, §5.2).
type HolidaysQuery struct {
	// Year is --year: keep only the days of that year. A year the calendar
	// does not cover is an honest-range error, never an empty list (T4).
	Year int
	// Grep is a plain-text filter over the name, never a regex (§5.2).
	Grep string
	// Limit caps the number of days returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// HolidaysResult holds the listed days with the years the calendar covers
// and their response meta (§6.1).
type HolidaysResult struct {
	Holidays []model.Holiday
	Years    []int
	Meta     output.Meta
}

// HolidayCheckVerdict is the answer of `holidays check`: the day is inhábil
// (listed or by the weekend rule the page states) or hábil.
type HolidayCheckVerdict string

// The verdicts of the check.
const (
	VerdictInhabil HolidayCheckVerdict = "inhabil"
	VerdictHabil   HolidayCheckVerdict = "habil"
)

// HolidayCheckQuery is the query of `holidays check DATE` (§5.1).
type HolidayCheckQuery struct {
	// Date is the calendar day to check, inside the published years: a date
	// outside them never gets a verdict (T4).
	Date model.Date
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// HolidayCheckResult is the verdict of one date with its response meta
// (§6.1). A listed day carries the holiday the page publishes; a day that is
// inhábil because of the weekend rule the page states carries Weekend; a
// working day carries neither, so nothing is inferred beyond the page (P-04).
type HolidayCheckResult struct {
	Date    model.Date
	Verdict HolidayCheckVerdict
	Holiday *model.Holiday
	Weekend bool
	Meta    output.Meta
}

// WithSedeSource replaces the sede source (tests).
func WithSedeSource(s HolidaysSource) Option {
	return func(a *App) { a.sede = s }
}

// Holidays lists the non-working days the Sede publishes: one polite fetch
// (P-06), the days filtered by the query, and the meta block with source,
// freshness and cache state (P-05, P-08). Asking for a year the page does
// not publish is the honest-range error of T4, never an empty list (L3).
func (a *App) Holidays(ctx context.Context, q HolidaysQuery) (HolidaysResult, error) {
	cal, err := a.sede.Fetch(ctx, sede.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return HolidaysResult{}, err
	}
	if q.Year != 0 && !hasYear(cal.Years, q.Year) {
		return HolidaysResult{}, noCalendarError(q.Year, cal.Years)
	}
	days := make([]model.Holiday, 0, len(cal.Holidays))
	for _, h := range cal.Holidays {
		if q.Year != 0 && h.Date.Time().Year() != q.Year {
			continue
		}
		if q.Grep != "" && !containsFold(h.Name, q.Grep) {
			continue
		}
		days = append(days, h)
		if q.Limit > 0 && len(days) >= q.Limit {
			break
		}
	}
	meta := output.Meta{
		Source:      sede.SourceID,
		SourceURL:   sede.InhabilesURL,
		RetrievedAt: cal.RetrievedAt.Format(time.RFC3339),
		Stale:       cal.Stale,
		Attribution: attribution,
		Notice:      yearsNotice(cal.Years),
	}
	return HolidaysResult{Holidays: days, Years: cal.Years, Meta: meta.WithAge(a.now())}, nil
}

// HolidayCheck answers whether one date is a non-working day of a published
// year: a listed day is inhábil with its holiday; any other Saturday or
// Sunday of a published year is inhábil because the page itself states the
// rule («todos los sábados y domingos del año»); the rest are hábil. A date
// of a year the page does not publish never gets a verdict: the honest-range
// error says which years the calendar covers (T4, L3).
func (a *App) HolidayCheck(ctx context.Context, q HolidayCheckQuery) (HolidayCheckResult, error) {
	cal, err := a.sede.Fetch(ctx, sede.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return HolidayCheckResult{}, err
	}
	year := q.Date.Time().Year()
	if !hasYear(cal.Years, year) {
		return HolidayCheckResult{}, noCalendarError(year, cal.Years)
	}
	res := HolidayCheckResult{
		Date:    q.Date,
		Verdict: VerdictHabil,
		Meta: output.Meta{
			Source:      sede.SourceID,
			SourceURL:   sede.InhabilesURL,
			RetrievedAt: cal.RetrievedAt.Format(time.RFC3339),
			Stale:       cal.Stale,
			Attribution: attribution,
			Notice:      yearsNotice(cal.Years),
		},
	}
	for i := range cal.Holidays {
		if cal.Holidays[i].Date.String() == q.Date.String() {
			h := cal.Holidays[i]
			res.Holiday = &h
			res.Verdict = VerdictInhabil
			break
		}
	}
	if res.Holiday == nil && isWeekend(q.Date) {
		res.Weekend = true
		res.Verdict = VerdictInhabil
	}
	res.Meta = res.Meta.WithAge(a.now())
	return res, nil
}

// noCalendarError is the honest answer of T4: a year without a published
// calendar is not a year without holidays. The error names the year asked
// for and the coverage the page publishes, so an agent can never read the
// silence as "working day" (L3).
func noCalendarError(year int, years []int) *errs.Error {
	coverage := publishedCoverage(years)
	e := errs.Newf(errs.TypeNotFound,
		"El calendario de días inhábiles publicado no incluye el año %d: %s. No se puede decir si una fecha de ese año es hábil.",
		year, coverage)
	e.Detail = fmt.Sprintf("años publicados por sedeelectronica.alicante.es/inhabiles.php: %v", years)
	return e
}

// publishedCoverage phrases the years the page publishes: one year, or the
// explicit list of years. A range "de X a Y" would lie when the list has
// gaps, so several years always travel as a list.
func publishedCoverage(years []int) string {
	if len(years) == 1 {
		return fmt.Sprintf("solo tiene publicado el calendario de %d", years[0])
	}
	parts := make([]string, 0, len(years))
	for _, y := range years {
		parts = append(parts, fmt.Sprintf("%d", y))
	}
	return "los calendarios publicados son los de " + strings.Join(parts, ", ")
}

// yearsNotice is the machine-readable and readable signal of which years the
// calendar covers (P-08): the meta notice of every `holidays` and
// `holidays check` answer, and the footer of the readable output. It always
// travels as an explicit list, never as a range: a range would lie when the
// published years have gaps.
func yearsNotice(years []int) *string {
	parts := make([]string, 0, len(years))
	for _, y := range years {
		parts = append(parts, fmt.Sprintf("%d", y))
	}
	n := "años publicados: " + strings.Join(parts, ", ")
	return &n
}

// hasYear reports whether the published calendar covers that year.
func hasYear(years []int, year int) bool {
	for _, y := range years {
		if y == year {
			return true
		}
	}
	return false
}

// isWeekend applies the rule the page states: every Saturday and Sunday of
// the year is a non-working day.
func isWeekend(d model.Date) bool {
	wd := d.Time().Weekday()
	return wd == time.Saturday || wd == time.Sunday
}
