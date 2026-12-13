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

// airGoldenTime is the fetch moment the goldens and the sample result pin,
// so they never depend on the clock: the capture instant plus one hour, so
// the age of the meta is one hour (P-08).
var airGoldenTime = time.Date(2026, 12, 13, 9, 0, 0, 0, time.FixedZone("CET", 3600))

// sampleAirResult builds a deterministic AirResult with three readings in
// the shape of the capture (ENV-01): the municipal one with its band, the
// one the source marks «Sin datos» in the colour, and a port one whose
// description carries a «<» that the JSON contract must not escape.
func sampleAirResult() app.AirResult {
	notice := "Las lecturas son datos provisionales: el Centro de Control de la red los valida más tarde. La hora es la solar que publica la fuente (hh:mm), no se convierte a la hora local. Las lecturas servidas son de la fecha que publica la fuente (11/12/2026)."
	return app.AirResult{
		Readings: []app.AirReading{
			{
				ID:                   "03014006-NO2-11/12/2026-23:00",
				Source:               "EXT-AIRE",
				SourceURL:            "https://dadesobertes.gva.es/dataset/a6cb2dcf-7c08-42b1-957f-0ec7cdd16ab4/resource/20e3d8ff-ee72-47fe-95c6-c36a134648a5/download/medidas-de-contaminacion-por-horas-ultimos-2000-registros.csv",
				RetrievedAt:          airGoldenTime,
				StationCode:          "03014006",
				StationName:          "Alacant - El Pla",
				ParameterID:          "NO2",
				ParameterDescription: "Dióxido de Nitrógeno",
				Value:                "13",
				Unit:                 "ug/m3",
				Date:                 "11/12/2026",
				Time:                 "23:00",
				Color:                "Azul",
			},
			{
				ID:                   "03014006-C6H6-11/12/2026-23:00",
				Source:               "EXT-AIRE",
				SourceURL:            "https://dadesobertes.gva.es/dataset/a6cb2dcf-7c08-42b1-957f-0ec7cdd16ab4/resource/20e3d8ff-ee72-47fe-95c6-c36a134648a5/download/medidas-de-contaminacion-por-horas-ultimos-2000-registros.csv",
				RetrievedAt:          airGoldenTime,
				StationCode:          "03014006",
				StationName:          "Alacant - El Pla",
				ParameterID:          "C6H6",
				ParameterDescription: "Benceno",
				Value:                "0.3",
				Unit:                 "ug/m3",
				Date:                 "11/12/2026",
				Time:                 "23:00",
				Color:                "Sin datos",
			},
			{
				ID:                   "03014015-PM2.5-11/12/2026-23:00",
				Source:               "EXT-AIRE",
				SourceURL:            "https://dadesobertes.gva.es/dataset/a6cb2dcf-7c08-42b1-957f-0ec7cdd16ab4/resource/20e3d8ff-ee72-47fe-95c6-c36a134648a5/download/medidas-de-contaminacion-por-horas-ultimos-2000-registros.csv",
				RetrievedAt:          airGoldenTime,
				StationCode:          "03014015",
				StationName:          "Alacant AP Parc Mar",
				ParameterID:          "PM2.5",
				ParameterDescription: "Partículas en Suspensión (< 2,5 µm)",
				Value:                "3",
				Unit:                 "ug/m3",
				Date:                 "11/12/2026",
				Time:                 "23:00",
				Color:                "Azul",
			},
		},
		Meta: output.Meta{
			Source:      "EXT-AIRE",
			SourceURL:   "https://dadesobertes.gva.es/dataset/a6cb2dcf-7c08-42b1-957f-0ec7cdd16ab4/resource/20e3d8ff-ee72-47fe-95c6-c36a134648a5/download/medidas-de-contaminacion-por-horas-ultimos-2000-registros.csv",
			RetrievedAt: airGoldenTime.Format(time.RFC3339),
			License:     strPtr("CC-BY"),
			Attribution: "Portal de datos abiertos de la Generalitat Valenciana (dadesobertes.gva.es): red de vigilancia y control de la contaminación atmosférica (RVVCCA)",
			Notice:      &notice,
		}.WithAge(airGoldenTime),
	}
}

