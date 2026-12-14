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

// lostFoundGoldenTime is the fetch moment the goldens and the sample
// result pin, so they never depend on the clock: the capture instant plus
// one minute, so the age of the meta is one minute (P-08).
var lostFoundGoldenTime = time.Date(2026, 12, 13, 12, 1, 0, 0, time.FixedZone("CET", 3600))

// lostFoundNotice is the notice the goldens pin: what the page does not
// publish (no phone of its own, no fees) and the announcement of the
// online portal as the fact it is (L5).
var lostFoundNotice = strings.Join([]string{
	"La página no publica un teléfono propio de la oficina ni tasas.",
	"La página anuncia que «en breve» dispondrá de un portal en línea para realizar consultas: hoy no existe ninguna consulta de objetos perdidos en línea, y este comando no la simula.",
}, " ")

// sampleLostFoundAnswer is the data item the goldens pin: the page's own
// paragraphs byte for byte.
func sampleLostFoundAnswer() app.LostFoundAnswer {
	return app.LostFoundAnswer{
		ID:          "lost-found-policia-local",
		Source:      "SRC-PERDIDOS",
		SourceURL:   "https://www.alicante.es/es/contenidos/objetos-perdidos",
		RetrievedAt: lostFoundGoldenTime,
		Kind:        "procedimiento",
		Title:       "Objetos perdidos",
		Procedure: []string{
			"Si usted ha encontrado algún objeto perdido debe entregarlo a cualquiera de nuestros Agentes.",
			"En caso de pérdida, le será enviado por correo o recibirá aviso. Si algún objeto que debido a su tamaño no pudiera serle enviado por correo, se le enviará una carta comunicándole el hallazgo a su dirección.",
			"Si los documentos que aparezcan son de fácil envío, los recibirá por correo ordinario en su domicilio.",
			"Si usted no reside en Alicante, el hallazgo le será enviado a la Policía Local de la localidad que figure en sus documentos para que se los entreguen.",
			"Si usted es extranjero o reside fuera de España, el hallazgo se enviará a la oficina consular de su país en Alicante o ciudad a la que corresponda por nuestra demarcación.",
			"En breve dispondremos de un portal on line para realizar consultas.",
		},
		Hours: []string{
			"Atención presencial en las oficinas: 8:00 h. a 13:30 h.",
			"SÁBADOS, DOMINGOS Y FESTIVOS CERRADO.",
		},
		Office:               "Oficina situada en Avda. D. Julián Besteiro nº 15 (Edificio Jefatura Policía Local)",
		OnlineQueryAnnounced: lostFoundAnnounced(),
	}
}

// sampleLostFoundResult builds a deterministic LostFoundResult with the
// meta of §6.1.
func sampleLostFoundResult() app.LostFoundResult {
	published := "2023-04-05T16:26:58+02:00"
	return app.LostFoundResult{
		Answer: sampleLostFoundAnswer(),
		Meta: output.Meta{
			Source:      "SRC-PERDIDOS",
			SourceURL:   "https://www.alicante.es/es/contenidos/objetos-perdidos",
			RetrievedAt: lostFoundGoldenTime.Format(time.RFC3339),
			PublishedAt: &published,
			Attribution: "Ayuntamiento de Alicante",
			Notice:      &lostFoundNotice,
		}.WithAge(lostFoundGoldenTime),
	}
}

// TestGoldenLostFoundText pins the readable render of the row: the
// procedure paragraph by paragraph, the hours, the office, the
// announcement as the fact it is, and the footer with the notice (P-05).
func TestGoldenLostFoundText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderLostFoundText(&buf, sampleLostFoundResult()); err != nil {
		t.Fatalf("renderLostFoundText: %v", err)
	}
	checkGolden(t, "lost-found.txt", buf.String())
}

// TestGoldenLostFoundJSON pins the §6.1 envelope of the same result.
func TestGoldenLostFoundJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderLostFoundEnvelope(&buf, sampleLostFoundResult()); err != nil {
		t.Fatalf("renderLostFoundEnvelope: %v", err)
	}
	checkGolden(t, "lost-found.json", buf.String())
}

