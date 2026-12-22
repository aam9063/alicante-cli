package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/boe"
	"github.com/aam9063/alicante-cli/internal/source/dogv"
	"github.com/aam9063/alicante-cli/internal/store"
)

// stubDOGV answers every day with the day the test builds, and counts the
// dates it was asked for, so the tests observe the walk.
type stubDOGV struct {
	day   dogv.Day
	dates []string
	err   error
	// byDate answers a different day per date; a date it does not name falls
	// back to day, so a test can mix published and empty days in one walk.
	byDate map[string]dogv.Day
}

func (s *stubDOGV) Announcements(_ context.Context, date string, _ dogv.Query) (dogv.Day, error) {
	s.dates = append(s.dates, date)
	if s.err != nil {
		return dogv.Day{}, s.err
	}
	if d, ok := s.byDate[date]; ok {
		return d, nil
	}
	return s.day, nil
}

// dogvTestDay builds one DOGV day from the SPIKE-05 captures: the committed
// day of 2026-12-10 (nº 10511) carrying the one announcement of the derived
// fixture (the Patronato Municipal entry with the catalogue's emisor).
func dogvTestDay() dogv.Day {
	retrieved := time.Date(2026, 12, 10, 16, 15, 6, 0, time.UTC)
	return dogv.Day{
		Date:        "2026-12-10",
		Number:      "10511",
		Total:       62,
		RetrievedAt: retrieved,
		Items: []dogv.Announcement{
			{
				ID:     "2026/36524",
				Title:  "ANUNCIO de la convocatoria del proceso selectivo para la provisión en propiedad de una plaza de cocinero o cocinera, del turno de promoción interna, y sistema concurso-oposición, de la oferta pública de empleo del año 2025.",
				Kind:   "A) OFERTAS DE EMPLEO PÚBLICO, OPOSICIONES Y CONCURSOS",
				Issuer: "Ayuntamiento de Alicante",
				URL:    "https://dogv.gva.es/es/resultat-dogv?signatura=2026/36524",
			},
		},
	}
}

// newDOGVTestApp builds an app with the stub DOGV source and a fixed clock
// at the minute after the fetch (P-08).
func newDOGVTestApp(t *testing.T, stub *stubDOGV) *App {
	t.Helper()
	retrieved := time.Date(2026, 12, 10, 16, 15, 6, 0, time.UTC)
	return New("0.1-test", WithDOGVSource(stub), WithClock(func() time.Time { return retrieved.Add(time.Minute) }))
}

// TestBulletinDOGVMapsEntries (PUB-04, T3): the source's announcements map
// onto §4 BulletinEntry with the DOGV stamp: bulletin DOGV, number of the
// day's issue, the date the API stamps, the catalogue's issuer, the
// subsection as kind, the signatura URL and no pdf_url.
func TestBulletinDOGVMapsEntries(t *testing.T) {
	stub := &stubDOGV{day: dogvTestDay()}
	a := newDOGVTestApp(t, stub)
	res, err := a.BulletinDOGV(context.Background(), BulletinQuery{})
	if err != nil {
		t.Fatalf("BulletinDOGV: %v", err)
	}
	if len(res.Entries) != 1 {
		t.Fatalf("entries %+v, want one", res.Entries)
	}
	e := res.Entries[0]
	if e.Bulletin != model.BulletinDOGV {
		t.Errorf("Bulletin %q, want DOGV", e.Bulletin)
	}
	if e.ID != "2026/36524" || e.Source != "EXT-DOGV" {
		t.Errorf("Base %+v, want the DOGV stamp", e.Base)
	}
	if e.SourceURL != "https://dogv.gva.es/dogv-portal/dogv?date=2026-12-10&lang=es" {
		t.Errorf("SourceURL %q, want the day endpoint", e.SourceURL)
	}
	if e.Number == nil || *e.Number != "10511" {
		t.Errorf("Number %+v, want 10511", e.Number)
	}
	if e.Date != (model.NewDate(2026, 12, 10)) {
		t.Errorf("Date %v, want 2026-12-10", e.Date)
	}
	if e.Issuer == nil || *e.Issuer != "Ayuntamiento de Alicante" {
		t.Errorf("Issuer %+v, want the catalogue name", e.Issuer)
	}
	if e.Kind == nil || *e.Kind != "A) OFERTAS DE EMPLEO PÚBLICO, OPOSICIONES Y CONCURSOS" {
		t.Errorf("Kind %+v, want the subsection", e.Kind)
	}
	if e.URL != "https://dogv.gva.es/es/resultat-dogv?signatura=2026/36524" {
		t.Errorf("URL %q, want the signatura page", e.URL)
	}
	if e.PDFURL != nil {
		t.Errorf("PDFURL %+v, want nil: robots.txt forbids /datos/", e.PDFURL)
	}
}