// TestGoldenAirText pins the readable render of the row: readings grouped
// by station, the published fields tal cual, the footer with the
// attribution (S7), the freshness, and the provisional and solar-time
// caveats of ENV-01.
func TestGoldenAirText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderAirText(&buf, sampleAirResult()); err != nil {
		t.Fatalf("renderAirText: %v", err)
	}
	checkGolden(t, "air.txt", buf.String())
}

// TestGoldenAirJSON pins the §6.1 envelope of the same result.
func TestGoldenAirJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderAirEnvelope(&buf, sampleAirResult()); err != nil {
		t.Fatalf("renderAirEnvelope: %v", err)
	}
	checkGolden(t, "air.json", buf.String())
}

// TestGoldenAirJSONL pins the one-envelope-per-line contract (CORE-01).
func TestGoldenAirJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderAirJSONL(&buf, sampleAirResult()); err != nil {
		t.Fatalf("renderAirJSONL: %v", err)
	}
	checkGolden(t, "air.jsonl", buf.String())
}

// TestAirValidatesAgainstItsSchema: the rendered data item validates
// against schemas/air_reading.json (P-09), completed by ENV-01 with only
// the fields the portal publishes (S6).
func TestAirValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "air_reading.json"))
	if err != nil {
		t.Fatalf("reading schemas/air_reading.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/air_reading.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/air_reading.json", doc)
	sch, err := compiler.Compile("schemas/air_reading.json")
	if err != nil {
		t.Fatalf("compiling schemas/air_reading.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderAirEnvelope(&buf, sampleAirResult()); err != nil {
		t.Fatalf("renderAirEnvelope: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	for i, raw := range envelope.Data {
		item, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("parsing data item %d: %v", i, err)
		}
		if err := sch.Validate(item); err != nil {
			t.Errorf("data item %d does not validate against schemas/air_reading.json: %v", i, err)
		}
	}
}

// TestAirFlagsRegistered: the row is a real body, not the not-implemented
// stub of the registration table, and --station is its own flag.
func TestAirFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "air")
	if cmd == nil {
		t.Fatal("the air command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the air row is still marked not-implemented")
	}
	if cmd.Flags().Lookup("station") == nil {
		t.Error("the --station flag is missing")
	}
	if findByInvocation(New("0.1.0"), "aire") == nil {
		t.Error("the aire alias does not resolve")
	}
}

