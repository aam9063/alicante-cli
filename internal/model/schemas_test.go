package model

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// The schemas under schemas/ are the contract of the model (P-09). These
// tests compile them once and validate real marshaled output against them;
// this is the "Validación en CI" criterion of MODEL-01.

const schemaIDPrefix = "https://raw.githubusercontent.com/aam9063/alicante-cli/dev/schemas/"

var (
	compiledSchemas map[string]*jsonschema.Schema
	compileOnce     sync.Once
	compileErr      error
)

// loadSchemas compiles every schema file under schemas/ once. Each schema is
// standalone: no cross-file references.
func loadSchemas() (map[string]*jsonschema.Schema, error) {
	compileOnce.Do(func() {
		compiledSchemas = map[string]*jsonschema.Schema{}
		compiler := jsonschema.NewCompiler()
		compiler.AssertFormat()
		for _, name := range schemaNames() {
			f, err := os.Open(filepath.Join("..", "..", "schemas", name+".json"))
			if err != nil {
				compileErr = err
				return
			}
			doc, err := jsonschema.UnmarshalJSON(f)
			f.Close()
			if err != nil {
				compileErr = err
				return
			}
			if err := compiler.AddResource(schemaIDPrefix+name+".json", doc); err != nil {
				compileErr = err
				return
			}
		}
		for name := range sampleBuilders {
			sch, err := compiler.Compile(schemaIDPrefix + name + ".json")
			if err != nil {
				compileErr = err
				return
			}
			compiledSchemas[name] = sch
		}
		for _, name := range []string{"envelope", "handoff", "holiday-check"} {
			sch, err := compiler.Compile(schemaIDPrefix + name + ".json")
			if err != nil {
				compileErr = err
				return
			}
			compiledSchemas[name] = sch
		}
	})
	return compiledSchemas, compileErr
}

// schemaNames lists the schema files the contract must have: one per public
// entity, plus the response envelope and the handoff object.
func schemaNames() []string {
	names := []string{"envelope", "handoff", "holiday-check"}
	for name := range sampleBuilders {
		names = append(names, name)
	}
	return names
}

// validateData renders one entity inside the real response envelope (built
// with internal/output, the single owner of the §6.1 contract) and validates
// the rendered output against schemas/envelope.json and the entity itself
// against schemas/<entity>.json.
func validateData(t *testing.T, name string, build func(full bool) Entity) {
	t.Helper()
	schemas, err := loadSchemas()
	if err != nil {
		t.Fatalf("compiling schemas: %v", err)
	}
	envSchema, ok := schemas["envelope"]
	if !ok {
		t.Fatal("schemas/envelope.json is missing")
	}
	entitySchema, ok := schemas[name]
	if !ok {
		t.Fatalf("schema for %s is missing", name)
	}
	for _, full := range []bool{false, true} {
		b := renderEnvelope(t, build(full))

		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s (full=%v): %v", name, full, err)
		}
		if err := envSchema.Validate(doc); err != nil {
			t.Errorf("%s (full=%v) does not validate against schemas/envelope.json: %v", name, full, err)
		}

		var envelope map[string]json.RawMessage
		if err := json.Unmarshal(b, &envelope); err != nil {
			t.Fatalf("%s (full=%v): %v", name, full, err)
		}
		var data []json.RawMessage
		if err := json.Unmarshal(envelope["data"], &data); err != nil {
			t.Fatalf("%s (full=%v): %v", name, full, err)
		}
		if len(data) != 1 {
			t.Fatalf("%s (full=%v): envelope must carry exactly one entity", name, full)
		}
		item, err := jsonschema.UnmarshalJSON(bytes.NewReader(data[0]))
		if err != nil {
			t.Fatalf("%s (full=%v): %v", name, full, err)
		}
		if err := entitySchema.Validate(item); err != nil {
			t.Errorf("%s (full=%v) does not validate against schemas/%s.json: %v", name, full, name, err)
		}
	}
}

// TestRealOutputValidatesAgainstSchemas validates the real marshaled output
// of every public entity, with its optional fields both unset and filled,
// against the JSON Schema files under schemas/.
func TestRealOutputValidatesAgainstSchemas(t *testing.T) {
	for name, build := range sampleBuilders {
		validateData(t, name, build)
	}
}

