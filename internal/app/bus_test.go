package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/movilidad"
)

// fakeBusSource answers every fetch with the feed the test builds, and
// records the query it received.
type fakeBusSource struct {
	feed movilidad.Feed
	err  error
	got  movilidad.BusQuery
}

func (s *fakeBusSource) Fetch(ctx context.Context, q movilidad.BusQuery) (movilidad.Feed, error) {
	s.got = q
	if s.err != nil {
		return movilidad.Feed{}, s.err
	}
	return s.feed, nil
}

// busClock is the clock the use-case tests pin: 2026-12-13 at 14:35, Madrid.
var busClock = time.Date(2026, 12, 13, 14, 35, 0, 0, model.Madrid())

// smallBusFeed builds a timetable the tests can read: one line (short name
// «C6») with two stops, the departures of the day of service and one trip
// whose service does not run that day.
func smallBusFeed() movilidad.Feed {
	f := movilidad.Feed{
		RetrievedAt: busClock,
		Routes: []movilidad.Route{
			{ID: "VEC-C6-1", ShortName: "C6", LongName: "Alicante - Aeropuerto", Color: "CE142B", TextColor: "FFFFFF"},
			{ID: "VEC-B21", ShortName: "21", LongName: "Playa San Juan"},
		},
		Stops: []movilidad.Stop{
			{ID: "102", Name: "Plaza de los Estudiantes", Lat: ptrFloat(38.3452), Lon: ptrFloat(-0.4866), Zone: ptrString("A")},
			{ID: "108", Name: "Aeropuerto - Salidas", Lat: ptrFloat(38.2822), Lon: ptrFloat(-0.5584)},
		},
		StopTimes: map[string][]movilidad.StopTime{},
		Trips: map[string]movilidad.Trip{
			"B1": {ID: "B1", RouteID: "VEC-C6-1", ServiceID: "SAB", Headsign: "Aeropuerto"},
			"B2": {ID: "B2", RouteID: "VEC-C6-1", ServiceID: "SAB", Headsign: "Aeropuerto"},
			"B3": {ID: "B3", RouteID: "VEC-B21", ServiceID: "LAB", Headsign: "Playa San Juan"},
		},
		ServiceDays: map[string]map[string]bool{
			"SAB": {"20261213": true},
			"LAB": {"20261214": true},
		},
	}
	f.StopTimes["102"] = []movilidad.StopTime{
		{TripID: "B3", ArrivalMinutes: 15 * 60, DepartureMinutes: 15 * 60, StopID: "102", Sequence: 1}, // service LAB, not today
		{TripID: "B1", ArrivalMinutes: 14 * 60, DepartureMinutes: 14 * 60, StopID: "102", Sequence: 1}, // 14:00, behind the clock
		{TripID: "B2", ArrivalMinutes: 15*60 + 10, DepartureMinutes: 15*60 + 10, StopID: "102", Sequence: 2},
	}
	f.StopTimes["108"] = []movilidad.StopTime{
		{TripID: "B2", ArrivalMinutes: 15*60 + 40, DepartureMinutes: 15*60 + 40, StopID: "108", Sequence: 2},
	}
	return f
}

// busApp builds the app around the fake source and the pinned clock.
func busApp(t *testing.T, src *fakeBusSource) *App {
	t.Helper()
	return New("test", WithBusSource(src), WithClock(func() time.Time { return busClock }))
}

