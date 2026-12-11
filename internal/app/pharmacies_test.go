package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/farmacias"
)

// errIs reports whether err is a typed error of that type.
func errIs(err error, want errs.Type) bool {
	var e *errs.Error
	return errors.As(err, &e) && e.Type == want
}

// fakeFarmacias is the in-memory PharmaciesSource the freshness and zone
// tests drive: it answers with queued feeds and records every query.
type fakeFarmacias struct {
	feed     farmacias.Roster
	feedErr  error
	zone     farmacias.Zone
	zoneErr  error
	duties   []farmacias.DutyQuery
	resolves []string
}

func (f *fakeFarmacias) Duties(_ context.Context, q farmacias.DutyQuery) (farmacias.Roster, error) {
	f.duties = append(f.duties, q)
	if f.feedErr != nil {
		return farmacias.Roster{}, f.feedErr
	}
	return f.feed, nil
}

func (f *fakeFarmacias) ResolveZone(_ context.Context, zone string, _ farmacias.Query) (farmacias.Zone, error) {
	f.resolves = append(f.resolves, zone)
	if f.zoneErr != nil {
		return farmacias.Zone{}, f.zoneErr
	}
	return f.zone, nil
}

// alicanteZone is the resolved default zone the fake returns.
var alicanteZone = farmacias.Zone{Label: "Alicante/Alacant", Locality: strPtr("13")}

// sampleFeed builds a Feed of the Alicante capture fetched at the given
// instant: two duties with the 09:30 shift of the 11th.
func sampleFeed(retrievedAt time.Time) farmacias.Roster {
	day := model.NewDate(2026, 12, 11)
	return farmacias.Roster{
		QueryDatetime: "2026-12-11 13:49",
		Duties: []model.PharmacyDuty{
			{
				Base: model.Base{
					ID:          "farmacias-2026-12-11-100184",
					Source:      "EXT-FARMA",
					SourceURL:   farmacias.SourceURL,
					RetrievedAt: retrievedAt,
				},
				Date: day,
				From: "09:30",
				To:   "09:30",
				Zone: "Alicante/Alacant",
				Name: "JORNET GARCIA, ISABEL",
			},
			{
				Base: model.Base{
					ID:          "farmacias-2026-12-10-100182",
					Source:      "EXT-FARMA",
					SourceURL:   farmacias.SourceURL,
					RetrievedAt: retrievedAt,
				},
				Date: model.NewDate(2026, 12, 10),
				From: "09:30",
				To:   "09:30",
				Zone: "Alicante/Alacant",
				Name: "RIGUAL BONASTRE, SERGIO",
			},
		},
		RetrievedAt: retrievedAt,
	}
}

// madridNow builds the controlled clock of the tests.
func madridNow(y int, mo time.Month, d, h, mi int) func() time.Time {
	return func() time.Time { return time.Date(y, mo, d, h, mi, 0, 0, model.Madrid()) }
}

// TestPharmaciesDefaultsToNowInAlicante pins the default query: --now with
// no --zone asks for the shift running right now (the 11th at 13:49) in
// Alicante/Alacant, and the meta carries the source of the Colegio.
func TestPharmaciesDefaultsToNowInAlicante(t *testing.T) {
	src := &fakeFarmacias{feed: sampleFeed(time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid())), zone: alicanteZone}
	a := New("0.1.0", WithFarmaciasSource(src), WithClock(madridNow(2026, 12, 11, 13, 49)))

	res, err := a.Pharmacies(context.Background(), PharmaciesQuery{Now: true})
	if err != nil {
		t.Fatalf("Pharmacies: %v", err)
	}
	if len(res.Duties) != 2 {
		t.Fatalf("got %d duties, want the 2 of the sample", len(res.Duties))
	}
	if len(src.duties) != 1 {
		t.Fatalf("got %d duty queries, want 1", len(src.duties))
	}
	q := src.duties[0]
	if q.Date.String() != "2026-12-11" {
		t.Errorf("the default day is %s, want 2026-12-11", q.Date)
	}
	if q.Locality == nil || *q.Locality != "13" {
		t.Errorf("the default locality is %+v, want value 13", q.Locality)
	}
	if res.Meta.Source != "EXT-FARMA" {
		t.Errorf("meta source %q", res.Meta.Source)
	}
	if res.Meta.Stale {
		t.Error("fresh data must not be marked stale")
	}
}