// TestBulletinDOGVMeta (P-05, P-08, S6, P-07): the meta names the DOGV, its
// attribution, and a notice that says the consulted range, the served
// language and the on-the-fly rule.
func TestBulletinDOGVMeta(t *testing.T) {
	stub := &stubDOGV{day: dogvTestDay()}
	a := newDOGVTestApp(t, stub)
	res, err := a.BulletinDOGV(context.Background(), BulletinQuery{})
	if err != nil {
		t.Fatalf("BulletinDOGV: %v", err)
	}
	if res.Meta.Source != "EXT-DOGV" || res.Meta.SourceURL != "https://dogv.gva.es/dogv-portal/dogv" {
		t.Errorf("Meta source %+v, want the DOGV identity", res.Meta)
	}
	if res.Meta.Attribution != "Diari Oficial de la Generalitat Valenciana" {
		t.Errorf("Attribution %q, want the DOGV", res.Meta.Attribution)
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 60 {
		t.Errorf("AgeSeconds %+v, want 60 (P-08)", res.Meta.AgeSeconds)
	}
	notice := ""
	if res.Meta.Notice != nil {
		notice = *res.Meta.Notice
	}
	for _, want := range []string{
		"Se consultó el DOGV del 2026-12-10",
		"edición en castellano (lang=es)",
		"no se traduce ni se fusiona",
		"no se guardan en el equipo",
	} {
		if !strings.Contains(notice, want) {
			t.Errorf("notice %q misses %q", notice, want)
		}
	}
}

// TestBulletinDOGVEmptyDay (S5): a day the Ayuntamiento publishes nothing is
// zero entries with its meta, never an error.
func TestBulletinDOGVEmptyDay(t *testing.T) {
	stub := &stubDOGV{day: dogv.Day{Date: "2026-12-10", Number: "10511", Total: 62,
		RetrievedAt: time.Date(2026, 12, 10, 16, 15, 6, 0, time.UTC)}}
	a := newDOGVTestApp(t, stub)
	res, err := a.BulletinDOGV(context.Background(), BulletinQuery{})
	if err != nil {
		t.Fatalf("BulletinDOGV: %v", err)
	}
	if len(res.Entries) != 0 {
		t.Fatalf("entries %+v, want none", res.Entries)
	}
	if res.Meta.Source != "EXT-DOGV" {
		t.Errorf("meta %+v, want the DOGV meta even when empty", res.Meta)
	}
}

// TestBulletinDOGVRangeWalksTheDays (S8): --since bounds the walk one day at
// a time, the cap keeps the most recent 7 days, and meta.notice says the
// range and the cap.
func TestBulletinDOGVRangeWalksTheDays(t *testing.T) {
	stub := &stubDOGV{day: dogvTestDay()}
	a := newDOGVTestApp(t, stub)
	since := model.NewDate(2026, 12, 1)
	res, err := a.BulletinDOGV(context.Background(), BulletinQuery{Since: &since})
	if err != nil {
		t.Fatalf("BulletinDOGV: %v", err)
	}
	if len(stub.dates) != 7 {
		t.Fatalf("walked days %v, want the capped 7", stub.dates)
	}
	if stub.dates[0] != "2026-12-04" || stub.dates[6] != "2026-12-10" {
		t.Errorf("walked days %v, want 2026-12-04..2026-12-10", stub.dates)
	}
	notice := ""
	if res.Meta.Notice != nil {
		notice = *res.Meta.Notice
	}
	if !strings.Contains(notice, "se acota a 7 días") || !strings.Contains(notice, "del 2026-12-04 al 2026-12-10") {
		t.Errorf("notice %q misses the capped range (S8)", notice)
	}
}

// TestBulletinDOGVNegativeLimitIsUsage: the shared guard of the row.
func TestBulletinDOGVNegativeLimitIsUsage(t *testing.T) {
	stub := &stubDOGV{day: dogvTestDay()}
	a := newDOGVTestApp(t, stub)
	if _, err := a.BulletinDOGV(context.Background(), BulletinQuery{Limit: -1}); err == nil {
		t.Fatal("a negative limit went through")
	}
	if len(stub.dates) != 0 {
		t.Errorf("a rejected query still walked %v days", stub.dates)
	}
}

// TestBulletinDOGVGrepAndLimitReuseTheSharedFilters (§5.2): grep is plain
// text over the title and limit caps the output.
func TestBulletinDOGVGrepAndLimitReuseTheSharedFilters(t *testing.T) {
	stub := &stubDOGV{day: dogvTestDay()}
	a := newDOGVTestApp(t, stub)
	res, err := a.BulletinDOGV(context.Background(), BulletinQuery{Grep: "cocinero"})
	if err != nil {
		t.Fatalf("grep: %v", err)
	}
	if len(res.Entries) != 1 {
		t.Fatalf("grep hit %d entries, want 1", len(res.Entries))
	}
	res, err = a.BulletinDOGV(context.Background(), BulletinQuery{Grep: "ESTO-NO-ESTA"})
	if err != nil {
		t.Fatalf("grep without hits: %v", err)
	}
	if len(res.Entries) != 0 {
		t.Fatalf("grep without hits answered %d entries", len(res.Entries))
	}
}

// TestBulletinDOGVSkipsDaysWithoutPublication pins PUB-06 through the use
// case: a day the DOGV does not publish (the API answers an empty document)
// contributes no entries, does not fail the walk, and the answer says how many
// days had no number — it never reads as a changed source.
func TestBulletinDOGVSkipsDaysWithoutPublication(t *testing.T) {
	published := dogvTestDay()
	stub := &stubDOGV{
		day: published,
		byDate: map[string]dogv.Day{
			"2026-12-11": published,
			"2026-12-12": {NoPublication: true},
			"2026-12-13": published,
		},
	}
	clock := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	a := New("0.1-test", WithDOGVSource(stub), WithClock(func() time.Time { return clock }))
	since := model.NewDate(2026, 12, 11)
	res, err := a.BulletinDOGV(context.Background(), BulletinQuery{Since: &since})
	if err != nil {
		t.Fatalf("BulletinDOGV over a range with an empty day: %v", err)
	}
	if len(res.Entries) != 2 {
		t.Errorf("entries = %d, want the two published days", len(res.Entries))
	}
	if res.Meta.Notice == nil {
		t.Fatal("the answer carries no notice")
	}
	if !strings.Contains(*res.Meta.Notice, "no publicó número en 1 de esos días") {
		t.Errorf("notice %q does not say the day without publication", *res.Meta.Notice)
	}
	if len(stub.dates) != 3 {
		t.Errorf("walked %d days, want the three of the range", len(stub.dates))
	}
}

// stubBOE answers one BOE day per date; a date it does not name is a day
// without sumario, and the dates it was asked for show the walk.
type stubBOE struct {
	byDate map[string]boe.Day
	dates  []string
}

func (s *stubBOE) Announcements(_ context.Context, date string, _ boe.Query) (boe.Day, error) {
	s.dates = append(s.dates, date)
	if d, ok := s.byDate[date]; ok {
		return d, nil
	}
	return boe.Day{Date: date, NoPublication: true, RetrievedAt: time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC)}, nil
}