// TestBusStopsListsWithTheirRoutes: the listing serves the stops of the
// timetable, each with the routes that pass by it, ordered by name, and the
// meta carries the notice and the attribution of the NAP dataset (MOV-01).
func TestBusStopsListsWithTheirRoutes(t *testing.T) {
	src := &fakeBusSource{feed: smallBusFeed()}
	res, err := busApp(t, src).BusStops(context.Background(), BusStopsQuery{})
	if err != nil {
		t.Fatalf("BusStops: %v", err)
	}
	if len(res.Stops) != 2 {
		t.Fatalf("got %d stops, want 2", len(res.Stops))
	}
	if res.Stops[0].ID != "108" || res.Stops[1].ID != "102" {
		t.Errorf("stops are not ordered by name: %q, %q", res.Stops[0].Name, res.Stops[1].Name)
	}
	if len(res.Stops[1].Routes) != 2 {
		t.Fatalf("routes of stop 102: %+v, want the two lines the timetable passes", res.Stops[1].Routes)
	}
	if res.Stops[1].Routes[0].ShortName != "21" || res.Stops[1].Routes[1].ShortName != "C6" {
		t.Errorf("routes are not ordered by line: %+v", res.Stops[1].Routes)
	}
	if res.Stops[0].Zone != nil {
		t.Error("the stop the feed leaves without zone carries one")
	}
	if res.Meta.Source != "SRC-MOV" || res.Meta.SourceURL != movilidad.BusDatasetURL {
		t.Errorf("meta source %q %q", res.Meta.Source, res.Meta.SourceURL)
	}
	if res.Meta.Attribution != busAttribution {
		t.Errorf("attribution %q", res.Meta.Attribution)
	}
	if res.Meta.Notice == nil {
		t.Fatal("the answer carries no notice")
	}
	notice := *res.Meta.Notice
	if !strings.Contains(notice, "no llegadas en tiempo real") || !strings.Contains(notice, "GTFS-Realtime") {
		t.Errorf("the notice does not say the times are scheduled: %q", notice)
	}
	if !strings.Contains(notice, "Powered by MITRAMS") || !strings.Contains(notice, "no están publicadas") {
		t.Errorf("the notice misses the licence words of S9: %q", notice)
	}
}

// TestBusStopsLimitRefusesNegatives: a negative --limit is a usage error,
// exit 2, and nothing reaches the source.
func TestBusStopsLimitRefusesNegatives(t *testing.T) {
	src := &fakeBusSource{feed: smallBusFeed()}
	_, err := busApp(t, src).BusStops(context.Background(), BusStopsQuery{Limit: -1})
	e := asErrs(t, err)
	if e.Type != errs.TypeUsage {
		t.Fatalf("type %v, want usage", err)
	}
	if src.got.Refresh || src.got.Offline {
		t.Error("the source was called before the query was validated")
	}
}

// TestBusStopsLimitCapsAndSaysSo: --limit cuts the listing and the notice
// names the cut (§5.2).
func TestBusStopsLimitCapsAndSaysSo(t *testing.T) {
	src := &fakeBusSource{feed: smallBusFeed()}
	res, err := busApp(t, src).BusStops(context.Background(), BusStopsQuery{Limit: 1})
	if err != nil {
		t.Fatalf("BusStops: %v", err)
	}
	if len(res.Stops) != 1 {
		t.Fatalf("got %d stops, want 1", len(res.Stops))
	}
	if !strings.Contains(*res.Meta.Notice, "--limit 1") {
		t.Errorf("the notice does not name the cut: %q", *res.Meta.Notice)
	}
}

// TestBusStopsEmptyFilterIsEmptyWithNotice: a text that matches nothing is
// an empty success whose notice says so, never an error.
func TestBusStopsEmptyFilterIsEmptyWithNotice(t *testing.T) {
	src := &fakeBusSource{feed: smallBusFeed()}
	res, err := busApp(t, src).BusStops(context.Background(), BusStopsQuery{Grep: "puerto viejo"})
	if err != nil {
		t.Fatalf("BusStops: %v", err)
	}
	if len(res.Stops) != 0 {
		t.Fatalf("got %d stops for a filter that matches nothing", len(res.Stops))
	}
	if !strings.Contains(*res.Meta.Notice, "Ninguna") {
		t.Errorf("the notice does not name the empty filter: %q", *res.Meta.Notice)
	}
}

