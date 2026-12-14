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

// housingFixtureServer serves the three committed captures the way the
// portal serves them; the host is 127.0.0.1, the only host a test may
// touch (ARRANQUE §10).
func housingFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(name string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "vivienda", name))
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", name, err)
		}
		return body
	}
	programmes := read("alquiler-viviendas-sociales.html")
	census := read("censo-solicitud-inscripcion.html")
	bases := read("bases-censo-demandantes-vivienda.pdf")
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
		{"unknown subcommand", []string{"housing", "census"}},
		{"unknown alias path", []string{"vivienda", "promociones"}},
		{"missing programme", []string{"housing", "requirements"}},
		{"missing programme on alias", []string{"vivienda", "requisitos"}},
		{"json with jsonl", []string{"housing", "programs", "--json", "--jsonl"}},
		{"negative limit", []string{"housing", "programs", "--limit", "-1", "--json"}},
		{"grep on the listing", []string{"housing", "programs", "--grep", "jovenes"}},
		{"grep on the answer", []string{"housing", "requirements", "general", "--grep", "jovenes"}},
		{"limit on the answer", []string{"housing", "requirements", "general", "--limit", "1"}},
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
