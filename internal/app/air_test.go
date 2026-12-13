package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/source/aire"
)

// fakeAirSource answers with a fixed feed and records the query it got, so
// the tests see the fetch policy flags pass through.
type fakeAirSource struct {
	q     aire.Query
	feed  aire.Feed
	fails error
}

func (f *fakeAirSource) Fetch(_ context.Context, q aire.Query) (aire.Feed, error) {
	f.q = q
	if f.fails != nil {
		return aire.Feed{}, f.fails
	}
	return f.feed, nil
}

// airFeed builds a feed in the shape the capture has: three Alicante
// stations (one of the port), readings with values, a station with no
// valid value in the window, and one row without value (the parser of the
// source drops it, the feed never carries it).
func airFeed() aire.Feed {
	retrieved := time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)
	reading := func(code, name, param, desc, value, unit, date, hour, colour string) aire.Reading {
		return aire.Reading{
			ID:          code + "-" + param + "-" + date + "-" + hour,
			Source:      aire.SourceID,
			SourceURL:   aire.DataURL,
			RetrievedAt: retrieved,
			Station:     aire.Station{Code: code, Name: name},
			Parameter:   aire.Parameter{ID: param, Description: desc},
			Value:       value,
			Unit:        unit,
			Date:        date,
			Time:        hour,
			Color:       colour,
		}
	}
	return aire.Feed{
		Readings: []aire.Reading{
			reading("03014006", "Alacant - El Pla", "NO2", "Dióxido de Nitrógeno", "13", "ug/m3", "11/12/2026", "23:00", "Azul"),
			reading("03014006", "Alacant - El Pla", "C6H6", "Benceno", "0.3", "ug/m3", "11/12/2026", "23:00", "Sin datos"),
			reading("03014015", "Alacant AP Parc Mar", "PM2.5", "Partículas en Suspensión (< 2,5 µm)", "3", "ug/m3", "11/12/2026", "23:00", "Azul"),
		},
		Stations: []aire.Station{
			{Code: "03014006", Name: "Alacant - El Pla"},
			{Code: "03014015", Name: "Alacant AP Parc Mar"},
			{Code: "03014009", Name: "Alacant - Rabassa"},
		},
		RetrievedAt: retrieved,
	}
}

// airApp builds an App with the fake air source and a fixed clock at the
// day after the capture, so the age of the meta is deterministic (P-08).
func airApp(t *testing.T) (*App, *fakeAirSource) {
	t.Helper()
	src := &fakeAirSource{feed: airFeed()}
	a := New("0.1.0-test", WithAirSource(src), WithClock(func() time.Time {
		return time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	}))
	return a, src
}

// TestAirServesEveryAlicanteReadingByDefault: without --station the answer
// carries every reading the source serves, mapped field for field (P-04),
// and the meta names the portal of the Generalitat (P-05).
func TestAirServesEveryAlicanteReadingByDefault(t *testing.T) {
	a, _ := airApp(t)
	res, err := a.Air(context.Background(), AirQuery{})
	if err != nil {
		t.Fatalf("Air: %v", err)
	}
	if len(res.Readings) != 3 {
		t.Fatalf("got %d readings, want the 3 of the feed", len(res.Readings))
	}
	first := res.Readings[0]
	if first.StationCode != "03014006" || first.StationName != "Alacant - El Pla" {
		t.Errorf("station %s/%q", first.StationCode, first.StationName)
	}
	if first.ParameterID != "NO2" || first.ParameterDescription != "Dióxido de Nitrógeno" {
		t.Errorf("parameter %s/%q", first.ParameterID, first.ParameterDescription)
	}
	if first.Value != "13" || first.Unit != "ug/m3" || first.Color != "Azul" {
		t.Errorf("value/unit/color %q %q %q, as published (P-04)", first.Value, first.Unit, first.Color)
	}
	if first.Date != "11/12/2026" || first.Time != "23:00" {
		t.Errorf("date/time %q %q, solar time tal cual (S5)", first.Date, first.Time)
	}
	if res.Meta.Source != "EXT-AIRE" {
		t.Errorf("meta source %q, want EXT-AIRE", res.Meta.Source)
	}
	if !strings.Contains(res.Meta.SourceURL, "dadesobertes.gva.es") {
		t.Errorf("meta source_url %q, want the portal dataset (P-05)", res.Meta.SourceURL)
	}
	if res.Meta.License == nil || *res.Meta.License != "CC-BY" {
		t.Errorf("license %v, want CC-BY (S3)", res.Meta.License)
	}
}