// TestBulletinBOESkipsDaysWithoutSumario pins PUB-07 through the use case: a
// Sunday inside the range contributes no entries, keeps the ones of the other
// days, and the notice names it.
func TestBulletinBOESkipsDaysWithoutSumario(t *testing.T) {
	published := func(date, id string) boe.Day {
		return boe.Day{
			Date:        date,
			RetrievedAt: time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC),
			Items:       []boe.Announcement{{ID: id, Title: "Resolución del Ayuntamiento de Alicante/Alacant."}},
		}
	}
	stub := &stubBOE{byDate: map[string]boe.Day{
		"20261219": published("20261219", "BOE-A-2026-1"),
		"20261221": published("20261221", "BOE-A-2026-2"),
	}}
	clock := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	a := New("0.1-test", WithBOESource(stub), WithClock(func() time.Time { return clock }))
	since := model.NewDate(2026, 12, 19)
	res, err := a.BulletinBOE(context.Background(), BulletinQuery{Since: &since})
	if err != nil {
		t.Fatalf("BulletinBOE over a range with a Sunday: %v", err)
	}
	if len(res.Entries) != 2 || res.Entries[0].ID != "BOE-A-2026-1" || res.Entries[1].ID != "BOE-A-2026-2" {
		t.Errorf("entries = %+v, want the two published days", res.Entries)
	}
	if len(stub.dates) != 3 {
		t.Errorf("walked %v, want the three days of the range", stub.dates)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "El BOE no tiene sumario del 2026-12-20:") {
		t.Errorf("notice %v does not name the day without sumario", res.Meta.Notice)
	}
}

