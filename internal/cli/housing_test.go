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

// housingSampleStamp is the retrieved_at the goldens pin, five minutes
// before the golden clock, so the age of the meta is five minutes
// (P-08).
const housingSampleStamp = "2026-12-14T12:00:00+01:00"

// housingFixtureServer serves the three committed captures of VIV-01
// plus the four census sheets of VIV-02 the way the portal serves them;
// the host is 127.0.0.1, the only host a test may touch (ARRANQUE §10).
func housingFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(dir, name string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", dir, name))
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", name, err)
		}
		return body
	}
	// The alta sheet lives once: testdata/censo/inscripcion.html is the
	// capture VIV-02 unified with the copy VIV-01 used to keep in
	// testdata/vivienda (JD-A-004); every fixture reads one file.
	programmes := read("vivienda", "alquiler-viviendas-sociales.html")
	census := read("censo", "inscripcion.html")
	bases := read("vivienda", "bases-censo-demandantes-vivienda.pdf")
	mux := http.NewServeMux()
	mux.HandleFunc("/es/contenidos/alquiler-viviendas-sociales", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(programmes)
	})
	mux.HandleFunc("/es/tramites/inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(census)
	})
	mux.HandleFunc("/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(bases)
	})
	for path, name := range map[string]string{
		"/es/tramites/renovacion-inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato": "renovacion.html",
		"/es/tramites/modificacion-datos-inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del":   "modificacion.html",
		"/es/tramites/baja-persona-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal": "baja-persona.html",
		"/es/tramites/baja-toda-unidad-convivencial-censo-demandantes-viviendas-publicas-arrendamiento-del":    "baja-unidad.html",
	} {
		body := read("censo", name)
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(body)
		})
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// housingSampleMeta is the meta of the golden answers, fixed.
func housingSampleMeta(notice, sourceURL string, now time.Time) output.Meta {
	published := "2026-09-24T10:00:17+02:00"
	return output.Meta{
		Source:      "SRC-PMVA",
		SourceURL:   sourceURL,
		RetrievedAt: housingSampleStamp,
		PublishedAt: &published,
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(now)
}

// housingSampleProgram is the first programme of the capture, the same
// published lines the app-level tests pin; the golden sample is
// deterministic, so it never depends on the engine that reads the bases
// PDF (the places pattern: the golden pins the render).
func housingSampleProgram() app.HousingProgram {
	return app.HousingProgram{
		ID:          "programa-municipal-de-arrendamiento-general",
		Source:      "SRC-PMVA",
		SourceURL:   "https://www.alicante.es/es/contenidos/alquiler-viviendas-sociales",
		RetrievedAt: housingSampleStamp,
		Name:        "Programa Municipal de Arrendamiento General",
		Owner:       "PMVA",
		Requirements: []app.HousingRequirementGroup{
			{
				Citation: app.HousingCitation{
					Origin:   "pagina_programas",
					Citation: "Página «Alquiler de viviendas sociales» del Ayuntamiento, apartado «Programa Municipal de Arrendamiento General»",
					URL:      "https://www.alicante.es/es/contenidos/alquiler-viviendas-sociales",
				},
				Lines: []string{
					"Este programa está dirigido a cubrir la necesidad de alojamiento de la ciudadanía en general.",
					"Los ingresos de la unidad convivencial, que se encuentren en el Barrio de San Blas, deben tener ingresos inferiores o iguales a 2,5 veces IPREM.",
					"Acreditar la disposición actual de una fuente de ingresos regular, estable y suficiente para hacer frente a los pagos de alquiler.",
				},
			},
		},
		HowToRegister: app.HousingRegistration{
			Notice: "La inscripción se presenta en los canales que la página publica: este comando no presenta nada. La presentación electrónica se hace en la Sede del Ayuntamiento con identificación; la tramitación es del Patronato (pmvalicante.org), donde prestan asistencia personalizada.",
			Electronic: []app.HousingLink{
				{
					Label: "Solicitud inscripción",
					URL:   "https://www.alicante.es/es/tramites/inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal",
				},
			},
			InPerson: []string{
				"Para realizar el trámite de forma presencial en las Oficinas de Atención Ciudadana (OAC) se debe solicitar cita previa: citaprevia.alicante.es.",
			},
		},
	}
}

// housingSampleRequirements is the cited answer of the emancipación
// programme: the published lines the app-level tests pin, one group per
// document and citation.
func housingSampleRequirements() app.HousingRequirementsAnswer {
	return app.HousingRequirementsAnswer{
		ID:          "programa-municipal-de-emancipacion-para-jovenes-casco-antiguo",
		Programme:   "Programa Municipal de Emancipación para Jóvenes (Casco Antiguo)",
		Source:      "SRC-PMVA",
		SourceURL:   "https://www.alicante.es/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf",
		RetrievedAt: housingSampleStamp,
		Owner:       "PMVA",
		Requirements: []app.HousingRequirementGroup{
			{
				Citation: app.HousingCitation{
					Origin:   "pagina_programas",
					Citation: "Página «Alquiler de viviendas sociales» del Ayuntamiento, apartado «Programa Municipal de Emancipación para Jóvenes (Casco Antiguo)»",
					URL:      "https://www.alicante.es/es/contenidos/alquiler-viviendas-sociales",
				},
				Lines: []string{
					"La unidad de convivencia debe estar compuesta por una o dos personas, que mantengan una unión estable de pareja o matrimonio, cuya edad sea mayor de 18 y menor de 36 años a la fecha de presentación de la inscripción.",
					"Ingresos inferiores o iguales a 2,5 veces IPREM.",
				},
			},
			{
				Citation: app.HousingCitation{
					Origin:   "bases_generales",
					Citation: "Bases generales del censo del Patronato (Junta General de 6-8-2024), cláusula 9ª, requisitos comunes",
					URL:      "https://www.alicante.es/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf",
				},
				Lines: []string{
					"1. En todo caso será requisito necesario estar inscritas en el Registro de Demanda de Vivienda de la Comunitat Valenciana.",
					"2. Contar con el empadronamiento como residente en la ciudad de Alicante, al menos los dos años anteriores a la fecha de inscripción.",
				},
			},
			{
				Citation: app.HousingCitation{
					Origin:   "bases_generales",
					Citation: "Bases generales del censo del Patronato (Junta General de 6-8-2024), cláusula 9ª, apartado C («Programa Municipal de Emancipación para Jóvenes»)",
					URL:      "https://www.alicante.es/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf",
				},
				Lines: []string{
					"1. La unidad convivencial debe estar compuesta por una o dos personas, cuya edad esté comprendida entre los 18 y 35 años a la fecha de presentación de la inscripción.",
				},
			},
			{
				Citation: app.HousingCitation{
					Origin:   "bases_generales",
					Citation: "Bases generales del censo del Patronato (Junta General de 6-8-2024), cláusula 20ª («Vigencia y renovación de la inscripción»)",
					URL:      "https://www.alicante.es/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf",
				},
				Lines: []string{
					"1. La inscripción en el Censo de Demandantes tendrá un plazo de vigencia de dos años a contar desde la fecha de alta inscripción.",
				},
			},
		},
	}
}

// sampleHousingProgramsResult builds the deterministic answer of the
// listing the goldens pin, without depending on the engine that reads the
// bases PDF (the engine is pinned in internal/source/pmva and the mapping
// in internal/app).
func sampleHousingProgramsResult(t *testing.T) app.HousingProgramsResult {
	t.Helper()
	now := time.Date(2026, 12, 14, 12, 5, 0, 0, time.FixedZone("CET", 3600))
	return app.HousingProgramsResult{
		Programs: []app.HousingProgram{housingSampleProgram()},
		Meta:     housingSampleMeta(app.HousingProgramsNotice, "https://www.alicante.es/es/contenidos/alquiler-viviendas-sociales", now),
	}
}

// sampleHousingRequirementsResult builds the deterministic answer of the
// cited requirements the goldens pin.
func sampleHousingRequirementsResult(t *testing.T) app.HousingRequirementsResult {
	t.Helper()
	now := time.Date(2026, 12, 14, 12, 5, 0, 0, time.FixedZone("CET", 3600))
	return app.HousingRequirementsResult{
		Answer: housingSampleRequirements(),
		Meta:   housingSampleMeta(app.HousingRequirementsNotice, "https://www.alicante.es/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf", now),
	}
}

// TestGoldenHousingProgramsText pins the readable listing: header with
// the count, one block per programme with its cited requirements and its
// published handoff, and the footer with source, freshness and notice.
func TestGoldenHousingProgramsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingProgramsText(&buf, sampleHousingProgramsResult(t)); err != nil {
		t.Fatalf("renderHousingProgramsText: %v", err)
	}
	checkGolden(t, "housing-programs.txt", buf.String())
}

// TestGoldenHousingProgramsJSON pins the §6.1 envelope of the listing.
func TestGoldenHousingProgramsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingProgramsEnvelope(&buf, sampleHousingProgramsResult(t)); err != nil {
		t.Fatalf("renderHousingProgramsEnvelope: %v", err)
	}
	checkGolden(t, "housing-programs.json", buf.String())
}

// TestGoldenHousingProgramsJSONL pins the one-envelope-per-line render
// (CORE-01).
func TestGoldenHousingProgramsJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingProgramsJSONL(&buf, sampleHousingProgramsResult(t)); err != nil {
		t.Fatalf("renderHousingProgramsJSONL: %v", err)
	}
	checkGolden(t, "housing-programs.jsonl", buf.String())
}

// TestGoldenHousingRequirementsText pins the readable cited answer: the
// programme, every group with its citation and its verbatim lines, and
// the footer with source, freshness and notice.
func TestGoldenHousingRequirementsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingRequirementsText(&buf, sampleHousingRequirementsResult(t)); err != nil {
		t.Fatalf("renderHousingRequirementsText: %v", err)
	}
	checkGolden(t, "housing-requirements.txt", buf.String())
}

// TestGoldenHousingRequirementsJSON pins the §6.1 envelope of the cited
// answer.
func TestGoldenHousingRequirementsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingRequirementsEnvelope(&buf, sampleHousingRequirementsResult(t)); err != nil {
		t.Fatalf("renderHousingRequirementsEnvelope: %v", err)
	}
	checkGolden(t, "housing-requirements.json", buf.String())
}