// TestPharmaciesDefaultFlipsAtTheShiftChange is the 09:30 boundary with a
// controlled clock (T5, S4): before 09:30 the shift running is the one that
// started the previous day at 09:30; from 09:30 on, it is the new one.
func TestPharmaciesDefaultFlipsAtTheShiftChange(t *testing.T) {
	src := &fakeFarmacias{feed: sampleFeed(time.Date(2026, 12, 12, 9, 31, 0, 0, model.Madrid())), zone: alicanteZone}
	a := New("0.1.0", WithFarmaciasSource(src), WithClock(madridNow(2026, 12, 12, 9, 29)))
	if _, err := a.Pharmacies(context.Background(), PharmaciesQuery{Now: true}); err != nil {
		t.Fatalf("Pharmacies at 09:29: %v", err)
	}
	if got := src.duties[len(src.duties)-1].Date.String(); got != "2026-12-11" {
		t.Errorf("at 09:29 the running shift is the one of %s, want 2026-12-11", got)
	}

	a2 := New("0.1.0", WithFarmaciasSource(src), WithClock(madridNow(2026, 12, 12, 9, 30)))
	if _, err := a2.Pharmacies(context.Background(), PharmaciesQuery{Now: true}); err != nil {
		t.Fatalf("Pharmacies at 09:30: %v", err)
	}
	if got := src.duties[len(src.duties)-1].Date.String(); got != "2026-12-12" {
		t.Errorf("at 09:30 the running shift is the one of %s, want 2026-12-12", got)
	}

	a3 := New("0.1.0", WithFarmaciasSource(src), WithClock(madridNow(2026, 12, 12, 8, 0)))
	if _, err := a3.Pharmacies(context.Background(), PharmaciesQuery{Now: true}); err != nil {
		t.Fatalf("Pharmacies at 08:00: %v", err)
	}
	if got := src.duties[len(src.duties)-1].Date.String(); got != "2026-12-11" {
		t.Errorf("at 08:00 the running shift is the one of %s, want 2026-12-11", got)
	}
}

// TestPharmaciesExplicitDateAndExclusions pins --date and the exclusive pair
// --now|--date (S2).
func TestPharmaciesExplicitDateAndExclusions(t *testing.T) {
	src := &fakeFarmacias{feed: sampleFeed(time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid())), zone: alicanteZone}
	a := New("0.1.0", WithFarmaciasSource(src), WithClock(madridNow(2026, 12, 11, 13, 49)))

	day, _ := model.ParseDate("2026-12-12")
	if _, err := a.Pharmacies(context.Background(), PharmaciesQuery{Date: &day}); err != nil {
		t.Fatalf("Pharmacies --date: %v", err)
	}
	if got := src.duties[len(src.duties)-1].Date.String(); got != "2026-12-12" {
		t.Errorf("the explicit date is %s, want 2026-12-12", got)
	}

	_, err := a.Pharmacies(context.Background(), PharmaciesQuery{Now: true, Date: &day})
	if !errIs(err, errs.TypeUsage) {
		t.Errorf("--now with --date must be a usage error, got %v", err)
	}
}