// TestGoldenLostFoundJSONL pins the one-envelope-per-line contract
// (CORE-01): the single data item of the answer.
func TestGoldenLostFoundJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderLostFoundJSONL(&buf, sampleLostFoundResult()); err != nil {
		t.Fatalf("renderLostFoundJSONL: %v", err)
	}
	checkGolden(t, "lost-found.jsonl", buf.String())
}

// TestLostFoundValidatesAgainstItsSchema: the rendered data item validates
// against schemas/lost_found.json (P-09).
func TestLostFoundValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "lost_found.json"))
	if err != nil {
		t.Fatalf("reading schemas/lost_found.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/lost_found.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/lost_found.json", doc)
	sch, err := compiler.Compile("schemas/lost_found.json")
	if err != nil {
		t.Fatalf("compiling schemas/lost_found.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderLostFoundEnvelope(&buf, sampleLostFoundResult()); err != nil {
		t.Fatalf("renderLostFoundEnvelope: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("the envelope carries %d items, want 1 (the procedure item)", len(envelope.Data))
	}
	item, err := jsonschema.UnmarshalJSON(bytes.NewReader(envelope.Data[0]))
	if err != nil {
		t.Fatalf("parsing the data item: %v", err)
	}
	if err := sch.Validate(item); err != nil {
		t.Errorf("the data item does not validate against schemas/lost_found.json: %v", err)
	}
}

// TestLostFoundFlagsRegistered: the row is a real body, not the
// not-implemented stub of the registration table, and the alias answers.
func TestLostFoundFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "lost-found")
	if cmd == nil {
		t.Fatal("the lost-found command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the lost-found row is still marked not-implemented")
	}
	if findByInvocation(New("0.1.0"), "objetos-perdidos") == nil {
		t.Error("the objetos-perdidos alias does not resolve")
	}
}

// lostFoundCaptureServer serves the committed capture the way the portal
// serves it. The host is 127.0.0.1, the only host a test may touch
// (AGENTS.md §5.1).
func lostFoundCaptureServer(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "perdidos", "objetos-perdidos.html"))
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