// aireCaptureServer serves the committed capture the way the portal serves
// it: one CSV download, text/csv. The host is 127.0.0.1, the only host a
// test may touch (AGENTS.md §5.1).
func aireCaptureServer(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "aire", "mediciones-ultimos-2000.csv"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// TestAirEndToEndServesTheCapture: over the real capture the answer carries
// the 200 readings of the eight Alicante stations (three municipal, five of
// the port), the meta names the portal of the Generalitat with its CC-BY
// licence, and the notice says the data is provisional and the hour solar
// (S3/S5).
func TestAirEndToEndServesTheCapture(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_AIRE", aireCaptureServer(t))
	stdout, stderr, code := runMain("air", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID          string `json:"id"`
			StationCode string `json:"station_code"`
			Value       string `json:"value"`
			Unit        string `json:"unit"`
			Date        string `json:"date"`
			Time        string `json:"time"`
		} `json:"data"`
		Meta struct {
			Source      string  `json:"source"`
			SourceURL   string  `json:"source_url"`
			License     *string `json:"license"`
			Attribution string  `json:"attribution"`
			Notice      string  `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" {
		t.Errorf("schema_version %q, want 1", envelope.SchemaVersion)
	}
	if len(envelope.Data) != 200 {
		t.Fatalf("data carries %d readings, want the 200 of the Alicante stations", len(envelope.Data))
	}
	for _, r := range envelope.Data {
		if !strings.HasPrefix(r.StationCode, "03014") {
			t.Errorf("reading %s serves station %s, and only 03014* may enter (S4)", r.ID, r.StationCode)
		}
		if r.Value == "" || r.Value == "Sin datos" {
			t.Errorf("reading %s serves value %q, and a reading without data must not enter (S5)", r.ID, r.Value)
		}
	}
	if envelope.Meta.Source != "EXT-AIRE" {
		t.Errorf("meta source %q, want EXT-AIRE", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.SourceURL, "dadesobertes.gva.es") {
		t.Errorf("meta source_url %q, want the portal dataset (S3)", envelope.Meta.SourceURL)
	}
	if envelope.Meta.License == nil || *envelope.Meta.License != "CC-BY" {
		t.Errorf("meta license %v, want CC-BY (S3)", envelope.Meta.License)
	}
	if !strings.Contains(envelope.Meta.Notice, "provisional") || !strings.Contains(envelope.Meta.Notice, "solar") {
		t.Errorf("meta notice %q does not say the data is provisional and the hour solar (S3/S5)", envelope.Meta.Notice)
	}
}

// TestAirAliasEqualsRow: `alicante aire` and `alicante air` print the same
// thing, byte for byte (S1: aire is the alias).
func TestAirAliasEqualsRow(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_AIRE", aireCaptureServer(t))
	aliasOut, aliasErr, aliasCode := runMain("aire")
	rowOut, rowErr, rowCode := runMain("air")
	if aliasCode != 0 || rowCode != 0 {
		t.Fatalf("exit codes alias=%d row=%d, stderr %q %q", aliasCode, rowCode, aliasErr, rowErr)
	}
	if aliasOut != rowOut {
		t.Errorf("the alias and the row disagree")
	}
}

// TestAirOfflineIsUsage: --offline can never serve anything (no persistent
// cache), so the honest answer is a usage error, exit 2 (§5.2).
func TestAirOfflineIsUsage(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_AIRE", aireCaptureServer(t))
	_, stderr, code := runMain("air", "--offline")
	if code != 2 {
		t.Fatalf("exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("the error %q does not say the source has no persistent cache", stderr)
	}
}

// TestAirStationEndToEnd: --station filters the capture to one station,
// by code and by the published name.
func TestAirStationEndToEnd(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_AIRE", aireCaptureServer(t))
	stdout, stderr, code := runMain("air", "--station", "03014012", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			StationCode string `json:"station_code"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) == 0 {
		t.Fatal("the port station 03014012 carried no reading in the capture")
	}
	for _, r := range envelope.Data {
		if r.StationCode != "03014012" {
			t.Errorf("reading of station %s served with --station 03014012 (S4)", r.StationCode)
		}
	}
	stdout, stderr, code = runMain("air", "--station", "rabassa", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "03014009") {
		t.Errorf("--station rabassa lost Rabassa: %s", stdout)
	}
	if strings.Contains(stdout, "03014006") {
		t.Errorf("--station rabassa served another station: %s", stdout)
	}
}

// TestAirStationUnknownIsUsage: an unknown station is a usage error, exit
// 2, in the error envelope of the JSON contract.
func TestAirStationUnknownIsUsage(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_AIRE", aireCaptureServer(t))
	stdout, _, code := runMain("air", "--station", "Peñíscola", "--json")
	if code != 2 {
		t.Fatalf("exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stdout, "Ninguna estación") {
		t.Errorf("the error envelope %q does not say the station is unknown", stdout)
	}
}

// TestAirStationAmbiguousIsUsage: a text that matches several stations is a
// usage error, exit 2 (S4: una sola estación).
func TestAirStationAmbiguousIsUsage(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_AIRE", aireCaptureServer(t))
	_, _, code := runMain("air", "--station", "Alacant", "--json")
	if code != 2 {
		t.Fatalf("exit code %d, want 2 (usage)", code)
	}
}