// TestPharmaciesZoneGoesToTheQuery pins --zone: the resolved zone names the
// roster (locality or postal code) and every duty carries it.
func TestPharmaciesZoneGoesToTheQuery(t *testing.T) {
	torre := farmacias.Zone{Label: "Torrevieja", Locality: strPtr("58")}
	// The fake answers duties already normalized with the zone the query
	// carried: the use case passes zone.Label into the roster request.
	feed := sampleFeed(time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid()))
	for i := range feed.Duties {
		feed.Duties[i].Zone = "Torrevieja"
	}
	src := &fakeFarmacias{feed: feed, zone: torre}
	a := New("0.1.0", WithFarmaciasSource(src), WithClock(madridNow(2026, 12, 11, 13, 49)))

	res, err := a.Pharmacies(context.Background(), PharmaciesQuery{Now: true, Zone: "Torrevieja"})
	if err != nil {
		t.Fatalf("Pharmacies Torrevieja: %v", err)
	}
	if len(src.resolves) != 1 || src.resolves[0] != "Torrevieja" {
		t.Errorf("the zone asked never reached the resolver: %+v", src.resolves)
	}
	for _, d := range res.Duties {
		if d.Zone != "Torrevieja" {
			t.Errorf("duty zone %q, want Torrevieja", d.Zone)
		}
	}
}

// TestPharmaciesNeverServesDataOlderThanTheShiftChange is the hard rule of
// S4 (AGENTS 5.1): an answer of "las de ahora" built on data fetched before
// the current shift began is never served — the use case degrades to the
// telephone of the Colegio with meta.stale true.
func TestPharmaciesNeverServesDataOlderThanTheShiftChange(t *testing.T) {
	src := &fakeFarmacias{
		// Fetched the evening before: it belongs to the shift that ended at
		// 09:30 of the 11th, not to the one running at 13:49.
		feed: sampleFeed(time.Date(2026, 12, 10, 20, 0, 0, 0, model.Madrid())),
		zone: alicanteZone,
	}
	a := New("0.1.0", WithFarmaciasSource(src), WithClock(madridNow(2026, 12, 11, 13, 49)))

	res, err := a.Pharmacies(context.Background(), PharmaciesQuery{Now: true})
	if err != nil {
		t.Fatalf("a stale cache must degrade, not fail: %v", err)
	}
	if len(res.Duties) != 0 {
		t.Errorf("a roster of another shift must never be served, got %d duties", len(res.Duties))
	}
	if !res.Meta.Stale {
		t.Error("the degraded answer must carry meta.stale true")
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, farmacias.COFPhone) {
		t.Errorf("the degraded answer must name the telephone of the COF (%s), notice %+v",
			farmacias.COFPhone, res.Meta.Notice)
	}
}

// TestPharmaciesNeverServesDataOlderThanSixHours pins the 6 h cap the
// feature map fixes on top of the shift rule: data fetched 7 h ago, even
// inside the current shift, is not fresh.
func TestPharmaciesNeverServesDataOlderThanSixHours(t *testing.T) {
	src := &fakeFarmacias{feed: sampleFeed(time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid())), zone: alicanteZone}
	a := New("0.1.0", WithFarmaciasSource(src), WithClock(madridNow(2026, 12, 11, 20, 49)))
	if _, err := a.Pharmacies(context.Background(), PharmaciesQuery{Now: true}); err != nil {
		t.Fatalf("Pharmacies: %v", err)
	}
	if got := src.duties[len(src.duties)-1].Date.String(); got != "2026-12-11" {
		t.Fatalf("unexpected day %s", got)
	}
	stale := &fakeFarmacias{
		feed: sampleFeed(time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid())),
		zone: alicanteZone,
	}
	a2 := New("0.1.0", WithFarmaciasSource(stale), WithClock(madridNow(2026, 12, 11, 20, 55)))
	res, err := a2.Pharmacies(context.Background(), PharmaciesQuery{Now: true})
	if err != nil {
		t.Fatalf("Pharmacies with 7 h old data: %v", err)
	}
	if len(res.Duties) != 0 || !res.Meta.Stale || res.Meta.Notice == nil ||
		!strings.Contains(*res.Meta.Notice, farmacias.COFPhone) {
		t.Errorf("data older than 6 h must degrade to the COF telephone, got %+v stale=%v notice=%+v",
			res.Duties, res.Meta.Stale, res.Meta.Notice)
	}
}

