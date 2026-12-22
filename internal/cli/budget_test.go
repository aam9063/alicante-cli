package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// budgetFixtureServer serves the committed captures of the portal of open
// government over 127.0.0.1, the only host a test may touch (ARRANQUE §10):
// the budget listing, the 2025 exercise page, its two chapter-summary PDFs
// and the credit-modifications listing, each under its canonical path.
func budgetFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	pages := map[string]struct {
		body []byte
		typ  string
	}{
		"partidas-presupuestarias":                       {readBudgetCapture(t, "presupuestos.html"), "text/html; charset=utf-8"},
		"modificaciones-presupuestarias":                 {readBudgetCapture(t, "modificaciones.html"), "text/html; charset=utf-8"},
		"presupuesto-general-ayuntamiento-alicante-2025": {readBudgetCapture(t, "presupuesto-2025.html"), "text/html; charset=utf-8"},
		"01-ingresos-resumen-capitulos_0.pdf":            {readBudgetCapture(t, "ingresos-resumen-capitulos-2025.pdf"), "application/pdf"},
		"03-gastos-resumen-capitulos.pdf":                {readBudgetCapture(t, "gastos-resumen-capitulos-2025.pdf"), "application/pdf"},
		"alicante-ejercicio-2026":                        {readBudgetCapture(t, "presupuesto-2026.html"), "text/html; charset=utf-8"},
		"2022-ejercicio-2023":                            {readBudgetCapture(t, "presupuesto-2023.html"), "text/html; charset=utf-8"},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for suffix, page := range pages {
			if strings.HasSuffix(r.URL.Path, suffix) {
				w.Header().Set("Content-Type", page.typ)
				_, _ = w.Write(page.body)
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// readBudgetCapture reads one committed capture of the source.
func readBudgetCapture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "transparencia", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// sampleBudget builds the deterministic answer the goldens pin: the first
// documents of the 2025 capture with a fixed freshness, so the goldens never
// depend on the clock or the network. The render only has to pin the shape,
// so the sample carries two exercise documents (one with amounts, one
// liquidation) and one modification.
func sampleBudget() app.BudgetResult {
	ret := time.Date(2026, 12, 12, 9, 34, 51, 0, time.UTC)
	total := "347.291.019,24"
	eur := "EUR"
	approved := ptr("2025-04-08")
	published := ptr("2025-04-09")
	bop := ptr("2025-11-20")
	items := []app.BudgetItem{
		{
			ID:   "budget-2025-presupuesto-general-del-ayuntamiento-de-alicante-2025-ingresos-resumen-por-capitulos",
			Kind: app.KindPresupuesto, Year: 2025,
			Organism:   "Presupuesto General del Ayuntamiento de Alicante 2025",
			Title:      "Ingresos resumen por capítulos",
			URL:        "https://www.alicante.es/sites/default/files/documentos/202504/01-ingresos-resumen-capitulos_0.pdf",
			ApprovedOn: approved, PublishedOn: published,
			Currency: &eur,
			Chapters: []app.BudgetChapter{
				{Budget: "ingresos", Chapter: 1, Name: "IMPUESTOS DIRECTOS.", Amount: "133.176.863,60"},
				{Budget: "ingresos", Chapter: 2, Name: "IMPUESTOS INDIRECTOS.", Amount: "17.098.576,80"},
			},
			Total: &total,
		},
		{
			ID:   "budget-2025-presupuesto-general-del-ayuntamiento-de-alicante-2025-liquidacion-ejercicio-anterior",
			Kind: app.KindLiquidacion, Year: 2025,
			Organism:   "Presupuesto General del Ayuntamiento de Alicante 2025",
			Title:      "Liquidación ejercicio anterior",
			URL:        "https://www.alicante.es/sites/default/files/documentos/202504/06-liquidacion-ejercicio-anterior_0.pdf",
			ApprovedOn: approved, PublishedOn: published,
		},
		{
			ID:   "budget-2025-modificacion-quinto-expediente-de-modificacion-de-creditos-de-2025-exposicion-publica",
			Kind: app.KindModificacion, Year: 2025,
			Title: "Quinto expediente de modificación de créditos de 2025 (Exposición Pública)",
			URL:   "https://www.alicante.es/es/contenidos/exposicion-publica-quinto-expediente-modificacion-creditos-dentro-del-presupuesto-del",
		},
		{
			ID:   "budget-2025-modificacion-publicacion-bop-20-11-2025-aprobacion-inicial",
			Kind: app.KindModificacion, Year: 2025,
			Title:       "Publicación BOP 20/11/2025 (Aprobación Inicial)",
			URL:         "https://www.alicante.es/sites/default/files/documentos/202602/bop-20-11-2025.pdf",
			PublishedOn: bop,
		},
		{
			ID:   "budget-2025-agencia-local-de-desarrollo-economico-y-social-2025-ingresos-resumen-capitulos",
			Kind: app.KindPresupuesto, Year: 2025,
			Organism: "Agencia Local de Desarrollo Económico y Social 2025",
			Title:    "Ingresos. Resumen capítulos",
			URL:      "https://www.alicante.es/sites/default/files/documentos/202504/01-ingresos-resumen-capitulos-2025.pdf",
		},
	}
	notice := "El comando sirve la documentación del ejercicio y las modificaciones de crédito tal como las publica el portal, cada una con su enlace. Los importes por capítulo son los que publican los PDF «resumen por capítulos» del presupuesto municipal, con el total que la fuente publica. No se calcula nada: ni desviaciones, ni porcentajes de ejecución."
	meta := output.Meta{
		Source:      "SRC-TRANSP",
		SourceURL:   "https://www.alicante.es/es/gobierno-abierto",
		RetrievedAt: ret.Format(time.RFC3339),
		PublishedAt: ptr("2026-02-02T00:00:00+01:00"),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 12, 9, 40, 51, 0, time.UTC))
	return app.BudgetResult{Year: 2025, Items: items, Meta: meta}
}

// TestGoldenBudgetText pins the readable render of the budget.
func TestGoldenBudgetText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBudgetText(&buf, sampleBudget()); err != nil {
		t.Fatalf("renderBudgetText: %v", err)
	}
	checkGolden(t, "budget.txt", buf.String())
}

// TestGoldenBudgetJSON pins the §6.1 envelope of the budget.
func TestGoldenBudgetJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBudgetEnvelope(&buf, sampleBudget()); err != nil {
		t.Fatalf("renderBudgetEnvelope: %v", err)
	}
	checkGolden(t, "budget.json", buf.String())
}

