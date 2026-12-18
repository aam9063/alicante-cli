package deadline

import (
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// The tests of PLZ-01 build their calendar as plain data (S4): no network,
// no clock and no os cross this package. The holidays mirror the committed
// capture of /inhabiles.php (SEDE-02) so the dates match what the Sede
// publishes for 2026.

func d(y int, m time.Month, day int) time.Time {
	return time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
}

func iso(t time.Time) string { return t.Format("2006-01-02") }

// cal2026 mirrors the capture year: Saturdays, Sundays, AÑO NUEVO, REYES,
// SAN JOSÉ, ASUNCIÓN and NAVIDAD.
func cal2026() Calendar {
	return Calendar{
		Years: []int{2026},
		Holidays: map[string]bool{
			"2026-01-01": true,
			"2026-01-06": true,
			"2026-03-19": true,
			"2026-08-15": true,
			"2026-12-25": true,
		},
	}
}

// calThreeYears covers 2026-2028 with no listed holidays, so months and
// years computations can land outside the capture year.
func calThreeYears() Calendar {
	return Calendar{Years: []int{2026, 2027, 2028}, Holidays: map[string]bool{}}
}

// stepOf returns the first step with that rule, or nil.
func stepOf(res Result, rule string) *Step {
	for i := range res.Steps {
		if res.Steps[i].Rule == rule {
			return &res.Steps[i]
		}
	}
	return nil
}

// stepIndex returns the position of the first step with that rule, or -1.
func stepIndex(res Result, rule string) int {
	for i := range res.Steps {
		if res.Steps[i].Rule == rule {
			return i
		}
	}
	return -1
}

// TestBusinessDaysSkipTheWeekend: three hábiles from Thursday 2026-01-14
// start on Friday 2026-01-15 and land on Monday 2026-01-19, because the
// Saturday and the Sunday in between are excluded from the count (art. 30.1).
func TestBusinessDaysSkipTheWeekend(t *testing.T) {
	res, err := cal2026().Compute(Query{From: d(2026, time.January, 14), Days: 3})
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got := iso(res.Start); got != "2026-01-15" {
		t.Errorf("start %s, want 2026-01-15 (the day after the notification, art. 30.3)", got)
	}
	if got := iso(res.Deadline); got != "2026-01-19" {
		t.Errorf("deadline %s, want 2026-01-19 (three hábiles, weekend excluded)", got)
	}
	step := stepOf(res, "exclusion_fin_semana")
	if step == nil {
		t.Fatal("the weekend exclusion has no step (art. 30.1)")
	}
	for _, want := range []string{"2026-01-17", "2026-01-18"} {
		if !strings.Contains(step.Text, want) {
			t.Errorf("the weekend step %q does not name %s", step.Text, want)
		}
	}
	if stepOf(res, "exclusion_festivo") != nil {
		t.Error("the window lists no holiday, so there must be no festivo step")
	}
}

// TestBusinessDaysSkipTheDeclaredHoliday: from Monday 2026-01-05, two
// hábiles start on Tuesday 2026-01-06, which the Sede lists as REYES, so
// they land on Thursday 2026-01-08 and the festivo has its own step.
func TestBusinessDaysSkipTheDeclaredHoliday(t *testing.T) {
	res, err := cal2026().Compute(Query{From: d(2026, time.January, 5), Days: 2})
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got := iso(res.Deadline); got != "2026-01-08" {
		t.Errorf("deadline %s, want 2026-01-08 (REYES excluded, art. 30.1)", got)
	}
	step := stepOf(res, "exclusion_festivo")
	if step == nil {
		t.Fatal("the declared holiday has no exclusion step")
	}
	if !strings.Contains(step.Text, "2026-01-06") {
		t.Errorf("the festivo step %q does not name 2026-01-06 (REYES)", step.Text)
	}
	if stepOf(res, "exclusion_fin_semana") != nil {
		t.Error("the window crosses no weekend, so there must be no weekend step")
	}
}

// TestNaturalModeIsCountedExplicitly: in natural mode every calendar day
// counts, weekends included; three naturales from Monday 2026-01-05 land on
// Thursday 2026-01-08 with no exclusion steps at all.
func TestNaturalModeCountsEveryDay(t *testing.T) {
	res, err := cal2026().Compute(Query{From: d(2026, time.January, 5), Days: 3, Mode: ModeNatural})
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got := iso(res.Deadline); got != "2026-01-08" {
		t.Errorf("deadline %s, want 2026-01-08 (three naturales counting the weekend)", got)
	}
	if stepOf(res, "exclusion_fin_semana") != nil || stepOf(res, "exclusion_festivo") != nil {
		t.Error("natural mode excludes no day, so it carries no exclusion steps")
	}
}

// TestNaturalLastDayIsProrrogated: five naturales from Thursday 2026-01-01
// end on Tuesday 2026-01-06, the REYES holiday; art. 30.4 extends the
// deadline to the first working day after it, Wednesday 2026-01-07.
func TestNaturalLastDayIsProrrogated(t *testing.T) {
	res, err := cal2026().Compute(Query{From: d(2026, time.January, 1), Days: 5, Mode: ModeNatural})
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got := iso(res.Deadline); got != "2026-01-07" {
		t.Errorf("deadline %s, want 2026-01-07 (2026-01-06 is REYES, prórroga art. 30.4)", got)
	}
	step := stepOf(res, "prorroga")
	if step == nil {
		t.Fatal("the inhábil last day has no prórroga step (art. 30.4)")
	}
	if !strings.Contains(step.Text, "2026-01-06") || !strings.Contains(step.Text, "2026-01-07") {
		t.Errorf("the prórroga step %q does not name the inhábil day and the extension", step.Text)
	}
}

// TestMonthDeadlineOnAnInhabilDayIsProrrogated: one month from Thursday
// 2026-01-15 expires on Sunday 2026-02-15; art. 30.4 extends it to Monday
// 2026-02-16.
func TestMonthDeadlineOnAnInhabilDayIsProrrogated(t *testing.T) {
	res, err := cal2026().Compute(Query{From: d(2026, time.January, 15), Months: 1})
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got := iso(res.Deadline); got != "2026-02-16" {
		t.Errorf("deadline %s, want 2026-02-16 (2026-02-15 is a Sunday, prórroga art. 30.4)", got)
	}
	step := stepOf(res, "prorroga")
	if step == nil {
		t.Fatal("the Sunday deadline has no prórroga step")
	}
	if !strings.Contains(step.Text, "domingo") {
		t.Errorf("the prórroga step %q does not say why the day is inhábil", step.Text)
	}
}

// TestMonthWithoutAnEquivalentDayExpiresOnItsLastDay: one month from
// Tuesday 2026-03-31 has no equivalent day in April, so art. 30.3 expires
// the period on the last day of that month, Thursday 2026-04-30.
func TestMonthWithoutAnEquivalentDayExpiresOnItsLastDay(t *testing.T) {
	res, err := cal2026().Compute(Query{From: d(2026, time.March, 31), Months: 1})
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got := iso(res.Deadline); got != "2026-04-30" {
		t.Errorf("deadline %s, want 2026-04-30 (April has no day 31, art. 30.3)", got)
	}
	step := stepOf(res, "mes_sin_dia_equivalente")
	if step == nil {
		t.Fatal("the month without an equivalent day has no step")
	}
	if !strings.Contains(step.Text, "2026-04-30") {
		t.Errorf("the equivalent-day step %q does not name the last day of the month", step.Text)
	}
}

// Test31JanuaryPlusOneMonth: one month from Saturday 2026-01-31 has no
// equivalent day in February, so it expires on 2026-02-28; that day is a
// Saturday, so art. 30.4 extends the deadline to Monday 2026-03-02. Both
// rules must appear, in that order.
func Test31JanuaryPlusOneMonth(t *testing.T) {
	res, err := cal2026().Compute(Query{From: d(2026, time.January, 31), Months: 1})
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got := iso(res.Deadline); got != "2026-03-02" {
		t.Errorf("deadline %s, want 2026-03-02 (no 31 of February, then a Saturday)", got)
	}
	missing := stepOf(res, "mes_sin_dia_equivalente")
	if missing == nil {
		t.Fatal("the no-equivalent-day rule has no step")
	}
	if !strings.Contains(missing.Text, "2026-02-28") {
		t.Errorf("the step %q does not name 2026-02-28", missing.Text)
	}
	prorroga := stepOf(res, "prorroga")
	if prorroga == nil {
		t.Fatal("the Saturday 2026-02-28 has no prórroga step")
	}
	if !strings.Contains(prorroga.Text, "2026-03-02") {
		t.Errorf("the prórroga step %q does not name 2026-03-02", prorroga.Text)
	}
	if stepIndex(res, "mes_sin_dia_equivalente") > stepIndex(res, "prorroga") {
		t.Error("the no-equivalent-day step must come before the prórroga step")
	}
}

// TestOneYearAddsWithNoEquivalentDayStep: one year from Monday 2027-02-15
// expires on Tuesday 2028-02-15, a working day with an equivalent day.
func TestOneYearKeepsTheEquivalentDay(t *testing.T) {
	res, err := calThreeYears().Compute(Query{From: d(2027, time.February, 15), Years: 1})
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got := iso(res.Deadline); got != "2028-02-15" {
		t.Errorf("deadline %s, want 2028-02-15", got)
	}
	if stepOf(res, "mes_sin_dia_equivalente") != nil || stepOf(res, "prorroga") != nil {
		t.Error("a working equivalent day carries no equivalent-day step and no prórroga")
	}
}

// TestLeapFebruaryKeepsDay29: one month from Saturday 2028-01-31 in a leap
// year has its equivalent day, 2028-02-29.
func TestLeapFebruaryKeepsDay29(t *testing.T) {
	res, err := calThreeYears().Compute(Query{From: d(2028, time.January, 31), Months: 1})
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got := iso(res.Deadline); got != "2028-02-29" {
		t.Errorf("deadline %s, want 2028-02-29 (2028 is a leap year)", got)
	}
}

// TestAugustCountsAsHabil: the Sede publishes no declaration of August as a
// non-working month for Alicante, so a computation through August counts
// its days and says so (S7, art. 43.4); a computation that never touches
// August says nothing about it.
func TestAugustCountsAsHabil(t *testing.T) {
	res, err := cal2026().Compute(Query{From: d(2026, time.August, 10), Days: 3})
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got := iso(res.Deadline); got != "2026-08-13" {
		t.Errorf("deadline %s, want 2026-08-13 (August days count as hábiles)", got)
	}
	step := stepOf(res, "agosto")
	if step == nil {
		t.Fatal("a computation through August must say that August counts as hábil (S7)")
	}
	if !strings.Contains(step.Text, "hábil") {
		t.Errorf("the August step %q does not say August counts as hábil", step.Text)
	}

	res, err = cal2026().Compute(Query{From: d(2026, time.January, 14), Days: 3})
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if stepOf(res, "agosto") != nil {
		t.Error("a computation that never touches August must not mention it")
	}
}

// TestFromOutsideThePublishedYearsIsATypedError: a --from of a year the
// calendar does not publish never gets computed; the typed error names the
// year and the coverage, and carries the exit-4 type of the honest range.
func TestFromOutsideThePublishedYearsIsATypedError(t *testing.T) {
	_, err := cal2026().Compute(Query{From: d(2027, time.January, 1), Days: 3})
	assertRangeError(t, err, "2027", []string{"2026"})
	_, err = Calendar{Years: []int{2026, 2028}}.Compute(Query{From: d(2027, time.June, 1), Days: 3})
	assertRangeError(t, err, "2027", []string{"2026", "2028"})
}

// TestDeadlineBeyondThePublishedYearsIsATypedError: a computation that
// walks into a year the calendar does not publish stops with the same
// honest-range error, in business and in natural mode.
func TestDeadlineBeyondThePublishedYearsIsATypedError(t *testing.T) {
	// Five hábiles from 2026-12-24 walk into 2027 through the NAVIDAD and
	// the weekend exclusions.
	_, err := cal2026().Compute(Query{From: d(2026, time.December, 24), Days: 5})
	assertRangeError(t, err, "2027", []string{"2026"})
	// Five naturales from 2026-12-28 end on 2027-01-01.
	_, err = cal2026().Compute(Query{From: d(2026, time.December, 28), Days: 5, Mode: ModeNatural})
	assertRangeError(t, err, "2027", []string{"2026"})
	// The prórroga walk of a months deadline can also cross into a year the
	// calendar does not cover: an expiry on NAVIDAD with the rest of the year
	// declared inhábil walks into 2027.
	cal := Calendar{Years: []int{2026}}
	cal.Holidays = map[string]bool{
		"2026-12-25": true, "2026-12-26": true, "2026-12-27": true,
		"2026-12-28": true, "2026-12-29": true, "2026-12-30": true, "2026-12-31": true,
	}
	_, err = cal.Compute(Query{From: d(2026, time.November, 25), Months: 1})
	assertRangeError(t, err, "2027", []string{"2026"})
}

// TestQueryWithoutAnAmountIsAnError: a period with no amount cannot be
// computed; the typed error says what is missing (S8).
func TestQueryWithoutAnAmountIsAnError(t *testing.T) {
	_, err := cal2026().Compute(Query{From: d(2026, time.January, 1)})
	if !errsIsUsage(err) {
		t.Fatalf("want a typed usage error, got %v", err)
	}
}

// TestQueryWithTwoAmountsIsAnError: days and months at once is not a period
// the law defines; the typed error refuses it instead of picking one.
func TestQueryWithTwoAmountsIsAnError(t *testing.T) {
	_, err := cal2026().Compute(Query{From: d(2026, time.January, 1), Days: 3, Months: 1})
	if !errsIsUsage(err) {
		t.Fatalf("want a typed usage error, got %v", err)
	}
}

// TestQueryWithANegativeAmountIsAnError: a negative amount is not a period.
func TestQueryWithANegativeAmountIsAnError(t *testing.T) {
	for _, q := range []Query{
		{From: d(2026, time.January, 1), Days: -1},
		{From: d(2026, time.January, 1), Months: -1},
		{From: d(2026, time.January, 1), Years: -1},
	} {
		if _, err := cal2026().Compute(q); !errsIsUsage(err) {
			t.Fatalf("query %+v: want a typed usage error, got %v", q, err)
		}
	}
}

// TestQueryWithAnUnknownModeIsAnError: only business and natural exist.
func TestQueryWithAnUnknownModeIsAnError(t *testing.T) {
	_, err := cal2026().Compute(Query{From: d(2026, time.January, 1), Days: 3, Mode: "lunar"})
	if !errsIsUsage(err) {
		t.Fatalf("want a typed usage error, got %v", err)
	}
}

// TestQueryWithAModeButNoDaysIsAnError: the mode options only apply to
// periods counted in days.
func TestQueryWithAModeButNoDaysIsAnError(t *testing.T) {
	_, err := cal2026().Compute(Query{From: d(2026, time.January, 1), Months: 1, Mode: ModeNatural})
	if !errsIsUsage(err) {
		t.Fatalf("want a typed usage error, got %v", err)
	}
}

// TestQueryWithoutAFromIsAnError: no start, no computation (S8).
func TestQueryWithoutAFromIsAnError(t *testing.T) {
	_, err := cal2026().Compute(Query{Days: 3})
	if !errsIsUsage(err) {
		t.Fatalf("want a typed usage error, got %v", err)
	}
}

// TestStepsCiteTheArticleOfTheirRule: every step of every computation in
// this suite names the LPAC article it applies, so the answer can be checked
// against the law (T5, S5).
func TestStepsCiteTheArticleOfTheirRule(t *testing.T) {
	articles := map[string]string{
		"inicio":                  "art. 30.3",
		"exclusion_fin_semana":    "art. 30.1",
		"exclusion_festivo":       "art. 30.1",
		"agosto":                  "art. 43.4",
		"mes_sin_dia_equivalente": "art. 30.3",
		"prorroga":                "art. 30.4",
	}
	computations := []struct {
		name string
		cal  Calendar
		q    Query
	}{
		{"business days over a weekend", cal2026(), Query{From: d(2026, time.January, 14), Days: 3}},
		{"business days over a holiday", cal2026(), Query{From: d(2026, time.January, 5), Days: 2}},
		{"natural days", cal2026(), Query{From: d(2026, time.January, 1), Days: 5, Mode: ModeNatural}},
		{"one month to a Sunday", cal2026(), Query{From: d(2026, time.January, 15), Months: 1}},
		{"31 January plus one month", cal2026(), Query{From: d(2026, time.January, 31), Months: 1}},
		{"March 31 plus one month", cal2026(), Query{From: d(2026, time.March, 31), Months: 1}},
		{"one year", calThreeYears(), Query{From: d(2027, time.February, 15), Years: 1}},
		{"through August", cal2026(), Query{From: d(2026, time.August, 10), Days: 3}},
	}
	for _, tc := range computations {
		res, err := tc.cal.Compute(tc.q)
		if err != nil {
			t.Fatalf("%s: Compute: %v", tc.name, err)
		}
		if len(res.Steps) == 0 {
			t.Fatalf("%s: no steps at all", tc.name)
		}
		for _, step := range res.Steps {
			want, ok := articles[step.Rule]
			if !ok {
				t.Errorf("%s: step rule %q is not in the article table", tc.name, step.Rule)
				continue
			}
			if step.Article != want {
				t.Errorf("%s: step %q cites %q, want %q", tc.name, step.Rule, step.Article, want)
			}
			if step.Text == "" {
				t.Errorf("%s: step %q carries no text", tc.name, step.Rule)
			}
		}
	}
}

// assertRangeError checks the honest-range answer: typed not_found (exit 4),
// naming the year asked for and every published year.
func assertRangeError(t *testing.T, err error, missing string, years []string) {
	t.Helper()
	if err == nil {
		t.Fatalf("want the honest range error for %s, got nil", missing)
	}
	var e *errs.Error
	if !errorsAs(err, &e) {
		t.Fatalf("%v is not a typed error", err)
	}
	if e.Type != errs.TypeNotFound {
		t.Errorf("error type %q, want not_found (exit code 4)", e.Type)
	}
	if !strings.Contains(e.Message, missing) {
		t.Errorf("the message %q does not name the year %s", e.Message, missing)
	}
	for _, y := range years {
		if !strings.Contains(e.Message, y) {
			t.Errorf("the message %q does not name the published year %s", e.Message, y)
		}
	}
	if e.Detail == "" {
		t.Error("the error carries no Detail with the published years")
	}
}

// errorsAs and errsIsUsage keep the tests of the package small.
func errorsAs(err error, target **errs.Error) bool {
	e, ok := err.(*errs.Error)
	if ok {
		*target = e
	}
	return ok
}

func errsIsUsage(err error) bool {
	var e *errs.Error
	if !errorsAs(err, &e) {
		return false
	}
	return e.Type == errs.TypeUsage
}