// TestGoldenHousingRequirementsJSONL pins the one-envelope-per-line render
// of the cited answer.
func TestGoldenHousingRequirementsJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingRequirementsJSONL(&buf, sampleHousingRequirementsResult(t)); err != nil {
		t.Fatalf("renderHousingRequirementsJSONL: %v", err)
	}
	checkGolden(t, "housing-requirements.jsonl", buf.String())
}

// TestHousingValidatesAgainstItsSchema: every data item of the two
// answers validates against its own schema, the contract of the row (S6).
// The served item of `housing programs` validates against
// schemas/housing_program_cited.json, its own file: the entity contract
// schemas/housing_program.json of §4 was not touched by VIV-01.
func TestHousingValidatesAgainstItsSchema(t *testing.T) {
	compile := func(t *testing.T, name string) *jsonschema.Schema {
		t.Helper()
		file, err := os.ReadFile(filepath.Join("..", "..", "schemas", name))
		if err != nil {
			t.Fatalf("reading schemas/%s: %v", name, err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(file))
		if err != nil {
			t.Fatalf("parsing schemas/%s: %v", name, err)
		}
		compiler := jsonschema.NewCompiler()
		compiler.AssertFormat()
		compiler.AddResource("schemas/"+name, doc)
		sch, err := compiler.Compile("schemas/" + name)
		if err != nil {
			t.Fatalf("compiling schemas/%s: %v", name, err)
		}
		return sch
	}
	programs := compile(t, "housing_program_cited.json")
	requirements := compile(t, "housing_requirement.json")
	renderers := []struct {
		name     string
		render   func(*bytes.Buffer) error
		schema   *jsonschema.Schema
		single   bool
		validate func(raw json.RawMessage) ([]json.RawMessage, error)
	}{
		{
			name: "programs",
			render: func(buf *bytes.Buffer) error {
				return renderHousingProgramsEnvelope(buf, sampleHousingProgramsResult(t))
			},
		},
		{
			name: "requirements",
			render: func(buf *bytes.Buffer) error {
				return renderHousingRequirementsEnvelope(buf, sampleHousingRequirementsResult(t))
			},
		},
	}
	for _, r := range renderers {
		var buf bytes.Buffer
		if err := r.render(&buf); err != nil {
			t.Fatalf("%s render: %v", r.name, err)
		}
		var envelope struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
			t.Fatalf("%s: stdout is not an envelope: %v", r.name, err)
		}
		for i, raw := range envelope.Data {
			item, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("%s: parsing data item %d: %v", r.name, i, err)
			}
			sch := programs
			if r.name == "requirements" {
				sch = requirements
			}
			if err := sch.Validate(item); err != nil {
				t.Errorf("%s: data item %d does not validate against its schema: %v", r.name, i, err)
			}
		}
	}
}

// TestHousingHasABody: the row answers instead of the not-implemented
// hole, and the alias reaches the same body.
func TestHousingHasABody(t *testing.T) {
	for _, name := range []string{"housing", "vivienda"} {
		cmd := findByInvocation(New("0.1.0"), name)
		if cmd == nil {
			t.Fatalf("the %s command is not registered", name)
		}
		if cmd.Annotations[annotationNotImplemented] == "true" {
			t.Errorf("the %s row still carries the not-implemented annotation", name)
		}
		if cmd.RunE == nil {
			t.Errorf("the %s row has no body", name)
		}
	}
}

// TestHousingRefusesWhatItCannotAnswer pins the refusals of §5.2 with
// exit 2: the bare row, an unknown subcommand, a missing programme name,
// the exclusive JSON flags, a negative --limit and the filters a
// published-listing answer cannot apply.
func TestHousingRefusesWhatItCannotAnswer(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cases := []struct {
		name string
		args []string
	}{
		{"bare row", []string{"housing"}},
		{"bare alias", []string{"vivienda"}},
		{"unknown subcommand", []string{"housing", "estados"}},
		{"unknown alias path", []string{"vivienda", "estados"}},
		{"missing programme", []string{"housing", "requirements"}},
		{"missing programme on alias", []string{"vivienda", "requisitos"}},
		{"bad inscription date", []string{"housing", "census", "--inscription-date", "14-03-2025"}},
		{"bad inscription date on alias", []string{"vivienda", "censo", "--inscription-date", "2025-3-14"}},
		{"json with jsonl on census", []string{"housing", "census", "--json", "--jsonl"}},
		{"grep on the census", []string{"housing", "census", "--grep", "baja"}},
		{"limit on the census", []string{"housing", "census", "--limit", "1"}},
		{"json with jsonl", []string{"housing", "programs", "--json", "--jsonl"}},
		{"negative limit", []string{"housing", "programs", "--limit", "-1", "--json"}},
		{"grep on the listing", []string{"housing", "programs", "--grep", "jovenes"}},
		{"grep on the answer", []string{"housing", "requirements", "general", "--grep", "jovenes"}},
		{"limit on the answer", []string{"housing", "requirements", "general", "--limit", "1"}},
		{"json with jsonl on calls", []string{"housing", "calls", "--json", "--jsonl"}},
		{"grep on the calls", []string{"housing", "calls", "--grep", "bono"}},
		{"limit on the calls", []string{"housing", "calls", "--limit", "1"}},
		{"argument on the calls", []string{"housing", "calls", "abierto"}},
		{"argument on the calls alias", []string{"vivienda", "convocatorias", "abiertas"}},
		{"argument on the promotions", []string{"housing", "promotions", "porton"}},
		{"argument on the promotions alias", []string{"vivienda", "promociones", "porton"}},
		{"json with jsonl on promotions", []string{"housing", "promotions", "--json", "--jsonl"}},
		{"grep on the promotions", []string{"housing", "promotions", "--grep", "porton"}},
		{"limit on the promotions", []string{"housing", "promotions", "--limit", "1"}},
		{"since on the promotions", []string{"housing", "promotions", "--since", "2026-01-01"}},
		{"refresh on the promotions", []string{"housing", "promotions", "--refresh"}},
		{"offline on the promotions", []string{"housing", "promotions", "--offline"}},
		{"status with extra words on the promotions", []string{"housing", "promotions", "--status", "entregada hoy"}},
	}
	for _, tc := range cases {
		stdout, _, code := runMain(tc.args...)
		if code != 2 {
			t.Errorf("%s (alicante %v): exit %d, want 2 (stdout %q)", tc.name, tc.args, code, stdout)
		}
	}
}

// TestHousingServesTheAnswerOnBothPaths pins the equivalence of the
// English row and its Spanish alias, in text. The requirements answer
// reads the bases PDF, whose body the pure Go engine cannot decode: on a
// machine without pdftotext the answer degrades honestly — the page's
// requirements are served with their citation, the notice names the
// unreadable bases with the published link and no bases clause is cited
// — and the alias must carry the same honesty engine-independently (S8).
func TestHousingServesTheAnswerOnBothPaths(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_PMVA", housingFixtureServer(t).URL)
	for _, args := range [][]string{{"housing", "programs"}, {"vivienda", "programas"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit %d, stderr %q", args, code, stderr)
		}
		if !strings.Contains(stdout, "Programa Municipal de Arrendamiento General") {
			t.Errorf("alicante %v: stdout does not carry the published programmes", args)
		}
	}
	_, lookErr := exec.LookPath("pdftotext")
	rowOut, rowErr, _ := runMain("housing", "requirements", "emancipacion")
	routeOut, routeErr, code := runMain("vivienda", "requisitos", "emancipacion")
	if rowOut != routeOut || rowErr != routeErr {
		t.Errorf("the Spanish alias does not answer the same as the English row:\n--- row ---\n%s / %s\n--- alias ---\n%s / %s", rowOut, rowErr, routeOut, routeErr)
	}
	if code != 0 {
		t.Fatalf("alicante vivienda requisitos emancipacion: exit %d, stderr %q", code, routeErr)
	}
	if lookErr != nil {
		// Without pdftotext the answer serves the page's requirements and
		// says what it could not read; no bases clause is cited.
		if !strings.Contains(routeOut, "apartado «Programa Municipal de Emancipación") {
			t.Errorf("the degraded answer does not carry the page's cited apartado: %s", routeOut)
		}
		for _, want := range []string{
			"no se han podido leer en esta máquina",
			"https://www.alicante.es/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf",
			"Con la herramienta pdftotext instalada",
		} {
			if !strings.Contains(routeOut, want) {
				t.Errorf("the degraded answer's notice misses %q: %s", want, routeOut)
			}
		}
		if strings.Contains(routeOut, "cláusula 9ª") {
			t.Errorf("the degraded answer cites bases clauses it could not read: %s", routeOut)
		}
		return
	}
	if !strings.Contains(routeOut, "cláusula 9ª") {
		t.Errorf("the cited answer does not carry the bases clause citation: %s", routeOut)
	}
}

