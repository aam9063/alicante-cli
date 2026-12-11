package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/boe"
)

// boeStub is the fake BOE source the use-case tests wire: it answers one day
// per requested date and records the dates it was asked for.
type boeStub struct {
	dates []string
	days  map[string]boe.Day
	err   error
	stale bool
}

func (s *boeStub) Announcements(_ context.Context, date string, _ boe.Query) (boe.Day, error) {
	if s.err != nil {
		return boe.Day{}, s.err
	}
	s.dates = append(s.dates, date)
	day, ok := s.days[date]
	if !ok {
		// The stub answers every day of the walk: the days the test did not
		// prefill are days without Ayuntamiento announcements (S5).
		return emptyDay(date), nil
	}
	day.Stale = s.stale
	return day, nil
}

// alicanteDay builds one stub day with two Ayuntamiento announcements of the
// capture (SPIKE-05) and the day's total before the emisor filter.
func alicanteDay(date string) boe.Day {
	return boe.Day{
		Date:   date,
		Number: "255",
		Items: []boe.Announcement{
			{
				ID:         "BOE-A-2026-21368",
				Title:      "Resolución de 8 de octubre de 2026, del Ayuntamiento de Alicante/Alacant, referente a la convocatoria para proveer varias plazas.",
				Section:    "II. Autoridades y personal. - B. Oposiciones y concursos",
				Epigraph:   "Personal funcionario y laboral",
				Department: "ADMINISTRACIÓN LOCAL",
				Issuer:     "Ayuntamiento de Alicante/Alacant",
				URL:        "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-21368",
				PDFURL:     "https://www.boe.es/boe/dias/2026/10/14/pdfs/BOE-A-2026-21368.pdf",
			},
			{
				ID:       "BOE-A-2026-21369",
				Title:    "Resolución de 9 de octubre de 2026, del Ayuntamiento de Alicante/Alacant, referente a la convocatoria para proveer una plaza.",
				Section:  "II. Autoridades y personal. - B. Oposiciones y concursos",
				Epigraph: "Personal funcionario y laboral",
				Issuer:   "Ayuntamiento de Alicante/Alacant",
				URL:      "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-21369",
			},
		},
		Total:       128,
		RetrievedAt: time.Date(2026, 12, 10, 9, 12, 3, 0, model.Madrid()),
	}
}

// emptyDay is the day the source serves when the Ayuntamiento publishes
// nothing (S5): the sumario exists, no announcement of the Ayuntamiento in
// it.
func emptyDay(date string) boe.Day {
	return boe.Day{Date: date, Number: "304", Total: 23, RetrievedAt: time.Date(2026, 12, 10, 9, 12, 3, 0, model.Madrid())}
}

// newApp is the test-local name of the composition root, so the stub tests
// read like the cli tests they mirror.
var newApp = func(version string, opts ...Option) *App { return New(version, opts...) }

// withBOEStub wires the stub and a clock fixed at 2026-12-10 (the capture
// day), so the day walk answers the same dates whatever day the suite runs.
func withBOEStub(t *testing.T, stub *boeStub) {
	t.Helper()
	previous := newApp
	fixed := time.Date(2026, 12, 10, 9, 0, 0, 0, model.Madrid())
	newApp = func(version string, opts ...Option) *App {
		all := append([]Option{WithBOESource(stub), WithClock(func() time.Time { return fixed })}, opts...)
		return New(version, all...)
	}
	t.Cleanup(func() { newApp = previous })
}

