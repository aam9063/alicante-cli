package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/sede"
)

// sedeStubSource is a fixed answer of the inhabiles page, with the facts of
// the committed capture (one year, 2026, and its 14 listed days), so the use
// case tests never touch the network.
type sedeStubSource struct {
	calendar sede.Calendar
	err      error
	got      sede.Query
}

func (s *sedeStubSource) Fetch(_ context.Context, q sede.Query) (sede.Calendar, error) {
	s.got = q
	if s.err != nil {
		return sede.Calendar{}, s.err
	}
	return s.calendar, nil
}

// sampleCalendar mirrors the committed capture plus the multi-year shape
// the page may publish: 2026 whole (the capture year), 2028 with two listed
// days, and a gap (2027) so the honest-range rule has a year the page does
// not publish in the middle of its coverage.
func sampleCalendar() sede.Calendar {
	madrid := time.FixedZone("CET", 3600)
	retrieved := time.Date(2026, 12, 10, 12, 49, 3, 0, madrid)
	sco := func(s model.HolidayScope) *model.HolidayScope { return &s }
	base := func(day model.Date) model.Base {
		return model.Base{
			ID:          "inhabil-" + day.String(),
			Source:      sede.SourceID,
			SourceURL:   sede.InhabilesURL,
			RetrievedAt: retrieved,
		}
	}
	d := func(y int, m time.Month, day int) model.Date { return model.NewDate(y, m, day) }
	return sede.Calendar{
		Holidays: []model.Holiday{
			{Base: base(d(2026, time.January, 1)), Date: d(2026, time.January, 1), Name: "AÑO NUEVO"},
			{Base: base(d(2026, time.January, 6)), Date: d(2026, time.January, 6), Name: "REYES"},
			{Base: base(d(2026, time.March, 19)), Date: d(2026, time.March, 19), Scope: sco(model.ScopeAutonomico), Name: "SAN JOSÉ (Fiesta Comunidad)"},
			{Base: base(d(2026, time.June, 24)), Date: d(2026, time.June, 24), Scope: sco(model.ScopeLocal), Name: "SAN JUAN F. AUTONÓMICA (Fiesta Local)"},
			{Base: base(d(2026, time.December, 25)), Date: d(2026, time.December, 25), Name: "NAVIDAD"},
			{Base: base(d(2028, time.January, 6)), Date: d(2028, time.January, 6), Name: "REYES"},
			{Base: base(d(2028, time.December, 25)), Date: d(2028, time.December, 25), Name: "NAVIDAD"},
		},
		Years:       []int{2026, 2028},
		RetrievedAt: retrieved,
	}
}

// newSedeStubApp builds an app whose sede source is the stub, with a fixed
// clock for the freshness computation (P-08).
func newSedeStubApp(t *testing.T, s *sedeStubSource, now time.Time) *App {
	t.Helper()
	return New("0.1.0",
		WithClock(func() time.Time { return now }),
		WithSedeSource(s),
	)
}

