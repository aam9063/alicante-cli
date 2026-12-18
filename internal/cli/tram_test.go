package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// tramFeedURL is the canonical URL of the GTFS feed the meta and the sample
// carry (the cli package talks to internal/app only, AGENTS §5.1, so the
// constant lives here as a literal like every other source URL in the
// golden samples).
const tramFeedURL = "http://www.tramalicante.es/google_transit_feed/google_transit.zip"

// tramGoldenTime is the fetch moment the goldens and the sample result pin,
// so they never depend on the clock: the capture instant plus one minute
// (P-08). The capture is the GTFS the operator published on 2026-12-13.
var tramGoldenTime = time.Date(2026, 12, 13, 9, 1, 0, 0, model.Madrid())

// sampleTramResult builds a deterministic TramResult for the goldens: two
// stops of the listing view, with the routes and zones the timetable
// publishes; the departures view adds the next passes of the first stop,
// including the 24:30 run of the night (MOV-02 S5).
func sampleTramResult() app.TramResult {
	retrieved := tramGoldenTime
	color := "CE142B"
	text := "FFFFFF"
	color2 := "00B23C"
	deps := []app.TramArrival{
		{ID: "T1@2@1", Source: "SRC-MOV", SourceURL: tramFeedURL, RetrievedAt: retrieved,
			StopID: "2", StopName: "Alicante - Luceros", TripID: "T1", Line: "1",
			Headsign: "Benidorm", ArrivalTime: "15:05", DepartureTime: "15:05"},
		{ID: "T2@2@2", Source: "SRC-MOV", SourceURL: tramFeedURL, RetrievedAt: retrieved,
			StopID: "2", StopName: "Alicante - Luceros", TripID: "T2", Line: "2",
			Headsign: "Sant Vicent del Raspeig", ArrivalTime: "16:00", DepartureTime: "16:00"},
		{ID: "T5@2@3", Source: "SRC-MOV", SourceURL: tramFeedURL, RetrievedAt: retrieved,
			StopID: "2", StopName: "Alicante - Luceros", TripID: "T5", Line: "1",
			Headsign: "El Campello", ArrivalTime: "24:30", DepartureTime: "24:30"},
	}
	notice := "Próximos según el horario publicado; el operador no publica posiciones en vivo. La hora de referencia es 15:00 (la del reloj). Los tiempos son los del horario (GTFS) del día de servicio 2026-12-13; no se calculan retrasos ni posiciones."
	return app.TramResult{
		Stops: []app.TramStop{
			{
				ID: "2", Source: "SRC-MOV", SourceURL: tramFeedURL, RetrievedAt: retrieved,
				Name: "Alicante - Luceros",
				Lat:  ptrTramFloat(38.3459892273), Lon: ptrTramFloat(-0.4906579852), Zone: ptrTramString("A"),
				Routes: []app.TramRoute{
					{ID: "A1-2-17", ShortName: "1", LongName: "1 - El Campello - Alicante - Luceros", Color: &color, TextColor: &text},
					{ID: "A2-124-2", ShortName: "2", LongName: "2 - Sant Vicent del Raspeig - Alicante - Luceros", Color: &color2, TextColor: &text},
				},
				Departures:     deps,
				HasPassesToday: true,
			},
			{
				ID: "33", Source: "SRC-MOV", SourceURL: tramFeedURL, RetrievedAt: retrieved,
				Name: "Benidorm",
				Lat:  ptrTramFloat(38.5481071472), Lon: ptrTramFloat(-0.1347540021), Zone: ptrTramString("B"),
				Routes: []app.TramRoute{
					{ID: "A1-33-2", ShortName: "1", LongName: "1 - Benidorm - Alicante - Luceros", Color: &color, TextColor: &text},
				},
				HasPassesToday: true,
			},
		},
		Meta: output.Meta{
			Source:      "SRC-MOV",
			SourceURL:   tramFeedURL,
			RetrievedAt: tramGoldenTime.Format(time.RFC3339),
			Attribution: "Horario del TRAM: lo publica el operador en tramalicante.es (GTFS)",
			Notice:      &notice,
		}.WithAge(tramGoldenTime),
	}
}

func ptrTramFloat(v float64) *float64 { return &v }

func ptrTramString(v string) *string { return &v }

// TestGoldenTramText pins the readable render of the listing view: header
// with the count, one block per stop with its lines and zone, footer with
// the attribution and the freshness.
func TestGoldenTramText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderTramText(&buf, sampleTramResult(), false); err != nil {
		t.Fatalf("renderTramText: %v", err)
	}
	checkGolden(t, "tram.txt", buf.String())
}

// TestGoldenTramJSON pins the §6.1 envelope of the listing view.
func TestGoldenTramJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderTramEnvelope(&buf, sampleTramResult(), false); err != nil {
		t.Fatalf("renderTramEnvelope: %v", err)
	}
	checkGolden(t, "tram.json", buf.String())
}

