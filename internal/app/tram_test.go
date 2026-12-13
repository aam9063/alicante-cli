package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/movilidad"
)

// fakeTramSource answers every fetch with the feed the test builds, and
// records the query it received.
type fakeTramSource struct {
	feed movilidad.Feed
	err  error
	got  movilidad.Query
}

func (s *fakeTramSource) Fetch(ctx context.Context, q movilidad.Query) (movilidad.Feed, error) {
	s.got = q
	if s.err != nil {
		return movilidad.Feed{}, s.err
	}
	return s.feed, nil
}

// tramClock is the clock the use-case tests pin: 2026-12-13 (a Sunday the
// capture covers with service 1259) at 14:35, Madrid.
var tramClock = time.Date(2026, 12, 13, 14, 35, 0, 0, model.Madrid())

// smallTramFeed builds a timetable the tests can read: one line (short name
// «1») with two routes, three stops and the departures the service 1259
// carries on the pinned day. Stop «2» also carries a trip of service 1130,
// which does not run that day, and a departure of 24:30, after midnight of
// the service day.
func smallTramFeed() movilidad.Feed {
	f := movilidad.Feed{
		// A real feed always carries the moment it was downloaded, and the
		// arrivals are stamped with it (review JD-A-002).
		RetrievedAt: tramClock,
		Routes: []movilidad.Route{
			{ID: "A1-2-17", ShortName: "1", LongName: "1 - Alicante - El Campello", Color: "CE142B", TextColor: "FFFFFF"},
			{ID: "A1-33-17", ShortName: "1", LongName: "1 - Benidorm - El Campello", Color: "CE142B", TextColor: "FFFFFF"},
			{ID: "A2-2-124", ShortName: "2", LongName: "2 - Alicante - Sant Vicent", Color: "00B23C", TextColor: "FFFFFF"},
		},
		Stops: []movilidad.Stop{
			{ID: "3", Name: "Mercado", Lat: ptrFloat(38.3482), Lon: ptrFloat(-0.4846), Zone: ptrString("A")},
			{ID: "2", Name: "Alicante - Luceros", Lat: ptrFloat(38.3459), Lon: ptrFloat(-0.4906), Zone: ptrString("A")},
			{ID: "17", Name: "El Campello", Lat: ptrFloat(38.4278), Lon: ptrFloat(-0.3951), Zone: ptrString("A T1")},
		},
		StopTimes: map[string][]movilidad.StopTime{},
		Trips: map[string]movilidad.Trip{
			"T1": {ID: "T1", RouteID: "A1-2-17", ServiceID: "1259", Headsign: "El Campello"},
			"T2": {ID: "T2", RouteID: "A1-2-17", ServiceID: "1259", Headsign: "El Campello"},
			"T3": {ID: "T3", RouteID: "A2-2-124", ServiceID: "1259", Headsign: "Sant Vicent"},
			"T4": {ID: "T4", RouteID: "A1-33-17", ServiceID: "1130", Headsign: "Benidorm"},
			"T5": {ID: "T5", RouteID: "A1-2-17", ServiceID: "1259", Headsign: "El Campello"},
		},
		ServiceDays: map[string]map[string]bool{
			"1259": {"20261213": true},
			"1130": {"20261215": true},
		},
	}
	f.StopTimes["2"] = []movilidad.StopTime{
		{TripID: "T4", ArrivalMinutes: 24 * 60, DepartureMinutes: 24 * 60, StopID: "2", Sequence: 1},       // service 1130, not today
		{TripID: "T1", ArrivalMinutes: 14 * 60, DepartureMinutes: 14 * 60, StopID: "2", Sequence: 1},       // 14:00, before the clock
		{TripID: "T2", ArrivalMinutes: 15*60 + 5, DepartureMinutes: 15*60 + 5, StopID: "2", Sequence: 2},   // 15:05
		{TripID: "T5", ArrivalMinutes: 24*60 + 30, DepartureMinutes: 24*60 + 30, StopID: "2", Sequence: 3}, // 24:30
	}
	f.StopTimes["3"] = []movilidad.StopTime{
		{TripID: "T3", ArrivalMinutes: 16 * 60, DepartureMinutes: 16 * 60, StopID: "3", Sequence: 1}, // 16:00
	}
	return f
}

func ptrFloat(v float64) *float64 { return &v }

func ptrString(v string) *string { return &v }

// tramApp builds the app around the fake source and the pinned clock.
func tramApp(t *testing.T, src *fakeTramSource) *App {
	t.Helper()
	return New("test", WithTramSource(src), WithClock(func() time.Time { return tramClock }))
}

