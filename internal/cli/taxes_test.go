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

// taxesFixtureServer serves the committed capture of the calendar page over
// 127.0.0.1, the only host a test may touch (ARRANQUE §10).
func taxesFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "tributos", "calendario-del-contribuyente.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sampleTaxes builds the deterministic answer the goldens pin: the four
// periods of the sample calendar with a fixed freshness, so the goldens
// never depend on the clock or the network.
func sampleTaxes() app.TaxesResult {
	ret := time.Date(2026, 12, 12, 9, 0, 46, 0, time.UTC)
	d := func(y int, m time.Month, day int) *model.Date {
		dd := model.NewDate(y, m, day)
		return &dd
	}
	base := func(id string) model.Base {
		return model.Base{
			ID:          id,
			Source:      "SRC-TRIB",
			SourceURL:   "https://www.alicante.es/es/contenidos/calendario-del-contribuyente",
			RetrievedAt: ret,
		}
	}
	periods := []model.TaxPeriod{
		{Base: base("tributos-padron-de-vados-2026"), Tax: "Padrón de Vados", From: d(2026, 3, 1), To: d(2026, 4, 30), DirectDebitDate: d(2026, 4, 3)},
		{Base: base("tributos-padron-de-impuesto-sobre-bienes-inmuebles-urbanos-i-b-i-2026"), Tax: "Padrón de Impuesto sobre Bienes Inmuebles Urbanos (I.B.I.)", From: d(2026, 3, 15), To: d(2026, 6, 30), DirectDebitDate: d(2026, 6, 3)},
		{Base: base("tributos-padron-de-impuesto-sobre-bienes-inmuebles-rusticos-2026"), Tax: "Padrón de Impuesto sobre Bienes Inmuebles rústicos", From: d(2026, 9, 1), To: d(2026, 10, 31), DirectDebitDate: d(2026, 10, 3)},
		{Base: base("tributos-sistemas-especiales-de-pago-para-el-impuesto-sobre-bienes-inmuebles-fraccionamiento-abril-2026"), Tax: "Sistemas especiales de pago para el impuesto sobre bienes inmuebles (fraccionamiento, abril)", DirectDebitDate: d(2026, 4, 3)},
	}
	meta := output.Meta{
		Source:      "SRC-TRIB",
		SourceURL:   "https://www.alicante.es/es/contenidos/calendario-del-contribuyente",
		RetrievedAt: ret.Format(time.RFC3339),
		PublishedAt: ptr("2021-03-09T00:00:00+01:00"),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      ptr("El calendario se publica recurrente («de cada año»): las fechas se sirven con el año 2026. Regla publicada por la fuente: Cuando coincida el último día del período voluntario o la fecha de cargo del recibo domiciliado con día festivo o inhábil a nivel nacional o de la Comunidad Valenciana, se trasladará al día hábil posterior. Este comando no computa vencimientos ni traslada fechas por festivos; eso lo hace `deadline` (PLZ-01)."),
	}.WithAge(time.Date(2026, 12, 12, 9, 6, 46, 0, time.UTC))
	return app.TaxesResult{Periods: periods, Meta: meta}
}

// TestGoldenTaxesText pins the readable render of the calendar.
func TestGoldenTaxesText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderTaxesText(&buf, sampleTaxes()); err != nil {
		t.Fatalf("renderTaxesText: %v", err)
	}
	checkGolden(t, "taxes-calendar.txt", buf.String())
}

// TestGoldenTaxesJSON pins the §6.1 envelope of the calendar.
func TestGoldenTaxesJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderTaxesEnvelope(&buf, sampleTaxes()); err != nil {
		t.Fatalf("renderTaxesEnvelope: %v", err)
	}
	checkGolden(t, "taxes-calendar.json", buf.String())
}

// TestGoldenTaxesJSONL pins one envelope per line.
func TestGoldenTaxesJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderTaxesJSONL(&buf, sampleTaxes()); err != nil {
		t.Fatalf("renderTaxesJSONL: %v", err)
	}
	checkGolden(t, "taxes-calendar.jsonl", buf.String())
}

// TestGoldenTaxesEmptyText pins the readable render of an answer with no
// periods after filtering: an empty list is a success with its meta (S6).
func TestGoldenTaxesEmptyText(t *testing.T) {
	res := sampleTaxes()
	res.Periods = nil
	var buf bytes.Buffer
	if err := renderTaxesText(&buf, res); err != nil {
		t.Fatalf("renderTaxesText: %v", err)
	}
	checkGolden(t, "taxes-calendar-empty.txt", buf.String())
}

