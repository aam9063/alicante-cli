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

// busDatasetURL is the canonical URL of the feed the meta and the sample
// carry (the cli package talks to internal/app only, AGENTS §5.1, so the
// constant lives here as a literal like every other source URL in the
// golden samples).
const busDatasetURL = "https://nap.transportes.gob.es/ConjuntoDato/Detail/1392"

// busGoldenTime is the fetch moment the goldens and the sample result pin,
// so they never depend on the clock (P-08).
var busGoldenTime = time.Date(2026, 12, 13, 9, 1, 0, 0, model.Madrid())

// busGoldenNotice is the notice the use case composes for a listing without
// filters: the two fixed sentences of MOV-01 S9.
const busGoldenNotice = "Los tiempos son los del horario publicado (GTFS), no llegadas en tiempo real: el conjunto 1392 del NAP no publica GTFS-Realtime. El horario lo publica Vectalia / UTE MIA en el NAP; la reutilización lleva la atribución «Powered by MITRAMS» (https://nap.transportes.gob.es/ConjuntoDato/Detail/1392) y las condiciones propias del operador no están publicadas."

// busSampleNotice is the pointer of busGoldenNotice for the sample.
var busSampleNotice = busGoldenNotice

// busGoldenAttribution is the attribution the use case carries.
const busGoldenAttribution = "Horario del bus urbano: conjunto 1392 del NAP, publicado por Vectalia / UTE MIA · atribución «Powered by MITRAMS» · https://nap.transportes.gob.es/ConjuntoDato/Detail/1392"

// sampleBusStops builds a deterministic BusStopsResult for the goldens: two
// stops of the listing, with the lines and zones the timetable publishes.
func sampleBusStops() app.BusStopsResult {
	retrieved := busGoldenTime
	color := "CE142B"
	text := "FFFFFF"
	return app.BusStopsResult{
		Stops: []app.BusStop{
			{
				ID: "108", Source: "SRC-MOV", SourceURL: busDatasetURL, RetrievedAt: retrieved,
				Name: "Aeropuerto - Salidas",
				Lat:  ptrBusFloat(38.2822), Lon: ptrBusFloat(-0.5584),
				Routes: []app.BusRoute{
					{ID: "VEC-C6-1", ShortName: "C6", LongName: "Alicante - Aeropuerto", Color: &color, TextColor: &text},
				},
			},
			{
				ID: "102", Source: "SRC-MOV", SourceURL: busDatasetURL, RetrievedAt: retrieved,
				Name: "Plaza de los Estudiantes",
				Lat:  ptrBusFloat(38.3452), Lon: ptrBusFloat(-0.4866), Zone: ptrBusString("A"),
				Routes: []app.BusRoute{
					{ID: "VEC-B21", ShortName: "21", LongName: "Playa San Juan"},
					{ID: "VEC-C6-1", ShortName: "C6", LongName: "Alicante - Aeropuerto", Color: &color, TextColor: &text},
				},
			},
		},
		Meta: output.Meta{
			Source:      "SRC-MOV",
			SourceURL:   busDatasetURL,
			RetrievedAt: busGoldenTime.Format(time.RFC3339),
			Attribution: busGoldenAttribution,
			Notice:      &busSampleNotice,
		}.WithAge(busGoldenTime),
	}
}

