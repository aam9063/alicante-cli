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
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// beachesGoldenTime is the fetch moment the goldens and the sample result
// pin, so they never depend on the clock: the capture instant plus one
// minute, so the age of the meta is one minute (P-08).
var beachesGoldenTime = time.Date(2026, 12, 12, 22, 41, 0, 0, time.FixedZone("CET", 3600))

// sampleBeachesResult builds a deterministic BeachesResult with one beach of
// the capture shape (San Juan, ENV-02): the fields the platform publishes,
// with the flag and the pH null the out-of-season capture proves (S5).
func sampleBeachesResult() app.BeachesResult {
	notice := "Estado publicado por la plataforma el 2026-12-12 22:40 (hora de Madrid). La plataforma no publica ahora mismo la bandera de baño de ninguna playa leída. La plataforma no publica el pH de ninguna playa leída. La plataforma no publica ocupación ni aforo de las playas."
	return app.BeachesResult{
		Beaches: []app.Beach{sampleSanJuanBeach()},
		Meta: output.Meta{
			Source:      "SRC-PLAYAS",
			SourceURL:   "https://idrometeo.es/services/swMapa.svc/ObtenerCostasYPlayasGeoJSon?pLoginID=18&pIdioma=es-ES",
			RetrievedAt: beachesGoldenTime.Format(time.RFC3339),
			Attribution: "Estado de playas: la concesionaria del servicio de agua de Alicante en la plataforma idrometeo.es",
			Notice:      &notice,
		}.WithAge(beachesGoldenTime),
	}
}

func sampleSanJuanBeach() app.Beach {
	published := "2026-12-12T22:40:00+01:00"
	quality := "Agua excelente"
	waterTemp := 17.92
	tempMax := 17.0
	tempMin := 11.0
	weather := "sol"
	wind := "Viento este"
	force := 6.0
	humidity := 79.0
	uv := "UVI Máx: Baja"
	analysis := "2026-09-06T00:00:00"
	recommendation := "Calidad agua: Excelente\r\nAspecto agua: Excelente\r\nAspecto arena: Excelente"
	return app.Beach{
		ID:             "39",
		Source:         "SRC-PLAYAS",
		SourceURL:      "https://idrometeo.es/services/swMapa.svc/ObtenerCostasYPlayasGeoJSon?pLoginID=18&pIdioma=es-ES",
		RetrievedAt:    beachesGoldenTime,
		Name:           "Playa de San Juan",
		BlueFlag:       true,
		WaterQuality:   &quality,
		WaterTemp:      &waterTemp,
		TempMax:        &tempMax,
		TempMin:        &tempMin,
		Weather:        &weather,
		WindDirection:  &wind,
		WindForce:      &force,
		Humidity:       &humidity,
		UVIndex:        &uv,
		AnalysisDate:   &analysis,
		Recommendation: &recommendation,
		PublishedAt:    &published,
	}
}

// TestGoldenBeachesText pins the readable render of the row: header with the
// count, one block per beach with what the platform publishes, footer with
// the attribution the reuse conditions demand (S7) and the freshness.
func TestGoldenBeachesText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBeachesText(&buf, sampleBeachesResult()); err != nil {
		t.Fatalf("renderBeachesText: %v", err)
	}
	checkGolden(t, "beaches.txt", buf.String())
}

// TestGoldenBeachesJSON pins the §6.1 envelope of the same result.
func TestGoldenBeachesJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBeachesEnvelope(&buf, sampleBeachesResult()); err != nil {
		t.Fatalf("renderBeachesEnvelope: %v", err)
	}
	checkGolden(t, "beaches.json", buf.String())
}

// TestGoldenBeachesJSONL pins the one-envelope-per-line contract (CORE-01).
func TestGoldenBeachesJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBeachesJSONL(&buf, sampleBeachesResult()); err != nil {
		t.Fatalf("renderBeachesJSONL: %v", err)
	}
	checkGolden(t, "beaches.jsonl", buf.String())
}