// TestTramListsStopsWithTheirRoutes: without filters the use case serves the
// stops of the timetable, each with the routes that pass by it, ordered by
// name (MOV-02 S4).
func TestTramListsStopsWithTheirRoutes(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	res, err := tramApp(t, src).Tram(context.Background(), TramQuery{})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	if len(res.Stops) != 3 {
		t.Fatalf("got %d stops, want 3", len(res.Stops))
	}
	if res.Stops[0].Name != "Alicante - Luceros" || res.Stops[1].Name != "El Campello" || res.Stops[2].Name != "Mercado" {
		t.Errorf("stops are not ordered by name: %q, %q, %q", res.Stops[0].Name, res.Stops[1].Name, res.Stops[2].Name)
	}
	luceros := res.Stops[0]
	if luceros.ID != "2" {
		t.Errorf("first stop id %q", luceros.ID)
	}
	// The routes of the stop are the variants of the timetable that pass by
	// it: two routes of line 1, each with its own code (P-04).
	if len(luceros.Routes) != 2 {
		t.Fatalf("routes of Alicante - Luceros: %v, want the two variants of line 1", luceros.Routes)
	}
	seen := map[string]bool{}
	for _, r := range luceros.Routes {
		seen[r.ID] = true
		if r.ShortName != "1" {
			t.Errorf("route %s carries line %q", r.ID, r.ShortName)
		}
	}
	if !seen["A1-2-17"] || !seen["A1-33-17"] {
		t.Errorf("routes of Alicante - Luceros: %v", luceros.Routes)
	}
	if luceros.Zone == nil || *luceros.Zone != "A" {
		t.Errorf("zone of Alicante - Luceros: %v", luceros.Zone)
	}
	if luceros.Source != "SRC-MOV" || luceros.SourceURL != movilidad.FeedURL {
		t.Errorf("base fields of the stop: %q %q", luceros.Source, luceros.SourceURL)
	}
}

// TestTramStopFilterServesTheNextDeparturesOfTheSchedule: --stop keeps the
// stops whose name carries the text, and each one carries the departures of
// the day of service from the reference time on (S4, S5), with the time the
// stop_times.txt publishes (here the 24:30 run keeps its schedule hour).
func TestTramStopFilterServesTheNextDeparturesOfTheSchedule(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	res, err := tramApp(t, src).Tram(context.Background(), TramQuery{Stop: "luceros"})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	if len(res.Stops) != 1 || res.Stops[0].ID != "2" {
		t.Fatalf("got %d stops, want only Alicante - Luceros", len(res.Stops))
	}
	deps := res.Stops[0].Departures
	if len(deps) != 2 {
		t.Fatalf("got %d departures, want 2 (15:05 and the 24:30 run of today's service)", len(deps))
	}
	if deps[0].DepartureTime != "15:05" || deps[1].DepartureTime != "24:30" {
		t.Errorf("departure times %q and %q, want 15:05 and 24:30", deps[0].DepartureTime, deps[1].DepartureTime)
	}
	if deps[0].Line != "1" || deps[0].Headsign != "El Campello" {
		t.Errorf("first departure line/headsign %q/%q", deps[0].Line, deps[0].Headsign)
	}
	if deps[0].StopID != "2" || deps[0].StopName != "Alicante - Luceros" {
		t.Errorf("first departure stop %q/%q", deps[0].StopID, deps[0].StopName)
	}
	if deps[0].ID == "" || deps[0].TripID != "T2" {
		t.Errorf("first departure id/trip %q/%q", deps[0].ID, deps[0].TripID)
	}
	if deps[0].Source != "SRC-MOV" || deps[0].RetrievedAt.IsZero() {
		t.Error("the base fields of the arrival were not stamped")
	}
}

// TestTramDeparturesHonourTheDayOfService: a trip whose service does not run
// on the reference day is not served, whatever its stop_times say (S5): the
// 24:00 pass of service 1130 never reaches the answer.
func TestTramDeparturesHonourTheDayOfService(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	res, err := tramApp(t, src).Tram(context.Background(), TramQuery{Stop: "luceros"})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	for _, d := range res.Stops[0].Departures {
		if d.DepartureTime == "24:00" {
			t.Errorf("service 1130 (not running on the reference day) served a departure: %+v", d)
		}
	}
	// A stop without any pass of the timetable stays empty, never guessed.
	res, err = tramApp(t, src).Tram(context.Background(), TramQuery{Stop: "campello"})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	if len(res.Stops) != 1 || res.Stops[0].ID != "17" {
		t.Fatalf("got %d stops, want El Campello", len(res.Stops))
	}
	if len(res.Stops[0].Departures) != 0 {
		t.Errorf("El Campello serves %d departures: no trip of the small feed passes by it", len(res.Stops[0].Departures))
	}
}

