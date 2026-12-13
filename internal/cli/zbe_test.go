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
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// DIA-05 T4: el cuerpo del comando `zbe`, su render legible, su sobre §6.1,
// su JSONL, su esquema y sus goldens. El comando nunca interpreta: cita (S2,
// S3). Los pasajes del golden se construyen a mano (patrón recycling): el
// recorrido de verdad por la captura y por el índice local se cubre en los
// tests del caso de uso (internal/app) y en el e2e de abajo, que va por el
// cliente real; este paquete no importa la capa de datos (archtest).

// zbeGoldenTime is the fetch moment the goldens and the sample result pin,
// so they never depend on the clock: the capture instant plus one minute,
// so the age of the meta is one minute (P-08).
var zbeGoldenTime = time.Date(2026, 12, 13, 12, 1, 0, 0, time.FixedZone("CET", 3600))

// zbeNotice is the notice the goldens pin: the standing warning (S2, S3),
// the identity of the ordenanza with its BOP from the stored row, and what
// the page does not publish.
var zbeNotice = "Los pasajes se citan tal como los escriben sus fuentes (las preguntas frecuentes del portal y la ordenanza publicada en el BOP): esta cita no es un permiso ni una prohibición, este programa no decide el acceso y el alta la hace la persona. Ordenanza: Ordenanza Reguladora de la Zona de Bajas Emisiones de Alicante (Pleno de 30-12-2024, BOP nº 5 de 9-1-2025). Esta página no publica todavía la URL de la plataforma de control de la ZBE: el alta se hace por los canales del handoff (OAC del Ayuntamiento, Plaza del Ayuntamiento, nº 5, 1º piso)."

// sampleZbeResult builds a deterministic ZbeResult with the published
// questions of the capture, the stored articles and the handoff, so the
// goldens never depend on the clock or on a source.
func sampleZbeResult() app.ZbeResult {
	retrieved := zbeGoldenTime.Add(-time.Minute)
	articleStamp := time.Date(2026, 12, 13, 11, 0, 0, 0, time.FixedZone("CET", 3600))
	ordinanzaURL := "https://www.alicante.es/es/normativa/ordenanza-reguladora-zona-bajas-emisiones-alicante"
	passages := []app.ZbePassage{
		{
			ID:          "pregunta-4",
			Source:      "SRC-ZBE",
			SourceURL:   "https://www.alicante.es/es/contenidos/preguntas-frecuentes-zbe-alicante",
			RetrievedAt: retrieved,
			Kind:        "faq",
			Reference:   "Pregunta 4",
			Heading:     "¿Cómo puedo saber si mi vehículo puede entrar en la ZBE?",
			Text:        "Dado que inicialmente no habrá restricciones de acceso para vehículos en la ZBE, todos los vehículos podrán entrar y circular sin necesidad de verificación de la etiqueta ambiental.",
		},
		{
			ID:          "pregunta-5",
			Source:      "SRC-ZBE",
			SourceURL:   "https://www.alicante.es/es/contenidos/preguntas-frecuentes-zbe-alicante",
			RetrievedAt: retrieved,
			Kind:        "faq",
			Reference:   "Pregunta 5",
			Heading:     "¿Qué debo hacer si soy residente en la ZBE y mi vehículo no tiene etiqueta ambiental?",
			Text:        "Cuando existan restricciones de acceso a algun anillo de la ZBE, como residente en el interior de la ZBE, no necesitará realizar ningún trámite adicional para su vehículo, ya que no habrá restricciones de acceso para vehículos de personas residentes empadronados en el ámbito de la ZBE.",
		},
		{
			ID:          "pregunta-13",
			Source:      "SRC-ZBE",
			SourceURL:   "https://www.alicante.es/es/contenidos/preguntas-frecuentes-zbe-alicante",
			RetrievedAt: retrieved,
			Kind:        "faq",
			Reference:   "Pregunta 13",
			Heading:     "¿Podré acceder con mi vehículo al centro?",
			Text:        "Todos los vehículos con distintivo ambiental B, C, ECO y CERO de la DGT tendrán libertad de circulación en la ZBE como por todo el término municipal de Alicante.",
		},
		{
			ID:          "articulo-3",
			Source:      "SRC-NORMA",
			SourceURL:   ordinanzaURL,
			RetrievedAt: articleStamp,
			Kind:        "article",
			Reference:   "Artículo 3 · Ordenanza Reguladora de la Zona de Bajas Emisiones de Alicante, BOP nº 5 de 9-1-2025",
			Heading:     "Vehículos autorizados",
			Text:        "Pueden circular los vehículos con etiqueta cero emisiones.",
		},
	}
	return app.ZbeResult{
		Passages: passages,
		Handoff: output.NewHandoff("https://www.alicante.es/es/contenidos/preguntas-frecuentes-zbe-alicante",
			app.ZbeHandoffInstructions,
			[]string{"web", "in-person"}, output.LevelHigh, output.ClaveUnknown),
		Meta: output.Meta{
			Source:      "SRC-ZBE",
			SourceURL:   "https://www.alicante.es/es/contenidos/preguntas-frecuentes-zbe-alicante",
			RetrievedAt: retrieved.Format(time.RFC3339),
			PublishedAt: strPtr("2026-07-27T00:00:00+02:00"),
			Attribution: "Ayuntamiento de Alicante",
			Notice:      &zbeNotice,
		}.WithAge(zbeGoldenTime),
	}
}

