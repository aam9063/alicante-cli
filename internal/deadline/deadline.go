// Package deadline computes the deadlines of the Ley 39/2015 (LPAC) with
// the published calendar of non-working days of the Sede Electrónica of
// Alicante as plain data (PLZ-01, S3). It is a pure package: no network, no
// global clock and no os cross it (AGENTS.md §5.1); the calendar and the
// start date arrive as arguments, and every rule it applies names its
// article so the answer can be checked against the law (S5).
//
// The package never assumes August is a non-working month: that declaration
// belongs to each Administration for each procedure (art. 43.4 LPAC) and no
// captured source states it for Alicante (S7). When a computation goes
// through August, the result says explicitly that its days count as
// working days.
package deadline

import (
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// isoDate is the layout every step text and every key of the calendar uses.
const isoDate = "2006-01-02"

// Mode selects how an amount of days counts (art. 30.1 and 30.2 LPAC).
type Mode string

// The two modes of the day amounts.
const (
	// ModeBusiness counts only working days: the Saturdays, the Sundays and
	// the declared holidays stay out of the count (art. 30.1). It is the
	// mode the law gives to periods counted in days when nothing else is
	// stated, so the CLI treats it as the default.
	ModeBusiness Mode = "business"
	// ModeNatural counts every calendar day. The law requires the
	// notification to state it explicitly (art. 30.2), so it is never a
	// silent default: the CLI takes it only from --natural.
	ModeNatural Mode = "natural"
)

// The rules the computation can apply, each with the article of the LPAC
// that states it. They are the values of Step.Rule.
const (
	ruleStart   = "inicio"
	ruleWeekend = "exclusion_fin_semana"
	ruleHoliday = "exclusion_festivo"
	ruleAugust  = "agosto"
	ruleMonth   = "mes_sin_dia_equivalente"
	ruleExtend  = "prorroga"
)

// articleStart, articleExclusion, articleAugust, articleMonth and
// articleExtend are the citations the steps carry, so the answer names the
// law it applies in every rule.
const (
	articleStart     = "art. 30.3"
	articleExclusion = "art. 30.1"
	articleAugust    = "art. 43.4"
	articleMonth     = "art. 30.3"
	articleExtend    = "art. 30.4"
)

// Calendar is the published calendar of non-working days as plain data (S4,
// S6): the years the source publishes and the ISO dates it lists as
// holidays. A date of a year outside Years is never computed: the answer is
// the honest-range error, never a date invented from an unknown calendar.
type Calendar struct {
	// Years are the years the source publishes, in any order.
	Years []int
	// Holidays maps the ISO date of every declared holiday the source lists.
	Holidays map[string]bool
}

// Query is one period to compute: the notification or publication day and
// the amount, either in days (with its mode) or in months or years (art.
// 30.3). Exactly one amount must be positive.
type Query struct {
	// From is the day of the notification or publication the period counts
	// from (art. 30.3).
	From time.Time
	// Days is the amount of days; Mode selects how they count.
	Days int
	// Months is the amount of months.
	Months int
	// Years is the amount of years.
	Years int
	// Mode is the day mode: ModeBusiness (the law default for days) or
	// ModeNatural (explicit, art. 30.2). Empty means ModeBusiness. It only
	// applies when Days is set.
	Mode Mode
}

// Step is one legible line of the computation: the rule applied, the
// article of the LPAC it comes from and the Spanish sentence the person or
// agent reads.
type Step struct {
	Rule    string `json:"rule"`
	Article string `json:"article"`
	Text    string `json:"text"`
}

// Result is the answer of one computation: the day the period expires, the
// day the count starts and the short list of the rules it applied.
type Result struct {
	// Start is the day after the notification or publication, where the
	// count begins (art. 30.3).
	Start time.Time
	// Deadline is the day the period expires, after the art. 30.4 extension
	// when the last day is not a working one.
	Deadline time.Time
	// Steps is the short, legible list of the rules the computation applied,
	// in the order they act.
	Steps []Step
}

// Compute answers the deadline of the query with the calendar of the
// receiver. Every rule it applies leaves a step with its article; a date
// outside the published years or an impossible amount is a typed error that
// says what is missing, never an invented date (S6, S8).
func (c Calendar) Compute(q Query) (Result, error) {
	if err := validate(q); err != nil {
		return Result{}, err
	}
	if err := c.checkYear(q.From.Year()); err != nil {
		return Result{}, err
	}
	start := q.From.AddDate(0, 0, 1)
	res := Result{Start: start}
	res.Steps = append(res.Steps, Step{
		Rule:    ruleStart,
		Article: articleStart,
		Text: fmt.Sprintf("El plazo empieza a contar el %s, el día siguiente al de la notificación o publicación (%s).",
			start.Format(isoDate), articleStart),
	})

	var (
		deadline     time.Time
		weekend      []string
		holidays     []string
		monthMissing bool
	)
	if q.Days > 0 {
		if q.Mode == ModeNatural {
			deadline = start.AddDate(0, 0, q.Days-1)
			if err := c.checkYear(deadline.Year()); err != nil {
				return Result{}, err
			}
		} else {
			var err error
			deadline, weekend, holidays, err = c.walkBusiness(start, q.Days)
			if err != nil {
				return Result{}, err
			}
		}
	} else {
		amount := q.Months
		if q.Years > 0 {
			amount = 12 * q.Years
		}
		deadline, monthMissing = addMonths(q.From, amount)
		if err := c.checkYear(deadline.Year()); err != nil {
			return Result{}, err
		}
	}
	if len(weekend) > 0 {
		res.Steps = append(res.Steps, exclusionStep(ruleWeekend, "el sábado o domingo", "sábados y domingos", weekend))
	}
	if len(holidays) > 0 {
		res.Steps = append(res.Steps, exclusionStep(ruleHoliday, "el festivo declarado", "festivos declarados", holidays))
	}
	if monthMissing {
		res.Steps = append(res.Steps, Step{
			Rule:    ruleMonth,
			Article: articleMonth,
			Text: fmt.Sprintf("El mes de vencimiento no tiene día %d: el plazo expira el último día del mes, el %s (%s).",
				q.From.Day(), deadline.Format(isoDate), articleMonth),
		})
	}
	// Art. 30.4: when the last day is not a working day, the deadline moves
	// to the first working day after it. The walk needs published years too.
	reason, extendTo, extended, err := c.extend(deadline)
	if err != nil {
		return Result{}, err
	}
	if extended {
		res.Steps = append(res.Steps, Step{
			Rule:    ruleExtend,
			Article: articleExtend,
			Text: fmt.Sprintf("El último día %s es inhábil (%s): el plazo se entiende prorrogado al primer día hábil siguiente, el %s (%s).",
				deadline.Format(isoDate), reason, extendTo.Format(isoDate), articleExtend),
		})
		deadline = extendTo
	}
	// S7: the package never assumes August is inhábil. When the computation
	// touches August, the result says its days count as working days.
	if crossesAugust(start, deadline) {
		res.Steps = append(res.Steps, Step{
			Rule:    ruleAugust,
			Article: articleAugust,
			Text: fmt.Sprintf("agosto se cuenta como hábil: ninguna fuente publicada lo declara inhábil para Alicante (%s).",
				articleAugust),
		})
	}
	res.Deadline = deadline
	return res, nil
}

// validate checks the amount and the mode of the query: exactly one
// positive amount, no negatives, a known mode and a mode only with days, so
// an impossible period is a typed error and never a silent pick (S8).
func validate(q Query) error {
	if q.From.IsZero() {
		return errs.New(errs.TypeUsage,
			"Falta la fecha de la notificación o publicación: no hay plazo que computar sin ella.")
	}
	if q.Days < 0 || q.Months < 0 || q.Years < 0 {
		return errs.New(errs.TypeUsage, "La cantidad del plazo no admite números negativos.")
	}
	amounts := 0
	if q.Days > 0 {
		amounts++
	}
	if q.Months > 0 {
		amounts++
	}
	if q.Years > 0 {
		amounts++
	}
	switch {
	case amounts == 0:
		return errs.New(errs.TypeUsage,
			"Falta la cantidad del plazo: indica --days N (hábiles o naturales), --months N o --years N.")
	case amounts > 1:
		return errs.New(errs.TypeUsage,
			"Las cantidades --days, --months y --years son excluyentes: elige una de las tres.")
	}
	switch q.Mode {
	case "":
		return nil
	case ModeBusiness, ModeNatural:
		if q.Days == 0 {
			return errs.New(errs.TypeUsage,
				"El modo del cómputo solo aplica a los plazos por días: un plazo en meses o años no lleva modo.")
		}
		return nil
	default:
		return errs.Newf(errs.TypeUsage, "El modo de cómputo %q no existe: solo hay días hábiles (art. 30.1) y días naturales (art. 30.2).", string(q.Mode))
	}
}

// walkBusiness counts n working days from start: the Saturdays, the Sundays
// and the declared holidays stay out of the count (art. 30.1). Every visited
// day must belong to a published year, so a count that walks outside the
// coverage stops with the honest-range error (S6).
func (c Calendar) walkBusiness(start time.Time, n int) (deadline time.Time, weekend, holidays []string, err error) {
	count := 0
	cur := start
	for {
		if err := c.checkYear(cur.Year()); err != nil {
			return time.Time{}, nil, nil, err
		}
		switch reason := c.inhabilReason(cur); {
		case reason == "sábado" || reason == "domingo":
			weekend = append(weekend, cur.Format(isoDate))
		case reason != "":
			holidays = append(holidays, cur.Format(isoDate))
		default:
			count++
		}
		if count == n {
			return cur, weekend, holidays, nil
		}
		cur = cur.AddDate(0, 0, 1)
	}
}

// extend applies art. 30.4: when the last day of the period is not a working
// day, the deadline moves to the first working day after it. It returns the
// reason the original day was inhábil, the extended day and whether the
// extension was needed. Every day of the walk must belong to a published
// year (S6).
func (c Calendar) extend(final time.Time) (reason string, extendedTo time.Time, wasExtended bool, err error) {
	if err := c.checkYear(final.Year()); err != nil {
		return "", time.Time{}, false, err
	}
	reason = c.inhabilReason(final)
	if reason == "" {
		return "", final, false, nil
	}
	cur := final.AddDate(0, 0, 1)
	for {
		if err := c.checkYear(cur.Year()); err != nil {
			return "", time.Time{}, false, err
		}
		if c.inhabilReason(cur) == "" {
			return reason, cur, true, nil
		}
		cur = cur.AddDate(0, 0, 1)
	}
}

// inhabilReason says why a day is a non-working day of the calendar: the
// weekend rule the Sede page itself states, or a listed holiday. An empty
// string means the day is hábil.
func (c Calendar) inhabilReason(t time.Time) string {
	switch t.Weekday() {
	case time.Saturday:
		return "sábado"
	case time.Sunday:
		return "domingo"
	}
	if c.Holidays[t.Format(isoDate)] {
		return "festivo declarado"
	}
	return ""
}

// checkYear is the honest-range guard of S6: a date of a year the calendar
// does not publish is never computed. The typed error names the year and
// the coverage, the same answer the `holidays` command gives.
func (c Calendar) checkYear(year int) error {
	if c.hasYear(year) {
		return nil
	}
	e := errs.Newf(errs.TypeNotFound,
		"El calendario de días inhábiles publicado no incluye el año %d: %s. No se puede computar el plazo con él.",
		year, coveragePhrase(c.Years))
	e.Detail = fmt.Sprintf("años publicados por sedeelectronica.alicante.es/inhabiles.php: %v", c.Years)
	return e
}

// hasYear reports whether the published calendar covers that year.
func (c Calendar) hasYear(year int) bool {
	for _, y := range c.Years {
		if y == year {
			return true
		}
	}
	return false
}

// coveragePhrase names the published years: one year, or the explicit list.
// A range «de X a Y» would lie when the list has gaps, so several years
// always travel as a list, the way `holidays` states them.
func coveragePhrase(years []int) string {
	if len(years) == 1 {
		return fmt.Sprintf("solo tiene publicado el calendario de %d", years[0])
	}
	parts := make([]string, 0, len(years))
	for _, y := range years {
		parts = append(parts, fmt.Sprintf("%d", y))
	}
	return "los calendarios publicados son los de " + strings.Join(parts, ", ")
}

// exclusionStep builds the step of one exclusion family (art. 30.1), with
// the singular and the plural sentence of the days it excluded.
func exclusionStep(rule, singular, plural string, days []string) Step {
	text := fmt.Sprintf("Se excluyen del cómputo los %s %s (%s).", plural, strings.Join(days, ", "), articleExclusion)
	if len(days) == 1 {
		text = fmt.Sprintf("Se excluye del cómputo %s %s (%s).", singular, days[0], articleExclusion)
	}
	return Step{Rule: rule, Article: articleExclusion, Text: text}
}

// addMonths moves from n calendar months ahead. When the target month has
// no day with the same number, the period expires on the last day of that
// month (art. 30.3); the second return says whether that rule acted.
func addMonths(from time.Time, n int) (time.Time, bool) {
	y, m, _ := from.Date()
	lastDay := time.Date(y, m+time.Month(n)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	day := from.Day()
	missing := day > lastDay
	if missing {
		day = lastDay
	}
	return time.Date(y, m+time.Month(n), day, 0, 0, 0, 0, time.UTC), missing
}

// crossesAugust reports whether the window [start, end] touches August, so
// the answer can state that its days count as working days (S7).
func crossesAugust(start, end time.Time) bool {
	for cur := start; !cur.After(end); cur = cur.AddDate(0, 0, 1) {
		if cur.Month() == time.August {
			return true
		}
	}
	return false
}