// TestGoldenTramJSONL pins the one-envelope-per-line contract (CORE-01).
func TestGoldenTramJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderTramJSONL(&buf, sampleTramResult(), false); err != nil {
		t.Fatalf("renderTramJSONL: %v", err)
	}
	checkGolden(t, "tram.jsonl", buf.String())
}

// TestGoldenTramDeparturesText pins the readable render of the departures
// view: the next passes of every matched stop, with the schedule hour the
// timetable publishes (the 24:30 run keeps it, MOV-02 S5), and the two empty
// reasons named apart: no service today, or no departures left.
func TestGoldenTramDeparturesText(t *testing.T) {
	res := sampleTramResult()
	res.Stops = append(res.Stops, app.TramStop{
		ID: "17", Source: "SRC-MOV", SourceURL: tramFeedURL, RetrievedAt: tramGoldenTime,
		Name: "El Campello", Zone: ptrTramString("A T1"),
	})
	var buf bytes.Buffer
	if err := renderTramText(&buf, res, true); err != nil {
		t.Fatalf("renderTramText: %v", err)
	}
	checkGolden(t, "tram-departures.txt", buf.String())
}

// TestGoldenTramDeparturesJSON pins the §6.1 envelope of the departures
// view: one arrival item per passing, each naming its stop.
func TestGoldenTramDeparturesJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderTramEnvelope(&buf, sampleTramResult(), true); err != nil {
		t.Fatalf("renderTramEnvelope: %v", err)
	}
	checkGolden(t, "tram-departures.json", buf.String())
}

// TestTramStopsValidateAgainstTheirSchema: the rendered stop items validate
// against schemas/stop.json (P-09), completed by MOV-02 with only the fields
// the GTFS publishes (S6).
func TestTramStopsValidateAgainstTheirSchema(t *testing.T) {
	validateTramItemsAgainst(t, "stop", sampleTramResult(), false)
}

// TestTramArrivalsValidateAgainstTheirSchema: the rendered arrival items of
// the departures view validate against schemas/arrival.json (P-09, S6).
func TestTramArrivalsValidateAgainstTheirSchema(t *testing.T) {
	validateTramItemsAgainst(t, "arrival", sampleTramResult(), true)
}

// validateTramItemsAgainst renders the given view and validates every data
// item of the envelope against schemas/<name>.json.
func validateTramItemsAgainst(t *testing.T, name string, res app.TramResult, departures bool) {
	t.Helper()
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", name+".json"))
	if err != nil {
		t.Fatalf("reading schemas/%s.json: %v", name, err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/%s.json: %v", name, err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/"+name+".json", doc)
	sch, err := compiler.Compile("schemas/" + name + ".json")
	if err != nil {
		t.Fatalf("compiling schemas/%s.json: %v", name, err)
	}
	var buf bytes.Buffer
	if err := renderTramEnvelope(&buf, res, departures); err != nil {
		t.Fatalf("renderTramEnvelope: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) == 0 {
		t.Fatalf("the envelope carries no data item to validate against %s", name)
	}
	for i, raw := range envelope.Data {
		item, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("parsing data item %d: %v", i, err)
		}
		if err := sch.Validate(item); err != nil {
			t.Errorf("data item %d does not validate against schemas/%s.json: %v", i, name, err)
		}
	}
}

// TestTramFlagsRegistered: the row is a real body, not the
// not-implemented stub of the registration table.
func TestTramFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "tram")
	if cmd == nil {
		t.Fatal("the tram command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the tram row is still marked not-implemented")
	}
	for _, flag := range []string{"route", "stop", "at"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("the tram row does not carry --%s", flag)
		}
	}
}

// withTramClock installs a clock fixed at the day the capture covers
// (2026-12-13, a Sunday service 1259 runs on), so the day of service and the
// reference hour of the end-to-end runs never depend on the real clock.
func withTramClock(t *testing.T) {
	t.Helper()
	previous := newApp
	fixed := time.Date(2026, 12, 13, 12, 0, 0, 0, model.Madrid())
	newApp = func(version string, opts ...app.Option) *app.App {
		return app.New(version, append(opts, app.WithClock(func() time.Time { return fixed }))...)
	}
	t.Cleanup(func() { newApp = previous })
}