// TestGoldenBudgetJSONL pins one envelope per line.
func TestGoldenBudgetJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBudgetJSONL(&buf, sampleBudget()); err != nil {
		t.Fatalf("renderBudgetJSONL: %v", err)
	}
	checkGolden(t, "budget.jsonl", buf.String())
}

// TestGoldenBudgetEmptyText pins the readable render of an exercise the
// portal does not publish: an empty list is a success with its meta (S5).
func TestGoldenBudgetEmptyText(t *testing.T) {
	res := sampleBudget()
	res.Items = nil
	res.Year = 2027
	var buf bytes.Buffer
	if err := renderBudgetText(&buf, res); err != nil {
		t.Fatalf("renderBudgetText: %v", err)
	}
	checkGolden(t, "budget-empty.txt", buf.String())
}

// TestBudgetValidatesAgainstItsSchema: every data item the renders write
// validates against schemas/budget_item.json (P-09), with and without the
// fields a document does not publish.
func TestBudgetValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "budget_item.json"))
	if err != nil {
		t.Fatalf("reading schemas/budget_item.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/budget_item.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/budget_item.json", doc)
	sch, err := compiler.Compile("schemas/budget_item.json")
	if err != nil {
		t.Fatalf("compiling schemas/budget_item.json: %v", err)
	}
	for _, res := range []app.BudgetResult{sampleBudget(), func() app.BudgetResult {
		r := sampleBudget()
		r.Items = nil
		return r
	}()} {
		var buf bytes.Buffer
		if err := renderBudgetEnvelope(&buf, res); err != nil {
			t.Fatalf("renderBudgetEnvelope: %v", err)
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
				t.Errorf("data item %d does not validate against schemas/budget_item.json: %v", i, err)
			}
		}
	}
}

// budgetEnginePresent reports whether this machine has the pdftotext
// binary, the way the sibling sources detect the engine for their pinned
// volumes (internal/source/pleno, internal/source/boe): with it the chapter
// amounts of the captures pair and pin; without it the answer degrades and
// the degraded path asserts instead of failing.
func budgetEnginePresent(t *testing.T) bool {
	t.Helper()
	_, err := exec.LookPath("pdftotext")
	return err == nil
}