// TestLostFoundEndToEndServesTheCapture: over the real capture the answer
// carries the published procedure, the hours, the office and the
// announcement fact, and the meta names the source and the page (P-05).
func TestLostFoundEndToEndServesTheCapture(t *testing.T) {
	withFixedClock(t)
	isolatedStore(t)
	t.Setenv("ALICANTE_BASE_URL_PERDIDOS", lostFoundCaptureServer(t))
	stdout, stderr, code := runMain("lost-found", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			Kind                 string   `json:"kind"`
			Procedure            []string `json:"procedure"`
			Hours                []string `json:"hours"`
			Office               string   `json:"office"`
			OnlineQueryAnnounced bool     `json:"online_query_announced"`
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
	if item.Kind != "procedimiento" {
		t.Errorf("item kind %q, want procedimiento", item.Kind)
	}
	if len(item.Procedure) != 6 {
		t.Errorf("procedure %d paragraphs, want the 6 the page publishes", len(item.Procedure))
	}
	if !strings.Contains(item.Office, "Avda. D. Julián Besteiro nº 15") {
		t.Errorf("office %q, want the published address", item.Office)
	}
	if !item.OnlineQueryAnnounced {
		t.Error("the page announces the online portal: the fact must be true (L5)")
	}
	if envelope.Meta.Source != "SRC-PERDIDOS" {
		t.Errorf("meta source %q, want SRC-PERDIDOS", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.SourceURL, "contenidos/objetos-perdidos") {
		t.Errorf("meta source_url %q, want the page (P-05)", envelope.Meta.SourceURL)
	}
	if !strings.Contains(envelope.Meta.Notice, "hoy no existe ninguna consulta de objetos perdidos en línea") {
		t.Errorf("notice %q does not say the online query does not exist", envelope.Meta.Notice)
	}
}

// TestLostFoundAliasEqualsRow: `alicante objetos-perdidos` and
// `alicante lost-found` print the same thing, byte for byte (D-01).
func TestLostFoundAliasEqualsRow(t *testing.T) {
	withFixedClock(t)
	isolatedStore(t)
	t.Setenv("ALICANTE_BASE_URL_PERDIDOS", lostFoundCaptureServer(t))
	aliasOut, aliasErr, aliasCode := runMain("objetos-perdidos")
	rowOut, rowErr, rowCode := runMain("lost-found")
	if aliasCode != 0 || rowCode != 0 {
		t.Fatalf("exit codes alias=%d row=%d, stderr %q %q", aliasCode, rowCode, aliasErr, rowErr)
	}
	if aliasOut != rowOut {
		t.Errorf("the alias and the row disagree:\n--- alias ---\n%s\n--- row ---\n%s", aliasOut, rowOut)
	}
}

// TestLostFoundTextNeverSellsTheQuery: in text mode the announcement line
// is the fact the page publishes, never an available service (L5).
func TestLostFoundTextNeverSellsTheQuery(t *testing.T) {
	var buf bytes.Buffer
	if err := renderLostFoundText(&buf, sampleLostFoundResult()); err != nil {
		t.Fatalf("renderLostFoundText: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "La página anuncia que en breve dispondrá de un portal en línea") {
		t.Errorf("the render %q does not report the announcement as a fact", out)
	}
	if !strings.Contains(out, "hoy no existe ninguna consulta de objetos perdidos en línea") {
		t.Errorf("the render %q does not say the query does not exist", out)
	}
	for _, forbidden := range []string{"puedes consultar en", "portal disponible", "accede al portal"} {
		if strings.Contains(out, forbidden) {
			t.Errorf("the render %q presents the query as available (%q)", out, forbidden)
		}
	}
}

// TestLostFoundRefusesArgumentsAndFilters: the row is a single answer, so
// a positional argument and the listing flags are refusals with exit 2,
// never silent no-ops (§5.2); nothing reaches stdout.
func TestLostFoundRefusesArgumentsAndFilters(t *testing.T) {
	withFixedClock(t)
	isolatedStore(t)
	t.Setenv("ALICANTE_BASE_URL_PERDIDOS", lostFoundCaptureServer(t))
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"lost-found", "movil"}, "no lleva argumentos"},
		{[]string{"lost-found", "--grep", "besteiro"}, "--grep"},
		{[]string{"lost-found", "--limit", "3"}, "--limit"},
		{[]string{"lost-found", "--since", "2026-12-01"}, "--since"},
		{[]string{"lost-found", "--until", "2026-12-31"}, "--until"},
	} {
		stdout, stderr, code := runMain(tc.args...)
		if code != 2 {
			t.Errorf("alicante %v: exit code %d, want 2", tc.args, code)
		}
		if stdout != "" {
			t.Errorf("alicante %v: a refusal left %q on stdout", tc.args, stdout)
		}
		if !strings.Contains(stderr, tc.want) {
			t.Errorf("alicante %v: stderr %q does not say %q", tc.args, stderr, tc.want)
		}
	}
}

// TestLostFoundJSONAndJSONLAreExclusive: --json and --jsonl together are a
// usage error, exit 2 (§5.2).
func TestLostFoundJSONAndJSONLAreExclusive(t *testing.T) {
	withFixedClock(t)
	isolatedStore(t)
	t.Setenv("ALICANTE_BASE_URL_PERDIDOS", lostFoundCaptureServer(t))
	stdout, stderr, code := runMain("lost-found", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "excluyentes") {
		t.Errorf("the error envelope %q does not say the options are exclusive", stdout)
	}
}

// TestLostFoundOfflineWithoutCacheFails: the source has no persistent
// cache, so --offline in a fresh process answers the source_unavailable
// envelope, exit 6 (§5.2).
func TestLostFoundOfflineWithoutCacheFails(t *testing.T) {
	withFixedClock(t)
	isolatedStore(t)
	t.Setenv("ALICANTE_BASE_URL_PERDIDOS", lostFoundCaptureServer(t))
	stdout, stderr, code := runMain("lost-found", "--offline")
	if code != 6 {
		t.Fatalf("exit code %d, want 6 (source_unavailable), stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "El modo sin red no tiene datos de objetos perdidos en caché.") {
		t.Errorf("stderr %q does not say what --offline is missing", stderr)
	}
	if stdout != "" {
		t.Errorf("a text-mode error left %q on stdout", stdout)
	}
}

// lostFoundAnnounced is the pointer form the announcement fact carries in the
// answer: the field is tri-state (true announced, null the page says
// nothing), so the sample cannot spell it as a bare bool.
func lostFoundAnnounced() *bool { v := true; return &v }
