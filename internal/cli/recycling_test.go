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

// recyclingGoldenTime is the fetch moment the goldens and the sample result
// pin, so they never depend on the clock: the capture instant plus one
// minute, so the age of the meta is one minute (P-08).
var recyclingGoldenTime = time.Date(2026, 12, 13, 12, 1, 0, 0, time.FixedZone("CET", 3600))

// recyclingNotice is the notice the goldens pin: the ecopoint cause with
// the published link (S4).
var recyclingNotice = "El calendario semanal de los ecopuntos no lo publica esta página en texto: la concesionaria de limpieza lo sirve como un PDF que es una imagen, sin capa de texto que parsear (comprobado el 2026-12-13). Localizaciones, horarios y calendario los publica ella: https://tuhacesalicante.com/quienes-somos/ecopunto/. No se inventa ningún día ni horario de ecopunto."

// sampleRecyclingResult builds a deterministic RecyclingResult with the two
// published ecoparque locations of the capture and the enseres handoff.
// The golden masks the service telephone the way the fixtures do: the
// number is public, but no testdata file carries a real one.
func sampleRecyclingResult() app.RecyclingResult {
	hours := "de lunes a viernes, de 09:00 a 20:00 horas, y sábados de 09:00 a 14:00 horas"
	nonHazardous := []string{
		"Cartón.", "Plásticos.", "Madera.", "Colchones.", "Voluminosos.",
		"Envases de plástico, latas y bricks.", "Restos de jardinería.",
		"Metal.", "Residuos construcción y demolición.", "Aceite vegetal.",
		"Textil.", "Envases vidrio.", "Vidrio plano.", "Pilas.",
		"Cartuchos y tóners.", "Neumáticos.", "RAEE´s.",
	}
	hazardous := []string{
		"Aceite motor.", "Pilas botón.", "Aerosoles llenos.",
		"Baterías coche.", "Baterías de móvil.", "Fluorescentes.",
		"Envases RP.", "Material absorbente contaminado.",
		"Pinturas y barnices.",
	}
	parks := []app.EcoPark{
		{
			ID:                   "ecoparque-avenida-de-elche-n-161",
			Source:               "SRC-ECO",
			SourceURL:            "https://www.alicante.es/es/contenidos/ecoparque-y-ecopuntos",
			RetrievedAt:          recyclingGoldenTime,
			Kind:                 "ecoparque",
			Location:             "Avenida de Elche Nº161",
			Hours:                hours,
			AcceptedNonHazardous: nonHazardous,
			AcceptedHazardous:    hazardous,
		},
		{
			ID:                   "ecoparque-calle-baritono-paco-latorre-frente-al-campo-municipal-antonio-solana",
			Source:               "SRC-ECO",
			SourceURL:            "https://www.alicante.es/es/contenidos/ecoparque-y-ecopuntos",
			RetrievedAt:          recyclingGoldenTime,
			Kind:                 "ecoparque",
			Location:             "calle Barítono Paco Latorre, frente al campo municipal 'Antonio Solana'",
			Hours:                hours,
			AcceptedNonHazardous: nonHazardous,
			AcceptedHazardous:    hazardous,
		},
	}
	return app.RecyclingResult{
		Parks: parks,
		Enseres: app.EcoEnseres{
			ID:          "enseres-handoff",
			Source:      "SRC-ENSERES",
			SourceURL:   "https://tuhacesalicante.com/",
			RetrievedAt: recyclingGoldenTime,
			Kind:        "enseres",
			Handoff: output.Handoff{
				Required: true,
				Level:    "low",
				Methods:  []string{"web", "phone"},
				URL:      "https://tuhacesalicante.com/",
				// The golden masks the telephone the way the fixtures
				// do (pharmacies pattern): no testdata file carries a
				// real one.
				Instructions: "La solicitud la hace la persona: en la web de la concesionaria o llamando al servicio de limpieza ([[TELEFONO_OCULTO]]). Todos los días salvo vísperas de festivo, dos enseres pequeños o uno grande por solicitud, junto al contenedor el día elegido. Este programa no envía nada: la solicitud es tuya (P-03).",
			},
		},
		Meta: output.Meta{
			Source:      "SRC-ECO",
			SourceURL:   "https://www.alicante.es/es/contenidos/ecoparque-y-ecopuntos",
			RetrievedAt: recyclingGoldenTime.Format(time.RFC3339),
			PublishedAt: strPtr("2025-12-10T00:00:00+01:00"),
			Attribution: "Ayuntamiento de Alicante",
			Notice:      &recyclingNotice,
		}.WithAge(recyclingGoldenTime),
	}
}

// TestGoldenRecyclingText pins the readable render of the row: header with
// the count, one block per published location, the enseres handoff, the
// footer with the attribution (P-05) and the freshness, and the notice.
func TestGoldenRecyclingText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRecyclingText(&buf, sampleRecyclingResult()); err != nil {
		t.Fatalf("renderRecyclingText: %v", err)
	}
	checkGolden(t, "recycling.txt", buf.String())
}