// TestBulletinBOEMapsTheAnnouncements: each announcement of the source
// becomes a §4 BulletinEntry with the BOE identity, the day's number and the
// date the API stamps (S6).
func TestBulletinBOEMapsTheAnnouncements(t *testing.T) {
	stub := &boeStub{days: map[string]boe.Day{"20261210": alicanteDay("20261210")}}
	withBOEStub(t, stub)
	res, err := newApp("0.1.0").BulletinBOE(context.Background(), BulletinQuery{})
	if err != nil {
		t.Fatalf("BulletinBOE: %v", err)
	}
	if len(res.Entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(res.Entries))
	}
	entry := res.Entries[0]
	if entry.ID != "BOE-A-2026-21368" {
		t.Errorf("id %q, want BOE-A-2026-21368", entry.ID)
	}
	if entry.Source != "EXT-BOE" {
		t.Errorf("source %q, want EXT-BOE", entry.Source)
	}
	if entry.SourceURL != boe.SumarioDayURL("20261210") {
		t.Errorf("source_url %q, want the day endpoint consulted", entry.SourceURL)
	}
	if entry.Bulletin != model.BulletinBOE {
		t.Errorf("bulletin %q, want BOE", entry.Bulletin)
	}
	if entry.Number == nil || *entry.Number != "255" {
		t.Errorf("number %v, want 255", entry.Number)
	}
	if entry.Date.String() != "2026-12-10" {
		t.Errorf("date %q, want 2026-12-10 (the date the API stamps)", entry.Date.String())
	}
	if entry.Issuer == nil || *entry.Issuer != "Ayuntamiento de Alicante/Alacant" {
		t.Errorf("issuer %v, want Ayuntamiento de Alicante/Alacant", entry.Issuer)
	}
	if entry.Kind == nil || *entry.Kind != "II. Autoridades y personal. - B. Oposiciones y concursos · Personal funcionario y laboral" {
		t.Errorf("kind %v, want the section and the epigraph", entry.Kind)
	}
	if entry.PDFURL == nil || *entry.PDFURL != "https://www.boe.es/boe/dias/2026/10/14/pdfs/BOE-A-2026-21368.pdf" {
		t.Errorf("pdf_url %v, want the capture PDF", entry.PDFURL)
	}
	// The second item carries no PDF: the pointer stays explicit null (P-04).
	if res.Entries[1].PDFURL != nil {
		t.Errorf("pdf_url %v of the second entry, want explicit null", res.Entries[1].PDFURL)
	}
	meta := res.Meta
	if meta.Source != "EXT-BOE" || meta.SourceURL != boe.SumarioURL {
		t.Errorf("meta %s/%s, want EXT-BOE over the canonical sumario base", meta.Source, meta.SourceURL)
	}
	if meta.Attribution != "Agencia Estatal Boletín Oficial del Estado" {
		t.Errorf("attribution %q, want the AEBOE (the reuse conditions demand the citation)", meta.Attribution)
	}
	if meta.Notice == nil || !strings.Contains(*meta.Notice, "Fuente de los datos: Agencia Estatal Boletín Oficial del Estado") {
		t.Fatalf("notice %v misses the required citation", meta.Notice)
	}
	if !strings.Contains(*meta.Notice, "no se guardan") {
		t.Errorf("notice %q misses the P-07 sentence", *meta.Notice)
	}
	if !strings.Contains(*meta.Notice, "2026-12-10") {
		t.Errorf("notice %q does not name the consulted day", *meta.Notice)
	}
	if strings.Contains(*meta.Notice, "acota") {
		t.Errorf("notice %q speaks of a cap for a one-day walk", *meta.Notice)
	}
}

// TestBulletinBOEDefaultConsultsToday: without --since the walk asks only
// today's sumario, in Madrid.
func TestBulletinBOEDefaultConsultsToday(t *testing.T) {
	stub := &boeStub{days: map[string]boe.Day{"20261210": emptyDay("20261210")}}
	withBOEStub(t, stub)
	if _, err := newApp("0.1.0").BulletinBOE(context.Background(), BulletinQuery{}); err != nil {
		t.Fatalf("BulletinBOE: %v", err)
	}
	if len(stub.dates) != 1 || stub.dates[0] != "20261210" {
		t.Fatalf("dates %v, want only 20261210", stub.dates)
	}
}