// TestHolidaysReturnsAllWithMeta: the use case hands over the listed days
// and the meta block with source, freshness and cache state (P-05, P-08).
func TestHolidaysReturnsAllWithMeta(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	app := newSedeStubApp(t, s, time.Date(2026, 12, 10, 12, 50, 3, 0, time.FixedZone("CET", 3600)))

	res, err := app.Holidays(context.Background(), HolidaysQuery{})
	if err != nil {
		t.Fatalf("Holidays: %v", err)
	}
	if len(res.Holidays) != 7 {
		t.Fatalf("got %d holidays, want 7 (the stub years)", len(res.Holidays))
	}
	if len(res.Years) != 2 || res.Years[0] != 2026 || res.Years[1] != 2028 {
		t.Errorf("years %v, want [2026 2028]", res.Years)
	}
	if res.Meta.Notice == nil || *res.Meta.Notice != "años publicados: 2026, 2028" {
		t.Errorf("meta notice %v, want the published years the calendar covers", res.Meta.Notice)
	}
	if res.Meta.Source != sede.SourceID {
		t.Errorf("meta source %q, want %q", res.Meta.Source, sede.SourceID)
	}
	if res.Meta.SourceURL != sede.InhabilesURL {
		t.Errorf("meta source_url %q, want %q", res.Meta.SourceURL, sede.InhabilesURL)
	}
	if want := "2026-12-10T12:49:03+01:00"; res.Meta.RetrievedAt != want {
		t.Errorf("meta retrieved_at %q, want %q", res.Meta.RetrievedAt, want)
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 60 {
		t.Errorf("meta age %v, want 60", res.Meta.AgeSeconds)
	}
	if res.Meta.Attribution != "Ayuntamiento de Alicante" {
		t.Errorf("meta attribution %q, want Ayuntamiento de Alicante (P-05)", res.Meta.Attribution)
	}
}

// TestHolidaysStaleFollowsTheCalendar: an answer past its TTL marks the meta
// stale (P-08).
func TestHolidaysStaleFollowsTheCalendar(t *testing.T) {
	cal := sampleCalendar()
	cal.Stale = true
	s := &sedeStubSource{calendar: cal}
	app := newSedeStubApp(t, s, time.Date(2026, 12, 10, 12, 49, 3, 0, time.FixedZone("CET", 3600)))
	res, err := app.Holidays(context.Background(), HolidaysQuery{})
	if err != nil {
		t.Fatalf("Holidays: %v", err)
	}
	if !res.Meta.Stale {
		t.Error("meta stale is false but the calendar was stale")
	}
}

// TestHolidaysPolicyFlagsReachTheSource: --refresh and --offline travel to
// the fetch layer (§5.2).
func TestHolidaysPolicyFlagsReachTheSource(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	app := newSedeStubApp(t, s, time.Date(2026, 12, 10, 12, 49, 3, 0, time.FixedZone("CET", 3600)))
	if _, err := app.Holidays(context.Background(), HolidaysQuery{Refresh: true, Offline: true}); err != nil {
		t.Fatalf("Holidays: %v", err)
	}
	if !s.got.Refresh || !s.got.Offline {
		t.Errorf("query %v did not carry --refresh and --offline", s.got)
	}
}

// TestHolidaysYearFilter: --year keeps only the days of that year; a year
// the calendar does not cover is answered honestly (see the trap test).
func TestHolidaysYearFilter(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	app := newSedeStubApp(t, s, time.Date(2026, 12, 10, 12, 49, 3, 0, time.FixedZone("CET", 3600)))
	res, err := app.Holidays(context.Background(), HolidaysQuery{Year: 2026})
	if err != nil {
		t.Fatalf("--year 2026: %v", err)
	}
	if len(res.Holidays) != 5 {
		t.Errorf("--year 2026 got %d holidays, want 5", len(res.Holidays))
	}
}

// TestHolidaysGrepFiltersByName: --grep is a plain-text contains over the
// name, insensitive to case, never a regex (§5.2).
func TestHolidaysGrepFiltersByName(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	app := newSedeStubApp(t, s, time.Date(2026, 12, 10, 12, 49, 3, 0, time.FixedZone("CET", 3600)))
	res, err := app.Holidays(context.Background(), HolidaysQuery{Grep: "año"})
	if err != nil {
		t.Fatalf("--grep año: %v", err)
	}
	if len(res.Holidays) != 1 || res.Holidays[0].Name != "AÑO NUEVO" {
		t.Errorf("--grep año got %d holidays, want the AÑO NUEVO one", len(res.Holidays))
	}
}

// TestHolidaysYearInTheGapIsNeverAList: a year inside the coverage gap (the
// page publishes 2026 and 2028, not 2027) is answered honestly, and the
// multi-year message names every published year, not a range (L3: a range
// would lie about the gap).
func TestHolidaysYearInTheGapIsNeverAList(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	app := newSedeStubApp(t, s, time.Date(2026, 12, 10, 12, 49, 3, 0, time.FixedZone("CET", 3600)))
	_, err := app.Holidays(context.Background(), HolidaysQuery{Year: 2027})
	assertNoCalendarError(t, err, 2027)
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatal("not a typed error")
	}
	if !strings.Contains(e.Message, "2028") {
		t.Errorf("the multi-year coverage message %q does not name the second published year", e.Message)
	}
}

// TestHolidayUnpublishedYearIsNeverAList is the honest-range rule of T4
// seen from `holidays --year`: asking for a year the page does not publish
// is an error that names the year and the coverage, never an empty list an
// agent could read as "no holidays that year" (L3).
func TestHolidayUnpublishedYearIsNeverAList(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	app := newSedeStubApp(t, s, time.Date(2026, 12, 10, 12, 49, 3, 0, time.FixedZone("CET", 3600)))
	for _, year := range []int{2027, 2025} {
		_, err := app.Holidays(context.Background(), HolidaysQuery{Year: year})
		assertNoCalendarError(t, err, year)
	}
}