// TestGoldenZbeText pins the readable render of the row: header with the
// count, one block per passage with its reference and its published text,
// the closing line that says this program does not decide (S2, S3), the
// handoff, the footer with the attribution (P-05) and the freshness, and the
// notice.
func TestGoldenZbeText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderZbeText(&buf, sampleZbeResult()); err != nil {
		t.Fatalf("renderZbeText: %v", err)
	}
	checkGolden(t, "zbe.txt", buf.String())
}

// TestGoldenZbeJSON pins the §6.1 envelope of the same result.
func TestGoldenZbeJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderZbeEnvelope(&buf, sampleZbeResult()); err != nil {
		t.Fatalf("renderZbeEnvelope: %v", err)
	}
	checkGolden(t, "zbe.json", buf.String())
}

// TestGoldenZbeJSONL pins the one-envelope-per-line contract (CORE-01): one
// line per item.
func TestGoldenZbeJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderZbeJSONL(&buf, sampleZbeResult()); err != nil {
		t.Fatalf("renderZbeJSONL: %v", err)
	}
	checkGolden(t, "zbe.jsonl", buf.String())
}

// TestZbeValidatesAgainstItsSchema: every rendered data item validates
// against schemas/zbe.json (P-09).
func TestZbeValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "zbe.json"))
	if err != nil {
		t.Fatalf("reading schemas/zbe.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/zbe.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/zbe.json", doc)
	sch, err := compiler.Compile("schemas/zbe.json")
	if err != nil {
		t.Fatalf("compiling schemas/zbe.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderZbeEnvelope(&buf, sampleZbeResult()); err != nil {
		t.Fatalf("renderZbeEnvelope: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 5 {
		t.Fatalf("the envelope carries %d items, want 5 (three passages, one article and the handoff)", len(envelope.Data))
	}
	for i, raw := range envelope.Data {
		item, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("parsing data item %d: %v", i, err)
		}
		if err := sch.Validate(item); err != nil {
			t.Errorf("data item %d does not validate against schemas/zbe.json: %v", i, err)
		}
	}
}

// TestZbeFlagsRegistered: the row is a real body, not the not-implemented
// stub of the registration table, and its own flags exist.
func TestZbeFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "zbe")
	if cmd == nil {
		t.Fatal("the zbe command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the zbe row is still marked not-implemented")
	}
	if cmd.Flags().Lookup("label") == nil {
		t.Error("the zbe row does not carry --label")
	}
	if cmd.Flags().Lookup("resident") == nil {
		t.Error("the zbe row does not carry --resident")
	}
}

// zbeCaptureServer serves the committed capture the way the portal serves
// it. The host is 127.0.0.1, the only host a test may touch (AGENTS.md
// §5.1).
func zbeCaptureServer(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "zbe", "preguntas-frecuentes-zbe-alicante.html"))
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

// zbeTestDataEnv isolates the local database of the command in a temp
// directory, so the e2e runs never touch a real store.
func zbeTestDataEnv(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
}