// sampleBusArrivals builds a deterministic BusArrivalsResult for the goldens:
// the departures view of one stop, with the scheduled times of the day of
// service.
func sampleBusArrivals() app.BusArrivalsResult {
	retrieved := busGoldenTime
	notice := "Los tiempos son los del horario publicado (GTFS), no llegadas en tiempo real: el conjunto 1392 del NAP no publica GTFS-Realtime. El horario lo publica Vectalia / UTE MIA en el NAP; la reutilización lleva la atribución «Powered by MITRAMS» (https://nap.transportes.gob.es/ConjuntoDato/Detail/1392) y las condiciones propias del operador no están publicadas. La hora de referencia es 09:00 (la pedida con --at). El día de servicio es 2026-12-13, según el calendario del propio horario."
	return app.BusArrivalsResult{
		Stop: app.BusStop{
			ID: "102", Source: "SRC-MOV", SourceURL: busDatasetURL, RetrievedAt: retrieved,
			Name: "Plaza de los Estudiantes",
			Lat:  ptrBusFloat(38.3452), Lon: ptrBusFloat(-0.4866), Zone: ptrBusString("A"),
			Routes: []app.BusRoute{
				{ID: "VEC-C6-1", ShortName: "C6", LongName: "Alicante - Aeropuerto"},
			},
		},
		Departures: []app.BusArrival{
			{ID: "B1@102@1", Source: "SRC-MOV", SourceURL: busDatasetURL, RetrievedAt: retrieved,
				StopID: "102", StopName: "Plaza de los Estudiantes", TripID: "B1", Line: "C6",
				Headsign: "Aeropuerto", ArrivalTime: "09:10", DepartureTime: "09:10"},
			{ID: "B2@102@2", Source: "SRC-MOV", SourceURL: busDatasetURL, RetrievedAt: retrieved,
				StopID: "102", StopName: "Plaza de los Estudiantes", TripID: "B2", Line: "C6",
				Headsign: "Aeropuerto", ArrivalTime: "09:45", DepartureTime: "09:45"},
		},
		Meta: output.Meta{
			Source:      "SRC-MOV",
			SourceURL:   busDatasetURL,
			RetrievedAt: busGoldenTime.Format(time.RFC3339),
			Attribution: busGoldenAttribution,
			Notice:      &notice,
		}.WithAge(busGoldenTime),
	}
}

// sampleBusRoute builds a deterministic BusRouteResult for the goldens: one
// line with its two stops in the order the timetable traverses them.
func sampleBusRoute() app.BusRouteResult {
	notice := "Los tiempos son los del horario publicado (GTFS), no llegadas en tiempo real: el conjunto 1392 del NAP no publica GTFS-Realtime. El horario lo publica Vectalia / UTE MIA en el NAP; la reutilización lleva la atribución «Powered by MITRAMS» (https://nap.transportes.gob.es/ConjuntoDato/Detail/1392) y las condiciones propias del operador no están publicadas. Línea servida: C6 (Alicante - Aeropuerto)."
	stops := sampleBusStops().Stops
	return app.BusRouteResult{
		Route: app.BusRoute{
			ID: "VEC-C6-1", ShortName: "C6", LongName: "Alicante - Aeropuerto",
		},
		Stops: []app.BusStop{stops[1], stops[0]},
		Meta: output.Meta{
			Source:      "SRC-MOV",
			SourceURL:   busDatasetURL,
			RetrievedAt: busGoldenTime.Format(time.RFC3339),
			Attribution: busGoldenAttribution,
			Notice:      &notice,
		}.WithAge(busGoldenTime),
	}
}

func ptrBusFloat(v float64) *float64 { return &v }

func ptrBusString(v string) *string { return &v }

// TestGoldenBusStopsText pins the readable render of the listing.
func TestGoldenBusStopsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBusStopsText(&buf, sampleBusStops()); err != nil {
		t.Fatalf("renderBusStopsText: %v", err)
	}
	checkGolden(t, "bus-stops.txt", buf.String())
}

// TestGoldenBusStopsJSON pins the §6.1 envelope of the listing.
func TestGoldenBusStopsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBusStopsEnvelope(&buf, sampleBusStops()); err != nil {
		t.Fatalf("renderBusStopsEnvelope: %v", err)
	}
	checkGolden(t, "bus-stops.json", buf.String())
}

// TestGoldenBusStopsJSONL pins the one-envelope-per-line contract (CORE-01).
func TestGoldenBusStopsJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBusStopsJSONL(&buf, sampleBusStops()); err != nil {
		t.Fatalf("renderBusStopsJSONL: %v", err)
	}
	checkGolden(t, "bus-stops.jsonl", buf.String())
}

