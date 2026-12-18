package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// reportGoldenTime is the fetch moment the goldens and the sample result
// pin, so they never depend on the clock: the capture instant plus one
// minute, so the age of the meta is one minute (P-08).
var reportGoldenTime = time.Date(2026, 12, 14, 12, 1, 0, 0, time.FixedZone("CET", 3600))

// reportFormURL is the link the capture publishes for the form of notices.
var reportFormURL = "https://www.alicante.es/es/formularios/formulario-avisos-incidencias-y-solicitud-informacion"

// reportGeneralTexts are the texts of the general list of the capture, in
// the page's own order, as the sheet writes them.
var reportGeneralTexts = []string{
	"A través del siguiente FORMULARIO.",
	"A través de las redes sociales SAIC.",
	"A través del Servicio de Atención Telefónica 010 - [[TELEFONO_OCULTO]].",
	"Presencialmente con cita previa en las Oficinas de Atención Ciudadana (OAC), con modelo de Instancia General del Ayuntamiento.",
	"A través de la Sede Electrónica.",
}

// reportConcessionaryTexts are the texts of the concessionaries' list of
// the capture, in the page's own order, as the sheet writes them.
var reportConcessionaryTexts = []string{
	"Aguas de Alicante: Tel. [[TELEFONO_OCULTO]] / www.aguasdealicante.es/contacta",
	"Limpieza Pública 'Tú haces Alicante': Whatsapp [[TELEFONO_OCULTO]] / Tel. [[TELEFONO_OCULTO]] / https://tuhacesalicante.com",
	"Tratamiento contra plagas Mancomunidad de l'Alacantí: Tel. [[TELEFONO_OCULTO]] / http://www.mancomunidad-alacanti.org/denuncias/",
}

// sampleReportIssueResult builds a deterministic ReportIssueResult with the
// channels the capture publishes. The sample keeps the masking token the
// capture carries: the fixture only checks the shape, never the digits.
func sampleReportIssueResult() app.ReportIssueResult {
	link := func(label, url string) app.ReportLink {
		return app.ReportLink{Label: label, URL: url}
	}
	channel := func(group string, n int, text string, links []app.ReportLink, phones []string) app.ReportChannel {
		return app.ReportChannel{
			ID:          "canal-" + group + "-" + strconv.Itoa(n),
			Source:      "SRC-INC",
			SourceURL:   "https://www.alicante.es/es/tramites/avisos-incidencias-y-solicitud-informacion",
			RetrievedAt: reportGoldenTime,
			Kind:        "channel",
			Group:       group,
			Text:        text,
			Links:       links,
			Phones:      phones,
		}
	}
	general := make([]app.ReportChannel, 0, len(reportGeneralTexts))
	linksOf := map[int][]app.ReportLink{
		0: {link("FORMULARIO", reportFormURL)},
		1: {link("redes sociales SAIC", "https://www.alicante.es/es/contenidos/redes-sociales-del-ayuntamiento-alicante")},
		2: {link("Servicio de Atención Telefónica 010 - [[TELEFONO_OCULTO]]", "https://www.alicante.es/es/contenidos/servicio-atencion-telefonica-010")},
		3: {
			link("Oficinas de Atención Ciudadana (OAC)", "https://www.alicante.es/es/contenidos/oficinas-atencion-ciudadana-oac"),
			link("Instancia General", "http://www.alicante.es/es/tramites/instancia-general-del-ayuntamiento-alicante"),
		},
		4: {link("Sede Electrónica", "https://sedeelectronica.alicante.es/servicios.php")},
	}
	phonesOf := map[int][]string{2: {"[[TELEFONO_OCULTO]]"}}
	for i, text := range reportGeneralTexts {
		phones := phonesOf[i]
		if phones == nil {
			phones = []string{}
		}
		general = append(general, channel(app.ReportGroupGeneral, i+1, text, linksOf[i], phones))
	}
	concessionaries := make([]app.ReportChannel, 0, len(reportConcessionaryTexts))
	concLinks := map[int][]app.ReportLink{
		0: {link("www.aguasdealicante.es/contacta", "http://www.aguasdealicante.es/contacta")},
		1: {link("https://tuhacesalicante.com", "https://tuhacesalicante.com/atencion-al-ciudadano/")},
		2: {link("http://www.mancomunidad-alacanti.org/denuncias/", "http://www.mancomunidad-alacanti.org/denuncias/")},
	}
	concPhones := map[int][]string{
		0: {"[[TELEFONO_OCULTO]]"},
		1: {"[[TELEFONO_OCULTO]]", "[[TELEFONO_OCULTO]]"},
		2: {"[[TELEFONO_OCULTO]]"},
	}
	for i, text := range reportConcessionaryTexts {
		concessionaries = append(concessionaries, channel(app.ReportGroupConcessionaries, i+1, text, concLinks[i], concPhones[i]))
	}
	notice := strings.Join([]string{
		app.ReportIssueWriteNotice,
		app.ReportIssueNoCatalogueNotice,
		app.ReportIssueConcessionariesNotice,
		app.ReportIssueRedirectNotice,
	}, " ")
	return app.ReportIssueResult{
		Channels:        general,
		Concessionaries: concessionaries,
		Handoff: output.NewHandoff(reportFormURL, app.ReportIssueHandoffInstructions,
			[]string{"web", "social", "phone", "in-person"}, output.LevelLow, output.ClaveUnknown),
		Meta: output.Meta{
			Source:      "SRC-INC",
			SourceURL:   "https://www.alicante.es/es/tramites/avisos-incidencias-y-solicitud-informacion",
			RetrievedAt: reportGoldenTime.Format(time.RFC3339),
			Attribution: "Ayuntamiento de Alicante",
			Notice:      &notice,
		}.WithAge(reportGoldenTime),
	}
}