// TestGoldenRecyclingJSON pins the §6.1 envelope of the same result.
func TestGoldenRecyclingJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRecyclingEnvelope(&buf, sampleRecyclingResult()); err != nil {
		t.Fatalf("renderRecyclingEnvelope: %v", err)
	}
	checkGolden(t, "recycling.json", buf.String())
}

// TestGoldenRecyclingJSONL pins the one-envelope-per-line contract
// (CORE-01): one line per item, three items in the sample.
func TestGoldenRecyclingJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRecyclingJSONL(&buf, sampleRecyclingResult()); err != nil {
		t.Fatalf("renderRecyclingJSONL: %v", err)
	}
	checkGolden(t, "recycling.jsonl", buf.String())
}

// TestRecyclingValidatesAgainstItsSchema: every rendered data item
// validates against schemas/eco_point.json (P-09), completed by DIA-01 with
// only what the page publishes (S3).
func TestRecyclingValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "eco_point.json"))
	if err != nil {
		t.Fatalf("reading schemas/eco_point.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/eco_point.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/eco_point.json", doc)
	sch, err := compiler.Compile("schemas/eco_point.json")
	if err != nil {
		t.Fatalf("compiling schemas/eco_point.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderRecyclingEnvelope(&buf, sampleRecyclingResult()); err != nil {
		t.Fatalf("renderRecyclingEnvelope: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 3 {
		t.Fatalf("the envelope carries %d items, want 3 (two parks and the enseres handoff)", len(envelope.Data))
	}
	for i, raw := range envelope.Data {
		item, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("parsing data item %d: %v", i, err)
		}
		if err := sch.Validate(item); err != nil {
			t.Errorf("data item %d does not validate against schemas/eco_point.json: %v", i, err)
		}
	}
}

// TestRecyclingFlagsRegistered: the row is a real body, not the
// not-implemented stub of the registration table.
func TestRecyclingFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "recycling")
	if cmd == nil {
		t.Fatal("the recycling command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the recycling row is still marked not-implemented")
	}
	if findByInvocation(New("0.1.0"), "reciclaje") == nil {
		t.Error("the reciclaje alias does not resolve")
	}
}