// TestBusArrivalsServeTheScheduledTimesOfOneStop: the view resolves the stop
// by id and serves the departures of the day of service from the reference
// hour on, with the schedule hour the feed publishes (MOV-01 S9).
func TestBusArrivalsServeTheScheduledTimesOfOneStop(t *testing.T) {
	src := &fakeBusSource{feed: smallBusFeed()}
	at := model.Clock("14:30")
	res, err := busApp(t, src).BusArrivals(context.Background(), BusArrivalsQuery{Stop: "102", At: &at})
	if err != nil {
		t.Fatalf("BusArrivals: %v", err)
	}
	if res.Stop.ID != "102" {
		t.Errorf("stop id %q, want 102", res.Stop.ID)
	}
	if len(res.Departures) != 1 {
		t.Fatalf("got %d departures, want 1", len(res.Departures))
	}
	dep := res.Departures[0]
	if dep.Line != "C6" || dep.Headsign != "Aeropuerto" || dep.DepartureTime != "15:10" {
		t.Errorf("departure %+v, want the 15:10 of C6 towards Aeropuerto", dep)
	}
	if dep.ID != "B2@102@2" {
		t.Errorf("departure id %q, want B2@102@2", dep.ID)
	}
	if !strings.Contains(*res.Meta.Notice, "La hora de referencia es 14:30 (la pedida con --at)") {
		t.Errorf("the notice does not name the reference hour: %q", *res.Meta.Notice)
	}
	if !strings.Contains(*res.Meta.Notice, "2026-12-13") {
		t.Errorf("the notice does not name the day of service: %q", *res.Meta.Notice)
	}
}

// TestBusArrivalsResolveAUniqueNameText: a text that matches exactly one
// stop name serves that stop.
func TestBusArrivalsResolveAUniqueNameText(t *testing.T) {
	src := &fakeBusSource{feed: smallBusFeed()}
	res, err := busApp(t, src).BusArrivals(context.Background(), BusArrivalsQuery{Stop: "estudiantes"})
	if err != nil {
		t.Fatalf("BusArrivals: %v", err)
	}
	if res.Stop.ID != "102" {
		t.Errorf("stop id %q, want 102", res.Stop.ID)
	}
}

// TestBusArrivalsRefuseUnknownAndAmbiguousStops: a stop that matches nothing
// is not_found (exit 4); a text that matches several stops is a usage error
// that asks for the id (exit 2).
func TestBusArrivalsRefuseUnknownAndAmbiguousStops(t *testing.T) {
	src := &fakeBusSource{feed: smallBusFeed()}
	_, err := busApp(t, src).BusArrivals(context.Background(), BusArrivalsQuery{Stop: "estación"})
	e := asErrs(t, err)
	if e.Type != errs.TypeNotFound {
		t.Fatalf("type %v, want not_found", err)
	}
	ambiguous := smallBusFeed()
	ambiguous.Stops = append(ambiguous.Stops,
		movilidad.Stop{ID: "109", Name: "Plaza de España", Lat: ptrFloat(38.34), Lon: ptrFloat(-0.49)})
	_, err = busApp(t, &fakeBusSource{feed: ambiguous}).BusArrivals(context.Background(), BusArrivalsQuery{Stop: "plaza"})
	if e := asErrs(t, err); e.Type != errs.TypeUsage {
		t.Fatalf("type %v, want usage", err)
	}
	_, err = busApp(t, src).BusArrivals(context.Background(), BusArrivalsQuery{})
	if e := asErrs(t, err); e.Type != errs.TypeUsage {
		t.Fatalf("type %v, want usage for a missing stop", err)
	}
}