// TestGoldenReportIssueText pins the readable render of the row: the two
// lists in the page's own order, each channel with its link and its phones
// as published, the handoff instructions, the footer with the attribution
// (P-05) and the freshness, and the notice.
func TestGoldenReportIssueText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderReportIssueText(&buf, sampleReportIssueResult()); err != nil {
		t.Fatalf("renderReportIssueText: %v", err)
	}
	checkGolden(t, "report-issue.txt", buf.String())
}

// TestGoldenReportIssueJSON pins the §6.1 envelope of the same result.
func TestGoldenReportIssueJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderReportIssueEnvelope(&buf, sampleReportIssueResult()); err != nil {
		t.Fatalf("renderReportIssueEnvelope: %v", err)
	}
	checkGolden(t, "report-issue.json", buf.String())
}

// TestGoldenReportIssueJSONL pins the one-envelope-per-line contract
// (CORE-01): one channel per line and the handoff last.
func TestGoldenReportIssueJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderReportIssueJSONL(&buf, sampleReportIssueResult()); err != nil {
		t.Fatalf("renderReportIssueJSONL: %v", err)
	}
	checkGolden(t, "report-issue.jsonl", buf.String())
}

// TestReportIssueValidatesAgainstItsSchema: every rendered data item
// validates against schemas/issue_channel.json (P-09), with only what the
// sheet publishes (P-04).
func TestReportIssueValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "issue_channel.json"))
	if err != nil {
		t.Fatalf("reading schemas/issue_channel.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/issue_channel.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/issue_channel.json", doc)
	sch, err := compiler.Compile("schemas/issue_channel.json")
	if err != nil {
		t.Fatalf("compiling schemas/issue_channel.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderReportIssueEnvelope(&buf, sampleReportIssueResult()); err != nil {
		t.Fatalf("renderReportIssueEnvelope: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 9 {
		t.Fatalf("the envelope carries %d items, want the 8 channels plus the handoff", len(envelope.Data))
	}
	for i, item := range envelope.Data {
		parsed, err := jsonschema.UnmarshalJSON(bytes.NewReader(item))
		if err != nil {
			t.Fatalf("parsing data item %d: %v", i, err)
		}
		if err := sch.Validate(parsed); err != nil {
			t.Errorf("data item %d does not validate against schemas/issue_channel.json: %v", i, err)
		}
	}
}

// TestReportIssueFlagsRegistered: the row is a real body, not the
// not-implemented stub of the registration table, and its Spanish alias
// resolves to the same command.
func TestReportIssueFlagsRegistered(t *testing.T) {
	root := New("0.1.0")
	cmd := findByInvocation(root, "report-issue")
	if cmd == nil {
		t.Fatal("the report-issue command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the report-issue row is still marked not-implemented")
	}
	alias := findByInvocation(root, "aviso")
	if alias == nil {
		t.Fatal("the aviso alias does not resolve")
	}
	if alias != cmd {
		t.Error("the aviso alias resolves to another command")
	}
}

// reportCaptureServer serves the committed capture the way the portal
// serves it. The host is 127.0.0.1, the only host a test may touch
// (AGENTS.md §5.1).
func reportCaptureServer(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "avisos", "avisos-incidencias-y-solicitud-informacion.html"))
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

// TestReportIssueEndToEndServesTheCapture: over the real capture the
// answer carries the eight published channels — the general list and the
// concessionaries' list in the page's own order — the handoff of the form
// and the meta that names the source and the sheet served (S7, P-05).
func TestReportIssueEndToEndServesTheCapture(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_INCIDENCIAS", reportCaptureServer(t))
	stdout, stderr, code := runMain("report-issue", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID    string `json:"id"`
			Kind  string `json:"kind"`
			Group string `json:"group"`
			Text  string `json:"text"`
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
		t.Fatalf("data carries %d items, want the 8 channels plus the handoff", len(envelope.Data))
	}
	for i, want := range reportGeneralTexts {
		item := envelope.Data[i]
		if item.Kind != "channel" || item.Group != "general" {
			t.Errorf("item %d is %s/%s, want channel/general", i, item.Kind, item.Group)
		}
		if item.Text != want {
			t.Errorf("item %d text %q, want the published wording verbatim", i, want)
		}
	}
	for i, want := range reportConcessionaryTexts {
		item := envelope.Data[len(reportGeneralTexts)+i]
		if item.Kind != "channel" || item.Group != "concesionarias" {
			t.Errorf("concessionary item %d is %s/%s, want channel/concesionarias", i, item.Kind, item.Group)
		}
		if item.Text != want {
			t.Errorf("concessionary item %d text %q, want the published wording verbatim", i, want)
		}
	}
	handoff := envelope.Data[8]
	if handoff.Kind != "handoff" {
		t.Errorf("the last item is %s, want handoff", handoff.Kind)
	}
	if envelope.Meta.Source != "SRC-INC" {
		t.Errorf("meta source %q, want SRC-INC", envelope.Meta.Source)
	}
	if !strings.HasSuffix(envelope.Meta.SourceURL, "avisos-incidencias-y-solicitud-informacion") {
		t.Errorf("meta source_url %q, want the sheet served (L2: the node 301s to it)", envelope.Meta.SourceURL)
	}
	if envelope.Meta.Attribution != "Ayuntamiento de Alicante" {
		t.Errorf("attribution %q", envelope.Meta.Attribution)
	}
	for _, want := range []string{"no envía nada", "no un catálogo", "propias condiciones", "/es/node/8136", "301"} {
		if !strings.Contains(envelope.Meta.Notice, want) {
			t.Errorf("notice %q does not carry %q", envelope.Meta.Notice, want)
		}
	}
}

// TestReportIssueJSONLCarriesOneChannelPerLine: every line explains itself
// with the meta of the batch, one channel per line and the handoff last
// (CORE-01).
func TestReportIssueJSONLCarriesOneChannelPerLine(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_INCIDENCIAS", reportCaptureServer(t))
	stdout, _, code := runMain("report-issue", "--jsonl")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) != 9 {
		t.Fatalf("stdout carries %d lines, want the 8 channels plus the handoff", len(lines))
	}
	for _, line := range lines {
		var envelope struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal([]byte(line), &envelope); err != nil {
			t.Fatalf("line %q is not an envelope: %v", line, err)
		}
		if len(envelope.Data) != 1 {
			t.Errorf("line %q carries %d items, want one", line, len(envelope.Data))
		}
	}
}

