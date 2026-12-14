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

// aguaGoldenTime is the fetch moment the goldens and the sample result pin,
// so they never depend on the clock: the capture instant plus one minute, so
// the age of the meta is one minute (P-08).
var aguaGoldenTime = time.Date(2026, 12, 13, 12, 1, 0, 0, time.FixedZone("CET", 3600))

// aguaNotice is the notice the goldens pin: the absences of the source and
// where the detail lives.
var aguaNotice = "La página de cortes programados de la concesionaria no publica ninguna lista de cortes por calle, fecha u hora: no hay tabla, ni lista, ni RSS, ni JSON. El detalle por calle lo publica ella en su dashboard de ArcGIS (https://amaem.maps.arcgis.com/apps/dashboards/6e9803356d1348df8f2a62c04f33cc9a), enlazado desde la propia página, y este programa no lo consulta: es otro host sin una fuente declarada. El teléfono publicado es el de averías e incidencias, disponible las 24 h los 365 días del año. Los compromisos de servicio de la concesionaria están en otra página."

// aguaIntro is the introductory text of the capture, as the page writes it.
var aguaIntro = "Agradecemos tu comprensión por las molestias que los cortes de suministro pueden ocasionarte A continuación, encontrarás información de todas esas interrupciones en el servicio necesarias para realizar mantenimiento o reparaciones imprescindibles en la red de distribución."

// aguaDashboardURL is the dashboard link the button of the capture publishes.
var aguaDashboardURL = "https://amaem.maps.arcgis.com/apps/dashboards/6e9803356d1348df8f2a62c04f33cc9a"

// sampleWaterResult builds a deterministic WaterResult with the three things
// the capture publishes. The golden keeps the masking token the capture
// carries: the fixture only checks the shape, never the digits.
func sampleWaterResult() app.WaterResult {
	instructions := "El detalle de los cortes lo publica la concesionaria en el mapa de cortes programados que enlaza su página: ábrelo tú. Para averías e incidencias, el teléfono de averías disponible las 24 h, los 365 días del año: [[TELEFONO_OCULTO]]. Este programa no envía nada y no consulta el mapa por ti."
	return app.WaterResult{
		Outage: app.WaterOutage{
			ID:          "water-outages-handoff",
			Source:      "EXT-AGUA",
			SourceURL:   "https://www.aguasdealicante.es/cortes-programados",
			RetrievedAt: aguaGoldenTime,
			Kind:        "handoff",
			MapURL:      aguaDashboardURL,
			Phone:       "[[TELEFONO_OCULTO]]",
			Intro:       aguaIntro,
			Handoff:     output.NewHandoff(aguaDashboardURL, instructions, []string{"web", "phone"}, output.LevelHigh, output.ClaveUnknown),
		},
		Meta: output.Meta{
			Source:      "EXT-AGUA",
			SourceURL:   "https://www.aguasdealicante.es/cortes-programados",
			RetrievedAt: aguaGoldenTime.Format(time.RFC3339),
			Attribution: "Aguas de Alicante",
			Notice:      &aguaNotice,
		}.WithAge(aguaGoldenTime),
	}
}

// TestGoldenWaterText pins the readable render of the row: the channel, the
// phone, the handoff instructions, the footer with the attribution (P-05)
// and the freshness, and the notice.
func TestGoldenWaterText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderWaterText(&buf, sampleWaterResult()); err != nil {
		t.Fatalf("renderWaterText: %v", err)
	}
	checkGolden(t, "water.txt", buf.String())
}

// TestGoldenWaterJSON pins the §6.1 envelope of the same result.
func TestGoldenWaterJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderWaterEnvelope(&buf, sampleWaterResult()); err != nil {
		t.Fatalf("renderWaterEnvelope: %v", err)
	}
	checkGolden(t, "water.json", buf.String())
}

// TestGoldenWaterJSONL pins the one-envelope-per-line contract (CORE-01):
// the single data item of the answer.
func TestGoldenWaterJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderWaterJSONL(&buf, sampleWaterResult()); err != nil {
		t.Fatalf("renderWaterJSONL: %v", err)
	}
	checkGolden(t, "water.jsonl", buf.String())
}