// TestTramDeparturesNeverGoBack: a departure before the reference time never
// reaches the answer, at the clock time or at --at (S4).
func TestTramDeparturesNeverGoBack(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	at := model.Clock("15:30")
	res, err := tramApp(t, src).Tram(context.Background(), TramQuery{Stop: "luceros", At: &at})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	deps := res.Stops[0].Departures
	if len(deps) != 1 || deps[0].DepartureTime != "24:30" {
		t.Fatalf("got %v, want only the 24:30 run", deps)
	}
}

// TestTramRouteFilterByShortNameOrCode: --route keeps the stops of the routes
// whose short name or code matches, and the departures of those routes only;
// a code that matches no route is an empty answer with its notice, never an
// error (S4).
func TestTramRouteFilterByShortNameOrCode(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	res, err := tramApp(t, src).Tram(context.Background(), TramQuery{Route: "2"})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	if len(res.Stops) != 1 || res.Stops[0].ID != "3" {
		t.Fatalf("got %d stops (%v), want the one line 2 passes by", len(res.Stops), res.Stops)
	}
	// The route filter also holds over the departures.
	res, err = tramApp(t, src).Tram(context.Background(), TramQuery{Stop: "mercado", Route: "2"})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	deps := res.Stops[0].Departures
	if len(deps) != 1 || deps[0].Line != "2" || deps[0].DepartureTime != "16:00" {
		t.Fatalf("departures %+v, want the 16:00 of line 2", deps)
	}
	res, err = tramApp(t, src).Tram(context.Background(), TramQuery{Route: "A2-2-124"})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	if len(res.Stops) != 1 || res.Stops[0].ID != "3" {
		t.Fatalf("the route code A2-2-124 did not reach line 2: %d stops", len(res.Stops))
	}
}

// TestTramUnknownStopAndRouteAreEmptyWithNotice: a filter that matches
// nothing is an empty success whose notice says so, never an error (S4).
func TestTramUnknownStopAndRouteAreEmptyWithNotice(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	res, err := tramApp(t, src).Tram(context.Background(), TramQuery{Stop: "nadaparada"})
	if err != nil {
		t.Fatalf("Tram with an unknown stop: %v", err)
	}
	if len(res.Stops) != 0 {
		t.Fatalf("got %d stops for a stop that does not exist", len(res.Stops))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "Ninguna parada casa con «nadaparada»") {
		t.Errorf("the notice does not name the empty stop filter: %v", res.Meta.Notice)
	}
	res, err = tramApp(t, src).Tram(context.Background(), TramQuery{Route: "99"})
	if err != nil {
		t.Fatalf("Tram with an unknown route: %v", err)
	}
	if len(res.Stops) != 0 {
		t.Fatalf("got %d stops for a route that does not exist", len(res.Stops))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "El código --route «99» no casa") {
		t.Errorf("the notice does not name the empty route filter: %v", res.Meta.Notice)
	}
}

// TestTramNoticeSaysTheTimetableIsTheSource: the notice says with the words
// of MOV-02 S3 that the operator publishes no live positions, and that the
// hours are the ones of the published timetable (S3, S5).
func TestTramNoticeSaysTheTimetableIsTheSource(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	res, err := tramApp(t, src).Tram(context.Background(), TramQuery{Stop: "luceros"})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	notice := ""
	if res.Meta.Notice != nil {
		notice = *res.Meta.Notice
	}
	if !strings.Contains(notice, "según el horario publicado; el operador no publica posiciones en vivo") {
		t.Errorf("the notice misses the words of S3: %q", notice)
	}
	if !strings.Contains(notice, "La hora de referencia es 14:35") {
		t.Errorf("the notice does not name the reference hour of the clock: %q", notice)
	}
	if !strings.Contains(notice, "día de servicio 2026-12-13") {
		t.Errorf("the notice does not name the day of service: %q", notice)
	}
	if !strings.Contains(notice, "Los tiempos son los del horario") {
		t.Errorf("the notice does not say the hours are schedule hours: %q", notice)
	}
}

// TestTramAtFlagNamesItselfInTheNotice: when the reference hour is the one
// --at asked, the notice says so (S4).
func TestTramAtFlagNamesItselfInTheNotice(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	at := model.Clock("22:00")
	res, err := tramApp(t, src).Tram(context.Background(), TramQuery{Stop: "luceros", At: &at})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "La hora de referencia es 22:00 (la pedida con --at)") {
		t.Errorf("the notice does not name the --at hour: %v", res.Meta.Notice)
	}
}