// TestHousingPromotionUnknownStateIsValid checks the conditional invariant of
// AGENTS §5.1: when no state is published the promotion renders with status,
// status_date and evidence null and the schema accepts it; a parser must never
// have to invent a state to satisfy the contract (P-04).
func TestHousingPromotionUnknownStateIsValid(t *testing.T) {
	validateData(t, "housing_promotion", func(bool) Entity { return sampleHousingPromotion(false) })
}

// TestAppointmentDocumentMaskKeepsLetters checks that a real mask whose last
// character is a letter still validates: DNI and NIE end in a letter. The
// exact mask shape is not frozen yet.
func TestAppointmentDocumentMaskKeepsLetters(t *testing.T) {
	a := sampleAppointment(true)
	a.DocumentMasked = ptr("***12A4*")
	validateData(t, "appointment", func(bool) Entity { return a })
}

// TestEnvelopeWithoutAgeSecondsValidates checks the envelope contract when the
// freshness is unknown: an AgeSeconds left nil renders as null (WithAge sets
// it only when it can parse retrieved_at), and the schema accepts that null.
func TestEnvelopeWithoutAgeSecondsValidates(t *testing.T) {
	schemas, err := loadSchemas()
	if err != nil {
		t.Fatalf("compiling schemas: %v", err)
	}
	b, err := json.Marshal(sampleNotice(true))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := output.JSON(&buf, output.Envelope{
		Data: []json.RawMessage{b},
		Meta: output.Meta{
			Source:      "SRC-OPO",
			SourceURL:   "https://w3.alicante.es/rrhh/oposiciones/",
			RetrievedAt: "2026-12-10T09:12:03+01:00",
			Attribution: "Ayuntamiento de Alicante",
		},
	}); err != nil {
		t.Fatal(err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if verr := schemas["envelope"].Validate(doc); verr != nil {
		t.Errorf("an envelope whose age is unknown does not validate against schemas/envelope.json: %v", verr)
	}
}

// TestHolidayCheckViewValidatesAgainstSchema validates the JSON shape of
// `holidays check` (model.HolidayCheckView, rendered by internal/cli)
// against schemas/holiday-check.json inside the real envelope, with the
// listed day both filled and null (P-04): the verdict of a working day
// carries no holiday.
func TestHolidayCheckViewValidatesAgainstSchema(t *testing.T) {
	schemas, err := loadSchemas()
	if err != nil {
		t.Fatalf("compiling schemas: %v", err)
	}
	checkSchema, ok := schemas["holiday-check"]
	if !ok {
		t.Fatal("schemas/holiday-check.json is missing")
	}
	envSchema, ok := schemas["envelope"]
	if !ok {
		t.Fatal("schemas/envelope.json is missing")
	}
	for _, full := range []bool{false, true} {
		b, err := json.Marshal(sampleHolidayCheckView(full))
		if err != nil {
			t.Fatalf("holiday-check (full=%v): %v", full, err)
		}
		var buf bytes.Buffer
		if err := output.JSON(&buf, output.Envelope{
			Data: []json.RawMessage{b},
			Meta: output.Meta{
				Source:      "SRC-SEDE",
				SourceURL:   "https://sedeelectronica.alicante.es/inhabiles.php",
				RetrievedAt: "2026-12-10T12:49:03+01:00",
				Attribution: "Ayuntamiento de Alicante",
			},
		}); err != nil {
			t.Fatalf("holiday-check (full=%v): %v", full, err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("holiday-check (full=%v): %v", full, err)
		}
		if verr := envSchema.Validate(doc); verr != nil {
			t.Errorf("holiday-check (full=%v) does not validate against schemas/envelope.json: %v", full, verr)
		}
		var envelope map[string]json.RawMessage
		if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
			t.Fatalf("holiday-check (full=%v): %v", full, err)
		}
		var data []json.RawMessage
		if err := json.Unmarshal(envelope["data"], &data); err != nil {
			t.Fatalf("holiday-check (full=%v): %v", full, err)
		}
		item, err := jsonschema.UnmarshalJSON(bytes.NewReader(data[0]))
		if err != nil {
			t.Fatalf("holiday-check (full=%v): %v", full, err)
		}
		if verr := checkSchema.Validate(item); verr != nil {
			t.Errorf("holiday-check (full=%v) does not validate against schemas/holiday-check.json: %v", full, verr)
		}
	}
}

// sampleHolidayCheckView builds a realistic check answer: full carries the
// listed day of the sample (the verdict inhabil with its holiday), the
// plain one is a working day (verdict habil, holiday null, P-04).
func sampleHolidayCheckView(full bool) HolidayCheckView {
	if full {
		h := sampleHoliday(true)
		return HolidayCheckView{Date: h.Date.String(), Verdict: "inhabil", Weekend: false, Holiday: &h}
	}
	return HolidayCheckView{Date: "2026-01-02", Verdict: "habil", Weekend: false, Holiday: nil}
}

// TestSchemaRejectsInvalidDocuments proves the schemas bite: each bad
// document must fail validation, so a model change that breaks the contract
// cannot slip through CI.
func TestSchemaRejectsInvalidDocuments(t *testing.T) {
	schemas, err := loadSchemas()
	if err != nil {
		t.Fatalf("compiling schemas: %v", err)
	}
	cases := []struct {
		name   string
		schema string
		doc    string
	}{
		{
			name:   "entity without id",
			schema: "notice",
			doc:    `{"source":"SRC-EDICTOS","source_url":"https://sedeelectronica.alicante.es/","retrieved_at":"2026-12-10T09:12:03+01:00","title":"t","category":"municipal","url":"https://sedeelectronica.alicante.es/es/edictos/1","raw_title":"t"}`,
		},
		{
			name:   "category outside the enum",
			schema: "notice",
			doc:    `{"id":"1","source":"SRC-EDICTOS","source_url":"https://sedeelectronica.alicante.es/","retrieved_at":"2026-12-10T09:12:03+01:00","title":"t","category":"boca","url":"https://sedeelectronica.alicante.es/es/edictos/1","raw_title":"t"}`,
		},
		{
			name:   "invented field",
			schema: "notice",
			doc:    `{"id":"1","source":"SRC-EDICTOS","source_url":"https://sedeelectronica.alicante.es/","retrieved_at":"2026-12-10T09:12:03+01:00","title":"t","category":"municipal","url":"https://sedeelectronica.alicante.es/es/edictos/1","raw_title":"t","conclusion":"cumple"}`,
		},
		{
			name:   "document returned without the mask",
			schema: "appointment",
			doc:    `{"id":"1","source":"SRC-CITA","source_url":"https://citaprevia.alicante.es/citaprevia/","retrieved_at":"2026-12-10T09:12:03+01:00","code":"1","service_code":"PAD-1","date":"2026-12-15","time":"10:30","office":"Casa de Mediodía","status":"confirmada","document_masked":"12345678Z"}`,
		},
		{
			name:   "date without ISO 8601 form",
			schema: "holiday",
			doc:    `{"id":"1","source":"SRC-SEDE","source_url":"https://sedeelectronica.alicante.es/","retrieved_at":"2026-12-10T09:12:03+01:00","date":"10-12-2026","scope":"nacional","name":"Natividad del Señor"}`,
		},
		{
			name:   "date in the zero Go year",
			schema: "holiday",
			doc:    `{"id":"1","source":"SRC-SEDE","source_url":"https://sedeelectronica.alicante.es/","retrieved_at":"2026-12-10T09:12:03+01:00","date":"0001-01-01","scope":"nacional","name":"Natividad del Señor"}`,
		},
		{
			name:   "holiday check with a verdict outside the vocabulary",
			schema: "holiday-check",
			doc:    `{"date":"2026-01-02","verdict":"quizas","weekend":false,"holiday":null}`,
		},
		{
			name:   "appointment with an empty status",
			schema: "appointment",
			doc:    `{"id":"1","source":"SRC-CITA","source_url":"https://citaprevia.alicante.es/citaprevia/","retrieved_at":"2026-12-10T09:12:03+01:00","code":"1","service_code":"PAD-1","date":"2026-12-15","time":"10:30","office":"Casa de Mediodía","status":""}`,
		},
		{
			name:   "job call with an empty status",
			schema: "job_call",
			doc:    `{"id":"1","source":"SRC-OPO","source_url":"https://w3.alicante.es/rrhh/oposiciones/","retrieved_at":"2026-12-10T09:12:03+01:00","year":2026,"title":"t","status":""}`,
		},
		{
			name:   "job call history entry with an empty status",
			schema: "job_call",
			doc:    `{"id":"1","source":"SRC-OPO","source_url":"https://w3.alicante.es/rrhh/oposiciones/","retrieved_at":"2026-12-10T09:12:03+01:00","year":2026,"title":"t","status":"publicacion_bases","status_history":[{"status":"","date":"2026-10-02T09:00:00+01:00"}]}`,
		},
		{
			name:   "deadline with an empty status",
			schema: "deadline",
			doc:    `{"id":"1","source":"SRC-SEDE","source_url":"https://sedeelectronica.alicante.es/","retrieved_at":"2026-12-10T09:12:03+01:00","title":"Plazo de alegaciones","status":""}`,
		},
		{
			name:   "envelope with a wrong schema_version",
			schema: "envelope",
			doc:    `{"schema_version":"2","data":[{"id":"1","source":"SRC-EDICTOS","source_url":"https://sedeelectronica.alicante.es/","retrieved_at":"2026-12-10T09:12:03+01:00","title":"t","category":"municipal","url":"https://sedeelectronica.alicante.es/es/edictos/1","raw_title":"t"}],"meta":{"source":"SRC-EDICTOS","source_url":"https://sedeelectronica.alicante.es/","retrieved_at":"2026-12-10T09:12:03+01:00","published_at":null,"age_seconds":0,"stale":false,"license":null,"attribution":"Ayuntamiento de Alicante","notice":null}}`,
		},
		{
			name:   "envelope data that is not an array",
			schema: "envelope",
			doc:    `{"schema_version":"1","data":{"id":"1"},"meta":{"source":"SRC-EDICTOS","source_url":"https://sedeelectronica.alicante.es/","retrieved_at":"2026-12-10T09:12:03+01:00","published_at":null,"age_seconds":0,"stale":false,"license":null,"attribution":"Ayuntamiento de Alicante","notice":null}}`,
		},
		{
			name:   "promotion without status_date",
			schema: "housing_promotion",
			doc:    `{"id":"1","source":"SRC-PROMO","source_url":"https://www.alicante.es/es/noticias","retrieved_at":"2026-12-10T09:12:03+01:00","name":"San Gabriel","status":"en_obras","evidence":[{"url":"https://www.alicante.es/es/noticias/1","date":"2026-10-30","kind":"noticia"}]}`,
		},
		{
			name:   "promotion without evidence",
			schema: "housing_promotion",
			doc:    `{"id":"1","source":"SRC-PROMO","source_url":"https://www.alicante.es/es/noticias","retrieved_at":"2026-12-10T09:12:03+01:00","name":"San Gabriel","status":"en_obras","status_date":"2026-11-01","evidence":[]}`,
		},
		{
			name:   "regulation without the publication flag",
			schema: "regulation",
			doc:    `{"id":"1","source":"SRC-NORMA","source_url":"https://www.alicante.es/es/normativa/","retrieved_at":"2026-12-10T09:12:03+01:00","title":"Ordenanza fiscal","kind":"ordenanza_fiscal"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sch, ok := schemas[tc.schema]
			if !ok {
				t.Fatalf("schema %s is missing", tc.schema)
			}
			doc, err := jsonschema.UnmarshalJSON(bytes.NewReader([]byte(tc.doc)))
			if err != nil {
				t.Fatal(err)
			}
			if verr := sch.Validate(doc); verr == nil {
				t.Errorf("schemas/%s.json accepted an invalid document: %s", tc.schema, tc.doc)
			}
		})
	}
}

// TestAccessHandoffValidatesAgainstHandoffSchema: the handoff SEDE-04 builds
// inside the access answer is the handoff object of §6.4, validated against
// its own schema, with the two shapes the task fixes (Cl@ve never consulted,
// checked_at null) and the alternative filled (SEDE-04, T2).
func TestAccessHandoffValidatesAgainstHandoffSchema(t *testing.T) {
	schemas, err := loadSchemas()
	if err != nil {
		t.Fatalf("compiling schemas: %v", err)
	}
	schema, ok := schemas["handoff"]
	if !ok {
		t.Fatal("schemas/handoff.json is missing")
	}
	for _, full := range []bool{false, true} {
		b, err := json.Marshal(sampleAccessLink(full).Handoff)
		if err != nil {
			t.Fatalf("marshal handoff (full=%v): %v", full, err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("unmarshal handoff (full=%v): %v", full, err)
		}
		if verr := schema.Validate(doc); verr != nil {
			t.Errorf("the handoff of the access answer (full=%v) does not validate against schemas/handoff.json: %v", full, verr)
		}
	}
}