// TestReportIssueAliasEqualsRow: `alicante aviso` and
// `alicante report-issue` print the same thing, byte for byte (D-01).
func TestReportIssueAliasEqualsRow(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_INCIDENCIAS", reportCaptureServer(t))
	aliasOut, aliasErr, aliasCode := runMain("aviso")
	rowOut, rowErr, rowCode := runMain("report-issue")
	if aliasCode != 0 || rowCode != 0 {
		t.Fatalf("exit codes alias=%d row=%d, stderr %q %q", aliasCode, rowCode, aliasErr, rowErr)
	}
	if aliasOut != rowOut {
		t.Errorf("the alias and the row disagree:\n--- alias ---\n%s\n--- row ---\n%s", aliasOut, rowOut)
	}
}

// TestReportIssueRefusesArguments: a positional argument is a usage
// refusal, exit 2, that leaves nothing on stdout: the channels are a single
// answer, not a lookup (DIA-06 pattern).
func TestReportIssueRefusesArguments(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_INCIDENCIAS", reportCaptureServer(t))
	for _, tc := range [][]string{
		{"report-issue", "alumbrado"},
		{"aviso", "basura"},
	} {
		stdout, stderr, code := runMain(tc...)
		if code != 2 {
			t.Errorf("alicante %v: exit code %d, want 2", tc, code)
		}
		if stdout != "" {
			t.Errorf("alicante %v: a refusal left %q on stdout", tc, stdout)
		}
		if !strings.Contains(stderr, "no lleva argumentos") {
			t.Errorf("alicante %v: stderr %q does not refuse the argument", tc, stderr)
		}
	}
}