// TestPharmaciesServesFreshDataAcrossMidnight pins that the window is the
// shift, not the calendar day: data fetched at 03:00 is fresh for the shift
// that started the previous day at 09:30 and still runs at 08:00.
func TestPharmaciesServesFreshDataAcrossMidnight(t *testing.T) {
	src := &fakeFarmacias{feed: sampleFeed(time.Date(2026, 12, 12, 3, 0, 0, 0, model.Madrid())), zone: alicanteZone}
	a := New("0.1.0", WithFarmaciasSource(src), WithClock(madridNow(2026, 12, 12, 8, 0)))

	res, err := a.Pharmacies(context.Background(), PharmaciesQuery{Now: true})
	if err != nil {
		t.Fatalf("Pharmacies: %v", err)
	}
	if len(res.Duties) != 2 {
		t.Errorf("fresh data of the running shift must be served, got %d duties", len(res.Duties))
	}
	if res.Meta.Stale {
		t.Error("fresh data must not be marked stale")
	}
}

// TestPharmaciesDegradesWhenTheSourceFails pins the degradation of S4: a
// network-class failure of the source is answered with the telephone of the
// Colegio and meta.stale true, exit 0 — while a reshaped source (exit 7)
// keeps being an error, because the shape changed.
func TestPharmaciesDegradesWhenTheSourceFails(t *testing.T) {
	networkErr := errs.New(errs.TypeNetwork, "No hay conexión con el Colegio ahora mismo.")
	src := &fakeFarmacias{feedErr: networkErr, zone: alicanteZone}
	a := New("0.1.0", WithFarmaciasSource(src), WithClock(madridNow(2026, 12, 11, 13, 49)))

	res, err := a.Pharmacies(context.Background(), PharmaciesQuery{Now: true})
	if err != nil {
		t.Fatalf("a failed fetch must degrade to the COF telephone, got %v", err)
	}
	if len(res.Duties) != 0 || !res.Meta.Stale || res.Meta.Notice == nil ||
		!strings.Contains(*res.Meta.Notice, farmacias.COFPhone) {
		t.Errorf("the degraded answer must carry no duties, stale true and the COF telephone: %+v", res.Meta)
	}

	changed := errs.New(errs.TypeSourceChanged, "La web del Colegio ha cambiado.")
	src2 := &fakeFarmacias{feedErr: changed, zone: alicanteZone}
	a2 := New("0.1.0", WithFarmaciasSource(src2), WithClock(madridNow(2026, 12, 11, 13, 49)))
	if _, err := a2.Pharmacies(context.Background(), PharmaciesQuery{Now: true}); !errIs(err, errs.TypeSourceChanged) {
		t.Errorf("a reshaped source must fail with source_changed, got %v", err)
	}
}

// TestPharmaciesUnknownZoneIsUsage pins the zone vocabulary at the use case:
// a zone the catalogue does not know is a usage error, never a fetch.
func TestPharmaciesUnknownZoneIsUsage(t *testing.T) {
	src := &fakeFarmacias{zoneErr: errs.New(errs.TypeUsage, "La zona no es una localidad del catálogo.")}
	a := New("0.1.0", WithFarmaciasSource(src), WithClock(madridNow(2026, 12, 11, 13, 49)))

	_, err := a.Pharmacies(context.Background(), PharmaciesQuery{Now: true, Zone: "Barcelona"})
	if !errIs(err, errs.TypeUsage) {
		t.Errorf("an unknown zone must be a usage error, got %v", err)
	}
	if len(src.duties) != 0 {
		t.Errorf("no roster may be fetched for an unknown zone, got %+v", src.duties)
	}
}