// TestGoldenBusArrivalsText pins the readable render of the departures view.
func TestGoldenBusArrivalsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBusArrivalsText(&buf, sampleBusArrivals()); err != nil {
		t.Fatalf("renderBusArrivalsText: %v", err)
	}
	checkGolden(t, "bus-arrivals.txt", buf.String())
}

// TestGoldenBusArrivalsJSON pins the §6.1 envelope of the departures view.
func TestGoldenBusArrivalsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBusArrivalsEnvelope(&buf, sampleBusArrivals()); err != nil {
		t.Fatalf("renderBusArrivalsEnvelope: %v", err)
	}
	checkGolden(t, "bus-arrivals.json", buf.String())
}

// TestGoldenBusArrivalsJSONL pins the one-envelope-per-line contract.
func TestGoldenBusArrivalsJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBusArrivalsJSONL(&buf, sampleBusArrivals()); err != nil {
		t.Fatalf("renderBusArrivalsJSONL: %v", err)
	}
	checkGolden(t, "bus-arrivals.jsonl", buf.String())
}

// TestGoldenBusRouteText pins the readable render of the route view.
func TestGoldenBusRouteText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBusRouteText(&buf, sampleBusRoute()); err != nil {
		t.Fatalf("renderBusRouteText: %v", err)
	}
	checkGolden(t, "bus-route.txt", buf.String())
}

// TestGoldenBusRouteJSON pins the §6.1 envelope of the route view: the data
// items are the stops of the line, and the notice names the line served.
func TestGoldenBusRouteJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBusRouteEnvelope(&buf, sampleBusRoute()); err != nil {
		t.Fatalf("renderBusRouteEnvelope: %v", err)
	}
	checkGolden(t, "bus-route.json", buf.String())
}

// TestGoldenBusRouteJSONL pins the one-envelope-per-line contract of the
// route view: the render path existed with no golden and no test, so a
// regression there would have passed CI green (JD-A-003).
func TestGoldenBusRouteJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBusRouteJSONL(&buf, sampleBusRoute()); err != nil {
		t.Fatalf("renderBusRouteJSONL: %v", err)
	}
	checkGolden(t, "bus-route.jsonl", buf.String())
}

// TestBusStopsValidateAgainstTheirSchema: the rendered stop items validate
// against schemas/bus_stop.json (P-09, MOV-01).
func TestBusStopsValidateAgainstTheirSchema(t *testing.T) {
	validateBusItemsAgainst(t, "bus_stop", func(w *bytes.Buffer) error {
		return renderBusStopsEnvelope(w, sampleBusStops())
	})
}

// TestBusArrivalsValidateAgainstTheirSchema: the rendered arrival items of
// the departures view validate against schemas/bus_arrival.json (P-09).
func TestBusArrivalsValidateAgainstTheirSchema(t *testing.T) {
	validateBusItemsAgainst(t, "bus_arrival", func(w *bytes.Buffer) error {
		return renderBusArrivalsEnvelope(w, sampleBusArrivals())
	})
}

// TestBusRouteStopsValidateAgainstTheirSchema: the data items of the route
// view are stops, so they validate against schemas/bus_stop.json.
func TestBusRouteStopsValidateAgainstTheirSchema(t *testing.T) {
	validateBusItemsAgainst(t, "bus_stop", func(w *bytes.Buffer) error {
		return renderBusRouteEnvelope(w, sampleBusRoute())
	})
}

