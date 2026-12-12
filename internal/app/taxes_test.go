package app

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/tributos"
)

// tributosStubSource is a fixed answer of the calendar page, with the facts
// of the committed capture (2026-12-12), so the use case tests never touch
// the network.
type tributosStubSource struct {
	calendar tributos.Calendar
	err      error
	got      tributos.Query
}

func (s *tributosStubSource) Fetch(_ context.Context, q tributos.Query) (tributos.Calendar, error) {
	s.got = q
	if s.err != nil {
		return tributos.Calendar{}, s.err
	}
	return s.calendar, nil
}

// sampleTaxCalendar mirrors the committed capture: the seven padrón rows
// plus the six instalments, read on 2026-12-12 with the year stamped.
func sampleTaxCalendar(year int) tributos.Calendar {
	y := strconv.Itoa(year)
	retrieved := time.Date(2026, 12, 12, 9, 0, 46, 0, time.UTC)
	d := func(y int, m time.Month, day int) *model.Date {
		dd := model.NewDate(y, m, day)
		return &dd
	}
	rule := "Cuando coincida el último día del período voluntario o la fecha de cargo del recibo domiciliado con día festivo o inhábil a nivel nacional o de la Comunidad Valenciana, se trasladará al día hábil posterior."
	updated := time.Date(2021, 3, 9, 0, 0, 0, 0, time.FixedZone("CET", 3600))
	return tributos.Calendar{
		Year: year,
		Periods: []tributos.Period{
			{ID: "tributos-padron-de-vados-" + y, Tax: "Padrón de Vados", From: d(year, 3, 1), To: d(year, 4, 30), DirectDebitDate: d(year, 4, 3)},
			{ID: "tributos-padron-de-impuesto-sobre-bienes-inmuebles-urbanos-i-b-i-" + y, Tax: "Padrón de Impuesto sobre Bienes Inmuebles Urbanos (I.B.I.)", From: d(year, 3, 15), To: d(year, 6, 30), DirectDebitDate: d(year, 6, 3)},
			{ID: "tributos-padron-de-impuesto-sobre-bienes-inmuebles-rusticos-" + y, Tax: "Padrón de Impuesto sobre Bienes Inmuebles rústicos", From: d(year, 9, 1), To: d(year, 10, 31), DirectDebitDate: d(year, 10, 3)},
			{ID: "tributos-padron-del-impuesto-de-vehiculos-de-traccion-mecanica-i-v-t-m-" + y, Tax: "Padrón del Impuesto de Vehículos de Tracción Mecánica (I.V.T.M.)", From: d(year, 9, 1), To: d(year, 10, 31), DirectDebitDate: d(year, 10, 3)},
		},
		Rule:        rule,
		UpdatedAt:   &updated,
		RetrievedAt: retrieved,
	}
}

// newTaxesStubApp builds an app whose tributos source is the stub, with a
// fixed clock for the freshness computation (P-08).
func newTaxesStubApp(t *testing.T, s *tributosStubSource, now time.Time) *App {
	t.Helper()
	return New("0.1.0",
		WithClock(func() time.Time { return now }),
		WithTaxesSource(s),
	)
}

// TestTaxesCalendarServesThePublishedPeriods: the use case hands over the
// periods with their dates as the source publishes them, never shifted and
// never computed (S5).
func TestTaxesCalendarServesThePublishedPeriods(t *testing.T) {
	s := &tributosStubSource{calendar: sampleTaxCalendar(2026)}
	app := newTaxesStubApp(t, s, time.Date(2026, 12, 12, 10, 0, 0, 0, time.FixedZone("CET", 3600)))
	res, err := app.TaxesCalendar(context.Background(), TaxesQuery{})
	if err != nil {
		t.Fatalf("TaxesCalendar: %v", err)
	}
	if len(res.Periods) != 4 {
		t.Fatalf("the use case serves %d periods, want the 4 of the sample", len(res.Periods))
	}
	vados := res.Periods[0]
	if vados.ID != "tributos-padron-de-vados-2026" {
		t.Errorf("id %q, want tributos-padron-de-vados-2026", vados.ID)
	}
	if vados.From == nil || vados.From.String() != "2026-03-01" || vados.To == nil || vados.To.String() != "2026-04-30" {
		t.Errorf("the vados period %v..%v is not what the page publishes", vados.From, vados.To)
	}
	if vados.DirectDebitDate == nil || vados.DirectDebitDate.String() != "2026-04-03" {
		t.Errorf("the vados charge date %v is not what the page publishes", vados.DirectDebitDate)
	}
	if vados.RuleNote != nil {
		t.Errorf("rule_note %v is not published per row; the rule travels in meta.notice", vados.RuleNote)
	}
}