// TestHousingJSONEnvelopeCarriesTheContract: with --json the answer is
// the §6.1 envelope with the served item and its meta (P-05).
func TestHousingJSONEnvelopeCarriesTheContract(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_PMVA", housingFixtureServer(t).URL)
	stdout, stderr, code := runMain("housing", "programs", "--json")
	if code != 0 {
		t.Fatalf("housing programs --json: exit %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
		Meta struct {
			Source    string  `json:"source"`
			SourceURL string  `json:"source_url"`
			Notice    *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 3 {
		t.Fatalf("the envelope carries %d items, want 3", len(envelope.Data))
	}
	if envelope.Meta.Source != "SRC-PMVA" {
		t.Errorf("meta source = %q, want SRC-PMVA", envelope.Meta.Source)
	}
	if envelope.Meta.Notice == nil {
		t.Error("the envelope carries no notice")
	}
}

// TestHousingJSONLEnvelopeCarriesTheContract: with --jsonl one envelope
// per programme (CORE-01).
func TestHousingJSONLEnvelopeCarriesTheContract(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_PMVA", housingFixtureServer(t).URL)
	stdout, stderr, code := runMain("housing", "programs", "--jsonl")
	if code != 0 {
		t.Fatalf("housing programs --jsonl: exit %d, stderr %q", code, stderr)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) != 3 {
		t.Fatalf("the JSONL answer carries %d lines, want 3", len(lines))
	}
	var envelope output.Envelope
	if err := json.Unmarshal([]byte(lines[0]), &envelope); err != nil {
		t.Fatalf("the first line is not an envelope: %v", err)
	}
}

// TestHousingRequirementsDegradeIsInTheJSONNotice: with --json the
// degraded answer — the bases PDF this machine cannot read — is a §6.1
// envelope with the page's one cited item and the notice in meta.notice;
// when the bases ARE read, the clause citations are back in the item
// (engine-aware, like the capture tests of internal/source/pmva, S8).
func TestHousingRequirementsDegradeIsInTheJSONNotice(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_PMVA", housingFixtureServer(t).URL)
	stdout, stderr, code := runMain("housing", "requirements", "emancipacion", "--json")
	if code != 0 {
		t.Fatalf("housing requirements --json: exit %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
		Meta struct {
			Notice    *string `json:"notice"`
			SourceURL string  `json:"source_url"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("the envelope carries %d items, want 1", len(envelope.Data))
	}
	var item struct {
		SourceURL    string `json:"source_url"`
		Requirements []struct {
			Citation struct {
				Origin string `json:"origin"`
			} `json:"citation"`
		} `json:"requirements"`
	}
	if err := json.Unmarshal(envelope.Data[0], &item); err != nil {
		t.Fatalf("the item is not JSON: %v", err)
	}
	if envelope.Meta.Notice == nil {
		t.Fatal("the envelope carries no notice")
	}
	notice := *envelope.Meta.Notice
	_, lookErr := exec.LookPath("pdftotext")
	if lookErr != nil {
		// Degraded: the notice names the unreadable bases with the
		// published link and the item carries the page's citation only.
		for _, want := range []string{
			"no se han podido leer en esta máquina",
			"https://www.alicante.es/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf",
			"pdftotext",
		} {
			if !strings.Contains(notice, want) {
				t.Errorf("meta.notice misses %q: %s", want, notice)
			}
		}
		if got, want := item.SourceURL, "https://www.alicante.es/es/contenidos/alquiler-viviendas-sociales"; got != want {
			t.Errorf("degraded item source_url = %q, want the published page %q", got, want)
		}
		for _, group := range item.Requirements {
			if group.Citation.Origin != "pagina_programas" {
				t.Errorf("the degraded item cites %q, a document this machine could not read", group.Citation.Origin)
			}
		}
		return
	}
	var bases bool
	for _, group := range item.Requirements {
		if group.Citation.Origin == "bases_generales" {
			bases = true
		}
	}
	if !bases {
		t.Error("with pdftotext the item lost the bases citations")
	}
}

// TestHousingUnknownProgrammeIsHonest pins the honest answer for a
// programme the source does not publish (S2): not_found (exit 4) with the
// published names, in text and in --json, never a guess.
func TestHousingUnknownProgrammeIsHonest(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_PMVA", housingFixtureServer(t).URL)
	_, stderr, code := runMain("housing", "requirements", "universitario")
	if code != 4 {
		t.Fatalf("an unknown programme: exit %d, want 4; stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "Arrendamiento General") {
		t.Errorf("the honest answer does not name the published programmes: %q", stderr)
	}
	stdout, _, code := runMain("housing", "requirements", "universitario", "--json")
	if code != 4 {
		t.Fatalf("an unknown programme with --json: exit %d, want 4", code)
	}
	var envelope struct {
		Error struct {
			Type string `json:"type"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an error envelope: %v\n%s", err, stdout)
	}
	if envelope.Error.Type != "not_found" {
		t.Errorf("error type %q, want not_found", envelope.Error.Type)
	}
}

// TestHousingNeverAssertsEligibilityInItsOutput pins the hard rule of
// ARRANQUE §5.1 over the served output itself (S3, S4): no stdout of the
// row says «cumples», «no cumples», «tienes derecho» or an equivalent,
// on a machine with or without pdftotext — the degraded answer carries
// its notice on stdout too, so the rule holds without the tool (S8).
func TestHousingNeverAssertsEligibilityInItsOutput(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_PMVA", housingFixtureServer(t).URL)
	banned := []string{"cumples", "tienes derecho", "puedes optar", "te corresponde"}
	for _, args := range [][]string{
		{"housing", "programs"},
		{"housing", "requirements", "emancipacion"},
		{"housing", "programs", "--json"},
		{"housing", "requirements", "general", "--json"},
	} {
		stdout, _, code := runMain(args...)
		// The degraded answer — the bases PDF this machine cannot read —
		// also answers exit 0 with its notice on stdout, so the rule
		// holds without the tool on every machine (S8).
		if code != 0 {
			t.Fatalf("alicante %v: exit %d", args, code)
		}
		text := strings.ToLower(stdout)
		for _, phrase := range banned {
			if strings.Contains(text, phrase) {
				t.Errorf("alicante %v: stdout asserts eligibility: it carries %q", args, phrase)
			}
		}
	}
}

// housingSampleCensusStep is one step of the deterministic census sample
// the goldens pin: what the sheets of the capture publish, trimmed to the
// lines the golden needs (the golden pins the render, not the parser).
// housingSampleTramitadorURLs are the direct tramitador links the five
// census fichas publish in their field-tramite-enlace link: the sample
// carries them the way the parser hands them over, for the goldens.
var housingSampleTramitadorURLs = map[string]string{
	"alta":         "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV02&useClave=true",
	"renovacion":   "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV14&useClave=true",
	"modificacion": "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV03&useClave=true",
	"baja-persona": "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV04&useClave=true",
	"baja-unidad":  "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV05&useClave=true",
}

func housingSampleCensusStep(kind, title string, object, observations, documentation []string, bases *app.HousingLink, remind *app.HousingCensusReminder) app.HousingCensusStep {
	models := []app.HousingLink{
		{Label: "Modelo de «" + kind + "»", URL: "https://www.alicante.es/sites/default/files/documentos/202409/modelo-" + kind + ".pdf"},
	}
	return app.HousingCensusStep{
		Kind:          kind,
		Title:         title,
		Source:        "SRC-PMVA",
		SourceURL:     "https://www.alicante.es/es/tramites/ficha-" + kind,
		RetrievedAt:   housingSampleStamp,
		Object:        object,
		Observations:  observations,
		Documentation: documentation,
		Models:        models,
		Bases:         bases,
		Handoff: app.HousingCensusHandoff{
			Notice:                 app.HousingCensusHandoffNotice,
			IdentificationRequired: true,
			WithCertificate:        true,
			URL:                    housingSampleTramitadorURLs[kind],
			Place:                  []string{},
		},
		RenewalReminder: remind,
	}
}

// housingSampleCensusSteps is the deterministic census sample of the
// goldens: the five procedures of the capture, with the renovación step
// carrying the reminder computed over the published two-year rule for
// the date the sample person passed (2025-03-14 → 2027-03-14).
func housingSampleCensusSteps() []app.HousingCensusStep {
	altaBases := &app.HousingLink{Label: "Bases generales del censo de demandantes de vivienda", URL: "https://www.alicante.es/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf"}
	return []app.HousingCensusStep{
		housingSampleCensusStep("alta",
			"Inscripción en el censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante",
			[]string{
				"El objeto del presente trámite es:",
				"La Solicitud de Inscripción en el Censo de Demandantes de Vivienda Pública en Arrendamiento del Patronato Municipal de la Vivienda de Alicante.",
			},
			[]string{
				"Las inscripciones tendrán un periodo de vigencia de dos años a contar desde la fecha de alta de la inscripción, se podrá solicitar renovación de la inscripción dentro del plazo de vigencia. La no renovación, supondrá la baja de oficio del Censo.",
			},
			[]string{"Copia del DNI o NIE de la persona solicitante y/o representante de la unidad convivencial"},
			altaBases, nil),
		housingSampleCensusStep("renovacion",
			"Renovación de la inscripción en el Censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante",
			[]string{
				"El objeto del presente trámite es:",
				"La renovación de la inscripción en el Censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante.",
			},
			[]string{
				"Las inscripciones mantendrán su vigencia durante un plazo de dos años a contar desde la fecha de alta. La renovación deberá solicitarse dentro del periodo de vigencia. La falta de renovación determinará la baja de oficio en el Censo.",
			},
			[]string{}, nil,
			&app.HousingCensusReminder{
				Rule:            "Las inscripciones mantendrán su vigencia durante un plazo de dos años a contar desde la fecha de alta. La renovación deberá solicitarse dentro del periodo de vigencia. La falta de renovación determinará la baja de oficio en el Censo.",
				Citation:        "Ficha de trámite «Renovación de la inscripción en el Censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante» del Ayuntamiento (SRC-PMVA)",
				URL:             "https://www.alicante.es/es/tramites/ficha-renovacion",
				InscriptionDate: "2025-03-14",
				ValidityUntil:   "2027-03-14",
			}),
		housingSampleCensusStep("modificacion",
			"Modificación de los datos de inscripción en el Censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante",
			[]string{
				"El objeto del presente trámite es:",
				"La modificación de los datos de inscripción en el Censo, con el fin de mantener actualizada la información y mediante una variación de datos.",
			},
			[]string{
				"La unidad de convivencia comunicará mediante declaración responsable en el plazo de un mes, cualquier modificación de los datos consignados y mantendrá actualizada la información que figura en el Censo de Demandantes de Viviendas Municipales.",
			},
			[]string{"Copia del DNI o NIE de la persona solicitante y/o representante de la unidad convivencial"},
			nil, nil),
		housingSampleCensusStep("baja-persona",
			"Baja de una persona en el censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante",
			[]string{
				"El objeto del presente trámite es:",
				"La Solicitud de baja de una persona en el Censo de Demandantes de Vivienda Pública en Arrendamiento del Patronato Municipal de la Vivienda de Alicante.",
			},
			[]string{
				"La salida de personas de la unidad de convivencia requerirá únicamente del consentimiento expreso de las personas salientes.",
			},
			[]string{"Copia del DNI o NIE de la persona solicitante y/o representante de la unidad convivencial"},
			altaBases, nil),
		housingSampleCensusStep("baja-unidad",
			"Baja de toda la unidad convivencial en el censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante",
			[]string{
				"El objeto del presente trámite es:",
				"La Solicitud de baja de la unidad convivencial en el Censo de Demandantes de Vivienda Pública en Arrendamiento del Patronato Municipal de la Vivienda de Alicante.",
			},
			[]string{
				"La baja de la unidad convivencial del censo requerirá del consentimiento expreso de todos los miembros mayores de 14 años.",
			},
			[]string{"Copia del DNI o NIE de la persona solicitante y/o representante de la unidad convivencial"},
			altaBases, nil),
	}
}

// sampleHousingCensusResult builds the deterministic census answer the
// goldens pin, with a fixed clock.
func sampleHousingCensusResult(t *testing.T) app.HousingCensusResult {
	t.Helper()
	now := time.Date(2026, 12, 14, 12, 5, 0, 0, time.FixedZone("CET", 3600))
	return app.HousingCensusResult{
		Steps: housingSampleCensusSteps(),
		Meta:  housingSampleMeta(app.HousingCensusNotice, "https://www.alicante.es/es/tramites/inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal", now),
	}
}

// TestGoldenHousingCensusText pins the readable census answer: header
// with the count, one block per procedure with its published lines,
// models and handoff, the renewal reminder with its date, and the footer
// with source, freshness and notice.
func TestGoldenHousingCensusText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingCensusText(&buf, sampleHousingCensusResult(t)); err != nil {
		t.Fatalf("renderHousingCensusText: %v", err)
	}
	checkGolden(t, "housing-census.txt", buf.String())
}

// TestGoldenHousingCensusJSON pins the §6.1 envelope of the census
// answer: one data item per procedure.
func TestGoldenHousingCensusJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingCensusEnvelope(&buf, sampleHousingCensusResult(t)); err != nil {
		t.Fatalf("renderHousingCensusEnvelope: %v", err)
	}
	checkGolden(t, "housing-census.json", buf.String())
}

// TestGoldenHousingCensusJSONL pins the one-envelope-per-procedure render
// (CORE-01).
func TestGoldenHousingCensusJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingCensusJSONL(&buf, sampleHousingCensusResult(t)); err != nil {
		t.Fatalf("renderHousingCensusJSONL: %v", err)
	}
	checkGolden(t, "housing-census.jsonl", buf.String())
}

// compileHousingCensusSchema loads and compiles the schema of the census
// answer, schemas/housing_census_step.json (P-09).
func compileHousingCensusSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	file, err := os.ReadFile(filepath.Join("..", "..", "schemas", "housing_census_step.json"))
	if err != nil {
		t.Fatalf("reading schemas/housing_census_step.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(file))
	if err != nil {
		t.Fatalf("parsing schemas/housing_census_step.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/housing_census_step.json", doc)
	sch, err := compiler.Compile("schemas/housing_census_step.json")
	if err != nil {
		t.Fatalf("compiling schemas/housing_census_step.json: %v", err)
	}
	return sch
}

// TestHousingCensusValidatesAgainstItsSchema: every data item of the
// census answer validates against its own schema, the contract of the
// command (S6): schemas/housing_census_step.json, its own file, created
// for this command (no housing_census schema existed in dev to rewrite).
func TestHousingCensusValidatesAgainstItsSchema(t *testing.T) {
	sch := compileHousingCensusSchema(t)
	var buf bytes.Buffer
	if err := renderHousingCensusEnvelope(&buf, sampleHousingCensusResult(t)); err != nil {
		t.Fatalf("renderHousingCensusEnvelope: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 5 {
		t.Fatalf("the envelope carries %d items, want 5", len(envelope.Data))
	}
	for i, raw := range envelope.Data {
		item, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("parsing data item %d: %v", i, err)
		}
		if err := sch.Validate(item); err != nil {
			t.Errorf("data item %d does not validate against its schema: %v", i, err)
		}
	}
}

// TestHousingCensusSchemaHandoffURL: the handoff of the step carries,
// optionally, the direct URL of the identification tramitador the sheet
// links — a non-empty string or explicit null, absent when the sheet
// links none — and the schema keeps rejecting properties it does not
// declare, at the root and inside the handoff. The census goldens still
// carry no url: the feature that emits it lands in its own PR.
func TestHousingCensusSchemaHandoffURL(t *testing.T) {
	sch := compileHousingCensusSchema(t)
	base := func(t *testing.T) map[string]any {
		t.Helper()
		var buf bytes.Buffer
		if err := renderHousingCensusEnvelope(&buf, sampleHousingCensusResult(t)); err != nil {
			t.Fatalf("renderHousingCensusEnvelope: %v", err)
		}
		var envelope struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
			t.Fatalf("stdout is not an envelope: %v", err)
		}
		if len(envelope.Data) != 5 {
			t.Fatalf("the envelope carries %d items, want 5", len(envelope.Data))
		}
		item, err := jsonschema.UnmarshalJSON(bytes.NewReader(envelope.Data[0]))
		if err != nil {
			t.Fatalf("parsing data item: %v", err)
		}
		doc, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("data item is not a JSON object: %T", item)
		}
		return doc
	}
	handoff := func(t *testing.T, item map[string]any) map[string]any {
		t.Helper()
		h, ok := item["handoff"].(map[string]any)
		if !ok {
			t.Fatalf("the item carries no handoff object: %T", item["handoff"])
		}
		return h
	}
	cases := []struct {
		name    string
		mutate  func(t *testing.T, item map[string]any)
		wantErr bool
	}{
		{"absent url stays valid", func(*testing.T, map[string]any) {}, false},
		{"direct url string", func(t *testing.T, item map[string]any) {
			handoff(t, item)["url"] = "https://bpmpmv.alicante.es/tramitadorExt/altasolicitudpv02"
		}, false},
		{"explicit null url", func(t *testing.T, item map[string]any) {
			handoff(t, item)["url"] = nil
		}, false},
		{"url must be a string or null", func(t *testing.T, item map[string]any) {
			handoff(t, item)["url"] = true
		}, true},
		{"url string cannot be empty", func(t *testing.T, item map[string]any) {
			handoff(t, item)["url"] = ""
		}, true},
		{"unknown property at the root", func(_ *testing.T, item map[string]any) {
			item["bogus"] = true
		}, true},
		{"unknown property inside the handoff", func(t *testing.T, item map[string]any) {
			handoff(t, item)["bogus"] = true
		}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			item := base(t)
			tc.mutate(t, item)
			err := sch.Validate(item)
			if tc.wantErr && err == nil {
				t.Errorf("the schema accepted %s", tc.name)
			}
			if !tc.wantErr && err != nil {
				t.Errorf("the schema rejects %s: %v", tc.name, err)
			}
		})
	}
}

// TestHousingCensusServesTheFiveProceduresOnBothPaths: the real pmva
// client runs over the loopback fixture server (the five census sheets
// of testdata/censo) and the row answers the five procedures in text,
// engine-independent, with the same answer on the Spanish alias.
func TestHousingCensusServesTheFiveProceduresOnBothPaths(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_PMVA", housingFixtureServer(t).URL)
	rowOut, _, rowCode := runMain("housing", "census")
	if rowCode != 0 {
		t.Fatalf("housing census: exit %d", rowCode)
	}
	for _, kind := range []string{"[alta]", "[renovacion]", "[modificacion]", "[baja-persona]", "[baja-unidad]"} {
		if !strings.Contains(rowOut, kind) {
			t.Errorf("housing census: stdout does not carry the procedure %s", kind)
		}
	}
	// The direct tramitador link each ficha publishes travels in the text
	// output with its short instruction.
	for kind, url := range housingSampleTramitadorURLs {
		if !strings.Contains(rowOut, "Enlace al tramitador: "+url) {
			t.Errorf("housing census: stdout does not carry the direct tramitador link of %s (%s)\n%s", kind, url, rowOut)
		}
	}
	if !strings.Contains(rowOut, app.HousingCensusLinkInstruction) {
		t.Errorf("housing census: stdout does not carry the instruction of the direct link\n%s", rowOut)
	}
	// The no-date reminder line, exactly as the renderer writes it: the
	// census goldens always carry the reminder WITH a date, so this exact
	// sentence is pinned here (JD-A-005).
	if !strings.Contains(rowOut, "       La vigencia dura dos años desde la fecha de alta. Con --inscription-date AAAA-MM-DD el comando calcula hasta cuándo llega la tuya; la fecha no se guarda.") {
		t.Errorf("housing census: stdout does not carry the no-date reminder line as the renderer writes it\n%s", rowOut)
	}
	if !strings.Contains(rowOut, "Recordatorio de renovación") || !strings.Contains(rowOut, "--inscription-date") {
		t.Errorf("housing census: stdout does not carry the renewal reminder\n%s", rowOut)
	}
	aliasOut, _, aliasCode := runMain("vivienda", "censo")
	if aliasCode != 0 {
		t.Fatalf("vivienda censo: exit %d", aliasCode)
	}
	if aliasOut != rowOut {
		t.Errorf("the Spanish alias does not answer the same as the English row")
	}
}

// TestHousingCensusReminderEndToEnd: with --inscription-date the answer
// says the validity period ends two years after the date the person
// passed, in text and in --json; the reminder carries the published rule
// and the computed end, and nothing else in the answer carries either
// date.
func TestHousingCensusReminderEndToEnd(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_PMVA", housingFixtureServer(t).URL)
	stdout, _, code := runMain("housing", "census", "--inscription-date", "2025-03-14")
	if code != 0 {
		t.Fatalf("housing census with a date: exit %d", code)
	}
	for _, want := range []string{
		"Si la inscripción es del 2025-03-14, la vigencia de dos años llega hasta el 2027-03-14",
		"Regla publicada: «Las inscripciones mantendrán su vigencia durante un plazo de dos años a contar desde la fecha de alta. La renovación deberá solicitarse dentro del periodo de vigencia.",
		"La fecha no se guarda",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the reminder does not say %q\n%s", want, stdout)
		}
	}
	stdoutJSON, _, code := runMain("housing", "census", "--inscription-date", "2025-03-14", "--json")
	if code != 0 {
		t.Fatalf("housing census --json with a date: exit %d", code)
	}
	var envelope struct {
		Data []struct {
			Kind            string `json:"kind"`
			RenewalReminder *struct {
				InscriptionDate string `json:"inscription_date"`
				ValidityUntil   string `json:"validity_until"`
			} `json:"renewal_reminder"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdoutJSON), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdoutJSON)
	}
	if len(envelope.Data) != 5 {
		t.Fatalf("the envelope carries %d items, want 5", len(envelope.Data))
	}
	var reminders int
	for _, item := range envelope.Data {
		if item.Kind == "renovacion" {
			reminders++
			if item.RenewalReminder == nil ||
				item.RenewalReminder.InscriptionDate != "2025-03-14" ||
				item.RenewalReminder.ValidityUntil != "2027-03-14" {
				t.Errorf("the renovación item lost its reminder dates: %+v", item.RenewalReminder)
			}
		} else if item.RenewalReminder != nil {
			t.Errorf("the item %s carries a reminder that belongs to the renovación", item.Kind)
		}
	}
	if reminders != 1 {
		t.Fatalf("the envelope carries %d reminders, want 1", reminders)
	}
}

// TestHousingCensusReminderLeapDayAndFutureEndToEnd pins the two honest
// clauses of the reminder through the binary (JD-A-001, JD-A-003): an
// alta on 29 February 2024 ends the two years on 2026-02-28 — the
// anniversary does not exist that year — with the adjustment clause and
// never the normalised 2026-03-01, and a future date is still served —
// the arithmetic goes over the published rule — with the clause asking
// the person to check it.
func TestHousingCensusReminderLeapDayAndFutureEndToEnd(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_PMVA", housingFixtureServer(t).URL)
	stdout, _, code := runMain("housing", "census", "--inscription-date", "2024-02-29")
	if code != 0 {
		t.Fatalf("housing census with a leap-day alta: exit %d", code)
	}
	for _, want := range []string{
		"la vigencia de dos años llega hasta el 2026-02-28",
		"El aniversario de la alta no existe en el año en que los dos años terminan",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the leap-day reminder does not say %q\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "2026-03-01") {
		t.Errorf("the reminder lands the two years after the real anniversary (2026-03-01)\n%s", stdout)
	}
	stdout, _, code = runMain("housing", "census", "--inscription-date", "2099-01-01")
	if code != 0 {
		t.Fatalf("housing census with a future date: exit %d", code)
	}
	for _, want := range []string{
		"la vigencia de dos años llega hasta el 2101-01-01",
		"La fecha de alta que pasaste es posterior a hoy",
		"comprueba la fecha",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the future-date reminder does not say %q\n%s", want, stdout)
		}
	}
}

// TestHousingCensusDateIsNeverStoredEndToEnd pins the hard rule (S3)
// through the binary: the XDG data and config directories of the run
// carry no file before or after the call with a date — the date the
// person passed is never written anywhere — and the answer carries the
// date only where the reminder needs it.
func TestHousingCensusDateIsNeverStoredEndToEnd(t *testing.T) {
	dataDir := t.TempDir()
	configDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("ALICANTE_BASE_URL_PMVA", housingFixtureServer(t).URL)
	stdout, _, code := runMain("housing", "census", "--inscription-date", "2025-03-14")
	if code != 0 {
		t.Fatalf("housing census with a date: exit %d", code)
	}
	if got, want := strings.Count(stdout, "2025-03-14"), 1; got != want {
		t.Errorf("the answer carries the passed date %d times, want only the reminder's echo", got)
	}
	for _, dir := range []string{dataDir, configDir} {
		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				t.Errorf("the run wrote a file where nothing may be stored: %s", path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walking %s: %v", dir, err)
		}
	}
}

// TestHousingCensusOutputCarriesNoEligibilityAndTheDirectTramitadorURL
// pins the hard rule over the served output itself (S3, L4) and the direct
// handoff the owner decided (VIV-06, S1): no stdout of the census says
// «cumples» or «tienes derecho» and no stdout carries personal data, and
// the exact tramitador href each ficha publishes travels in the text and
// in the JSON contract (--json and --jsonl), every item validating against
// its schema. The program never calls that link: only the five sheets are
// fetched and the URL is data for the person to identify with certificate
// or Cl@ve and continue on their own.
func TestHousingCensusOutputCarriesNoEligibilityAndTheDirectTramitadorURL(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_PMVA", housingFixtureServer(t).URL)
	banned := []string{"cumples", "tienes derecho", "puedes optar", "te corresponde"}
	for _, args := range [][]string{
		{"housing", "census"},
		{"housing", "census", "--inscription-date", "2025-03-14"},
		{"housing", "census", "--json"},
		{"housing", "census", "--jsonl"},
		{"vivienda", "censo"},
	} {
		stdout, _, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit %d", args, code)
		}
		// Both spellings are checked: the raw output (case-sensitive) and
		// case-insensitively over the whole output, in plain code (JD-A-005).
		low := strings.ToLower(stdout)
		for _, phrase := range banned {
			if strings.Contains(stdout, phrase) || strings.Contains(low, strings.ToLower(phrase)) {
				t.Errorf("alicante %v: the output carries %q", args, phrase)
			}
		}
	}
	text, _, code := runMain("housing", "census")
	if code != 0 {
		t.Fatalf("housing census: exit %d", code)
	}
	for kind, url := range housingSampleTramitadorURLs {
		if !strings.Contains(text, "Enlace al tramitador: "+url) {
			t.Errorf("the text output does not carry the direct tramitador link of %s (%s)", kind, url)
		}
	}
	if !strings.Contains(text, app.HousingCensusLinkInstruction) {
		t.Error("the text output does not carry the short instruction of the direct link")
	}
	sch := compileHousingCensusSchema(t)
	for _, flag := range []string{"--json", "--jsonl"} {
		stdout, _, code := runMain("housing", "census", flag)
		if code != 0 {
			t.Fatalf("housing census %s: exit %d", flag, code)
		}
		items := censusOutputItems(t, flag, stdout)
		if len(items) != 5 {
			t.Fatalf("housing census %s: the answer carries %d items, want 5", flag, len(items))
		}
		seen := map[string]bool{}
		for _, raw := range items {
			item, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("housing census %s: parsing an item: %v", flag, err)
			}
			if err := sch.Validate(item); err != nil {
				t.Errorf("housing census %s: an item does not validate against its schema: %v", flag, err)
			}
			var step struct {
				Kind    string `json:"kind"`
				Handoff struct {
					URL string `json:"url"`
				} `json:"handoff"`
			}
			if err := json.Unmarshal(raw, &step); err != nil {
				t.Fatalf("housing census %s: decoding a step: %v", flag, err)
			}
			seen[step.Kind] = true
			if want := housingSampleTramitadorURLs[step.Kind]; step.Handoff.URL != want {
				t.Errorf("housing census %s: %s handoff.url = %q, want the published href %q", flag, step.Kind, step.Handoff.URL, want)
			}
		}
		for kind := range housingSampleTramitadorURLs {
			if !seen[kind] {
				t.Errorf("housing census %s: the answer does not carry the procedure %s", flag, kind)
			}
		}
	}
}

// censusOutputItems decodes the five step items of the census answer in
// either contract form: the --json envelope carries them in data, the
// --jsonl answer carries one envelope per line (CORE-01).
func censusOutputItems(t *testing.T, flag, stdout string) []json.RawMessage {
	t.Helper()
	if flag == "--json" {
		var envelope struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("housing census %s: stdout is not an envelope: %v", flag, err)
		}
		return envelope.Data
	}
	var items []json.RawMessage
	for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
		var envelope struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal([]byte(line), &envelope); err != nil {
			t.Fatalf("housing census %s: a line is not an envelope: %v", flag, err)
		}
		items = append(items, envelope.Data...)
	}
	return items
}

// TestHousingCensusHelpNamesTheForm: the help of the row names the census
// form and its --inscription-date, and the subcommand exists on both
// paths.
func TestHousingCensusHelpNamesTheForm(t *testing.T) {
	stdout, _, code := runMain("help", "housing")
	if code != 0 {
		t.Fatalf("help housing: exit %d", code)
	}
	for _, want := range []string{"housing census", "--inscription-date", "vivienda censo", "nunca se guarda"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the help of the row does not name %q\n%s", want, stdout)
		}
	}
}

// ---- VIV-04: `housing calls`, the crossed convocatorias ----

// housingCallsSampleNotice is the notice the goldens pin: the composition
// the app-level tests pin over the stub crossing, written out here so the
// golden sample is deterministic.
const housingCallsSampleNotice = "El estado abierto o cerrado de una convocatoria es aritmética sobre las fechas que publica la fuente y la fecha de hoy, no una decisión: quien fija o prorroga el plazo es el órgano que convoca. No existe un listado público de convocatorias por municipio de EVha ni del Registro de Vivienda de la Comunitat Valenciana (SPIKE-14): lo de Alicante sale de BDNS y de la web municipal. La Generalitat publica su propio Bono Alquiler Joven por ejercicio, no por municipio: este comando no sirve la convocatoria de la Generalitat. El cruce con BDNS se acotó por el título publicado: solo entran las convocatorias cuyo título lleva una de estas palabras — vivienda, viviendas, alquiler, lloguer, habitatge, habitatges — (2 convocatorias del Ayuntamiento leídas en 1 página; 1 entraron). El DOGV se consultó en el número del día 2026-12-14: solo entran sus anuncios del Ayuntamiento, acotados por el mismo título publicado (3 disposiciones leídas; 1 entraron). Fuente de los datos: Base de Datos Nacional de Subvenciones (SNPSAP). El API advierte que la información es dinámica: los datos pueden corregirse, modificarse o eliminarse después de su extracción."

// housingCallsSampleMeta is the meta of the golden answers, fixed.
func housingCallsSampleMeta() output.Meta {
	published := "2026-05-08T13:30:30+02:00"
	return output.Meta{
		Source:      "SRC-PMVA",
		SourceURL:   "https://www.alicante.es/es/noticias/bases-ayudas-destinadas-al-alquiler-vivienda",
		RetrievedAt: housingSampleStamp,
		PublishedAt: &published,
		Attribution: "Ayuntamiento de Alicante",
		Notice:      strPtr(housingCallsSampleNotice),
	}.WithAge(time.Date(2026, 12, 14, 12, 5, 0, 0, time.FixedZone("CET", 3600)))
}

// housingCallsSample is the deterministic crossing the goldens pin: the
// three kinds of the capture (the Bono news, the BDNS convocatoria of
// SPIKE-14 narrowed in by its published title, the DOGV announcement),
// with the arithmetic states the fixed clock computes.
func housingCallsSample() app.HousingCallsResult {
	openFrom := "2026-05-14"
	openTo := "2026-06-12"
	closed := false
	amount := "La cuantía de las ayudas podrá alcanzar un máximo de 400 euros mensuales con un máximo de 12 mensualidades en 2026, lo que permite recibir hasta 4.800 euros por beneficiario hasta agotar el crédito disponible."
	deadline := "El plazo para presentación de solicitudes será del 14 de mayo de 2026 al 12 de junio de 2026 a través de la sede electrónica municipal mediante el trámite específico habilitado."
	bdnsFrom := "2026-12-01"
	bdnsTo := "2027-01-31"
	open := true
	budget := 248000.0
	return app.HousingCallsResult{
		Calls: []app.HousingCall{
			{
				ID:          "bases-ayudas-destinadas-al-alquiler-de-la-vivienda",
				Kind:        "bono",
				Source:      "SRC-PMVA",
				SourceURL:   "https://www.alicante.es/es/noticias/bases-ayudas-destinadas-al-alquiler-vivienda",
				RetrievedAt: housingSampleStamp,
				Title:       "Bases Ayudas destinadas al Alquiler de la Vivienda.",
				URL:         "https://www.alicante.es/es/noticias/bases-ayudas-destinadas-al-alquiler-vivienda",
				Organ:       "Ayuntamiento de Alicante",
				StatusDate:  "2026-05-08",
				OpenFrom:    &openFrom,
				OpenTo:      &openTo,
				Open:        &closed,
				Amount:      &amount,
				Conditions: []string{
					"Los solicitantes deberán presentar un contrato de arrendamiento de vivienda con un mínimo de duración de un año y un alquiler que no podrá exceder los 1.000 euros mensuales.",
					"En ningún caso podrán presentarse solicitudes por arrendamientos de habitaciones ni subarrendamientos de viviendas.",
				},
				Deadline: &deadline,
				Channels: []app.HousingLink{
					{Label: "Enlace directo para tramitar la solicitud", URL: "https://www.alicante.es/es/tramites/ayudas-destinadas-al-alquiler-vivienda-2026"},
				},
				Evidence: []app.HousingEvidence{
					{Date: strPtr("2026-05-08"), URL: "https://www.alicante.es/es/noticias/bases-ayudas-destinadas-al-alquiler-vivienda", Kind: "noticia"},
					{URL: "https://www.alicante.es/sites/default/files/documentos/202605/bases-aprobadas-jgl-28-04-2026.pdf", Kind: "pdf"},
				},
				Bases: &app.HousingCallBases{
					URL:    "https://www.alicante.es/sites/default/files/documentos/202605/bases-aprobadas-jgl-28-04-2026.pdf",
					Engine: "pdftotext-xpdf",
					Pages:  9,
					Sections: []app.HousingCallSection{
						{Number: "1", Heading: "OBJETO Y FINALIDAD", Lines: []string{"1.1 – El objeto de estas Bases es regular un programa de subvenciones, para el ejercicio 2026."}},
						{Number: "3", Heading: "REQUISITOS DE LOS SOLICITANTES PARA PODER ACCEDER A LA AYUDA", Lines: []string{"a) Ser persona física mayor de edad de hasta 35 años cumplidos en el momento de la solicitud."}},
						{Number: "7", Heading: "SOLICITUDES Y PLAZO", Lines: []string{"Las solicitudes, acompañadas de la documentación detallada en la Base 5, se presentarán únicamente mediante trámite electrónico."}},
						{Number: "8", Heading: "CUANTÍA Y FINANCIACIÓN DE LAS AYUDAS", Lines: []string{"8.2 - La cuantía máxima de cada subvención otorgada al amparo de esta convocatoria no podrá exceder en ningún caso de 400 euros mensuales."}},
					},
				},
			},
			{
				ID:          "904546",
				Kind:        "bdns",
				Source:      "EXT-BDNS",
				SourceURL:   "https://www.infosubvenciones.es/bdnstrans/api/convocatorias/busqueda",
				RetrievedAt: housingSampleStamp,
				Title:       "AYUDAS DESTINADAS AL ALQUILER DE VIVIENDA HABITUAL PARA JÓVENES DEL MUNICIPIO DE ALICANTE EN 2026",
				URL:         "https://www.infosubvenciones.es/bdnstrans/GE/es/convocatorias/904546",
				Organ:       "AYUNTAMIENTO DE ALICANTE",
				StatusDate:  "2026-05-11",
				OpenFrom:    &bdnsFrom,
				OpenTo:      &bdnsTo,
				Open:        &open,
				Budget:      &budget,
				Conditions:  []string{},
				Channels:    []app.HousingLink{},
				Evidence: []app.HousingEvidence{
					{Date: strPtr("2026-05-11"), URL: "https://www.infosubvenciones.es/bdnstrans/GE/es/convocatorias/904546", Kind: "bdns"},
				},
			},
			{
				ID:          "2026/11234",
				Kind:        "dogv",
				Source:      "EXT-DOGV",
				SourceURL:   "https://dogv.gva.es/dogv-portal/dogv?date=2026-12-14&lang=es",
				RetrievedAt: housingSampleStamp,
				Title:       "RESOLUCIÓN DE 8 DE MAYO DE 2026, SOBRE AYUDAS AL ALQUILER DE VIVIENDA PARA JÓVENES",
				URL:         "https://dogv.gva.es/es/resultat-dogv?signatura=2026/11234",
				Organ:       "Ayuntamiento de Alicante",
				StatusDate:  "2026-12-14",
				Conditions:  []string{},
				Channels:    []app.HousingLink{},
				Evidence: []app.HousingEvidence{
					{Date: strPtr("2026-12-14"), URL: "https://dogv.gva.es/es/resultat-dogv?signatura=2026/11234", Kind: "boletin"},
				},
			},
		},
		Meta: housingCallsSampleMeta(),
	}
}

// TestGoldenHousingCallsText pins the readable crossing: header with the
// count, one block per call with its published data and its evidence, and
// the footer with the sources, the freshness and the notice.
func TestGoldenHousingCallsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingCallsText(&buf, housingCallsSample()); err != nil {
		t.Fatalf("renderHousingCallsText: %v", err)
	}
	checkGolden(t, "housing-calls.txt", buf.String())
}

// TestGoldenHousingCallsJSON pins the §6.1 envelope of the crossing.
func TestGoldenHousingCallsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingCallsEnvelope(&buf, housingCallsSample()); err != nil {
		t.Fatalf("renderHousingCallsEnvelope: %v", err)
	}
	checkGolden(t, "housing-calls.json", buf.String())
}

// TestGoldenHousingCallsJSONL pins the one-envelope-per-line render
// (CORE-01).
func TestGoldenHousingCallsJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingCallsJSONL(&buf, housingCallsSample()); err != nil {
		t.Fatalf("renderHousingCallsJSONL: %v", err)
	}
	checkGolden(t, "housing-calls.jsonl", buf.String())
}

// TestHousingCallsValidatesAgainstItsSchema: every data item of the
// crossing validates against schemas/housing_call.json, its own file (the
// contract of the row, S6).
func TestHousingCallsValidatesAgainstItsSchema(t *testing.T) {
	file, err := os.ReadFile(filepath.Join("..", "..", "schemas", "housing_call.json"))
	if err != nil {
		t.Fatalf("reading schemas/housing_call.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(file))
	if err != nil {
		t.Fatalf("parsing schemas/housing_call.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/housing_call.json", doc)
	sch, err := compiler.Compile("schemas/housing_call.json")
	if err != nil {
		t.Fatalf("compiling schemas/housing_call.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderHousingCallsEnvelope(&buf, housingCallsSample()); err != nil {
		t.Fatalf("renderHousingCallsEnvelope: %v", err)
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
			t.Errorf("data item %d does not validate against its schema: %v", i, err)
		}
	}
}

// housingCallsFixtureServers serves the three sources of the crossing over
// loopback: the two committed captures of the Bono call, a BDNS search
// page and detail built in the test (the emisor publishes the Bono
// convocatoria of SPIKE-14 and one non-housing convocatoria), and a DOGV
// day built in the test. No test listens on 0.0.0.0 and nothing touches
// the real network (ARRANQUE §10).
func housingCallsFixtureServers(t *testing.T) (pmvaURL, bdnsURL, dogvURL string) {
	t.Helper()
	news, err := os.ReadFile(filepath.Join("..", "..", "testdata", "convocatorias", "bono-noticia.html"))
	if err != nil {
		t.Fatalf("reading the committed news capture: %v", err)
	}
	bases, err := os.ReadFile(filepath.Join("..", "..", "testdata", "convocatorias", "bases-bono-2026.pdf"))
	if err != nil {
		t.Fatalf("reading the committed bases capture: %v", err)
	}
	pmvaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/es/noticias/bases-ayudas-destinadas-al-alquiler-vivienda":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(news)
		case "/sites/default/files/documentos/202605/bases-aprobadas-jgl-28-04-2026.pdf":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(bases)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(pmvaSrv.Close)
	search := `{"content":[` +
		`{"id":700001,"numeroConvocatoria":"904546","descripcion":"AYUDAS DESTINADAS AL ALQUILER DE VIVIENDA HABITUAL PARA JÓVENES DEL MUNICIPIO DE ALICANTE EN 2026","fechaRecepcion":"2026-05-11","nivel1":"LOCAL","nivel2":"ALICANTE","nivel3":"AYUNTAMIENTO DE ALICANTE"},` +
		`{"id":700002,"numeroConvocatoria":"904547","descripcion":"SUBVENCIONES A ASOCIACIONES DE FESTIVALES DE LA CIUDAD","fechaRecepcion":"2026-05-12","nivel1":"LOCAL","nivel2":"ALICANTE","nivel3":"AYUNTAMIENTO DE ALICANTE"},` +
		`{"id":700003,"numeroConvocatoria":"904548","descripcion":"AYUDAS PARA EL MANTENIMIENTO DE VIVIENDAS EN BENISSA","fechaRecepcion":"2026-05-12","nivel1":"LOCAL","nivel2":"BENISSA","nivel3":"AYUNTAMIENTO DE BENISSA"}` +
		`],"last":true}`
	details := map[string]string{
		"904546": `,{"codigoBDNS":"904546","descripcion":"AYUDAS DESTINADAS AL ALQUILER DE VIVIENDA HABITUAL PARA JÓVENES DEL MUNICIPIO DE ALICANTE EN 2026","presupuestoTotal":248000.0,"fechaInicioSolicitud":"2026-12-01","fechaFinSolicitud":"2027-01-31","tiposBeneficiarios":[{"descripcion":"Personas físicas"}]}`,
		"904547": `,{"codigoBDNS":"904547","descripcion":"SUBVENCIONES A ASOCIACIONES DE FESTIVALES DE LA CIUDAD"}`,
	}
	bdnsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/bdnstrans/api/convocatorias/busqueda":
			_, _ = w.Write([]byte(search))
		case "/bdnstrans/api/convocatorias":
			detail, ok := details[r.URL.Query().Get("numConv")]
			if !ok {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(strings.TrimPrefix(detail, ",")))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(bdnsSrv.Close)
	day := `{"cabecera":{"numeroDogv":10511,"fecha":"14-12-2026","any":"2026"},"disposiciones":[` +
		`{"id":1,"titulo":"RESOLUCIÓN DE 8 DE MAYO DE 2026, SOBRE AYUDAS AL ALQUILER DE VIVIENDA PARA JÓVENES","seccion":{"id":1,"descripcion":"I. DISPOSICIONES GENERALES"},"subseccion":{"id":2,"descripcion":"Ayuntamiento de Alicante"},"paginaInicial":"1234","organismo":"Ayuntamiento de Alicante","consolidacion":false,"fechaPublicacion":"14/12/2026","codigoInsercion":"2026/11234","numOrden":1,"urlPdf":"","borrador":false},` +
		`{"id":2,"titulo":"ANUNCIO DE LICITACIÓN DEL SERVICIO DE LIMPIEZA VIARIA","seccion":{"id":1,"descripcion":"III. CONVENIOS Y ACUERDOS"},"subseccion":{"id":2,"descripcion":"Ayuntamiento de Alicante"},"paginaInicial":"1240","organismo":"Ayuntamiento de Alicante","consolidacion":false,"fechaPublicacion":"14/12/2026","codigoInsercion":"2026/11235","numOrden":2,"urlPdf":"","borrador":false}` +
		`],"fechaSumario":"14-12-2026"}`
	dogvSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(day))
	}))
	t.Cleanup(dogvSrv.Close)
	return pmvaSrv.URL, bdnsSrv.URL, dogvSrv.URL
}

// TestHousingCallsServesTheAnswerOnBothPaths pins the equivalence of the
// English row and its Spanish alias over the real clients: the crossing
// runs the pmva, BDNS and DOGV clients over loopback fixtures and serves
// the three kinds, and the alias carries the same honesty
// engine-independently (S8).
func TestHousingCallsServesTheAnswerOnBothPaths(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	pmvaURL, bdnsURL, dogvURL := housingCallsFixtureServers(t)
	t.Setenv("ALICANTE_BASE_URL_PMVA", pmvaURL)
	t.Setenv("ALICANTE_BASE_URL_BDNS", bdnsURL)
	t.Setenv("ALICANTE_BASE_URL_DOGV", dogvURL)
	for _, args := range [][]string{{"housing", "calls"}, {"vivienda", "convocatorias"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit %d, stderr %q", args, code, stderr)
		}
		if !strings.Contains(stdout, "[bono] Bases Ayudas destinadas al Alquiler de la Vivienda.") {
			t.Errorf("alicante %v: stdout does not carry the municipal call", args)
		}
		if !strings.Contains(stdout, "904546") {
			t.Errorf("alicante %v: stdout does not carry the BDNS convocatoria", args)
		}
		if !strings.Contains(stdout, "[dogv]") {
			t.Errorf("alicante %v: stdout does not carry the DOGV announcement", args)
		}
		if !strings.Contains(stdout, "aritmética sobre las fechas publicadas") {
			t.Errorf("alicante %v: the state is not declared as arithmetic", args)
		}
		if strings.Contains(stdout, "cumples") || strings.Contains(stdout, "tienes derecho") {
			t.Errorf("alicante %v: the output asserts eligibility", args)
		}
	}
}

// TestHousingCallsJSONPathServesTheEnvelope: the --json render of the
// crossing over the loopback fixtures is the §6.1 envelope with the three
// items, whatever engine reads the bases PDF (S8).
func TestHousingCallsJSONPathServesTheEnvelope(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	pmvaURL, bdnsURL, dogvURL := housingCallsFixtureServers(t)
	t.Setenv("ALICANTE_BASE_URL_PMVA", pmvaURL)
	t.Setenv("ALICANTE_BASE_URL_BDNS", bdnsURL)
	t.Setenv("ALICANTE_BASE_URL_DOGV", dogvURL)
	stdout, stderr, code := runMain("housing", "calls", "--json")
	if code != 0 {
		t.Fatalf("alicante housing calls --json: exit %d, stderr %q", code, stderr)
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
	if len(envelope.Data) != 3 {
		t.Fatalf("the envelope carries %d items, want the three kinds\n%s", len(envelope.Data), stdout)
	}
	if envelope.Meta.Source != "SRC-PMVA" {
		t.Errorf("meta.source = %q, want SRC-PMVA", envelope.Meta.Source)
	}
}

// ---- VIV-03: the housing promotions subcommand ----

// sampleHousingPromotion is the El Portón entry the goldens pin, as the
// review round unified it (JD-A-001, JD-A-002): ONE promotion with its
// TWO evidences in publication order — the works-finished piece first
// (history), the handed-keys piece last (the state served) — each with
// its meta date AND its dateline, both dates published.
func sampleHousingPromotion() app.HousingPromotion {
	return app.HousingPromotion{
		ID:            "porton-entrega",
		Source:        "SRC-PROMO",
		SourceURL:     "https://www.alicante.es/es/noticias",
		RetrievedAt:   "2026-12-14T12:00:00+01:00",
		Name:          "El Portón (15 viviendas de alquiler joven)",
		Neighbourhood: "Casco Antiguo",
		Regime:        "alquiler_asequible",
		Status:        "entregada",
		StatusDate:    "2026-04-01",
		Evidence: []app.HousingPromotionEvidence{
			{
				URL:      "https://www.alicante.es/es/noticias/alicante-termina-15-viviendas-alquiler-joven-del-porton-casco-antiguo",
				Date:     "2025-12-15",
				Dateline: "2025-12-13",
				Kind:     "noticia",
				Sentence: "Alicante termina las 15 viviendas del Portón en el Casco Antiguo e inicia el proceso de selección de inquilinos de hasta 35 años de la bolsa de vivienda con el objetivo de poder entregar las llaves en febrero",
			},
			{
				URL:      "https://www.alicante.es/es/noticias/patronato-vivienda-da-10-primeras-llaves-viviendas-jovenes-porton",
				Date:     "2026-04-01",
				Dateline: "2026-03-31",
				Kind:     "noticia",
				Sentence: "El Patronato Municipal de la Vivienda ha entregado este martes las primeras 10 nuevas viviendas de alquiler asequible para jóvenes en la promoción de El Portón",
			},
		},
	}
}

// sampleHousingCeuta is the calle Ceuta entry of the goldens: a state
// whose two dates coincide, so the render shows one (the branches of the
// render stay pinned: both dates only when they differ).
func sampleHousingCeuta() app.HousingPromotion {
	return app.HousingPromotion{
		ID:            "ceuta",
		Source:        "SRC-PROMO",
		SourceURL:     "https://www.alicante.es/es/noticias",
		RetrievedAt:   "2026-12-14T12:00:00+01:00",
		Name:          "Calle Ceuta, 5 (32 viviendas sociales)",
		Neighbourhood: "San Blas",
		Regime:        "alquiler_social",
		Status:        "licitacion",
		StatusDate:    "2025-03-13",
		Evidence: []app.HousingPromotionEvidence{
			{
				URL:      "https://www.alicante.es/es/noticias/alicante-construira-32-viviendas-sociales-calle-ceuta-35-millones",
				Date:     "2025-03-13",
				Dateline: "2025-03-13",
				Kind:     "noticia",
				Sentence: "El Ayuntamiento de Alicante saca a concurso la construcción de 32 nuevas viviendas en un solar de la calle Ceuta, 5",
			},
		},
	}
}

// sampleHousingPromotionsResult builds the deterministic answer the
// goldens pin, with a fixed clock (the review stamp of the list): the
// unified El Portón and one single-evidence promotion with coinciding
// dates, so both render branches stay pinned.
func sampleHousingPromotionsResult(t *testing.T) app.HousingPromotionsResult {
	t.Helper()
	now := time.Date(2026, 12, 14, 12, 5, 0, 0, time.FixedZone("CET", 3600))
	return app.HousingPromotionsResult{
		Promotions: []app.HousingPromotion{sampleHousingPromotion(), sampleHousingCeuta()},
		Meta: output.Meta{
			Source:      "SRC-PROMO",
			SourceURL:   "https://www.alicante.es/es/noticias",
			RetrievedAt: "2026-12-14T12:00:00+01:00",
			Attribution: "Ayuntamiento de Alicante",
			Notice:      &app.HousingPromotionsNotice,
		}.WithAge(now),
	}
}

// TestGoldenHousingPromotionsText pins the readable listing: header with
// the count, one block per promotion with its state, its status date and
// its evidence link with the published sentence, and the footer with
// source, freshness and notice.
func TestGoldenHousingPromotionsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingPromotionsText(&buf, sampleHousingPromotionsResult(t)); err != nil {
		t.Fatalf("renderHousingPromotionsText: %v", err)
	}
	checkGolden(t, "housing-promotions.txt", buf.String())
}

// TestGoldenHousingPromotionsJSON pins the §6.1 envelope of the listing.
func TestGoldenHousingPromotionsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingPromotionsEnvelope(&buf, sampleHousingPromotionsResult(t)); err != nil {
		t.Fatalf("renderHousingPromotionsEnvelope: %v", err)
	}
	checkGolden(t, "housing-promotions.json", buf.String())
}

// TestGoldenHousingPromotionsJSONL pins the one-envelope-per-line render
// (CORE-01).
func TestGoldenHousingPromotionsJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingPromotionsJSONL(&buf, sampleHousingPromotionsResult(t)); err != nil {
		t.Fatalf("renderHousingPromotionsJSONL: %v", err)
	}
	checkGolden(t, "housing-promotions.jsonl", buf.String())
}

// TestHousingPromotionsValidatesAgainstItsSchema: the served item of
// `housing promotions` validates against
// schemas/housing_promotion_item.json, its own file — the entity
// contract schemas/housing_promotion.json of §4 was not touched by
// VIV-03.
func TestHousingPromotionsValidatesAgainstItsSchema(t *testing.T) {
	file, err := os.ReadFile(filepath.Join("..", "..", "schemas", "housing_promotion_item.json"))
	if err != nil {
		t.Fatalf("reading schemas/housing_promotion_item.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(file))
	if err != nil {
		t.Fatalf("parsing schemas/housing_promotion_item.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/housing_promotion_item.json", doc)
	sch, err := compiler.Compile("schemas/housing_promotion_item.json")
	if err != nil {
		t.Fatalf("compiling schemas/housing_promotion_item.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderHousingPromotionsEnvelope(&buf, sampleHousingPromotionsResult(t)); err != nil {
		t.Fatalf("render: %v", err)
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
			t.Errorf("data item %d does not validate against its schema: %v", i, err)
		}
	}
}

// TestHousingPromotionsServesOnBothPaths pins the equivalence of the
// English row and its Spanish alias, against the real curated list (no
// source needed: the list is repository data).
func TestHousingPromotionsServesOnBothPaths(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, args := range [][]string{{"housing", "promotions"}, {"vivienda", "promociones"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit %d, stderr %q", args, code, stderr)
		}
		for _, want := range []string{
			"El Portón (15 viviendas de alquiler joven)",
			"Calle Ceuta, 5 (32 viviendas sociales)",
			"Estado: entregada · Fecha del estado: 2026-04-01",
			"curada y versionada",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("alicante %v: stdout misses %q", args, want)
			}
		}
		for _, banned := range []string{"cumples", "tienes derecho"} {
			if strings.Contains(strings.ToLower(stdout), banned) {
				t.Errorf("alicante %v: stdout says %q", args, banned)
			}
		}
	}
	rowOut, rowErr, _ := runMain("housing", "promotions", "--json")
	aliasOut, aliasErr, code := runMain("vivienda", "promociones", "--json")
	if code != 0 {
		t.Fatalf("vivienda promociones --json: exit %d, stderr %q", code, aliasErr)
	}
	// The two envelopes must answer the same, except for age_seconds: the
	// freshness age is computed from the wall clock at serve time (JD-A-002,
	// a pre-existing flake surfaced by the review), so two runs a moment
	// apart legitimately differ there. retrieved_at is the review stamp of
	// the repository data, not a fetch, so it stays compared.
	if rowErr != aliasErr {
		t.Errorf("the Spanish alias does not answer the same stderr as the English row")
	}
	if jsonWithoutAgeSeconds(t, rowOut) != jsonWithoutAgeSeconds(t, aliasOut) {
		t.Errorf("the Spanish alias does not answer the same --json as the English row")
	}
}

// jsonWithoutAgeSeconds parses a §6.1 envelope and renders it back with
// meta.age_seconds removed, so two serves on different wall-clock ticks
// compare equal outside the freshness field that legitimately differs.
func jsonWithoutAgeSeconds(t *testing.T, raw string) string {
	t.Helper()
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &envelope); err != nil {
		t.Fatalf("--json stdout is not an envelope: %v\n%s", err, raw)
	}
	var metaFields map[string]json.RawMessage
	if err := json.Unmarshal(envelope["meta"], &metaFields); err != nil {
		t.Fatalf("meta is not an object: %v", err)
	}
	delete(metaFields, "age_seconds")
	cleaned, err := json.Marshal(metaFields)
	if err != nil {
		t.Fatalf("re-encoding meta: %v", err)
	}
	return string(cleaned) + "|" + string(envelope["data"])
}

// TestHousingPromotionsJSONEnvelopeCarriesTheContract: with --json the
// answer is the §6.1 envelope with the served items and their meta
// (P-05), each item with its status_date and its evidence URL — the
// hard rule of AGENTS §5.1, over the real binary path.
func TestHousingPromotionsJSONEnvelopeCarriesTheContract(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	stdout, stderr, code := runMain("housing", "promotions", "--json")
	if code != 0 {
		t.Fatalf("housing promotions --json: exit %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			ID         string `json:"id"`
			Status     string `json:"status"`
			StatusDate string `json:"status_date"`
			Evidence   []struct {
				URL string `json:"url"`
			} `json:"evidence"`
		} `json:"data"`
		Meta struct {
			Source string `json:"source"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("--json stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.Meta.Source != "SRC-PROMO" {
		t.Errorf("meta.source = %q, want SRC-PROMO", envelope.Meta.Source)
	}
	if len(envelope.Data) == 0 {
		t.Fatal("--json carried no items")
	}
	for _, item := range envelope.Data {
		if item.StatusDate == "" {
			t.Errorf("the item %s carries no status_date (AGENTS §5.1)", item.ID)
		}
		if len(item.Evidence) == 0 || item.Evidence[0].URL == "" {
			t.Errorf("the item %s carries no evidence URL (AGENTS §5.1)", item.ID)
		}
	}
}

// TestHousingPromotionsFiltersOnTheBinary drives the three filters and
// the vocabulary refusal through the real command path.
func TestHousingPromotionsFiltersOnTheBinary(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	statusOut, _, code := runMain("housing", "promotions", "--status", "entregada")
	if code != 0 {
		t.Fatalf("--status: exit %d", code)
	}
	if !strings.Contains(statusOut, "El Portón") || strings.Contains(statusOut, "Rabasa") {
		t.Errorf("--status entregada served the wrong promotions")
	}
	if !strings.Contains(statusOut, "2026-04-01") || strings.Contains(statusOut, "2025-12-15 ·") {
		t.Errorf("--status entregada served the wrong status date (the state served is the latest evidence, 2026-04-01): %s", statusOut)
	}
	nbOut, _, _ := runMain("housing", "promotions", "--neighbourhood", "san blas")
	if !strings.Contains(nbOut, "Calle Ceuta") || strings.Contains(nbOut, "Plan Vive") {
		t.Errorf("--neighbourhood served the wrong promotions: %s", nbOut)
	}
	regimeOut, _, _ := runMain("vivienda", "promociones", "--regime", "alquiler_social")
	if !strings.Contains(regimeOut, "Calle Ceuta") || strings.Contains(regimeOut, "El Portón") {
		t.Errorf("--regime served the wrong promotions: %s", regimeOut)
	}
	_, _, refuse := runMain("housing", "promotions", "--status", "derribada")
	if refuse != 2 {
		t.Errorf("--status derribada: exit %d, want 2 (a token no entry carries is refused, never an empty answer)", refuse)
	}
	_, hoyErr, hoyCode := runMain("housing", "promotions", "--status", "entregada hoy")
	if hoyCode != 2 {
		t.Errorf("--status %q: exit %d, want 2 (the gate must match the matcher: a status that is not a published one is refused, never an empty answer)", "entregada hoy", hoyCode)
	}
	if !strings.Contains(hoyErr, "entregada") || !strings.Contains(hoyErr, "licitacion") {
		t.Errorf("--status 'entregada hoy' does not name the published vocabulary: %s", hoyErr)
	}
	_, refreshErr, refreshCode := runMain("housing", "promotions", "--refresh")
	if refreshCode != 2 {
		t.Errorf("--refresh: exit %d, want 2 (a no-op flag is refused, never silently ignored)", refreshCode)
	}
	if !strings.Contains(refreshErr, "--refresh") || !strings.Contains(refreshErr, "repositorio") {
		t.Errorf("--refresh refusal does not say why: %s", refreshErr)
	}
	_, offlineErr, offlineCode := runMain("vivienda", "promociones", "--offline")
	if offlineCode != 2 {
		t.Errorf("--offline: exit %d, want 2 (a no-op flag is refused, never silently ignored)", offlineCode)
	}
	if !strings.Contains(offlineErr, "--offline") || !strings.Contains(offlineErr, "repositorio") {
		t.Errorf("--offline refusal does not say why: %s", offlineErr)
	}
	emptyOut, _, emptyCode := runMain("housing", "promotions", "--neighbourhood", "playa san juan")
	if emptyCode != 0 || !strings.Contains(emptyOut, "Sin promociones") {
		t.Errorf("a literal filter with no match: exit %d, want an honest empty answer (exit 0)", emptyCode)
	}
}

// TestHousingPromotionsRenderShowsBothDatesAndHistory pins the render of
// JD-A-002 and JD-A-001: when the two dates of a piece differ, the render
// shows both and says which is which (meta = article:published_time,
// texto = the dateline inside the text); when they coincide, one; and
// the earlier evidence of a multi-evidence entry is marked as history —
// the state served is the one the latest evidence states.
func TestHousingPromotionsRenderShowsBothDatesAndHistory(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHousingPromotionsText(&buf, sampleHousingPromotionsResult(t)); err != nil {
		t.Fatalf("renderHousingPromotionsText: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"Evidencia (noticia, meta 2025-12-15, texto 2025-12-13)",
		"Evidencia (noticia, meta 2026-04-01, texto 2026-03-31)",
		"evidencia anterior",
		"el estado servido es el de la última evidencia",
		"Evidencia (noticia, 2025-03-13):",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the render misses %q:\n%s", want, out)
		}
	}
}
