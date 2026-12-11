package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/deadline"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/sede"
)

// The tests of PLZ-01 reuse the sede stub of holidays_test.go: the calendar
// of the capture year (2026) plus 2028, with the honest gap of 2027.

func deadlineNow() time.Time {
	return time.Date(2026, 12, 10, 12, 50, 3, 0, time.FixedZone("CET", 3600))
}

// TestDeadlineComputesWithTheSedeCalendar: the use case asks the sede source
// for the calendar, hands it to the pure package as data and answers the
// deadline with its steps and the meta block of the fetch (P-05, P-08).
func TestDeadlineComputesWithTheSedeCalendar(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	a := newSedeStubApp(t, s, deadlineNow())
	from, _ := model.ParseDate("2026-01-01")
	res, err := a.Deadline(context.Background(), DeadlineQuery{From: from, Days: 3})
	if err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	// 2026-01-02 counts, the weekend is excluded, REYES (2026-01-06) too:
	// the third hábil is Wednesday 2026-01-07.
	if res.Deadline.String() != "2026-01-07" {
		t.Errorf("deadline %s, want 2026-01-07", res.Deadline.String())
	}
	if res.Start.String() != "2026-01-02" {
		t.Errorf("start %s, want 2026-01-02 (art. 30.3)", res.Start.String())
	}
	if res.Mode != "business" {
		t.Errorf("mode %q, want business (days are hábiles unless the law says otherwise, art. 30.1)", res.Mode)
	}
	if len(res.Steps) == 0 {
		t.Fatal("the answer carries no steps")
	}
	if res.Meta.Source != sede.SourceID {
		t.Errorf("meta source %q, want %q", res.Meta.Source, sede.SourceID)
	}
	if res.Meta.SourceURL != sede.InhabilesURL {
		t.Errorf("meta source_url %q, want %q", res.Meta.SourceURL, sede.InhabilesURL)
	}
	if res.Meta.Notice == nil || *res.Meta.Notice != "años publicados: 2026, 2028" {
		t.Errorf("meta notice %v, want the published years", res.Meta.Notice)
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 60 {
		t.Errorf("meta age %v, want 60", res.Meta.AgeSeconds)
	}
}

// TestDeadlineNaturalModeIsExplicit: --natural reaches the engine as the
// explicit mode of the query (art. 30.2); five naturales from 2026-01-01 end
// on REYES, so art. 30.4 extends the deadline to 2026-01-07.
func TestDeadlineNaturalModeIsExplicit(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	a := newSedeStubApp(t, s, deadlineNow())
	from, _ := model.ParseDate("2026-01-01")
	res, err := a.Deadline(context.Background(), DeadlineQuery{From: from, Days: 5, Mode: deadline.ModeNatural})
	if err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	if res.Deadline.String() != "2026-01-07" {
		t.Errorf("deadline %s, want 2026-01-07", res.Deadline.String())
	}
	if res.Mode != "natural" {
		t.Errorf("mode %q, want natural", res.Mode)
	}
}

// TestDeadlineMonthsReportTheMonthsMode: a months period reports itself as
// months, not as a day mode.
func TestDeadlineMonthsReportTheMonthsMode(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	a := newSedeStubApp(t, s, deadlineNow())
	from, _ := model.ParseDate("2026-01-15")
	res, err := a.Deadline(context.Background(), DeadlineQuery{From: from, Months: 1})
	if err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	if res.Mode != "months" {
		t.Errorf("mode %q, want months", res.Mode)
	}
	if res.Deadline.String() != "2026-02-16" {
		t.Errorf("deadline %s, want 2026-02-16 (Sunday, prórroga art. 30.4)", res.Deadline.String())
	}
}

// TestDeadlineViewIsTheOwnShapeOfTheRow: the JSON view of the answer is the
// row's own shape, defined here, not a change of internal/model (PLZ-01
// rules): from, mode, amounts, start, deadline and the steps.
func TestDeadlineViewIsTheOwnShapeOfTheRow(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	a := newSedeStubApp(t, s, deadlineNow())
	from, _ := model.ParseDate("2026-01-01")
	res, err := a.Deadline(context.Background(), DeadlineQuery{From: from, Days: 3})
	if err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	view := res.View()
	if view.From != "2026-01-01" || view.Start != "2026-01-02" || view.Deadline != "2026-01-07" {
		t.Errorf("view dates %q %q %q, want 2026-01-01 2026-01-02 2026-01-07", view.From, view.Start, view.Deadline)
	}
	if view.Mode != "business" || view.Days != 3 || view.Months != 0 || view.Years != 0 {
		t.Errorf("view amounts %+v, want 3 days in business mode", view)
	}
	if len(view.Steps) == 0 {
		t.Error("the view carries no steps")
	}
	for _, step := range view.Steps {
		if step.Rule == "" || step.Article == "" || step.Text == "" {
			t.Errorf("incomplete step %+v", step)
		}
	}
}

// TestDeadlineUnpublishedYearIsTheHonestRangeError: a --from of a year the
// Sede does not publish never gets computed; the typed not_found error names
// the year and the coverage (S6, S8), the same answer `holidays` gives.
func TestDeadlineUnpublishedYearIsTheHonestRangeError(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	a := newSedeStubApp(t, s, deadlineNow())
	from, _ := model.ParseDate("2027-01-01")
	_, err := a.Deadline(context.Background(), DeadlineQuery{From: from, Days: 3})
	assertNoCalendarError(t, err, 2027)
}

// TestDeadlineDeadlineBeyondCoverageIsTheSameError: a deadline that walks
// into a year without calendar stops with the same honest answer.
func TestDeadlineDeadlineBeyondCoverageIsTheSameError(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	a := newSedeStubApp(t, s, deadlineNow())
	from, _ := model.ParseDate("2026-12-28")
	_, err := a.Deadline(context.Background(), DeadlineQuery{From: from, Days: 5, Mode: deadline.ModeNatural})
	assertNoCalendarError(t, err, 2027)
}

// TestDeadlinePolicyFlagsReachTheSource: --refresh and --offline travel to
// the fetch layer (§5.2).
func TestDeadlinePolicyFlagsReachTheSource(t *testing.T) {
	s := &sedeStubSource{calendar: sampleCalendar()}
	a := newSedeStubApp(t, s, deadlineNow())
	from, _ := model.ParseDate("2026-01-01")
	if _, err := a.Deadline(context.Background(), DeadlineQuery{From: from, Days: 3, Refresh: true, Offline: true}); err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	if !s.got.Refresh || !s.got.Offline {
		t.Errorf("query %v did not carry --refresh and --offline", s.got)
	}
}

// TestDeadlineFetchFailureIsTyped: a source failure comes back as the typed
// error of the source, not as an invented message.
func TestDeadlineFetchFailureIsTyped(t *testing.T) {
	s := &sedeStubSource{err: errs.New(errs.TypeNetwork, "No hay conexión con la Sede Electrónica ahora mismo.")}
	a := newSedeStubApp(t, s, deadlineNow())
	from, _ := model.ParseDate("2026-01-01")
	_, err := a.Deadline(context.Background(), DeadlineQuery{From: from, Days: 3})
	var e *errs.Error
	if !errorsAs(err, &e) {
		t.Fatalf("%v is not a typed error", err)
	}
	if e.Type != errs.TypeNetwork {
		t.Errorf("error type %q, want network", e.Type)
	}
	if !strings.Contains(e.Message, "Sede") {
		t.Errorf("message %q does not name the source", e.Message)
	}
}

// errorsAs keeps the test small.
func errorsAs(err error, target **errs.Error) bool {
	e, ok := err.(*errs.Error)
	if ok {
		*target = e
	}
	return ok
}