// validateBusItemsAgainst renders the given view and validates every data
// item of the envelope against schemas/<name>.json.
func validateBusItemsAgainst(t *testing.T, name string, render func(*bytes.Buffer) error) {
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
	if err := render(&buf); err != nil {
		t.Fatalf("render: %v", err)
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

// TestBusRowIsAFamilyRoot: the row carries its three hidden subcommands and
// refuses to answer bare (MOV-01).
func TestBusRowIsAFamilyRoot(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "bus")
	if cmd == nil {
		t.Fatal("the bus command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the bus row is still marked not-implemented")
	}
	for _, sub := range []string{"stops", "arrivals", "route"} {
		found := false
		for _, c := range cmd.Commands() {
			if c.Name() == sub {
				found = true
			}
		}
		if !found {
			t.Errorf("the bus row does not carry the subcommand %s", sub)
		}
	}
}

// TestBusBareRowAndUnknownSubcommandRefuse: bare `bus` and `bus loquesea`
// are usage errors, exit 2 (§5.2).
func TestBusBareRowAndUnknownSubcommandRefuse(t *testing.T) {
	stdout, stderr, code := runMain("bus")
	if code != 2 {
		t.Fatalf("bus: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stdout+stderr, "Elige un subcomando") {
		t.Errorf("the refusal does not name the subcommands: %q %q", stdout, stderr)
	}
	_, _, code = runMain("bus", "lines")
	if code != 2 {
		t.Fatalf("bus lines: exit code %d, want 2 (usage)", code)
	}
}

// TestBusArrivalsRequireAStop: `bus arrivals` without --stop is a usage
// error, exit 2, and nothing reaches the source.
func TestBusArrivalsRequireAStop(t *testing.T) {
	_, _, code := runMain("bus", "arrivals")
	if code != 2 {
		t.Fatalf("bus arrivals: exit code %d, want 2 (usage)", code)
	}
}

// TestBusRouteRequiresACode: `bus route` without the code is a usage error,
// exit 2.
func TestBusRouteRequiresACode(t *testing.T) {
	_, _, code := runMain("bus", "route")
	if code != 2 {
		t.Fatalf("bus route: exit code %d, want 2 (usage)", code)
	}
}

// TestBusLimitRefusesNegatives: a negative --limit is a usage error, exit 2.
func TestBusLimitRefusesNegatives(t *testing.T) {
	_, _, code := runMain("bus", "stops", "--limit", "-1")
	if code != 2 {
		t.Fatalf("bus stops --limit -1: exit code %d, want 2 (usage)", code)
	}
}

// TestBusFlagsThatCannotApplyRefuse: a flag the chosen subcommand does not
// read is refused, exit 2, never a silent no-op (§5.2).
func TestBusFlagsThatCannotApplyRefuse(t *testing.T) {
	_, _, code := runMain("bus", "stops", "--since", "2026-12-01")
	if code != 2 {
		t.Fatalf("bus stops --since: exit code %d, want 2 (usage)", code)
	}
	_, _, code = runMain("bus", "arrivals", "--stop", "102", "--grep", "plaza")
	if code != 2 {
		t.Fatalf("bus arrivals --grep: exit code %d, want 2 (usage)", code)
	}
}

// TestBusOfflineIsAUsageError: the timetable has no persistent cache, so
// --offline is a usage error, exit 2 (same answer the `tram` row gives).
func TestBusOfflineIsAUsageError(t *testing.T) {
	stdout, stderr, code := runMain("bus", "stops", "--offline")
	if code != 2 {
		t.Fatalf("bus stops --offline: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stdout+stderr, "no tiene caché persistente") {
		t.Errorf("the usage error does not say why --offline cannot serve: %q %q", stdout, stderr)
	}
}

// TestBusJSONAndJSONLAreExclusive: the two contract flags together are a
// usage error, exit 2 (§5.2).
func TestBusJSONAndJSONLAreExclusive(t *testing.T) {
	withBusClock(t)
	t.Setenv("ALICANTE_BASE_URL_BUS", busNapDouble(t))
	t.Setenv("ALICANTE_NAP_TOKEN", "nap-test-"+t.Name())
	_, _, code := runMain("bus", "stops", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("bus stops --json --jsonl: exit code %d, want 2 (usage)", code)
	}
}

// withBusClock installs a clock fixed at the day the sample covers, so the
// day of service and the reference hour of the end-to-end runs never depend
// on the real clock.
func withBusClock(t *testing.T) {
	t.Helper()
	previous := newApp
	fixed := time.Date(2026, 12, 13, 9, 0, 0, 0, model.Madrid())
	newApp = func(version string, opts ...app.Option) *app.App {
		return app.New(version, append(opts, app.WithClock(func() time.Time { return fixed }))...)
	}
	t.Cleanup(func() { newApp = previous })
}

// busNapDouble starts the loopback stand-in for the two-step NAP flow: the
// descarga step answers the JSON of the capture shape pointing at /zip of
// the same server, and /zip serves the committed GTFS capture. The host is
// 127.0.0.1, the only host a test may touch (AGENTS.md §5.1).
func busNapDouble(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "tram", "google_transit.zip"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	var srvURL string
	mux := http.NewServeMux()
	mux.HandleFunc("/descarga", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"enlaceDescarga":"` + srvURL + `/zip"}}`))
	})
	mux.HandleFunc("/zip", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/zip")
		_, _ = w.Write(body)
	})
	srv := httptest.NewServer(mux)
	srvURL = srv.URL
	t.Cleanup(srv.Close)
	return srv.URL + "/descarga"
}

// TestBusEndToEndServesTheCaptureOverTheTwoStepFlow: over the loopback
// double, the three subcommands answer through the two-step flow, the
// credential travels only through the environment, and the output never
// carries it (MOV-01).
func TestBusEndToEndServesTheCaptureOverTheTwoStepFlow(t *testing.T) {
	withBusClock(t)
	t.Setenv("ALICANTE_BASE_URL_BUS", busNapDouble(t))
	t.Setenv("ALICANTE_NAP_TOKEN", "nap-test-"+t.Name())

	stdout, stderr, code := runMain("bus", "stops", "--json")
	if code != 0 {
		t.Fatalf("bus stops: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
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
	if len(envelope.Data) != 70 {
		t.Fatalf("data carries %d stops, want the 70 of the capture", len(envelope.Data))
	}
	if envelope.Meta.Source != "SRC-MOV" {
		t.Errorf("meta source %q", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.Notice, "no llegadas en tiempo real") {
		t.Errorf("the notice misses the words of MOV-01 S9: %q", envelope.Meta.Notice)
	}
	if strings.Contains(stdout, "nap-test-") {
		t.Error("the output carries the credential")
	}

	// The departures view: the stop by name text of the capture.
	stdout, stderr, code = runMain("bus", "arrivals", "--stop", "luceros", "--at", "12:00", "--json")
	if code != 0 {
		t.Fatalf("bus arrivals: exit code %d, stderr %q", code, stderr)
	}
	var arrivals struct {
		Data []struct {
			StopID        string `json:"stop_id"`
			Line          string `json:"line"`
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
	for _, a := range arrivals.Data {
		if a.DepartureTime < "12:00" {
			t.Errorf("arrival %s departs before the reference hour", a.StopID)
		}
	}
	if !strings.Contains(arrivals.Meta.Notice, "La hora de referencia es 12:00 (la pedida con --at)") {
		t.Errorf("the notice does not name the --at hour: %q", arrivals.Meta.Notice)
	}

	// The route view: a line of the capture, matched by its route id.
	stdout, stderr, code = runMain("bus", "route", "A1-2-17", "--json")
	if code != 0 {
		t.Fatalf("bus route: exit code %d, stderr %q", code, stderr)
	}
	var route struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &route); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(route.Data) == 0 {
		t.Fatal("the route view served no stop")
	}
}

// TestBusMissingCredentialAnswer: without ALICANTE_NAP_TOKEN the command
// answers the credential failure with exit code 3, naming the variable and
// the dataset, and nothing reaches the network (MOV-01).
func TestBusMissingCredentialAnswer(t *testing.T) {
	withBusClock(t)
	t.Setenv("ALICANTE_BASE_URL_BUS", busNapDouble(t))
	t.Setenv("ALICANTE_NAP_TOKEN", "")

	stdout, stderr, code := runMain("bus", "stops")
	if code != 3 {
		t.Fatalf("bus stops without credential: exit code %d, want 3 (auth_required)", code)
	}
	if !strings.Contains(stdout+stderr, "ALICANTE_NAP_TOKEN") || !strings.Contains(stdout+stderr, "1392") {
		t.Errorf("the answer does not name the variable and the dataset: %q %q", stdout, stderr)
	}
}