// TestHolidayCheckUnpublishedYearNeverSaysHabil is the RED trap of T4: a
// date outside the published years must never come back as «hábil». The
// answer is a typed error that says the calendar of that year is missing and
// up to which year the published calendar reaches (2027 after 2026, and an
// earlier year too).
func TestHolidayCheckUnpublishedYearNeverSaysHabil(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	app := newSedeStubApp(t, s, time.Date(2026, 12, 10, 12, 49, 3, 0, time.FixedZone("CET", 3600)))
	for _, date := range []string{"2027-01-01", "2025-12-25"} {
		d, err := model.ParseDate(date)
		if err != nil {
			t.Fatalf("parsing %s: %v", date, err)
		}
		res, err := app.HolidayCheck(context.Background(), HolidayCheckQuery{Date: d})
		if err == nil {
			t.Fatalf("check %s: got verdict %q with no error: a year without calendar came back as a working day (T4, L3)", date, res.Verdict)
		}
		assertNoCalendarError(t, err, d.Time().Year())
	}
}

// TestHolidayCheckListedDayIsInhabil: a listed day answers inhábil with the
// holiday the page publishes.
func TestHolidayCheckListedDayIsInhabil(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	app := newSedeStubApp(t, s, time.Date(2026, 12, 10, 12, 49, 3, 0, time.FixedZone("CET", 3600)))
	d, _ := model.ParseDate("2026-01-01")
	res, err := app.HolidayCheck(context.Background(), HolidayCheckQuery{Date: d})
	if err != nil {
		t.Fatalf("check 2026-01-01: %v", err)
	}
	if res.Verdict != VerdictInhabil {
		t.Errorf("verdict %q, want inhabil", res.Verdict)
	}
	if res.Holiday == nil || res.Holiday.Name != "AÑO NUEVO" {
		t.Errorf("holiday %v, want the listed AÑO NUEVO", res.Holiday)
	}
	if res.Weekend {
		t.Error("a listed day is not inhábil because of the weekend rule")
	}
	if res.Meta.Source != sede.SourceID {
		t.Errorf("meta source %q, want %q", res.Meta.Source, sede.SourceID)
	}
}

// TestHolidayCheckOrdinaryWeekdayIsHabil: a non-listed weekday of a
// published year answers hábil (2026-01-02 is a Friday).
func TestHolidayCheckOrdinaryWeekdayIsHabil(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	app := newSedeStubApp(t, s, time.Date(2026, 12, 10, 12, 49, 3, 0, time.FixedZone("CET", 3600)))
	d, _ := model.ParseDate("2026-01-02")
	res, err := app.HolidayCheck(context.Background(), HolidayCheckQuery{Date: d})
	if err != nil {
		t.Fatalf("check 2026-01-02: %v", err)
	}
	if res.Verdict != VerdictHabil {
		t.Errorf("verdict %q, want habil", res.Verdict)
	}
	if res.Holiday != nil || res.Weekend {
		t.Errorf("a working Friday carries no holiday and no weekend mark: %v %v", res.Holiday, res.Weekend)
	}
}

// TestHolidayCheckWeekendIsInhabilByThePageRule: the page states that every
// Saturday and Sunday of the year is inhábil, so a non-listed Saturday
// answers inhábil with the weekend mark, never hábil.
func TestHolidayCheckWeekendIsInhabilByThePageRule(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	app := newSedeStubApp(t, s, time.Date(2026, 12, 10, 12, 49, 3, 0, time.FixedZone("CET", 3600)))
	for _, date := range []string{"2026-01-03", "2026-01-04"} {
		d, err := model.ParseDate(date)
		if err != nil {
			t.Fatalf("parsing %s: %v", date, err)
		}
		res, err := app.HolidayCheck(context.Background(), HolidayCheckQuery{Date: d})
		if err != nil {
			t.Fatalf("check %s: %v", date, err)
		}
		if res.Verdict != VerdictInhabil {
			t.Errorf("check %s: verdict %q, want inhabil (the page rule covers it)", date, res.Verdict)
		}
		if !res.Weekend || res.Holiday != nil {
			t.Errorf("check %s: weekend %v holiday %v, want the weekend rule and no listed day", date, res.Weekend, res.Holiday)
		}
	}
}

// assertNoCalendarError checks that err is the typed not_found error of the
// honest range: it names the year asked for and the published coverage.
func assertNoCalendarError(t *testing.T, err error, year int) {
	t.Helper()
	if err == nil {
		t.Fatalf("want the honest no-calendar answer for %d, got nil", year)
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("%v is not a typed error", err)
	}
	if e.Type != errs.TypeNotFound {
		t.Errorf("error type %q, want not_found (exit code 4)", e.Type)
	}
	if !strings.Contains(e.Message, "2026") {
		t.Errorf("the message %q does not say up to which year the calendar reaches", e.Message)
	}
}
