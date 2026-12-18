package movilidad

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// captureBody reads the committed capture (S2): the whole GTFS the operator
// published on 2026-12-13, byte for byte.
func captureBody(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile("../../../testdata/tram/google_transit.zip")
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// parseCapture parses the capture with a fixed retrievedAt, so every test
// stamps the same moment (P-08).
func parseCapture(t *testing.T) Feed {
	t.Helper()
	retrieved := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	feed, err := parseGTFS(captureBody(t), retrieved, FeedURL)
	if err != nil {
		t.Fatalf("parseGTFS: %v", err)
	}
	return feed
}

// TestParseCaptureReadsTheWholeTimetable: the capture yields the routes,
// stops and trips it carries, with the fields the GTFS publishes (S2, S5).
func TestParseCaptureReadsTheWholeTimetable(t *testing.T) {
	feed := parseCapture(t)
	if len(feed.Routes) != 53 {
		t.Fatalf("got %d routes, want the 53 of the capture", len(feed.Routes))
	}
	if len(feed.Stops) != 70 {
		t.Fatalf("got %d stops, want the 70 of the capture", len(feed.Stops))
	}
	if len(feed.Trips) == 0 || len(feed.StopTimes) == 0 {
		t.Fatal("the trips or the stop times were not read")
	}
}

// TestParseCaptureStopFields: the fields of one stop are the ones stops.txt
// publishes, byte for byte (P-04).
func TestParseCaptureStopFields(t *testing.T) {
	feed := parseCapture(t)
	stop, ok := feed.Stop("2")
	if !ok {
		t.Fatal("stop 2 is not in the capture")
	}
	if stop.Name != "Alicante - Luceros" {
		t.Errorf("stop 2 name %q", stop.Name)
	}
	if stop.Lat == nil || *stop.Lat < 38.3459 || *stop.Lat > 38.3460 {
		t.Errorf("stop 2 lat %v", stop.Lat)
	}
	if stop.Lon == nil || *stop.Lon > -0.4906 || *stop.Lon < -0.4907 {
		t.Errorf("stop 2 lon %v", stop.Lon)
	}
	if stop.Zone == nil || *stop.Zone != "A" {
		t.Errorf("stop 2 zone %v", stop.Zone)
	}
	// A stop whose zone carries the ticket zone next to the fare zone (S2).
	stop17, ok := feed.Stop("17")
	if !ok {
		t.Fatal("stop 17 is not in the capture")
	}
	if stop17.Name != "El Campello" || stop17.Zone == nil || *stop17.Zone != "A T1" {
		t.Errorf("stop 17 %q zone %v", stop17.Name, stop17.Zone)
	}
}

// TestParseCaptureRouteFields: the fields of one route are the ones
// routes.txt publishes (P-04).
func TestParseCaptureRouteFields(t *testing.T) {
	feed := parseCapture(t)
	route, ok := feed.Route("A1-17-33")
	if !ok {
		t.Fatal("route A1-17-33 is not in the capture")
	}
	if route.ShortName != "1" {
		t.Errorf("route short name %q", route.ShortName)
	}
	if route.LongName != "1 - El Campello - Benidorm" {
		t.Errorf("route long name %q", route.LongName)
	}
	if route.Color != "CE142B" || route.TextColor != "FFFFFF" {
		t.Errorf("route colors %q/%q", route.Color, route.TextColor)
	}
}

// TestParseCaptureTripFields: one trip of the capture carries the route, the
// service and the headsign trips.txt publishes.
func TestParseCaptureTripFields(t *testing.T) {
	feed := parseCapture(t)
	trip, ok := feed.Trips["859574"]
	if !ok {
		t.Fatal("trip 859574 is not in the capture")
	}
	if trip.RouteID != "A1-17-33" || trip.ServiceID != "1132" || trip.Headsign != "Benidorm" {
		t.Errorf("trip 859574 %+v", trip)
	}
}

// TestParseCaptureStopTimesSortedByDeparture: the stop times of one stop come
// ordered by departure, so the use case reads the next ones from the front,
// and the minutes are the ones stop_times.txt publishes (S5).
func TestParseCaptureStopTimesSortedByDeparture(t *testing.T) {
	feed := parseCapture(t)
	times := feed.StopTimes["17"]
	if len(times) == 0 {
		t.Fatal("stop 17 has no stop times")
	}
	previous := -1
	found := false
	for _, st := range times {
		if st.TripID == "859574" {
			found = true
			if st.DepartureMinutes != 6*60+5 || st.ArrivalMinutes != 6*60+5 {
				t.Errorf("trip 859574 at stop 17 departs at %d min, want 06:05", st.DepartureMinutes)
			}
			if st.Sequence != 1 {
				t.Errorf("trip 859574 at stop 17 sequence %d, want 1", st.Sequence)
			}
		}
		if st.DepartureMinutes < previous {
			t.Fatalf("stop times of stop 17 are not sorted by departure: %d after %d", st.DepartureMinutes, previous)
		}
		previous = st.DepartureMinutes
	}
	if !found {
		t.Error("trip 859574 is not among the stop times of stop 17")
	}
}

// TestParseCaptureServiceDays: the day of service comes from calendar plus
// calendar_dates (S5): service 1259 runs on 2026-12-13 by exception 1,
// service 1130 on 2026-12-15, and no service runs on 2026-11-01.
func TestParseCaptureServiceDays(t *testing.T) {
	feed := parseCapture(t)
	if !feed.ServiceDays["1259"]["20261213"] {
		t.Error("service 1259 does not run on 20261213")
	}
	if !feed.ServiceDays["1130"]["20261215"] {
		t.Error("service 1130 does not run on 20261215")
	}
	if feed.ServiceDays["1130"]["20261212"] {
		t.Error("service 1130 runs on 20261212 against the calendar")
	}
	for id, days := range feed.ServiceDays {
		if days["20261101"] {
			t.Errorf("service %s runs on 20261101: no service of the capture covers that day", id)
		}
	}
}

// TestParseRejectsBytesThatAreNotAZip: anything that is not the ZIP the
// source documents is a shape change, the source_changed type, exit code 7.
func TestParseRejectsBytesThatAreNotAZip(t *testing.T) {
	retrieved := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	_, err := parseGTFS([]byte("no es un zip"), retrieved, FeedURL)
	assertChanged(t, err)
}

// TestParseRejectsAZipWithoutTheFilesItNeeds: a ZIP without the GTFS files
// the source reads is a shape change, exit code 7.
func TestParseRejectsAZipWithoutTheFilesItNeeds(t *testing.T) {
	body := testZip(t, map[string]string{
		"routes.txt": "route_id,route_short_name,route_long_name,route_type\nR,1,Uno,0\n",
		"trips.txt":  "route_id,service_id,trip_id,trip_headsign\nR,1130,T,Casa\n",
	})
	retrieved := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	_, err := parseGTFS(body, retrieved, FeedURL)
	assertChanged(t, err)
}

// TestParseRejectsACSVWithAnUnexpectedRow: a row that does not have the
// columns its header declares is a shape change, exit code 7.
func TestParseRejectsACSVWithAnUnexpectedRow(t *testing.T) {
	body := testZip(t, map[string]string{
		"routes.txt":     "route_id,route_short_name,route_long_name,route_type\nR,1,Uno,0\n",
		"stops.txt":      "stop_id,stop_name,stop_lat,stop_lon,zone_id\n1,Parada,38.3,-0.4,A\nrota\n",
		"trips.txt":      "route_id,service_id,trip_id,trip_headsign\nR,1130,T,Casa\n",
		"stop_times.txt": "trip_id,arrival_time,departure_time,stop_id,stop_sequence\nT,06:00:00,06:00:00,1,1\n",
		"calendar.txt":   "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n1130,1,0,0,0,0,0,0,20261201,20261231\n",
	})
	retrieved := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	_, err := parseGTFS(body, retrieved, FeedURL)
	assertChanged(t, err)
}

// TestParseRejectsAStopTimeItCannotRead: a departure time outside the shape
// stop_times.txt documents is a shape change, exit code 7 (S5: the hours are
// the ones the timetable publishes, never guessed).
func TestParseRejectsAStopTimeItCannotRead(t *testing.T) {
	body := testZip(t, map[string]string{
		"routes.txt":     "route_id,route_short_name,route_long_name,route_type\nR,1,Uno,0\n",
		"stops.txt":      "stop_id,stop_name,stop_lat,stop_lon,zone_id\n1,Parada,38.3,-0.4,A\n",
		"trips.txt":      "route_id,service_id,trip_id,trip_headsign\nR,1130,T,Casa\n",
		"stop_times.txt": "trip_id,arrival_time,departure_time,stop_id,stop_sequence\nT,06:00:00,madrugada,1,1\n",
		"calendar.txt":   "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n1130,1,0,0,0,0,0,0,20261201,20261231\n",
	})
	retrieved := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	_, err := parseGTFS(body, retrieved, FeedURL)
	assertChanged(t, err)
}

// TestParseAcceptsAFeedWithoutCalendarDates: calendar_dates.txt is optional
// in the GTFS shape when calendar.txt carries the service days; the parse
// serves what the feed publishes instead of refusing the shape the GTFS
// allows.
func TestParseAcceptsAFeedWithoutCalendarDates(t *testing.T) {
	body := testZip(t, map[string]string{
		"routes.txt":     "route_id,route_short_name,route_long_name,route_type\nR,1,Uno,0\n",
		"stops.txt":      "stop_id,stop_name,stop_lat,stop_lon,zone_id\n1,Parada,38.3,-0.4,A\n",
		"trips.txt":      "route_id,service_id,trip_id,trip_headsign\nR,1130,T,Casa\n",
		"stop_times.txt": "trip_id,arrival_time,departure_time,stop_id,stop_sequence\nT,06:00:00,06:00:00,1,1\n",
		"calendar.txt":   "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n1130,1,0,0,0,0,0,0,20261201,20261231\n",
	})
	retrieved := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	feed, err := parseGTFS(body, retrieved, FeedURL)
	if err != nil {
		t.Fatalf("parseGTFS: %v", err)
	}
	if !feed.ServiceDays["1130"]["20261214"] {
		t.Error("the Monday flag of the calendar did not reach 20261214")
	}
}

// TestParseRejectsAStopTimeWithoutItsTrip: the referential integrity the
// GTFS shape promises — every stop_time names a trip of trips.txt — is part
// of the documented shape; a dangling pass stops the parse with
// source_changed instead of being served as a departure without a line.
func TestParseRejectsAStopTimeWithoutItsTrip(t *testing.T) {
	body := testZip(t, map[string]string{
		"routes.txt":     "route_id,route_short_name,route_long_name,route_type\nR,1,Uno,0\n",
		"stops.txt":      "stop_id,stop_name,stop_lat,stop_lon,zone_id\n1,Parada,38.3,-0.4,A\n",
		"trips.txt":      "route_id,service_id,trip_id,trip_headsign\nR,1130,T,Casa\n",
		"stop_times.txt": "trip_id,arrival_time,departure_time,stop_id,stop_sequence\nT,06:00:00,06:00:00,1,1\nFANTASMA,06:10:00,06:10:00,1,2\n",
		"calendar.txt":   "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n1130,1,0,0,0,0,0,0,20261201,20261231\n",
	})
	retrieved := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	_, err := parseGTFS(body, retrieved, FeedURL)
	assertChanged(t, err)
}

// assertChanged pins the typed error of a shape change: message in Spanish,
// source_changed, exit code 7.
func assertChanged(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected a source_changed error, got nil")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error is not a typed errs.Error: %v", err)
	}
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("type %q, want source_changed (exit 7)", e.Type)
	}
	if errs.ExitCode(e.Type) != 7 {
		t.Errorf("exit code %d, want 7", errs.ExitCode(e.Type))
	}
}

// testZip builds a GTFS ZIP in memory out of the given files, for the shape
// guards.
func testZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, content := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatalf("creating %s: %v", name, err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("closing the zip: %v", err)
	}
	return buf.Bytes()
}