// TestAirNoticeSaysProvisionalAndSolar: the data is provisional until the
// Control Centre validates it and the hour is solar (ENV-01 S3/S5): both
// are said in meta.notice, never silently.
func TestAirNoticeSaysProvisionalAndSolar(t *testing.T) {
	a, _ := airApp(t)
	res, err := a.Air(context.Background(), AirQuery{})
	if err != nil {
		t.Fatalf("Air: %v", err)
	}
	if res.Meta.Notice == nil {
		t.Fatal("the notice is missing: the provisional character of the data must be said")
	}
	if !strings.Contains(*res.Meta.Notice, "provisional") || !strings.Contains(*res.Meta.Notice, "Centro de Control") {
		t.Errorf("notice %q does not say the data is provisional (S3)", *res.Meta.Notice)
	}
	if !strings.Contains(*res.Meta.Notice, "solar") {
		t.Errorf("notice %q does not say the hour is solar (S5)", *res.Meta.Notice)
	}
	if !strings.Contains(res.Meta.Attribution, "Generalitat") {
		t.Errorf("attribution %q does not name the publisher (S3)", res.Meta.Attribution)
	}
}

// TestAirFiltersByStationCode: --station 03014015 serves only the readings
// of that station.
func TestAirFiltersByStationCode(t *testing.T) {
	a, _ := airApp(t)
	res, err := a.Air(context.Background(), AirQuery{Station: "03014015"})
	if err != nil {
		t.Fatalf("Air: %v", err)
	}
	if len(res.Readings) != 1 || res.Readings[0].StationCode != "03014015" {
		t.Fatalf("readings %v, want only 03014015", res.Readings)
	}
	if !strings.Contains(*res.Meta.Notice, "Alacant AP Parc Mar") {
		t.Errorf("notice %q does not name the station asked (S4)", *res.Meta.Notice)
	}
}

// TestAirFiltersByStationName: --station matches the published name too,
// insensitive to case; the name is the one the source publishes.
func TestAirFiltersByStationName(t *testing.T) {
	a, _ := airApp(t)
	res, err := a.Air(context.Background(), AirQuery{Station: "rabassa"})
	if err != nil {
		t.Fatalf("Air: %v", err)
	}
	if len(res.Readings) != 0 {
		t.Fatalf("Rabassa carries no reading in the feed, got %d", len(res.Readings))
	}
	// The station matched the list the source serves, so it is not a usage
	// error: the honest answer is an empty success that says it.
	if !strings.Contains(*res.Meta.Notice, "Rabassa") || !strings.Contains(*res.Meta.Notice, "ninguna lectura") {
		t.Errorf("notice %q does not say the matched station brought no reading (S5)", *res.Meta.Notice)
	}
}

// TestAirStationAmbiguousNameIsUsage: a text that matches several stations
// is a usage error, exit code 2, never a guess (P-04).
func TestAirStationAmbiguousNameIsUsage(t *testing.T) {
	a, _ := airApp(t)
	_, err := a.Air(context.Background(), AirQuery{Station: "Alacant"})
	if err == nil {
		t.Fatal("an ambiguous --station must fail")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want usage", err)
	}
}

// TestAirStationUnknownIsUsage: a station the feed does not carry is a
// usage error, exit code 2.
func TestAirStationUnknownIsUsage(t *testing.T) {
	a, _ := airApp(t)
	_, err := a.Air(context.Background(), AirQuery{Station: "Peñíscola"})
	if err == nil {
		t.Fatal("an unknown --station must fail")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want usage", err)
	}
}

// TestAirPassesFetchPolicyToSource: --refresh and --offline reach the
// source untouched (§5.2).
func TestAirPassesFetchPolicyToSource(t *testing.T) {
	a, src := airApp(t)
	if _, err := a.Air(context.Background(), AirQuery{Refresh: true, Offline: false}); err != nil {
		t.Fatalf("Air: %v", err)
	}
	if !src.q.Refresh || src.q.Offline {
		t.Errorf("source query %v, want refresh true and offline false", src.q)
	}
	if _, err := a.Air(context.Background(), AirQuery{Offline: true}); err != nil {
		// The fake serves the cache-only answer whatever the flag; what
		// matters is the flag arriving.
		t.Fatalf("Air offline: %v", err)
	}
	if !src.q.Offline {
		t.Errorf("source query %v, want offline true", src.q)
	}
}

// TestAirNoticeWindowCrossesMonths pins review JD-A-001: the served window is
// ordered by the parsed day, not by the dd/mm/yyyy string, so a window that
// crosses a month or a year is never reported inverted.
func TestAirNoticeWindowCrossesMonths(t *testing.T) {
	served := []AirReading{
		{Date: "31/12/2026", Time: "23:00"},
		{Date: "01/01/2027", Time: "00:00"},
	}
	notice := airNotice(AirQuery{}, aire.Feed{}, served, nil)
	if notice == nil {
		t.Fatal("airNotice answered nil")
	}
	if !strings.Contains(*notice, "del 31/12/2026 al 01/01/2027") {
		t.Errorf("notice %q does not carry the window in chronological order", *notice)
	}
}