// TestTaxesValidatesAgainstItsSchema: every data item the renders write
// validates against schemas/tax_period.json (P-09), with and without the
// dates a row does not publish.
func TestTaxesValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "tax_period.json"))
	if err != nil {
		t.Fatalf("reading schemas/tax_period.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/tax_period.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/tax_period.json", doc)
	sch, err := compiler.Compile("schemas/tax_period.json")
	if err != nil {
		t.Fatalf("compiling schemas/tax_period.json: %v", err)
	}
	for _, res := range []app.TaxesResult{sampleTaxes()} {
		var buf bytes.Buffer
		if err := renderTaxesEnvelope(&buf, res); err != nil {
			t.Fatalf("renderTaxesEnvelope: %v", err)
		}
		var envelope struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
			t.Fatalf("stdout is not an envelope: %v", err)
		}
		for i, item := range envelope.Data {
			parsed, err := jsonschema.UnmarshalJSON(bytes.NewReader(item))
			if err != nil {
				t.Fatalf("parsing the data item %d: %v", i, err)
			}
			if err := sch.Validate(parsed); err != nil {
				t.Errorf("data item %d does not validate against schemas/tax_period.json: %v", i, err)
			}
		}
	}
}

// TestTaxesCalendarEndToEnd: `alicante taxes calendar --json`, the §5.1
// alias path `tributos calendario --json` and the bare row `alicante
// tributos --json` against the capture served on loopback return the §6.1
// envelope with the periods normalized, and the two paths print the same
// thing (S1).
func TestTaxesCalendarEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_TRIBUTOS", taxesFixtureServer(t).URL)
	stdout, stderr, code := runMain("taxes", "calendar", "--json")
	if code != 0 {
		t.Fatalf("taxes calendar --json: exit code %d, stderr %q", code, stderr)
	}
	aliasOut, stderr, code := runMain("tributos", "calendario", "--json")
	if code != 0 {
		t.Fatalf("tributos calendario --json: exit code %d, stderr %q", code, stderr)
	}
	if !sameAnswerWithoutFreshness(t, stdout, aliasOut) {
		t.Errorf("the alias path and the English path print different things")
	}
	bareOut, stderr, code := runMain("tributos", "--json")
	if code != 0 {
		t.Fatalf("tributos --json: exit code %d, stderr %q", code, stderr)
	}
	if !sameAnswerWithoutFreshness(t, stdout, bareOut) {
		t.Errorf("the bare row and the calendar path print different things")
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID  string `json:"id"`
			Tax string `json:"tax"`
			To  string `json:"to"`
		} `json:"data"`
		Meta struct {
			Source string `json:"source"`
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" {
		t.Errorf("schema_version %q, want 1", envelope.SchemaVersion)
	}
	if len(envelope.Data) != 13 {
		t.Errorf("data holds %d periods, want the 13 of the capture", len(envelope.Data))
	}
	if envelope.Data[0].ID != "tributos-padron-de-vados-2026" {
		t.Errorf("the first period is %q", envelope.Data[0].ID)
	}
	if envelope.Data[0].To != "2026-04-30" {
		t.Errorf("the vados period ends %q, want 2026-04-30 as the page publishes it", envelope.Data[0].To)
	}
	if envelope.Meta.Source != "SRC-TRIB" {
		t.Errorf("meta source %q, want SRC-TRIB", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.Notice, "no computa vencimientos") {
		t.Errorf("the notice does not carry the no-computation rule: %q", envelope.Meta.Notice)
	}
}

// TestTaxesCalendarYearEndToEnd: --year stamps the published day and month
// with the year asked, and the identifier follows it (S5).
func TestTaxesCalendarYearEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_TRIBUTOS", taxesFixtureServer(t).URL)
	stdout, stderr, code := runMain("taxes", "calendar", "--year", "2029", "--json")
	if code != 0 {
		t.Fatalf("taxes calendar --year 2029 --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			ID   string `json:"id"`
			From string `json:"from"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.Data[0].From != "2029-03-01" {
		t.Errorf("the vados period starts %q, want 2029-03-01 (published month and day, requested year)", envelope.Data[0].From)
	}
	if envelope.Data[0].ID != "tributos-padron-de-vados-2029" {
		t.Errorf("the identifier %q does not carry the requested year", envelope.Data[0].ID)
	}
}

// TestTaxesCalendarImplausibleYearIsUsage: --year 3000 is a usage error
// (§6.3, exit 2), never a served list (S5, S6).
func TestTaxesCalendarImplausibleYearIsUsage(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_TRIBUTOS", taxesFixtureServer(t).URL)
	stdout, _, code := runMain("taxes", "calendar", "--year", "3000", "--json")
	if code != 2 {
		t.Fatalf("--year 3000: exit code %d, want 2 (usage); stdout %s", code, stdout)
	}
	var e struct {
		Error struct {
			Type string `json:"type"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &e); err != nil {
		t.Fatalf("stdout is not an error envelope: %v\n%s", err, stdout)
	}
	if e.Error.Type != "usage" {
		t.Errorf("error type %q, want usage", e.Error.Type)
	}
}