// TestZbeEndToEndServesTheCapture: over the real capture the answer carries
// the thirteen published questions, the meta names the page, and — with no
// ordenanza in the local index — the notice says the `regs sync` cause
// instead of inventing any article (P-04).
func TestZbeEndToEndServesTheCapture(t *testing.T) {
	withFixedClock(t)
	zbeTestDataEnv(t)
	t.Setenv("ALICANTE_BASE_URL_ZBE", zbeCaptureServer(t))
	stdout, stderr, code := runMain("zbe", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			Kind      string `json:"kind"`
			Reference string `json:"reference"`
			Heading   string `json:"heading"`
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
	if len(envelope.Data) != 14 {
		t.Fatalf("data carries %d items, want 14 (thirteen questions and the handoff)", len(envelope.Data))
	}
	for i, want := range []string{"Pregunta 1", "Pregunta 2", "Pregunta 3", "Pregunta 4", "Pregunta 5", "Pregunta 6", "Pregunta 7", "Pregunta 8", "Pregunta 9", "Pregunta 10", "Pregunta 11", "Pregunta 12", "Pregunta 13"} {
		if envelope.Data[i].Kind != "faq" || envelope.Data[i].Reference != want {
			t.Errorf("item %d = kind %q ref %q, want faq %q", i, envelope.Data[i].Kind, envelope.Data[i].Reference, want)
		}
	}
	if envelope.Data[13].Kind != "handoff" {
		t.Errorf("the last item is not the handoff: %q", envelope.Data[13].Kind)
	}
	if envelope.Data[9].Heading != "¿Qué pasa si mi vehículo es necesario para mi trabajo pero no tiene etiqueta?" {
		t.Errorf("question 10 heading %q, want the published question verbatim (the number the page leaves outside the bold run)", envelope.Data[9].Heading)
	}
	if envelope.Meta.Source != "SRC-ZBE" {
		t.Errorf("meta source %q, want SRC-ZBE", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.SourceURL, "preguntas-frecuentes-zbe-alicante") {
		t.Errorf("meta source_url %q, want the page (P-05)", envelope.Meta.SourceURL)
	}
	if envelope.Meta.Notice == "" || !strings.Contains(envelope.Meta.Notice, "regs sync") {
		t.Errorf("notice %q does not say how to fill the index when the ordenanza is missing", envelope.Meta.Notice)
	}
	if !strings.Contains(envelope.Meta.Notice, "No se inventa ningún artículo") {
		t.Errorf("notice %q does not say no article is invented (P-04)", envelope.Meta.Notice)
	}
	if !strings.Contains(envelope.Meta.Notice, "no decide el acceso") {
		t.Errorf("notice %q does not say this program does not decide (S2, S3)", envelope.Meta.Notice)
	}
}

// TestZbeLabelSelectionEndToEnd: --label keeps the passages whose published
// text mentions the asked label, literally, and serves the handoff anyway.
func TestZbeLabelSelectionEndToEnd(t *testing.T) {
	withFixedClock(t)
	zbeTestDataEnv(t)
	t.Setenv("ALICANTE_BASE_URL_ZBE", zbeCaptureServer(t))
	stdout, stderr, code := runMain("zbe", "--label", "C", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Kind      string `json:"kind"`
			Reference string `json:"reference"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 2 {
		t.Fatalf("--label C served %d items, want the one question that publishes C and the handoff", len(envelope.Data))
	}
	if envelope.Data[0].Reference != "Pregunta 13" {
		t.Errorf("--label C served %q, want Pregunta 13 («B, C, ECO y CERO»)", envelope.Data[0].Reference)
	}
	if envelope.Data[1].Kind != "handoff" {
		t.Errorf("the handoff must stay: %q", envelope.Data[1].Kind)
	}

	stdout, _, code = runMain("zbe", "--label", "0", "--json")
	if code != 0 {
		t.Fatalf("exit code %d over the CERO label", code)
	}
	if !strings.Contains(stdout, "Pregunta 13") || strings.Contains(stdout, "Pregunta 4") {
		t.Errorf("--label 0 (CERO) picked the wrong passages: %s", stdout)
	}

	stdout, _, code = runMain("zbe", "--label", "none", "--json")
	if code != 0 {
		t.Fatalf("exit code %d over the no-label filter: a selection without hits must not fail", code)
	}
	var noLabel struct {
		Data []struct {
			Kind      string `json:"kind"`
			Reference string `json:"reference"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &noLabel); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	// The page writes the no-label case in the question itself («…mi vehículo
	// no tiene etiqueta ambiental?», questions 5 and 10), so --label none
	// serves those two questions and the handoff, and never the passages that
	// list the labels a vehicle may carry.
	if len(noLabel.Data) != 3 {
		t.Fatalf("--label none served %v, want the two questions that publish the no-label case and the handoff", noLabel.Data)
	}
	if noLabel.Data[0].Reference != "Pregunta 5" || noLabel.Data[1].Reference != "Pregunta 10" {
		t.Errorf("--label none served %q and %q, want Pregunta 5 and Pregunta 10", noLabel.Data[0].Reference, noLabel.Data[1].Reference)
	}
	if noLabel.Data[2].Kind != "handoff" {
		t.Errorf("the handoff must stay: %q", noLabel.Data[2].Kind)
	}
}

// TestZbeResidentSelectionEndToEnd: --resident keeps the passages whose
// published text mentions the resident condition, literally — which is why
// it also serves the question about non-resident companies («residente»
// matches inside «no residentes», DIA-05 JD-A-007, noted as a trap in the
// Feature Map): the notice names the filter and every passage keeps its
// reference, so the reader sees what the source says and about whom.
func TestZbeResidentSelectionEndToEnd(t *testing.T) {
	withFixedClock(t)
	zbeTestDataEnv(t)
	t.Setenv("ALICANTE_BASE_URL_ZBE", zbeCaptureServer(t))
	stdout, stderr, code := runMain("zbe", "--resident", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Kind      string `json:"kind"`
			Reference string `json:"reference"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 4 {
		t.Fatalf("--resident served %d items, want the three resident questions and the handoff", len(envelope.Data))
	}
	refs := make([]string, 0, len(envelope.Data))
	for _, item := range envelope.Data {
		refs = append(refs, item.Reference)
	}
	if envelope.Data[0].Reference != "Pregunta 1" || envelope.Data[1].Reference != "Pregunta 5" || envelope.Data[2].Reference != "Pregunta 8" || envelope.Data[3].Kind != "handoff" {
		t.Errorf("--resident served %v, want the questions that publish the resident condition", refs)
	}
}

// TestZbeBadLabelUsageEndToEnd: a --label outside the accepted values is a
// usage error, exit 2 (§5.2), with the message that names the values.
func TestZbeBadLabelUsageEndToEnd(t *testing.T) {
	withFixedClock(t)
	zbeTestDataEnv(t)
	t.Setenv("ALICANTE_BASE_URL_ZBE", zbeCaptureServer(t))
	_, stderr, code := runMain("zbe", "--label", "A")
	if code != errs.ExitCode(errs.TypeUsage) {
		t.Fatalf("exit code %d, want %d (usage), stderr %q", code, errs.ExitCode(errs.TypeUsage), stderr)
	}
	for _, value := range []string{"0", "ECO", "C", "B", "none"} {
		if !strings.Contains(stderr, value) {
			t.Errorf("stderr %q does not name the accepted value %q", stderr, value)
		}
	}
}

// TestZbeRenderNeverDecidesAboutAccess: no render of the row says this
// program grants or denies the access (S2, S3); the only «entrar» wording
// the render carries is inside the passages it quotes, and the closing line
// says who decides.
func TestZbeRenderNeverDecidesAboutAccess(t *testing.T) {
	var buf bytes.Buffer
	if err := renderZbeText(&buf, sampleZbeResult()); err != nil {
		t.Fatalf("renderZbeText: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "puedes entrar") || strings.Contains(out, "no puedes entrar") {
		t.Errorf("the render decides about the access outside a quotation: %s", out)
	}
	if !strings.Contains(out, "Este programa no decide sobre el acceso") {
		t.Errorf("the render does not carry the closing line that says who decides: %s", out)
	}
	if !strings.Contains(out, "¿Cómo puedo saber si mi vehículo puede entrar en la ZBE?") {
		t.Errorf("the quoted passage lost its published wording: %s", out)
	}
}