// ecoCaptureServer serves the committed capture the way the portal serves
// it. The host is 127.0.0.1, the only host a test may touch (AGENTS.md
// §5.1).
func ecoCaptureServer(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "eco", "ecoparque-y-ecopuntos.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// TestRecyclingEndToEndServesTheCapture: over the real capture the answer
// carries the two published locations, the schedule, the two waste lists,
// the meta names the page, and the notice says the ecopoint cause with the
// published link (S4).
func TestRecyclingEndToEndServesTheCapture(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_ECO", ecoCaptureServer(t))
	stdout, stderr, code := runMain("recycling", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			Kind     string `json:"kind"`
			Location string `json:"location"`
			Hours    string `json:"hours"`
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
	if len(envelope.Data) != 3 {
		t.Fatalf("data carries %d items, want 3", len(envelope.Data))
	}
	if envelope.Data[0].Kind != "ecoparque" || envelope.Data[1].Kind != "ecoparque" {
		t.Errorf("the first two items are not ecoparques: %q, %q", envelope.Data[0].Kind, envelope.Data[1].Kind)
	}
	if envelope.Data[2].Kind != "enseres" {
		t.Errorf("the third item is not the enseres handoff: %q", envelope.Data[2].Kind)
	}
	if envelope.Data[0].Location != "Avenida de Elche Nº161" {
		t.Errorf("first location %q, want the published one verbatim", envelope.Data[0].Location)
	}
	if envelope.Data[0].Hours != "de lunes a viernes, de 09:00 a 20:00 horas, y sábados de 09:00 a 14:00 horas" {
		t.Errorf("hours %q, want the published sentence verbatim", envelope.Data[0].Hours)
	}
	if envelope.Meta.Source != "SRC-ECO" {
		t.Errorf("meta source %q, want SRC-ECO", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.SourceURL, "ecoparque-y-ecopuntos") {
		t.Errorf("meta source_url %q, want the page (P-05)", envelope.Meta.SourceURL)
	}
	if !strings.Contains(envelope.Meta.Notice, "PDF") || !strings.Contains(envelope.Meta.Notice, "tuhacesalicante.com/quienes-somos/ecopunto/") {
		t.Errorf("notice %q does not carry the ecopoint cause and link (S4)", envelope.Meta.Notice)
	}
}

// TestRecyclingEnseresHandoffCarriesThePhone: the production use case puts
// the official service telephone in the handoff instructions the person
// reads (S5), the way the pharmacies row does.
func TestRecyclingEnseresHandoffCarriesThePhone(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_ECO", ecoCaptureServer(t))
	stdout, stderr, code := runMain("recycling", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "900 729 729") {
		t.Errorf("the served handoff does not carry the official service telephone: %s", stdout)
	}
	if strings.Contains(stdout, "[[TELEFONO_OCULTO]]") {
		t.Error("the served answer carries the masking token instead of the published telephone")
	}
}

// TestRecyclingAliasEqualsRow: `alicante reciclaje` and `alicante recycling`
// print the same thing, byte for byte (D-01).
func TestRecyclingAliasEqualsRow(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_ECO", ecoCaptureServer(t))
	aliasOut, aliasErr, aliasCode := runMain("reciclaje")
	rowOut, rowErr, rowCode := runMain("recycling")
	if aliasCode != 0 || rowCode != 0 {
		t.Fatalf("exit codes alias=%d row=%d, stderr %q %q", aliasCode, rowCode, aliasErr, rowErr)
	}
	if aliasOut != rowOut {
		t.Errorf("the alias and the row disagree:\n--- alias ---\n%s\n--- row ---\n%s", aliasOut, rowOut)
	}
}

// TestRecyclingJSONAndJSONLAreExclusive: --json and --jsonl together are a
// usage error, exit 2 (§5.2); in --json mode the error goes to stdout as the
// error envelope.
func TestRecyclingJSONAndJSONLAreExclusive(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_ECO", ecoCaptureServer(t))
	stdout, stderr, code := runMain("recycling", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "excluyentes") {
		t.Errorf("the error envelope %q does not say the options are exclusive", stdout)
	}
}

// TestRecyclingGrepEndToEnd: --grep filters over the real capture by plain
// text, case-insensitive, over the location and the waste items.
func TestRecyclingGrepEndToEnd(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_ECO", ecoCaptureServer(t))
	stdout, stderr, code := runMain("recycling", "--grep", "elche", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Kind     string `json:"kind"`
			Location string `json:"location"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 2 {
		t.Fatalf("--grep elche served %d items, want 2 (the Elche park and the handoff)", len(envelope.Data))
	}
	if envelope.Data[0].Location != "Avenida de Elche Nº161" {
		t.Errorf("--grep elche served %q", envelope.Data[0].Location)
	}

	stdout, _, code = runMain("recycling", "--grep", "neumáticos", "--json")
	if code != 0 {
		t.Fatalf("exit code %d over the waste item", code)
	}
	if !strings.Contains(stdout, "Avenida de Elche") {
		t.Errorf("--grep over a published waste item lost the parks: %s", stdout)
	}

	stdout, _, code = runMain("recycling", "--grep", "sin-coincidencia", "--json")
	if code != 0 {
		t.Fatalf("a --grep without hits must not fail: exit %d", code)
	}
	var empty struct {
		Data []json.RawMessage `json:"data"`
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &empty); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(empty.Data) != 1 {
		t.Errorf("a grep without hits served %d items, want the handoff only", len(empty.Data))
	}
}

// TestRecyclingLimitEndToEnd: --limit caps the parks; the handoff stays.
func TestRecyclingLimitEndToEnd(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_ECO", ecoCaptureServer(t))
	stdout, _, code := runMain("recycling", "--limit", "1", "--json")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	var envelope struct {
		Data []struct {
			Kind string `json:"kind"`
		} `json:"data"`
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 2 {
		t.Fatalf("--limit 1 served %d items, want 2 (one park and the handoff)", len(envelope.Data))
	}
	if !strings.Contains(envelope.Meta.Notice, "--limit 1") {
		t.Errorf("the notice does not say the limit was reached: %q", envelope.Meta.Notice)
	}
}

// TestRecyclingOfflineWithoutCacheFails: the source has no persistent
// cache, so --offline in a fresh process answers the source_unavailable
// envelope, exit 6, with the message that says what is missing (§5.2).
func TestRecyclingOfflineWithoutCacheFails(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_ECO", ecoCaptureServer(t))
	stdout, stderr, code := runMain("recycling", "--offline")
	if code != 6 {
		t.Fatalf("exit code %d, want 6 (source_unavailable), stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "El modo sin red no tiene datos del ecoparque en caché.") {
		t.Errorf("stderr %q does not say what --offline is missing", stderr)
	}
	if stdout != "" {
		t.Errorf("a text-mode error left %q on stdout", stdout)
	}

	stdout, _, code = runMain("recycling", "--offline", "--json")
	if code != 6 {
		t.Fatalf("json offline: exit code %d, want 6", code)
	}
	var envelope struct {
		Error struct {
			Type     string `json:"type"`
			ExitCode int    `json:"exit_code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout %q is not an error envelope: %v", stdout, err)
	}
	if envelope.Error.Type != "source_unavailable" || envelope.Error.ExitCode != 6 {
		t.Errorf("error envelope %v, want source_unavailable/6", envelope.Error)
	}
}