// TestBeachesValidatesAgainstItsSchema: the rendered data item validates
// against schemas/beach.json (P-09), completed by ENV-02 with only the
// fields the platform publishes (S10).
func TestBeachesValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "beach.json"))
	if err != nil {
		t.Fatalf("reading schemas/beach.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/beach.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/beach.json", doc)
	sch, err := compiler.Compile("schemas/beach.json")
	if err != nil {
		t.Fatalf("compiling schemas/beach.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderBeachesEnvelope(&buf, sampleBeachesResult()); err != nil {
		t.Fatalf("renderBeachesEnvelope: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	item, err := jsonschema.UnmarshalJSON(bytes.NewReader(envelope.Data[0]))
	if err != nil {
		t.Fatalf("parsing the data item: %v", err)
	}
	if err := sch.Validate(item); err != nil {
		t.Errorf("the answer does not validate against schemas/beach.json: %v", err)
	}
}

// TestBeachesFlagsRegistered: the row is a real body, not the
// not-implemented stub of the registration table.
func TestBeachesFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "beaches")
	if cmd == nil {
		t.Fatal("the beaches command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the beaches row is still marked not-implemented")
	}
	if findByInvocation(New("0.1.0"), "playas") == nil {
		t.Error("the playas alias does not resolve")
	}
}

// playasCaptureServer serves the committed capture the way the platform
// serves it: the whole GeoJSON inside one JSON string (SPIKE-07). The host
// is 127.0.0.1, the only host a test may touch (AGENTS.md §5.1).
func playasCaptureServer(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "playas", "playas.json"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	envelope, err := json.Marshal(string(body))
	if err != nil {
		t.Fatalf("wrapping the capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write(envelope)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// TestBeachesEndToEndServesTheCapture: over the real capture the answer
// carries the nine beaches (the coastline polygon stays out), the meta names
// the platform and its concession holder, and the notice says what the
// source does not publish (S5): the flag, the occupancy and the pH.
func TestBeachesEndToEndServesTheCapture(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLAYAS", playasCaptureServer(t))
	stdout, stderr, code := runMain("beaches", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID          string   `json:"id"`
			Name        string   `json:"name"`
			Flag        *string  `json:"flag"`
			PH          *float64 `json:"ph"`
			PublishedAt *string  `json:"published_at"`
		} `json:"data"`
		Meta struct {
			Source      string `json:"source"`
			SourceURL   string `json:"source_url"`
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
	if len(envelope.Data) != 9 {
		t.Fatalf("data carries %d beaches, want the nine of the capture", len(envelope.Data))
	}
	for _, beach := range envelope.Data {
		if beach.Flag != nil {
			t.Errorf("beach %s serves a flag the out-of-season capture does not publish (S5)", beach.Name)
		}
		if beach.PH != nil {
			t.Errorf("beach %s serves a pH the capture does not publish (S5)", beach.Name)
		}
		if beach.PublishedAt == nil {
			t.Errorf("beach %s lost its FechaPublication stamp (P-08)", beach.Name)
		}
	}
	if envelope.Meta.Source != "SRC-PLAYAS" {
		t.Errorf("meta source %q, want SRC-PLAYAS", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.SourceURL, "idrometeo.es") {
		t.Errorf("meta source_url %q, want the platform service (S7)", envelope.Meta.SourceURL)
	}
	if !strings.Contains(envelope.Meta.Attribution, "concesionaria") {
		t.Errorf("attribution %q does not name the concession holder (S7)", envelope.Meta.Attribution)
	}
	if !strings.Contains(envelope.Meta.Notice, "bandera de baño") || !strings.Contains(envelope.Meta.Notice, "ocupación") || !strings.Contains(envelope.Meta.Notice, "pH") {
		t.Errorf("notice %q does not say what the source does not publish (S5)", envelope.Meta.Notice)
	}
	if strings.Contains(stdout, "UsuarioPublica") || strings.Contains(stdout, "control@") {
		t.Errorf("the operator block entered the answer (P-07): %s", stdout)
	}
}

// TestBeachesAliasEqualsRow: `alicante playas` and `alicante beaches` print
// the same thing, byte for byte (S2: playas is the top-level alias).
func TestBeachesAliasEqualsRow(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLAYAS", playasCaptureServer(t))
	aliasOut, aliasErr, aliasCode := runMain("playas")
	rowOut, rowErr, rowCode := runMain("beaches")
	if aliasCode != 0 || rowCode != 0 {
		t.Fatalf("exit codes alias=%d row=%d, stderr %q %q", aliasCode, rowCode, aliasErr, rowErr)
	}
	if aliasOut != rowOut {
		t.Errorf("the alias and the row disagree:\n--- alias ---\n%s\n--- row ---\n%s", aliasOut, rowOut)
	}
}

// TestBeachesJSONAndJSONLAreExclusive: --json and --jsonl together are a
// usage error, exit 2 (§5.2); in --json mode the error goes to stdout as the
// error envelope.
func TestBeachesJSONAndJSONLAreExclusive(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLAYAS", playasCaptureServer(t))
	stdout, stderr, code := runMain("beaches", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "excluyentes") {
		t.Errorf("the error envelope %q does not say the options are exclusive", stdout)
	}
}

// TestBeachesGrepEndToEnd: --grep filters over the real capture by plain
// text, case-insensitive.
func TestBeachesGrepEndToEnd(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLAYAS", playasCaptureServer(t))
	stdout, stderr, code := runMain("beaches", "--grep", "tabarca", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "Playa de Tabarca") {
		t.Errorf("--grep tabarca lost Tabarca: %s", stdout)
	}
	if strings.Contains(stdout, "Postiguet") {
		t.Errorf("--grep tabarca served another beach: %s", stdout)
	}
}

// TestBeachDateFormatsWhatThePlatformPublishes pins the day of the last
// analysis in the readable output: the platform publishes it without a zone
// («2026-09-06T00:00:00»), the answer says the calendar day in Spanish, and a
// shape this program cannot read is kept as it came.
func TestBeachDateFormatsWhatThePlatformPublishes(t *testing.T) {
	plain := "2026-09-06T00:00:00"
	zoned := "2026-09-06T00:00:00+02:00"
	odd := "septiembre de 2026"
	cases := []struct {
		in   *string
		want string
	}{
		{nil, "—"},
		{&plain, "6 de septiembre de 2026"},
		{&zoned, "6 de septiembre de 2026"},
		{&odd, "septiembre de 2026"},
	}
	for _, tc := range cases {
		if got := beachDate(tc.in); got != tc.want {
			t.Errorf("beachDate(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