// TestBulletinBOESinceWalksTheRange: --since walks the days from that date
// to today, in order.
func TestBulletinBOESinceWalksTheRange(t *testing.T) {
	stub := &boeStub{days: map[string]boe.Day{
		"20261208": emptyDay("20261208"),
		"20261209": emptyDay("20261209"),
		"20261210": alicanteDay("20261210"),
	}}
	withBOEStub(t, stub)
	since := model.NewDate(2026, 12, 8)
	res, err := newApp("0.1.0").BulletinBOE(context.Background(), BulletinQuery{Since: &since})
	if err != nil {
		t.Fatalf("BulletinBOE: %v", err)
	}
	if len(stub.dates) != 3 || stub.dates[0] != "20261208" || stub.dates[2] != "20261210" {
		t.Fatalf("dates %v, want the ascending range 20261208..20261210", stub.dates)
	}
	if len(res.Entries) != 2 {
		t.Fatalf("entries %d, want the two of the last day", len(res.Entries))
	}
	if !strings.Contains(*res.Meta.Notice, "2026-12-08 al 2026-12-10") {
		t.Errorf("notice %q does not name the consulted range", *res.Meta.Notice)
	}
	if strings.Contains(*res.Meta.Notice, "acota") {
		t.Errorf("notice %q speaks of a cap for an uncapped walk", *res.Meta.Notice)
	}
}

// TestBulletinBOESinceIsCapped (S8): --since over a daily API is bounded, and
// the notice says the range was capped.
func TestBulletinBOESinceIsCapped(t *testing.T) {
	stub := &boeStub{days: map[string]boe.Day{"20261210": emptyDay("20261210")}}
	withBOEStub(t, stub)
	since := model.NewDate(2026, 12, 1)
	if _, err := newApp("0.1.0").BulletinBOE(context.Background(), BulletinQuery{Since: &since}); err != nil {
		t.Fatalf("BulletinBOE: %v", err)
	}
	if len(stub.dates) != 7 {
		t.Fatalf("dates %d, want the capped 7, got %v", len(stub.dates), stub.dates)
	}
	if stub.dates[0] != "20261204" || stub.dates[6] != "20261210" {
		t.Fatalf("the cap kept the wrong end: %v", stub.dates)
	}
}

// TestBulletinBOECappedNotice: the capped walk says so in meta.notice (S8).
func TestBulletinBOECappedNotice(t *testing.T) {
	stub := &boeStub{days: map[string]boe.Day{"20261210": emptyDay("20261210")}}
	withBOEStub(t, stub)
	since := model.NewDate(2026, 12, 1)
	res, err := newApp("0.1.0").BulletinBOE(context.Background(), BulletinQuery{Since: &since})
	if err != nil {
		t.Fatalf("BulletinBOE: %v", err)
	}
	if !strings.Contains(*res.Meta.Notice, "acota") {
		t.Errorf("notice %q does not say the range was capped", *res.Meta.Notice)
	}
	if !strings.Contains(*res.Meta.Notice, "2026-12-04 al 2026-12-10") {
		t.Errorf("notice %q does not name the consulted range", *res.Meta.Notice)
	}
}

// TestBulletinBOESinceInFutureIsUsage: a --since after today can walk no day.
func TestBulletinBOESinceInFutureIsUsage(t *testing.T) {
	stub := &boeStub{days: map[string]boe.Day{}}
	withBOEStub(t, stub)
	since := model.NewDate(2026, 12, 11)
	_, err := newApp("0.1.0").BulletinBOE(context.Background(), BulletinQuery{Since: &since})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want usage", err)
	}
	if len(stub.dates) != 0 {
		t.Errorf("the walk asked %v", stub.dates)
	}
}