// TestTaxesCalendarYearRidesToTheSource: --year reaches the source and the
// source stamps the published day/month with it.
func TestTaxesCalendarYearRidesToTheSource(t *testing.T) {
	s := &tributosStubSource{calendar: sampleTaxCalendar(2029)}
	app := newTaxesStubApp(t, s, time.Date(2026, 12, 12, 10, 0, 0, 0, time.FixedZone("CET", 3600)))
	res, err := app.TaxesCalendar(context.Background(), TaxesQuery{Year: 2029})
	if err != nil {
		t.Fatalf("TaxesCalendar --year 2029: %v", err)
	}
	if res.Periods[0].From == nil || res.Periods[0].From.String() != "2029-03-01" {
		t.Errorf("the served dates do not carry the requested year: %v", res.Periods[0].From)
	}
	if s.got.Year != 2029 {
		t.Errorf("the source received year %d, want 2029", s.got.Year)
	}
}

// TestTaxesCalendarRejectsImplausibleYears: a year that cannot be a
// four-digit year is a usage error (§6.3, exit 2), never a served list.
func TestTaxesCalendarRejectsImplausibleYears(t *testing.T) {
	s := &tributosStubSource{}
	app := newTaxesStubApp(t, s, time.Date(2026, 12, 12, 10, 0, 0, 0, time.FixedZone("CET", 3600)))
	for _, y := range []int{-5, 3000, 12345} {
		_, err := app.TaxesCalendar(context.Background(), TaxesQuery{Year: y})
		if err == nil {
			t.Fatalf("--year %d answered, want usage", y)
		}
		var e *errs.Error
		if !errorsAsApp(err, &e) || e.Type != errs.TypeUsage {
			t.Errorf("--year %d: error = %v, want usage", y, err)
		}
	}
	if s.got != (tributos.Query{}) {
		t.Errorf("the source was consulted with %v, want no consultation", s.got)
	}
}

// TestTaxesCalendarMetaCarriesTheRecurringNotice: the notice names the year
// the dates carry and quotes the published transfer rule as a note; the use
// case never computes or shifts a date (S5).
func TestTaxesCalendarMetaCarriesTheRecurringNotice(t *testing.T) {
	s := &tributosStubSource{calendar: sampleTaxCalendar(2026)}
	app := newTaxesStubApp(t, s, time.Date(2026, 12, 12, 10, 0, 0, 0, time.FixedZone("CET", 3600)))
	res, err := app.TaxesCalendar(context.Background(), TaxesQuery{})
	if err != nil {
		t.Fatalf("TaxesCalendar: %v", err)
	}
	if res.Meta.Source != tributos.SourceID || res.Meta.SourceURL != tributos.CalendarURL {
		t.Errorf("meta names %q at %q, want SRC-TRIB and the calendar URL", res.Meta.Source, res.Meta.SourceURL)
	}
	if res.Meta.Notice == nil {
		t.Fatal("the answer carries no notice")
	}
	if !strings.Contains(*res.Meta.Notice, "año 2026") || !strings.Contains(*res.Meta.Notice, "no computa vencimientos") {
		t.Errorf("the notice %q does not name the stamped year nor the no-computation rule", *res.Meta.Notice)
	}
	if res.Meta.PublishedAt == nil || !strings.HasPrefix(*res.Meta.PublishedAt, "2021-03-09") {
		t.Errorf("published_at %v, want the «Última actualización» stamp of the page", res.Meta.PublishedAt)
	}
	if res.Meta.Attribution != attribution {
		t.Errorf("attribution %q", res.Meta.Attribution)
	}
}

// TestTaxesCalendarGrepAndLimit: --grep filters over the tax name as plain
// text and --limit caps the answer (§5.2).
func TestTaxesCalendarGrepAndLimit(t *testing.T) {
	s := &tributosStubSource{calendar: sampleTaxCalendar(2026)}
	app := newTaxesStubApp(t, s, time.Date(2026, 12, 12, 10, 0, 0, 0, time.FixedZone("CET", 3600)))
	res, err := app.TaxesCalendar(context.Background(), TaxesQuery{Grep: "vados"})
	if err != nil {
		t.Fatalf("TaxesCalendar --grep vados: %v", err)
	}
	if len(res.Periods) != 1 || res.Periods[0].Tax != "Padrón de Vados" {
		t.Errorf("--grep vados serves %d periods, want the vados row", len(res.Periods))
	}
	res, err = app.TaxesCalendar(context.Background(), TaxesQuery{Limit: 2})
	if err != nil {
		t.Fatalf("TaxesCalendar --limit 2: %v", err)
	}
	if len(res.Periods) != 2 {
		t.Errorf("--limit 2 serves %d periods, want 2", len(res.Periods))
	}
	res, err = app.TaxesCalendar(context.Background(), TaxesQuery{Grep: "no-existe"})
	if err != nil {
		t.Fatalf("TaxesCalendar --grep sin resultados: %v", err)
	}
	if len(res.Periods) != 0 {
		t.Errorf("an empty answer after filtering carries %d periods", len(res.Periods))
	}
	if res.Meta.Source != tributos.SourceID {
		t.Errorf("the empty answer lost its meta: %+v", res.Meta)
	}
}

// errorsAsApp unwraps an errs.Error for the assertions above.
func errorsAsApp(err error, target **errs.Error) bool {
	if e, ok := err.(*errs.Error); ok {
		*target = e
		return true
	}
	return false
}
