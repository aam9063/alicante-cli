package app

import (
	"context"
	"time"

	"github.com/aam9063/alicante-cli/internal/deadline"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/sede"
)

// DeadlineQuery is the query of the `deadline` command (§5.1, PLZ-01): the
// notification or publication day and exactly one amount, days (with an
// explicit or default mode), months or years.
type DeadlineQuery struct {
	// From is the day of the notification or publication (art. 30.3).
	From model.Date
	// Days is the amount of days; Mode selects how they count (art. 30.1
	// and 30.2). Empty Mode is the law default for days: hábiles.
	Days int
	// Months is the amount of months.
	Months int
	// Years is the amount of years.
	Years int
	// Mode is deadline.ModeBusiness, deadline.ModeNatural or empty.
	Mode deadline.Mode
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// DeadlineResult holds the answer of the computation: the start and the
// deadline as calendar days, the mode the answer used, the amount echoed,
// the steps of the engine and the meta block of the fetch (§6.1).
type DeadlineResult struct {
	From     model.Date
	Start    model.Date
	Deadline model.Date
	// Mode is one of business, natural, months or years: how the amount
	// counted.
	Mode   string
	Days   int
	Months int
	Years  int
	Steps  []deadline.Step
	Meta   output.Meta
}

// DeadlineStepView is one step of the JSON view: the rule, its article and
// its Spanish text.
type DeadlineStepView = deadline.Step

// DeadlineView is the JSON shape of one `deadline` answer, the row's own
// view (PLZ-01 rules): it lives here, not in internal/model, so no schema
// of the catalogue changes.
type DeadlineView struct {
	From     string             `json:"from"`
	Mode     string             `json:"mode"`
	Days     int                `json:"days"`
	Months   int                `json:"months"`
	Years    int                `json:"years"`
	Start    string             `json:"start"`
	Deadline string             `json:"deadline"`
	Steps    []DeadlineStepView `json:"steps"`
}

// View flattens the result into its JSON shape.
func (r DeadlineResult) View() DeadlineView {
	steps := make([]DeadlineStepView, 0, len(r.Steps))
	steps = append(steps, r.Steps...)
	return DeadlineView{
		From:     r.From.String(),
		Mode:     r.Mode,
		Days:     r.Days,
		Months:   r.Months,
		Years:    r.Years,
		Start:    r.Start.String(),
		Deadline: r.Deadline.String(),
		Steps:    steps,
	}
}

// Deadline computes one period with the calendar the Sede publishes: one
// polite fetch (P-06), the pure engine of internal/deadline over the
// holidays and the years it lists, and the meta block with source,
// freshness and cache state (P-05, P-08). A date outside the published
// years never gets computed: the honest-range error of the engine says
// which years the calendar covers (S6, S8).
func (a *App) Deadline(ctx context.Context, q DeadlineQuery) (DeadlineResult, error) {
	cal, err := a.sede.Fetch(ctx, sede.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return DeadlineResult{}, err
	}
	engine := deadline.Calendar{Years: cal.Years, Holidays: holidaysByDate(cal.Holidays)}
	res, err := engine.Compute(deadline.Query{
		From:   q.From.Time(),
		Days:   q.Days,
		Months: q.Months,
		Years:  q.Years,
		Mode:   q.Mode,
	})
	if err != nil {
		return DeadlineResult{}, err
	}
	meta := output.Meta{
		Source:      sede.SourceID,
		SourceURL:   sede.InhabilesURL,
		RetrievedAt: cal.RetrievedAt.Format(time.RFC3339),
		Stale:       cal.Stale,
		Attribution: attribution,
		Notice:      yearsNotice(cal.Years),
	}
	return DeadlineResult{
		From:     q.From,
		Start:    newDay(res.Start),
		Deadline: newDay(res.Deadline),
		Mode:     deadlineMode(q),
		Days:     q.Days,
		Months:   q.Months,
		Years:    q.Years,
		Steps:    res.Steps,
		Meta:     meta.WithAge(a.now()),
	}, nil
}

// holidaysByDate maps the listed days of the fetch onto the ISO dates the
// engine consults; the weekend rule lives in the engine, not here.
func holidaysByDate(days []model.Holiday) map[string]bool {
	out := make(map[string]bool, len(days))
	for _, h := range days {
		out[h.Date.String()] = true
	}
	return out
}

// newDay turns an instant of the engine into its calendar day.
func newDay(t time.Time) model.Date {
	return model.NewDate(t.Year(), t.Month(), t.Day())
}

// deadlineMode names how the amount counted: the mode of the query for day
// amounts (empty is the law default, art. 30.1), months or years for the
// other two.
func deadlineMode(q DeadlineQuery) string {
	if q.Days > 0 {
		if q.Mode == "" {
			return string(deadline.ModeBusiness)
		}
		return string(q.Mode)
	}
	if q.Months > 0 {
		return "months"
	}
	return "years"
}