// TestBulletinBOEGrepAndLimit: the query filters over the title (plain text,
// case-insensitive) and caps the count (§5.2).
func TestBulletinBOEGrepAndLimit(t *testing.T) {
	stub := &boeStub{days: map[string]boe.Day{"20261210": alicanteDay("20261210")}}
	withBOEStub(t, stub)
	res, err := newApp("0.1.0").BulletinBOE(context.Background(), BulletinQuery{Grep: "UNA PLAZA"})
	if err != nil {
		t.Fatalf("BulletinBOE: %v", err)
	}
	if len(res.Entries) != 1 || res.Entries[0].ID != "BOE-A-2026-21369" {
		t.Fatalf("grep answer %+v, want only BOE-A-2026-21369", res.Entries)
	}
	res, err = newApp("0.1.0").BulletinBOE(context.Background(), BulletinQuery{Limit: 1})
	if err != nil {
		t.Fatalf("BulletinBOE: %v", err)
	}
	if len(res.Entries) != 1 {
		t.Fatalf("limit answer %d entries, want 1", len(res.Entries))
	}
}

// TestBulletinBOENegativeLimitIsUsage.
func TestBulletinBOENegativeLimitIsUsage(t *testing.T) {
	stub := &boeStub{days: map[string]boe.Day{}}
	withBOEStub(t, stub)
	_, err := newApp("0.1.0").BulletinBOE(context.Background(), BulletinQuery{Limit: -1})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want usage", err)
	}
}

// TestBulletinBOEEmptyDayIsSuccess (S5, S11): a day where the Ayuntamiento
// does not appear is an empty list with its meta, never an error.
func TestBulletinBOEEmptyDayIsSuccess(t *testing.T) {
	stub := &boeStub{days: map[string]boe.Day{"20261210": emptyDay("20261210")}}
	withBOEStub(t, stub)
	res, err := newApp("0.1.0").BulletinBOE(context.Background(), BulletinQuery{})
	if err != nil {
		t.Fatalf("BulletinBOE: %v", err)
	}
	if len(res.Entries) != 0 {
		t.Fatalf("entries %d, want none", len(res.Entries))
	}
	if res.Meta.Source != "EXT-BOE" {
		t.Errorf("meta %q, want the source even for the empty answer", res.Meta.Source)
	}
}

// TestBulletinBOEStaleAggregates: one stale day makes the whole answer stale
// (P-08: freshness cannot be made to lie).
func TestBulletinBOEStaleAggregates(t *testing.T) {
	stub := &boeStub{stale: true, days: map[string]boe.Day{"20261210": emptyDay("20261210")}}
	withBOEStub(t, stub)
	res, err := newApp("0.1.0").BulletinBOE(context.Background(), BulletinQuery{})
	if err != nil {
		t.Fatalf("BulletinBOE: %v", err)
	}
	if !res.Meta.Stale {
		t.Error("a stale day did not make the meta stale")
	}
}

// TestBulletinBOEDayFailurePropagates: the typed failure of a day (5, 6 or 7)
// is the failure of the answer (S11), and the entries gathered so far are
// never returned with it.
func TestBulletinBOEDayFailurePropagates(t *testing.T) {
	stub := &boeStub{err: errs.New(errs.TypeUpstreamUnavailable, "El BOE no responde bien ahora mismo.")}
	withBOEStub(t, stub)
	_, err := newApp("0.1.0").BulletinBOE(context.Background(), BulletinQuery{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("error %v, want upstream_unavailable", err)
	}
}

// TestBulletinBOEKeepsNothingOnDisk (S7): the use case writes nothing to the
// local database or any store: after a walk, the lazy handles of the App
// never opened.
func TestBulletinBOEKeepsNothingOnDisk(t *testing.T) {
	stub := &boeStub{days: map[string]boe.Day{"20261210": alicanteDay("20261210")}}
	withBOEStub(t, stub)
	a := newApp("0.1.0")
	if _, err := a.BulletinBOE(context.Background(), BulletinQuery{}); err != nil {
		t.Fatalf("BulletinBOE: %v", err)
	}
	if a.indexDB != nil || a.indexErr != nil {
		t.Error("the walk opened the local norm index")
	}
	if a.jobStoreDB != nil || a.jobStoreErr != nil {
		t.Error("the walk opened the local job store")
	}
	if a.slotsMemo == nil || len(a.slotsMemo) != 0 {
		t.Errorf("the walk wrote slots memory: %v", a.slotsMemo)
	}
}