// TestTaxesCalendarLimitEndToEnd: --limit caps the answer (§5.2).
func TestTaxesCalendarLimitEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_TRIBUTOS", taxesFixtureServer(t).URL)
	stdout, stderr, code := runMain("taxes", "calendar", "--limit", "2", "--json")
	if code != 0 {
		t.Fatalf("taxes calendar --limit 2 --json: exit code %d, stderr %q", code, stderr)
	}
	if n := countEnvelopeItems(t, stdout); n != 2 {
		t.Errorf("--limit 2 returned %d items, want 2", n)
	}
}

// TestTaxesErrorsEndToEnd: the exit codes of §6.3 through the binary:
// --offline with no persistent cache is usage (2), --json with --jsonl is
// usage (2), a source that no longer has the table is source_changed (7),
// and a source that answers 500 is upstream_unavailable (5).
func TestTaxesErrorsEndToEnd(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		args   []string
		code   int
		typ    string
	}{
		{"offline", 200, "irrelevant (offline never sends)", []string{"taxes", "calendar", "--offline", "--json"}, 2, "usage"},
		{"json and jsonl", 200, "irrelevant (flag conflict first)", []string{"taxes", "calendar", "--json", "--jsonl"}, 2, "usage"},
		{"source changed", 200, "<html><body><p>Otra cosa</p></body></html>", []string{"taxes", "calendar", "--json"}, 7, "source_changed"},
		{"upstream down", 500, "boom", []string{"taxes", "calendar", "--json"}, 5, "upstream_unavailable"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(c.status)
				_, _ = w.Write([]byte(c.body))
			}))
			t.Cleanup(srv.Close)
			t.Setenv("ALICANTE_BASE_URL_TRIBUTOS", srv.URL)
			stdout, stderr, code := runMain(c.args...)
			if code != c.code {
				t.Fatalf("alicante %v: exit code %d (stderr %q), want %d", c.args, code, stderr, c.code)
			}
			var e struct {
				Error struct {
					Type    string `json:"type"`
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.Unmarshal([]byte(stdout), &e); err != nil {
				t.Fatalf("alicante %v: stdout is not an error envelope: %v\n%s", c.args, err, stdout)
			}
			if e.Error.Type != c.typ {
				t.Errorf("alicante %v: error type %q, want %q", c.args, e.Error.Type, c.typ)
			}
			if c.typ == "source_changed" && !strings.Contains(e.Error.Message, "issues/new") {
				t.Errorf("the message does not carry the pre-filled issue link: %q", e.Error.Message)
			}
		})
	}
}

// TestTaxesCalendarTextModeEndToEnd: the readable render through the binary
// names the tributos and the dates as the page publishes them, and stdout
// carries only the result.
func TestTaxesCalendarTextModeEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_TRIBUTOS", taxesFixtureServer(t).URL)
	stdout, stderr, code := runMain("tributos", "calendario")
	if code != 0 {
		t.Fatalf("tributos calendario: exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "Calendario del contribuyente") {
		t.Errorf("the header is missing: %q", firstLine(stdout))
	}
	if !strings.Contains(stdout, "Padrón de Vados") {
		t.Errorf("the vados row is missing: %q", firstLine(stdout))
	}
	if !strings.Contains(stdout, "del 2026-03-01 al 2026-04-30") {
		t.Errorf("the published window is missing: %q", firstLine(stdout))
	}
	if strings.Contains(stdout, "error") {
		t.Errorf("stdout carries a diagnostic: %q", firstLine(stdout))
	}
}

// firstLine is the trimmed first line of a text, for the failure messages.
func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}

// sameAnswerWithoutFreshness compares two JSON answers ignoring the freshness
// stamps, at every object level (the envelope meta and each data item, which
// carries its own retrieved_at; JD-A-005). Two invocations are two readings:
// they can land on different seconds, and the alias question is whether they
// answer the same thing, not whether they were read at the same instant (the
// budget end-to-end test does the same). Everything else — data and meta — is
// compared unchanged.
func sameAnswerWithoutFreshness(t *testing.T, a, b string) bool {
	t.Helper()
	normalise := func(in string) string {
		var doc any
		if err := json.Unmarshal([]byte(in), &doc); err != nil {
			t.Fatalf("the answer is not JSON: %v", err)
		}
		var strip func(any)
		strip = func(v any) {
			switch x := v.(type) {
			case map[string]any:
				delete(x, "retrieved_at")
				delete(x, "age_seconds")
				for _, child := range x {
					strip(child)
				}
			case []any:
				for _, child := range x {
					strip(child)
				}
			}
		}
		strip(doc)
		out, err := json.Marshal(doc)
		if err != nil {
			t.Fatalf("re-encoding the answer: %v", err)
		}
		return string(out)
	}
	return normalise(a) == normalise(b)
}