// TestBulletinBOETodayWithoutSumario: without --since, a day without BOE is
// an empty answer with its real freshness, and several missing days are all
// named.
func TestBulletinBOETodayWithoutSumario(t *testing.T) {
	stub := &stubBOE{}
	clock := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	a := New("0.1-test", WithBOESource(stub), WithClock(func() time.Time { return clock }))
	res, err := a.BulletinBOE(context.Background(), BulletinQuery{})
	if err != nil {
		t.Fatalf("BulletinBOE on a day without BOE: %v", err)
	}
	if res.Entries == nil || len(res.Entries) != 0 {
		t.Errorf("entries = %#v, want an empty list", res.Entries)
	}
	if res.Meta.RetrievedAt != "2026-12-21T08:00:00Z" || res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 3600 {
		t.Errorf("freshness = %s, %v; want the stamp of the fetch", res.Meta.RetrievedAt, res.Meta.AgeSeconds)
	}
	since := model.NewDate(2026, 12, 20)
	res, err = a.BulletinBOE(context.Background(), BulletinQuery{Since: &since})
	if err != nil {
		t.Fatalf("BulletinBOE over two days without BOE: %v", err)
	}
	if !strings.Contains(*res.Meta.Notice, "El BOE no tiene sumario de estos días: 2026-12-20, 2026-12-21.") {
		t.Errorf("notice %q does not name both days", *res.Meta.Notice)
	}
}

