package movilidad

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// The real GTFS the owner captured from the NAP on 2026-12-15
// (testdata/bus/Vectalia_Alicante.zip, ficha in testdata/bus/README.md).
// The test reads the committed ZIP bytes through the same parser the tram
// feed uses — no second parser (MOV-01 T2) and no extracted copy of the
// capture in the tree — and pins the facts the feed itself carries, so a
// feed republished with another shape stops the suite instead of serving a
// different timetable as if it were the same one.
const busCapturePath = "../../../testdata/bus/Vectalia_Alicante.zip"

// busCaptureMembers are the seven members the capture carries, in the order
// the ZIP lists them; the test pins the list, so a feed that gains or loses
// a file is noticed.
var busCaptureMembers = []string{
	"agency.txt", "calendar_dates.txt", "routes.txt", "shapes.txt",
	"stops.txt", "stop_times.txt", "trips.txt",
}

// TestBusCaptureParsesTheRealFeed reads the real capture of the NAP dataset
// 1392 and asserts the counts and rows the ficha documents: one agency
// (UTE MIA), 29 routes, 657 stops, 5 915 trips, 151 624 passes, and the
// calendar carried by calendar_dates.txt alone (the capture has no
// calendar.txt).
func TestBusCaptureParsesTheRealFeed(t *testing.T) {
	_, feed := busCaptureParsed(t)
	if got, want := len(feed.Routes), 29; got != want {
		t.Errorf("routes: got %d, want %d", got, want)
	}
	if got, want := len(feed.Stops), 657; got != want {
		t.Errorf("stops: got %d, want %d", got, want)
	}
	if got, want := len(feed.Trips), 5915; got != want {
		t.Errorf("trips: got %d, want %d", got, want)
	}
	if got, want := len(feed.StopTimes), 657; got != want {
		t.Errorf("stops with passes: got %d, want %d (every stop of stops.txt carries passes)", got, want)
	}
	total := 0
	for _, times := range feed.StopTimes {
		total += len(times)
	}
	if got, want := total, 151624; got != want {
		t.Errorf("passes: got %d, want %d", got, want)
	}
	if len(feed.ServiceDays) == 0 {
		t.Error("the capture carries calendar_dates.txt only and the parse left no service days")
	}
}

// TestBusCaptureAgency: the agency the feed names is the one the owner saw
// at capture time — UTE MIA, with the operator URL and the Madrid timezone.
// agency.txt is read straight out of the ZIP: the capture is never extracted
// into the tree (its phone and e-mail fields would trip scan_pii.sh).
func TestBusCaptureAgency(t *testing.T) {
	body, err := os.ReadFile(busCapturePath)
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("opening the capture: %v", err)
	}
	if len(zr.File) != len(busCaptureMembers) {
		t.Fatalf("the capture carries %d members, want %d", len(zr.File), len(busCaptureMembers))
	}
	for i, name := range busCaptureMembers {
		if zr.File[i].Name != name {
			t.Errorf("member %d is %q, want %q", i, zr.File[i].Name, name)
		}
	}
	var agency []byte
	for _, f := range zr.File {
		if f.Name != "agency.txt" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("opening agency.txt: %v", err)
		}
		agency, err = io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("reading agency.txt: %v", err)
		}
	}
	if agency == nil {
		t.Fatal("the capture carries no agency.txt")
	}
	table, rows, err := csvTable("agency.txt", agency, []string{"agency_name", "agency_url", "agency_timezone"})
	if err != nil {
		t.Fatalf("reading the agency table: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("agency.txt carries %d rows, want 1", len(rows))
	}
	if got := cell(rows[0], table, "agency_name"); got != "UTE MIA" {
		t.Errorf("agency_name %q, want UTE MIA", got)
	}
	if got := cell(rows[0], table, "agency_url"); got != "https://alicante.vectalia.es/" {
		t.Errorf("agency_url %q, want the operator URL", got)
	}
	if got := cell(rows[0], table, "agency_timezone"); got != "Europe/Madrid" {
		t.Errorf("agency_timezone %q, want Europe/Madrid", got)
	}
}

// TestBusCaptureConcreteRows pins the concrete rows the ficha names: the
// stop 2501 (MAISONNAVE-PORTUGAL) with its 151 scheduled passes, and the
// route 001 (short name 01, SAN GABRIEL - CIUDAD ELEGIDA) with its colors.
func TestBusCaptureConcreteRows(t *testing.T) {
	_, feed := busCaptureParsed(t)
	stop, ok := feed.Stop("2501")
	if !ok {
		t.Fatal("stop 2501 is not in the capture")
	}
	if stop.Name != "MAISONNAVE-PORTUGAL" {
		t.Errorf("stop 2501 name %q, want MAISONNAVE-PORTUGAL", stop.Name)
	}
	if stop.Lat == nil || *stop.Lat != 38.3434 {
		t.Errorf("stop 2501 lat %v, want 38.3434", stop.Lat)
	}
	if stop.Lon == nil || *stop.Lon != -0.491749 {
		t.Errorf("stop 2501 lon %v, want -0.491749", stop.Lon)
	}
	if got, want := len(feed.StopTimes["2501"]), 151; got != want {
		t.Errorf("stop 2501 passes: got %d, want %d", got, want)
	}
	route, ok := feed.Route("001")
	if !ok {
		t.Fatal("route 001 is not in the capture")
	}
	if route.ShortName != "01" || route.LongName != "SAN GABRIEL - CIUDAD ELEGIDA" {
		t.Errorf("route 001 is %q / %q, want 01 / SAN GABRIEL - CIUDAD ELEGIDA", route.ShortName, route.LongName)
	}
	if route.Color != "5494CF" || route.TextColor != "FFFFFF" {
		t.Errorf("route 001 colors %q / %q, want 5494CF / FFFFFF", route.Color, route.TextColor)
	}
}