// TestWaterValidatesAgainstItsSchema: the rendered data item validates
// against schemas/water_handoff.json (P-09), with only what the page
// publishes (S3).
func TestWaterValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "water_handoff.json"))
	if err != nil {
		t.Fatalf("reading schemas/water_handoff.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/water_handoff.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/water_handoff.json", doc)
	sch, err := compiler.Compile("schemas/water_handoff.json")
	if err != nil {
		t.Fatalf("compiling schemas/water_handoff.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderWaterEnvelope(&buf, sampleWaterResult()); err != nil {
		t.Fatalf("renderWaterEnvelope: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("the envelope carries %d items, want 1 (the handoff item)", len(envelope.Data))
	}
	item, err := jsonschema.UnmarshalJSON(bytes.NewReader(envelope.Data[0]))
	if err != nil {
		t.Fatalf("parsing the data item: %v", err)
	}
	if err := sch.Validate(item); err != nil {
		t.Errorf("the data item does not validate against schemas/water_handoff.json: %v", err)
	}
}

// TestWaterFlagsRegistered: the row is a real body, not the
// not-implemented stub of the registration table, and its only subcommand
// answers on both names.
func TestWaterFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "water")
	if cmd == nil {
		t.Fatal("the water command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the water row is still marked not-implemented")
	}
	if findByInvocation(New("0.1.0"), "agua") == nil {
		t.Error("the agua alias does not resolve")
	}
	outages := findByInvocation(New("0.1.0"), "outages")
	if outages == nil {
		t.Fatal("the outages subcommand is not registered")
	}
	if findByInvocation(New("0.1.0"), "cortes") == nil {
		t.Error("the cortes alias does not resolve to the subcommand")
	}
	if cmd.PersistentFlags().Lookup("street") == nil {
		t.Error("the --street flag of the row is not registered")
	}
}

// aguaCaptureServer serves the committed capture the way the portal serves
// it. The host is 127.0.0.1, the only host a test may touch (AGENTS.md
// §5.1).
func aguaCaptureServer(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "agua", "cortes-programados.html"))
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

// TestWaterEndToEndServesTheCapture: over the real capture the answer
// carries the published channel, the phone the page publishes and the
// notice, and the meta names the source and the page (S7).
func TestWaterEndToEndServesTheCapture(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_AGUA", aguaCaptureServer(t))
	stdout, stderr, code := runMain("water", "outages", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			Kind   string `json:"kind"`
			MapURL string `json:"map_url"`
			Phone  string `json:"phone"`
			Intro  string `json:"intro"`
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
	if len(envelope.Data) != 1 {
		t.Fatalf("data carries %d items, want 1", len(envelope.Data))
	}
	item := envelope.Data[0]
	if item.Kind != "handoff" {
		t.Errorf("item kind %q, want handoff", item.Kind)
	}
	if item.MapURL != aguaDashboardURL {
		t.Errorf("map_url %q, want the published dashboard link", item.MapURL)
	}
	if item.Phone == "" {
		t.Error("the served item lost the published phone")
	}
	if item.Intro != aguaIntro {
		t.Errorf("intro %q, want the published text verbatim", item.Intro)
	}
	if envelope.Meta.Source != "EXT-AGUA" {
		t.Errorf("meta source %q, want EXT-AGUA", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.SourceURL, "cortes-programados") {
		t.Errorf("meta source_url %q, want the page (P-05)", envelope.Meta.SourceURL)
	}
	if !strings.Contains(envelope.Meta.Notice, "no publica ninguna lista de cortes") {
		t.Errorf("notice %q does not say the page publishes no list", envelope.Meta.Notice)
	}
}

// TestWaterAliasEqualsRow: `alicante agua cortes` and
// `alicante water outages` print the same thing, byte for byte (D-01).
func TestWaterAliasEqualsRow(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_AGUA", aguaCaptureServer(t))
	aliasOut, aliasErr, aliasCode := runMain("agua", "cortes")
	rowOut, rowErr, rowCode := runMain("water", "outages")
	if aliasCode != 0 || rowCode != 0 {
		t.Fatalf("exit codes alias=%d row=%d, stderr %q %q", aliasCode, rowCode, aliasErr, rowErr)
	}
	if aliasOut != rowOut {
		t.Errorf("the alias and the row disagree:\n--- alias ---\n%s\n--- row ---\n%s", aliasOut, rowOut)
	}
}

// TestWaterRowWithoutSubcommandExits2: a missing or unknown subcommand is a
// usage refusal, exit 2, that names the only subcommand the row has; the
// row never answers by default.
func TestWaterRowWithoutSubcommandExits2(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_AGUA", aguaCaptureServer(t))
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"water"}, "Falta el subcomando"},
		{[]string{"agua"}, "Falta el subcomando"},
		{[]string{"water", "bomberos"}, "Subcomando desconocido"},
	} {
		stdout, stderr, code := runMain(tc.args...)
		if code != 2 {
			t.Errorf("alicante %v: exit code %d, want 2", tc.args, code)
		}
		if stdout != "" {
			t.Errorf("alicante %v: a text-mode refusal left %q on stdout", tc.args, stdout)
		}
		if !strings.Contains(stderr, tc.want) {
			t.Errorf("alicante %v: stderr %q does not say %q", tc.args, stderr, tc.want)
		}
		if !strings.Contains(stderr, "outages") {
			t.Errorf("alicante %v: stderr %q does not name the subcommand", tc.args, stderr)
		}
	}
}