// budgetDegradedNotice is the sentence the meta notice carries when the
// chapter amounts could not be read on this machine; the cli asserts the
// same fragment the use case builds.
const budgetDegradedNotice = "No se han podido leer todos los importes por capítulo"

// TestBudgetEndToEnd: `alicante budget --json` and the alias path
// `presupuesto --json` against the captures served on loopback return the
// §6.1 envelope with the documents normalized, and the two paths print the
// same thing (S1). Without the PDF engine, the documents still serve with
// exit 0 and the notice names the unreadable amounts (the degradation rule:
// one part that cannot be read does not sink the answer).
func TestBudgetEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_TRANSPARENCIA", budgetFixtureServer(t).URL)
	stdout, stderr, code := runMain("budget", "--year", "2025", "--json")
	if code != 0 {
		t.Fatalf("budget --year 2025 --json: exit code %d, stderr %q", code, stderr)
	}
	aliasOut, stderr, code := runMain("presupuesto", "--year", "2025", "--json")
	if code != 0 {
		t.Fatalf("presupuesto --year 2025 --json: exit code %d, stderr %q", code, stderr)
	}
	if !sameEnvelope(stdout, aliasOut) {
		t.Errorf("the alias path and the English path print different things")
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID    string `json:"id"`
			Kind  string `json:"kind"`
			Year  int    `json:"year"`
			Title string `json:"title"`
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
	if len(envelope.Data) != 47 {
		t.Errorf("data holds %d documents, want the 47 of the captures (37 del ejercicio + 10 de modificaciones)", len(envelope.Data))
	}
	if envelope.Data[0].ID != "budget-2025-presupuesto-general-del-ayuntamiento-de-alicante-2025-ingresos-resumen-por-capitulos" {
		t.Errorf("the first document is %q", envelope.Data[0].ID)
	}
	if envelope.Data[0].Kind != "presupuesto" {
		t.Errorf("the first document kind is %q", envelope.Data[0].Kind)
	}
	if envelope.Meta.Source != "SRC-TRANSP" {
		t.Errorf("meta source %q, want SRC-TRANSP", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.Notice, "No se calcula nada") {
		t.Errorf("the notice does not carry the no-computation rule: %q", envelope.Meta.Notice)
	}
	if !budgetEnginePresent(t) {
		// Degraded path: exit 0 (checked above), the documents of the
		// exercise serve, and the notice says the chapter amounts could not
		// be read and why — never source_changed for a missing tool.
		if !strings.Contains(envelope.Meta.Notice, budgetDegradedNotice) {
			t.Errorf("the degraded notice is missing: %q", envelope.Meta.Notice)
		}
		if !strings.Contains(envelope.Meta.Notice, "motor de extracción local") {
			t.Errorf("the degraded notice does not say why: %q", envelope.Meta.Notice)
		}
		return
	}
}

// sameEnvelope compares two §6.1 envelopes modulo the freshness stamps: two
// runs fetch at different seconds, so retrieved_at and age_seconds differ by
// design and must not mask an otherwise identical answer.
func sameEnvelope(a, b string) bool {
	strip := func(s string) string {
		var e map[string]json.RawMessage
		if err := json.Unmarshal([]byte(s), &e); err != nil {
			return s
		}
		var meta map[string]json.RawMessage
		if err := json.Unmarshal(e["meta"], &meta); err != nil {
			return s
		}
		delete(meta, "retrieved_at")
		delete(meta, "age_seconds")
		out, _ := json.Marshal(meta)
		e["meta"], _ = json.Marshal(out)
		// Delete and re-encode only the meta: the data items stay verbatim.
		result, err := json.Marshal(e)
		if err != nil {
			return s
		}
		return string(result)
	}
	return strip(a) == strip(b)
}

// TestBudgetEndToEndChapters: the amounts of the municipal summaries are the
// ones the PDFs publish, verbatim, with the published total (S5, S6).
// Without the PDF engine the summaries stay links without amounts, the
// documents still serve with exit 0, and the notice names the unreadable
// amounts.
func TestBudgetEndToEndChapters(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_TRANSPARENCIA", budgetFixtureServer(t).URL)
	degraded := !budgetEnginePresent(t)
	stdout, stderr, code := runMain("budget", "--year", "2025", "--json")
	if code != 0 {
		t.Fatalf("budget --year 2025 --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Title    string `json:"title"`
			Currency string `json:"currency"`
			Chapters []struct {
				Budget  string `json:"budget"`
				Chapter int    `json:"chapter"`
				Name    string `json:"name"`
				Amount  string `json:"amount"`
			} `json:"chapters"`
			Total      string `json:"total"`
			Year       int    `json:"year"`
			ApprovedOn string `json:"approved_on"`
		} `json:"data"`
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if degraded {
		// Degraded path: the documents of the exercise serve (the first one
		// is the ingresos summary, with the dates the page publishes), the
		// summaries carry no amounts the engine did not read, and the notice
		// says why.
		first := envelope.Data[0]
		if first.Title != "Ingresos resumen por capítulos" || first.ApprovedOn != "2025-04-08" {
			t.Errorf("the first document is %+v", first)
		}
		if first.Currency != "" || first.Chapters != nil || first.Total != "" {
			t.Errorf("the degraded answer carries amounts it did not read: %+v", first)
		}
		for _, d := range envelope.Data {
			if d.Currency != "" || d.Chapters != nil || d.Total != "" {
				t.Errorf("document %q carries amounts the engine did not read", d.Title)
			}
		}
		if !strings.Contains(envelope.Meta.Notice, budgetDegradedNotice) {
			t.Errorf("the degraded notice is missing: %q", envelope.Meta.Notice)
		}
		return
	}
	// A pdftotext variant that lays the captured table out differently
	// cannot pin the volume; it degrades honestly instead, the way the
	// sibling sources skip their reference volumes.
	if strings.Contains(envelope.Meta.Notice, "no se han podido leer") {
		t.Skipf("the local pdftotext lays the captured table out differently and the amounts degrade: the volume cannot be pinned on this machine")
	}
	var ingresos, gastos int
	for _, d := range envelope.Data {
		if d.Currency == "" {
			continue
		}
		if d.Currency != "EUR" {
			t.Errorf("document %q carries currency %q", d.Title, d.Currency)
		}
		switch d.Chapters[0].Budget {
		case "ingresos":
			ingresos = len(d.Chapters)
			if d.Total != "347.291.019,24" {
				t.Errorf("ingresos total %q, want the published total", d.Total)
			}
		case "gastos":
			gastos = len(d.Chapters)
			if d.Total != "347.291.019,24" {
				t.Errorf("gastos total %q, want the published total", d.Total)
			}
		}
		if d.ApprovedOn != "2025-04-08" {
			t.Errorf("document %q approved_on %q, want the date the page publishes", d.Title, d.ApprovedOn)
		}
	}
	if ingresos != 8 || gastos != 9 {
		t.Errorf("chapters: ingresos %d, gastos %d, want 8 and 9 as the PDFs publish them", ingresos, gastos)
	}
}

// TestBudgetUnpublishedYearEndToEnd: --year 2027, which the portal does not
// publish, is an empty list with its meta and exit 0 (S5), never an error.
func TestBudgetUnpublishedYearEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_TRANSPARENCIA", budgetFixtureServer(t).URL)
	stdout, stderr, code := runMain("budget", "--year", "2027", "--json")
	if code != 0 {
		t.Fatalf("budget --year 2027 --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
		Meta struct {
			Source string `json:"source"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 0 {
		t.Errorf("the answer carries %d documents, want none", len(envelope.Data))
	}
	if envelope.Meta.Source != "SRC-TRANSP" {
		t.Errorf("meta source %q, want SRC-TRANSP", envelope.Meta.Source)
	}
}

// TestBudgetErrorsEndToEnd: the exit codes of §6.3 through the binary:
// --offline with no persistent cache is usage (2), --json with --jsonl is
// usage (2), a source of another shape is source_changed (7), a source that
// answers 500 is upstream_unavailable (5), and an implausible year is usage.
func TestBudgetErrorsEndToEnd(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		args   []string
		code   int
		typ    string
	}{
		{"offline", 200, "irrelevant (offline never sends)", []string{"budget", "--year", "2025", "--offline", "--json"}, 2, "usage"},
		{"json and jsonl", 200, "irrelevant (flag conflict first)", []string{"budget", "--year", "2025", "--json", "--jsonl"}, 2, "usage"},
		{"implausible year", 200, "irrelevant (flag check first)", []string{"budget", "--year", "3000", "--json"}, 2, "usage"},
		{"negative limit", 200, "irrelevant (flag check first)", []string{"budget", "--year", "2025", "--limit", "-1", "--json"}, 2, "usage"},
		{"source changed", 200, "<html><body><p>Otra cosa</p></body></html>", []string{"budget", "--year", "2025", "--json"}, 7, "source_changed"},
		{"upstream down", 500, "boom", []string{"budget", "--year", "2025", "--json"}, 5, "upstream_unavailable"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(c.status)
				_, _ = w.Write([]byte(c.body))
			}))
			t.Cleanup(srv.Close)
			t.Setenv("ALICANTE_BASE_URL_TRANSPARENCIA", srv.URL)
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

// TestBudgetLimitEndToEnd: --limit caps the answer (§5.2).
func TestBudgetLimitEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_TRANSPARENCIA", budgetFixtureServer(t).URL)
	stdout, stderr, code := runMain("budget", "--year", "2025", "--limit", "5", "--json")
	if code != 0 {
		t.Fatalf("budget --year 2025 --limit 5 --json: exit code %d, stderr %q", code, stderr)
	}
	if n := countEnvelopeItems(t, stdout); n != 5 {
		t.Errorf("--limit 5 returned %d items, want 5", n)
	}
}

// TestBudgetProrrogaEndToEnd: 2023 serves its decree and says in the text that
// it is a prórroga; without --year, 2026 answers with a null approval date and
// the reason in the notice (TRIB-03, S4).
func TestBudgetProrrogaEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_TRANSPARENCIA", budgetFixtureServer(t).URL)
	stdout, stderr, code := runMain("presupuesto", "--year", "2023")
	if code != 0 {
		t.Fatalf("presupuesto --year 2023: exit code %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"como prórroga del presupuesto anterior", "Decreto de prórroga del Presupuesto Gral de 2022 para el ejercicio 2023"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the text does not say %q: %q", want, stdout)
		}
	}
	stdout, stderr, code = runMain("presupuesto", "--json")
	if code != 0 {
		t.Fatalf("presupuesto --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Year       int     `json:"year"`
			ApprovedOn *string `json:"approved_on"`
		} `json:"data"`
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) < 5 || envelope.Data[0].Year != 2026 || envelope.Data[0].ApprovedOn != nil {
		t.Errorf("data = %+v, want the documents of 2026 without approval date", envelope.Data)
	}
	if !strings.Contains(envelope.Meta.Notice, "no da una fecha de aprobación definitiva") {
		t.Errorf("notice = %q, want it to say why the date is missing", envelope.Meta.Notice)
	}
}

// TestBudgetTextModeEndToEnd: the readable render through the binary names
// the documents as the pages publish them, and stdout carries only the
// result. Without the PDF engine the documents still list, with no amount
// line the render never invented.
func TestBudgetTextModeEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_TRANSPARENCIA", budgetFixtureServer(t).URL)
	stdout, stderr, code := runMain("presupuesto", "--year", "2025")
	if code != 0 {
		t.Fatalf("presupuesto --year 2025: exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "Presupuesto municipal · ejercicio 2025") {
		t.Errorf("the header is missing: %q", firstLine(stdout))
	}
	if !strings.Contains(stdout, "Ingresos resumen por capítulos") {
		t.Errorf("the summary document is missing: %q", firstLine(stdout))
	}
	if !budgetEnginePresent(t) {
		if strings.Contains(stdout, "Capítulo 1 ") || strings.Contains(stdout, "Total publicado por la fuente") {
			t.Errorf("the degraded render carries amounts the engine could not read")
		}
		if !strings.Contains(stdout, budgetDegradedNotice) {
			t.Errorf("the degraded render does not say why the amounts are missing")
		}
		if strings.Contains(stdout, "error") {
			t.Errorf("stdout carries a diagnostic: %q", firstLine(stdout))
		}
		return
	}
	if !strings.Contains(stdout, "Capítulo 1 IMPUESTOS DIRECTOS. — 133.176.863,60 EUR") {
		t.Errorf("the published chapter amount is missing")
	}
	if !strings.Contains(stdout, "Total publicado por la fuente: 347.291.019,24 EUR") {
		t.Errorf("the published total is missing")
	}
	if strings.Contains(stdout, "error") {
		t.Errorf("stdout carries a diagnostic: %q", firstLine(stdout))
	}
}