// TestBusCaptureReferentialIntegrityAndServiceDays walks the feed the real
// capture parses into: every trip names a route of routes.txt, the service
// the example trip 623563 names runs on 2026-12-13 (the day the feed is
// stamped), the calendar is calendar_dates.txt alone, and the runs that
// cross midnight keep their schedule hour (30 h appear in the capture).
func TestBusCaptureReferentialIntegrityAndServiceDays(t *testing.T) {
	body, err := os.ReadFile(busCapturePath)
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("opening the capture: %v", err)
	}
	for _, f := range zr.File {
		if f.Name == "calendar.txt" {
			t.Error("the capture carries calendar.txt; the ficha documents a calendar_dates.txt-only feed")
		}
		if !bytes.HasSuffix([]byte(f.Name), []byte(".txt")) {
			continue
		}
		rc, _ := f.Open()
		data, rerr := io.ReadAll(rc)
		_ = rc.Close()
		if rerr != nil {
			t.Fatalf("reading %s: %v", f.Name, rerr)
		}
		if !bytes.HasPrefix(data, []byte("\xef\xbb\xbf")) {
			t.Errorf("%s lost its UTF-8 BOM: the capture the parser handles carries BOM headers", f.Name)
		}
		if f.Name == fileRoutes {
			// The ficha says every route of this feed is route_type 3 (bus).
			// The parser does not keep the column, so it is pinned here.
			bad, rterr := busRouteTypeNot3(data)
			if rterr != nil {
				t.Fatalf("reading routes.txt route_type: %v", rterr)
			}
			if bad != 0 {
				t.Errorf("routes.txt carries %d rows whose route_type is not 3", bad)
			}
		}
	}
	_, feed := busCaptureParsed(t)
	dangling := 0
	for _, trip := range feed.Trips {
		if _, ok := feed.Route(trip.RouteID); !ok {
			dangling++
		}
	}
	if dangling != 0 {
		t.Errorf("%d trips name a route_id routes.txt does not carry", dangling)
	}
	trip, ok := feed.Trips["623563"]
	if !ok {
		t.Fatal("trip 623563 is not in the capture")
	}
	if trip.RouteID != "022" || trip.ServiceID != "5889" || trip.Headsign != "PLAYA SAN JUAN" {
		t.Errorf("trip 623563 is %+v, want route 022, service 5889, headsign PLAYA SAN JUAN", trip)
	}
	if !feed.ServiceDays[trip.ServiceID]["20261213"] {
		t.Errorf("service 5889 does not run on 20261213, though the feed is stamped that day")
	}
	pastMidnight := 0
	for _, times := range feed.StopTimes {
		for _, st := range times {
			if st.DepartureMinutes >= 24*60 {
				pastMidnight++
			}
		}
	}
	if pastMidnight == 0 {
		t.Error("no pass keeps a schedule hour of 24 or more, though the capture carries runs past midnight")
	}
}

var (
	errNoRouteRows       = errors.New("routes.txt has no route rows")
	errNoRouteTypeColumn = errors.New("routes.txt has no route_type column")
)

// busRouteTypeNot3 counts the rows of routes.txt whose route_type column is
// not 3 (bus), the only type this feed carries; it also fails when the
// column or the rows are missing, so the count cannot be vacuously zero.
func busRouteTypeNot3(data []byte) (int, error) {
	trimmed := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	r := csv.NewReader(bytes.NewReader(trimmed))
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return 0, err
	}
	if len(rows) < 2 {
		return 0, errNoRouteRows
	}
	col := -1
	for i, name := range rows[0] {
		if strings.TrimSpace(name) == "route_type" {
			col = i
		}
	}
	if col < 0 {
		return 0, errNoRouteTypeColumn
	}
	bad := 0
	for _, row := range rows[1:] {
		if col >= len(row) || strings.TrimSpace(row[col]) != "3" {
			bad++
		}
	}
	return bad, nil
}

// busCaptureParsed reads and parses the committed capture once for the whole
// package. Parsing 151k stop_times three times made this package heavy enough
// to disturb the timing-sensitive suites that run beside it in `go test ./...`
// (the search performance test of internal/store missed its 100 ms budget on
// the CI runner), so the ZIP is read and parsed once and shared.
var (
	busCaptureOnce sync.Once
	busCaptureBody []byte
	busCaptureFeed Feed
	busCaptureErr  error
)

func busCaptureParsed(t *testing.T) ([]byte, Feed) {
	t.Helper()
	busCaptureOnce.Do(func() {
		busCaptureBody, busCaptureErr = os.ReadFile(busCapturePath)
		if busCaptureErr != nil {
			return
		}
		busCaptureFeed, busCaptureErr = parseGTFS(busCaptureBody, time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC), BusDatasetURL)
	})
	if busCaptureErr != nil {
		t.Fatalf("parsing the committed capture: %v", busCaptureErr)
	}
	return busCaptureBody, busCaptureFeed
}