// TestTramNoServiceTodayIsSaid: a reference day the calendar of the feed
// does not cover is said in the notice, never turned into an error (S5).
func TestTramNoServiceTodayIsSaid(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	clock := time.Date(2027, 3, 2, 10, 0, 0, 0, model.Madrid())
	a := New("test", WithTramSource(src), WithClock(func() time.Time { return clock }))
	res, err := a.Tram(context.Background(), TramQuery{Stop: "luceros"})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "Hoy no hay servicio según el calendario del horario") {
		t.Errorf("the notice does not say there is no service today: %v", res.Meta.Notice)
	}
	if len(res.Stops) != 1 || len(res.Stops[0].Departures) != 0 {
		t.Errorf("a day without service served departures: %+v", res.Stops)
	}
}

// TestTramLimitCapsTheAnswer: --limit caps the stops of the listing, and in
// the departures view the departures served across the matched stops.
func TestTramLimitCapsTheAnswer(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	res, err := tramApp(t, src).Tram(context.Background(), TramQuery{Limit: 2})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	if len(res.Stops) != 2 {
		t.Fatalf("got %d stops, want the 2 the limit asks", len(res.Stops))
	}
	// The departures view: the text «a» matches every stop of the small feed;
	// one departure in total survives the limit.
	res, err = tramApp(t, src).Tram(context.Background(), TramQuery{Stop: "a", Limit: 1})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	total := 0
	for _, s := range res.Stops {
		total += len(s.Departures)
	}
	if total != 1 {
		t.Fatalf("the limit left %d departures, want 1", total)
	}
}

// TestTramNegativeLimitIsAUsageError: a negative --limit never reaches the
// source (§5.2).
func TestTramNegativeLimitIsAUsageError(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	_, err := tramApp(t, src).Tram(context.Background(), TramQuery{Limit: -1})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want a usage error", err)
	}
}

// TestTramPolicyFlagsTravelToTheSource: --refresh and --offline reach the
// fetch of the source (§5.2).
func TestTramPolicyFlagsTravelToTheSource(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	_, err := tramApp(t, src).Tram(context.Background(), TramQuery{Refresh: true, Offline: true})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	if !src.got.Refresh || !src.got.Offline {
		t.Errorf("query %v did not carry --refresh and --offline", src.got)
	}
}

// TestTramMetaCarriesSourceAndFreshness: the meta block names the source,
// its URL and the moment of the download, with the age over the app clock
// (P-05, P-08).
func TestTramMetaCarriesSourceAndFreshness(t *testing.T) {
	src := &fakeTramSource{feed: smallTramFeed()}
	src.feed.RetrievedAt = tramClock.Add(-5 * time.Minute)
	res, err := tramApp(t, src).Tram(context.Background(), TramQuery{})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	if res.Meta.Source != "SRC-MOV" || res.Meta.SourceURL != movilidad.FeedURL {
		t.Errorf("meta source %q %q", res.Meta.Source, res.Meta.SourceURL)
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 300 {
		t.Errorf("meta age %v, want 300", res.Meta.AgeSeconds)
	}
	if res.Meta.Attribution == "" {
		t.Error("the meta carries no attribution")
	}
	_ = output.Meta{}
}

// TestTramDeparturesStampTheDownload pins review JD-A-002: the arrivals carry
// the moment the timetable was downloaded — the one the stops carry — and not
// the app clock, so a cached feed never claims to be fresher than it is.
func TestTramDeparturesStampTheDownload(t *testing.T) {
	downloaded := time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)
	feed := smallTramFeed()
	feed.RetrievedAt = downloaded
	a := New("0.1-test",
		WithTramSource(&fakeTramSource{feed: feed}),
		WithClock(func() time.Time { return time.Date(2026, 12, 13, 13, 0, 0, 0, time.UTC) }),
	)
	res, err := a.Tram(context.Background(), TramQuery{Stop: "luceros"})
	if err != nil {
		t.Fatalf("Tram: %v", err)
	}
	if len(res.Stops) != 1 || len(res.Stops[0].Departures) == 0 {
		t.Fatalf("stops = %+v, want one stop with departures", res.Stops)
	}
	if !res.Stops[0].Departures[0].RetrievedAt.Equal(downloaded) {
		t.Errorf("arrival retrieved_at = %s, want the download moment %s",
			res.Stops[0].Departures[0].RetrievedAt, downloaded)
	}
}