// TestWaterRefusesStreet: --street is refused, never silently ignored (L4):
// exit 2, a message that says the page publishes no cut per street and
// points at the map and the emergency phone, and nothing on stdout.
func TestWaterRefusesStreet(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_AGUA", aguaCaptureServer(t))
	stdout, stderr, code := runMain("water", "outages", "--street", "mayor")
	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("a refused filter left %q on stdout", stdout)
	}
	for _, want := range []string{"no publica", "calle", "cortes-programados", "teléfono de averías"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr %q does not point at %q", stderr, want)
		}
	}
	if strings.Contains(stderr, "mayor") && !strings.Contains(stderr, "no simula") {
		t.Errorf("the refusal %q looks like the street was used to filter", stderr)
	}
}

// TestWaterJSONAndJSONLAreExclusive: --json and --jsonl together are a
// usage error, exit 2 (§5.2).
func TestWaterJSONAndJSONLAreExclusive(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_AGUA", aguaCaptureServer(t))
	stdout, stderr, code := runMain("water", "outages", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "excluyentes") {
		t.Errorf("the error envelope %q does not say the options are exclusive", stdout)
	}
}

// TestWaterOfflineWithoutCacheFails: the source has no persistent cache, so
// --offline in a fresh process answers the source_unavailable envelope,
// exit 6, with the message that says what is missing (§5.2).
func TestWaterOfflineWithoutCacheFails(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_AGUA", aguaCaptureServer(t))
	stdout, stderr, code := runMain("water", "outages", "--offline")
	if code != 6 {
		t.Fatalf("exit code %d, want 6 (source_unavailable), stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "El modo sin red no tiene datos de los cortes de agua en caché.") {
		t.Errorf("stderr %q does not say what --offline is missing", stderr)
	}
	if stdout != "" {
		t.Errorf("a text-mode error left %q on stdout", stdout)
	}

	stdout, _, code = runMain("water", "outages", "--offline", "--json")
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

// TestWaterStreetEmptyIsRefusedNotIgnored: an explicit --street with an
// empty value is still an invocation of a flag the source cannot honour, so
// it is refused with exit 2 before any fetch instead of being ignored
// (JD-A-001, L4).
func TestWaterStreetEmptyIsRefusedNotIgnored(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_AGUA", aguaCaptureServer(t))
	for _, value := range []string{"", "   "} {
		stdout, stderr, code := runMain("water", "outages", "--street", value)
		if code != 2 {
			t.Errorf("--street %q: exit %d, want the usage code 2", value, code)
		}
		if stdout != "" {
			t.Errorf("--street %q: stdout carries %q, want nothing", value, stdout)
		}
		if !strings.Contains(stderr, "--street") {
			t.Errorf("--street %q: the message does not name the flag: %q", value, stderr)
		}
	}
}