// TestReportIssueRefusesTheListingFlags: --grep, --limit, --since and
// --until cannot change a single handoff, so they are refused with exit 2
// instead of silently ignored (§5.2).
func TestReportIssueRefusesTheListingFlags(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_INCIDENCIAS", reportCaptureServer(t))
	for _, flag := range []string{"--grep=010", "--limit=3", "--since=2026-12-01", "--until=2026-12-31"} {
		stdout, stderr, code := runMain("report-issue", flag)
		if code != 2 {
			t.Errorf("report-issue %s: exit code %d, want 2", flag, code)
		}
		if stdout != "" {
			t.Errorf("report-issue %s: a refusal left %q on stdout", flag, stdout)
		}
		if !strings.Contains(stderr, "no cambia nada") {
			t.Errorf("report-issue %s: stderr %q does not refuse the flag", flag, stderr)
		}
	}
}

// TestReportIssueJSONAndJSONLAreExclusive: --json and --jsonl together are
// a usage error, exit 2 (§5.2).
func TestReportIssueJSONAndJSONLAreExclusive(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_INCIDENCIAS", reportCaptureServer(t))
	stdout, stderr, code := runMain("report-issue", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "excluyentes") {
		t.Errorf("the error envelope %q does not say the options are exclusive", stdout)
	}
}

// TestReportIssueOfflineWithoutCacheFails: the source has no persistent
// cache, so --offline in a fresh process answers the source_unavailable
// envelope, exit 6, with the message that says what is missing (§5.2).
func TestReportIssueOfflineWithoutCacheFails(t *testing.T) {
	withFixedClock(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_INCIDENCIAS", reportCaptureServer(t))
	stdout, stderr, code := runMain("report-issue", "--offline")
	if code != 6 {
		t.Fatalf("exit code %d, want 6 (source_unavailable), stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "El modo sin red no tiene datos de los avisos de incidencias en caché.") {
		t.Errorf("stderr %q does not say what --offline is missing", stderr)
	}
	if stdout != "" {
		t.Errorf("a text-mode error left %q on stdout", stdout)
	}

	stdout, _, code = runMain("report-issue", "--offline", "--json")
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

// TestReportIssueTextNamesTheHandoffAndTheFreshness: the readable render
// shows the published form as the channel of the handoff and says the
// freshness of the answer (UX-04).
func TestReportIssueTextNamesTheHandoffAndTheFreshness(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_INCIDENCIAS", reportCaptureServer(t))
	stdout, _, code := runMain("report-issue")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	for _, want := range []string{
		"¿Dónde pueden presentarse?",
		"Canales de las concesionarias",
		"Enlace: FORMULARIO · " + reportFormURL,
		"Teléfono: [[TELEFONO_OCULTO]]",
		"este programa no envía nada",
		"Fuente: Ayuntamiento de Alicante",
		"consultado hace",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the readable answer does not carry %q", want)
		}
	}
}