// TestBulletinBOPReadsTheIndex pins the BOP row: it serves the references the
// Ayuntamiento publishes in its normativa index —number and date of each norm—
// newest first, leaves out the norms without a BOP reference, and its notice
// says the BOP itself is not listed (PUB-02 S2-S6).
func TestBulletinBOPReadsTheIndex(t *testing.T) {
	index := newFakeRegsIndex()
	index.listed = []store.RegulationRow{
		{ID: "normativa-1", Title: "Impuesto sobre bienes inmuebles", Kind: "ordenanza_fiscal", BulletinName: "BOP", BulletinNumber: "227", BulletinDate: "2026-11-27", Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa/ibi", RetrievedAt: "2026-12-12T10:00:00+01:00"},
		{ID: "normativa-2", Title: "Sin referencia de boletín", Kind: "ordenanza", Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa/x", RetrievedAt: "2026-12-12T10:00:00+01:00"},
		{ID: "normativa-3", Title: "Ordenanza del año pasado", Kind: "ordenanza", BulletinName: "BOP", BulletinNumber: "250", BulletinDate: "2025-12-31", Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa/y", RetrievedAt: "2026-12-12T10:00:00+01:00"},
		{ID: "normativa-4", Title: "Sin número de boletín", Kind: "ordenanza", BulletinName: "BOP", BulletinDate: "2026-10-01", Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa/z", RetrievedAt: "2026-12-12T10:00:00+01:00"},
	}
	a := New("0.1-test", WithClock(func() time.Time { return time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC) }))
	a.regsIndex = index

	res, err := a.BulletinBOP(context.Background(), BulletinQuery{})
	if err != nil {
		t.Fatalf("BulletinBOP: %v", err)
	}
	if len(res.Entries) != 2 {
		t.Fatalf("entries = %d, want the two norms with a BOP number and date (the one without number stays out, S6)", len(res.Entries))
	}
	if res.Entries[0].Title != "Impuesto sobre bienes inmuebles" {
		t.Errorf("first entry = %q, want the newest bulletin", res.Entries[0].Title)
	}
	if res.Entries[0].Bulletin != model.BulletinBOP {
		t.Errorf("bulletin = %q, want BOP", res.Entries[0].Bulletin)
	}
	if res.Entries[0].Number == nil || *res.Entries[0].Number != "227" {
		t.Errorf("number = %v, want 227", res.Entries[0].Number)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "no se lista en origen") {
		t.Errorf("notice = %v, want the honest reason", res.Meta.Notice)
	}
	// --since cuts by the bulletin date.
	since := model.NewDate(2026, 1, 1)
	res, err = a.BulletinBOP(context.Background(), BulletinQuery{Since: &since})
	if err != nil {
		t.Fatalf("BulletinBOP with --since: %v", err)
	}
	if len(res.Entries) != 1 {
		t.Errorf("entries with --since = %d, want only the 2026 one", len(res.Entries))
	}
}

// TestBulletinBOPHonoursTheFilters pins --grep and --limit on the BOP row, and
// that --offline is served from the index — the promises S5 makes and that the
// command cannot keep from the network (PUB-02, JD-A-010).
func TestBulletinBOPHonoursTheFilters(t *testing.T) {
	index := newFakeRegsIndex()
	index.listed = []store.RegulationRow{
		{ID: "normativa-1", Title: "Impuesto sobre bienes inmuebles", Kind: "ordenanza_fiscal", BulletinName: "BOP", BulletinNumber: "227", BulletinDate: "2026-11-27", Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa/ibi", RetrievedAt: "2026-12-12T10:00:00+01:00"},
		{ID: "normativa-2", Title: "Ordenanza de convivencia", Kind: "ordenanza", BulletinName: "BOP", BulletinNumber: "210", BulletinDate: "2026-10-01", Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa/conv", RetrievedAt: "2026-12-12T10:00:00+01:00"},
	}
	a := New("0.1-test", WithClock(func() time.Time { return time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC) }))
	a.regsIndex = index

	res, err := a.BulletinBOP(context.Background(), BulletinQuery{Grep: "convivencia"})
	if err != nil {
		t.Fatalf("BulletinBOP with --grep: %v", err)
	}
	if len(res.Entries) != 1 || res.Entries[0].Title != "Ordenanza de convivencia" {
		t.Errorf("grep entries = %+v, want only the convivencia norm", res.Entries)
	}
	res, err = a.BulletinBOP(context.Background(), BulletinQuery{Limit: 1})
	if err != nil {
		t.Fatalf("BulletinBOP with --limit: %v", err)
	}
	if len(res.Entries) != 1 {
		t.Errorf("limit entries = %d, want 1", len(res.Entries))
	}
	res, err = a.BulletinBOP(context.Background(), BulletinQuery{Offline: true})
	if err != nil {
		t.Fatalf("BulletinBOP --offline from the index: %v", err)
	}
	if len(res.Entries) != 2 {
		t.Errorf("offline entries = %d, want the two of the index", len(res.Entries))
	}
	future := model.NewDate(2030, 1, 1)
	if _, err := a.BulletinBOP(context.Background(), BulletinQuery{Since: &future}); err == nil {
		t.Error("a --since in the future answered with no error, want the usage error the other branches give")
	}
}