// TestBusArrivalsNameAnEmptyAnswer: when the day of service carries no
// departure at the stop, the readable answer can tell a day without service
// apart from a day whose departures are all behind the reference hour.
func TestBusArrivalsNameAnEmptyAnswer(t *testing.T) {
	src := &fakeBusSource{feed: smallBusFeed()}
	res, err := busApp(t, src).BusArrivals(context.Background(), BusArrivalsQuery{Stop: "102", At: ptrClock("23:00")})
	if err != nil {
		t.Fatalf("BusArrivals: %v", err)
	}
	if len(res.Departures) != 0 {
		t.Fatalf("got %d departures behind a 23:00 reference", len(res.Departures))
	}
	if res.NoServiceToday {
		t.Error("the day carries service (SAB runs on 20261213): NoServiceToday cannot be true")
	}
	if !strings.Contains(*res.Meta.Notice, "quedan detrás de la hora de referencia") {
		t.Errorf("the notice does not name the empty reason: %q", *res.Meta.Notice)
	}
}

// TestBusRouteServesOneLineWithItsStops: the route view serves the line and
// its stops in the order the timetable traverses them (MOV-01).
func TestBusRouteServesOneLineWithItsStops(t *testing.T) {
	src := &fakeBusSource{feed: smallBusFeed()}
	res, err := busApp(t, src).BusRoute(context.Background(), BusRouteQuery{Route: "C6"})
	if err != nil {
		t.Fatalf("BusRoute: %v", err)
	}
	if res.Route.ID != "VEC-C6-1" || res.Route.LongName != "Alicante - Aeropuerto" {
		t.Errorf("route %+v", res.Route)
	}
	if len(res.Stops) != 2 {
		t.Fatalf("got %d stops, want 2", len(res.Stops))
	}
	if res.Stops[0].ID != "102" || res.Stops[1].ID != "108" {
		t.Errorf("stops are not in the order of the timetable: %q, %q", res.Stops[0].ID, res.Stops[1].ID)
	}
	if !strings.Contains(*res.Meta.Notice, "C6 (Alicante - Aeropuerto)") {
		t.Errorf("the notice does not name the line served: %q", *res.Meta.Notice)
	}
}

// TestBusRouteResolvesTheRouteIDToo: the code is matched against the route
// id of the timetable, not only against the short name.
func TestBusRouteResolvesTheRouteIDToo(t *testing.T) {
	src := &fakeBusSource{feed: smallBusFeed()}
	res, err := busApp(t, src).BusRoute(context.Background(), BusRouteQuery{Route: "21"})
	if err != nil {
		t.Fatalf("BusRoute: %v", err)
	}
	if res.Route.ID != "VEC-B21" || len(res.Stops) != 1 || res.Stops[0].ID != "102" {
		t.Errorf("route %q stops %+v", res.Route.ID, res.Stops)
	}
}

// TestBusRouteRefusesUnknownAndAmbiguousCodes: a code that matches nothing
// is not_found (exit 4); a short name that matches several route ids is a
// usage error that names the candidates (exit 2).
func TestBusRouteRefusesUnknownAndAmbiguousCodes(t *testing.T) {
	src := &fakeBusSource{feed: smallBusFeed()}
	_, err := busApp(t, src).BusRoute(context.Background(), BusRouteQuery{Route: "C99"})
	e := asErrs(t, err)
	if e.Type != errs.TypeNotFound {
		t.Fatalf("type %v, want not_found", err)
	}
	ambiguous := smallBusFeed()
	ambiguous.Routes = append(ambiguous.Routes, movilidad.Route{ID: "VEC-C6-2", ShortName: "C6", LongName: "variante"})
	_, err = busApp(t, &fakeBusSource{feed: ambiguous}).BusRoute(context.Background(), BusRouteQuery{Route: "C6"})
	if e := asErrs(t, err); e.Type != errs.TypeUsage {
		t.Fatalf("type %v, want usage", err)
	}
	_, err = busApp(t, src).BusRoute(context.Background(), BusRouteQuery{Route: " "})
	if e := asErrs(t, err); e.Type != errs.TypeUsage {
		t.Fatalf("type %v, want usage for a blank code", err)
	}
}

// ptrClock builds the pointer of a clock literal.
func ptrClock(v string) *model.Clock { c := model.Clock(v); return &c }