// tramCaptureServer serves the committed capture the way the operator serves
// it: the whole GTFS in one ZIP download (MOV-02 S2). The host is
// 127.0.0.1, the only host a test may touch (AGENTS.md §5.1).
func tramCaptureServer(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "tram", "google_transit.zip"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/zip")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// TestTramEndToEndServesTheCapture: over the real capture, the listing
// serves the 70 stops of the timetable and the departures view serves the
// next passes of the matched stop with the schedule hour (MOV-02 S2, S5).
func TestTramEndToEndServesTheCapture(t *testing.T) {
	withTramClock(t)
	t.Setenv("ALICANTE_BASE_URL_TRAM", tramCaptureServer(t))
	stdout, stderr, code := runMain("tram", "--json")
	if code != 0 {
		t.Fatalf("tram: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Routes []struct {
				ShortName string `json:"short_name"`
			} `json:"routes"`
		} `json:"data"`
		Meta struct {
			Source      string `json:"source"`
			Attribution string `json:"attribution"`
			Notice      string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" {
		t.Errorf("schema_version %q, want 1", envelope.SchemaVersion)
	}
	if len(envelope.Data) != 70 {
		t.Fatalf("data carries %d stops, want the 70 of the capture", len(envelope.Data))
	}
	if envelope.Meta.Source != "SRC-MOV" {
		t.Errorf("meta source %q", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.Notice, "según el horario publicado; el operador no publica posiciones en vivo") {
		t.Errorf("the notice misses the words of MOV-02 S3: %q", envelope.Meta.Notice)
	}

	// The departures view: stop 2 (Alicante - Luceros) at 12:00 of the
	// capture's Sunday; the first pass is the 12:01 of line 4.
	stdout, stderr, code = runMain("tram", "--stop", "luceros", "--at", "12:00", "--json")
	if code != 0 {
		t.Fatalf("tram --stop luceros: exit code %d, stderr %q", code, stderr)
	}
	var arrivals struct {
		Data []struct {
			ID            string `json:"id"`
			StopID        string `json:"stop_id"`
			Line          string `json:"line"`
			Headsign      string `json:"headsign"`
			DepartureTime string `json:"departure_time"`
		} `json:"data"`
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &arrivals); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(arrivals.Data) == 0 {
		t.Fatal("the departures view served no arrival")
	}
	first := arrivals.Data[0]
	if first.StopID != "2" || first.Line != "4" || first.Headsign != "Alicante - Luceros" || first.DepartureTime != "12:01" {
		t.Errorf("first arrival %+v, want the 12:01 of line 4 towards Alicante - Luceros", first)
	}
	for _, a := range arrivals.Data {
		if a.DepartureTime < "12:00" {
			t.Errorf("arrival %s departs before the reference hour", a.ID)
		}
	}
	if !strings.Contains(arrivals.Meta.Notice, "La hora de referencia es 12:00 (la pedida con --at)") {
		t.Errorf("the notice does not name the --at hour: %q", arrivals.Meta.Notice)
	}
}

// TestTramUnknownStopIsEmptyWithNotice: a stop the name filter does not
// match is an empty success whose notice says so, exit 0, never an error
// (MOV-02 S4).
func TestTramUnknownStopIsEmptyWithNotice(t *testing.T) {
	withTramClock(t)
	t.Setenv("ALICANTE_BASE_URL_TRAM", tramCaptureServer(t))
	stdout, stderr, code := runMain("tram", "--stop", "centro", "--json")
	if code != 0 {
		t.Fatalf("tram --stop centro: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 0 {
		t.Fatalf("data carries %d stops for a filter that matches nothing", len(envelope.Data))
	}
	if !strings.Contains(envelope.Meta.Notice, "Ninguna parada casa con «centro»") {
		t.Errorf("the notice does not name the empty filter: %q", envelope.Meta.Notice)
	}
}

// TestTramOfflineIsAUsageError: the timetable has no persistent cache, so
// --offline is a usage error, exit 2, and nothing reaches the source.
func TestTramOfflineIsAUsageError(t *testing.T) {
	stdout, stderr, code := runMain("tram", "--offline")
	if code != 2 {
		t.Fatalf("tram --offline: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stdout+stderr, "no tiene caché persistente") {
		t.Errorf("the usage error does not say why --offline cannot serve: %q %q", stdout, stderr)
	}
}

// TestTramAtFlagRejectsAnUnreadableHour: --at is an HH:MM flag; anything
// else is a usage error, exit 2 (MOV-02 S4).
func TestTramAtFlagRejectsAnUnreadableHour(t *testing.T) {
	_, stderr, code := runMain("tram", "--stop", "luceros", "--at", "mañana")
	if code != 2 {
		t.Fatalf("tram --at mañana: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "--at") {
		t.Errorf("the usage error does not name the flag: %q", stderr)
	}
}

// TestTramJSONAndJSONLAreExclusive: the two contract flags together are a
// usage error, exit 2 (§5.2).
func TestTramJSONAndJSONLAreExclusive(t *testing.T) {
	withTramClock(t)
	t.Setenv("ALICANTE_BASE_URL_TRAM", tramCaptureServer(t))
	_, _, code := runMain("tram", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("tram --json --jsonl: exit code %d, want 2 (usage)", code)
	}
}

// TestTramTruncatedListSaysSo pins review JD-A-001: a list cut by --limit is
// never presented as the whole timetable.
func TestTramTruncatedListSaysSo(t *testing.T) {
	stop := app.TramStop{
		ID: "1", Name: "Alicante - Luceros", HasPassesToday: true, DeparturesTruncated: true,
		Departures: []app.TramArrival{{DepartureTime: "12:01", Line: "4", Headsign: "Alicante - Luceros"}},
	}
	var buf bytes.Buffer
	if err := renderTramDepartures(&buf, stop); err != nil {
		t.Fatalf("renderTramDepartures: %v", err)
	}
	if !strings.Contains(buf.String(), "cortada por --limit") {
		t.Errorf("the readable list %q does not say it was cut", buf.String())
	}
}
