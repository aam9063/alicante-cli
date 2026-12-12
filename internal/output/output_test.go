package output_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
)

var update = flag.Bool("update", false, "rewrite golden files instead of comparing")

func golden(name string, got []byte) []byte {
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			panic(err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			panic(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return want
}

func compareGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	want := golden(name, got)
	if want == nil {
		if *update {
			return
		}
		t.Fatalf("golden file testdata/%s is missing; run go test ./internal/output -run Golden -update", name)
	}
	if !bytes.Equal(want, got) {
		t.Errorf("output does not match golden testdata/%s:\n--- want ---\n%s\n--- got ---\n%s", name, want, got)
	}
}

// exampleMeta returns the meta block of ARRANQUE §6.1 with age_seconds
// computed against a fixed clock, so tests stay deterministic.
func exampleMeta() output.Meta {
	m := output.Meta{
		Source:      "SRC-OPO",
		SourceURL:   "https://w3.alicante.es/rrhh/oposiciones/",
		RetrievedAt: "2026-12-10T09:12:03+01:00",
		Attribution: "Ayuntamiento de Alicante",
	}
	return m.WithAge(time.Date(2026, 12, 10, 9, 12, 3, 0, time.FixedZone("CET", 3600)))
}

func compactJSON(t *testing.T, raw []byte) string {
	t.Helper()
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		t.Fatalf("compacting %s: %v", raw, err)
	}
	return buf.String()
}

func TestEnvelopeContract(t *testing.T) {
	env := output.Envelope{
		Data: []json.RawMessage{[]byte(`{"id":"2025/34","title":"Técnico de Informática"}`)},
		Meta: exampleMeta(),
	}
	var buf bytes.Buffer
	if err := output.JSON(&buf, env); err != nil {
		t.Fatalf("JSON: %v", err)
	}

	var got struct {
		SchemaVersion string            `json:"schema_version"`
		Data          []json.RawMessage `json:"data"`
		Meta          struct {
			Source      string  `json:"source"`
			SourceURL   string  `json:"source_url"`
			RetrievedAt string  `json:"retrieved_at"`
			PublishedAt *string `json:"published_at"`
			AgeSeconds  *int64  `json:"age_seconds"`
			Stale       bool    `json:"stale"`
			License     *string `json:"license"`
			Attribution string  `json:"attribution"`
			Notice      *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v\nraw: %s", err, buf.String())
	}
	if got.SchemaVersion != "1" {
		t.Errorf("schema_version = %q, want \"1\" (P-09)", got.SchemaVersion)
	}
	if len(got.Data) != 1 {
		t.Fatalf("data has %d items, want 1", len(got.Data))
	}
	// Data items keep the envelope's indentation (the encoder indents nested
	// JSON), so they are compared as JSON values, not as raw bytes.
	if compactJSON(t, got.Data[0]) != `{"id":"2025/34","title":"Técnico de Informática"}` {
		t.Errorf("data = %s", got.Data[0])
	}
	m := got.Meta
	if m.Source != "SRC-OPO" || m.SourceURL != "https://w3.alicante.es/rrhh/oposiciones/" {
		t.Errorf("source attribution missing: %+v", m)
	}
	if m.RetrievedAt != "2026-12-10T09:12:03+01:00" {
		t.Errorf("retrieved_at = %q", m.RetrievedAt)
	}
	if m.PublishedAt != nil {
		t.Errorf("published_at = %v, want null", *m.PublishedAt)
	}
	if m.AgeSeconds == nil || *m.AgeSeconds != 0 {
		t.Errorf("age_seconds = %v, want 0", m.AgeSeconds)
	}
	if m.Stale {
		t.Errorf("stale = true, want false")
	}
	if m.License != nil {
		t.Errorf("license = %v, want null", *m.License)
	}
	if m.Attribution != "Ayuntamiento de Alicante" {
		t.Errorf("attribution = %q", m.Attribution)
	}
	if m.Notice != nil {
		t.Errorf("notice = %v, want null", *m.Notice)
	}
}

func TestEnvelopeForcesSchemaVersion(t *testing.T) {
	env := output.Envelope{SchemaVersion: "9", Meta: output.Meta{}}
	var buf bytes.Buffer
	if err := output.JSON(&buf, env); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got["schema_version"] != "1" {
		t.Errorf("schema_version = %v, want \"1\"", got["schema_version"])
	}
}

func TestEnvelopeNilDataIsArray(t *testing.T) {
	var buf bytes.Buffer
	if err := output.JSON(&buf, output.Envelope{Meta: output.Meta{}}); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	raw := buf.String()
	if !strings.Contains(raw, `"data": []`) {
		t.Errorf("nil data must render as an empty array, got: %s", raw)
	}
	if strings.Contains(raw, `"data": null`) {
		t.Errorf("nil data must not render as null, got: %s", raw)
	}
}

// TestJSONLEachLineIsCompleteEnvelope pins the owner decision for CORE-01:
// every line of --jsonl is a full §6.1 envelope
// {"schema_version":"1","data":[<one item>],"meta":{...}}, so an agent that
// starts reading mid-stream still sees source, retrieved_at, age_seconds and
// stale (P-08). A line emitted without meta fails this test.
func TestJSONLEachLineIsCompleteEnvelope(t *testing.T) {
	env := output.Envelope{
		Data: []json.RawMessage{
			[]byte(`{"id":"a"}`),
			[]byte(`{"id":"b"}`),
		},
		Meta: exampleMeta(),
	}
	var buf bytes.Buffer
	if err := output.JSONL(&buf, env); err != nil {
		t.Fatalf("JSONL: %v", err)
	}
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("JSONL produced %d lines, want 2: %q", len(lines), buf.String())
	}
	want := []string{"a", "b"}
	for i, line := range lines {
		var top map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &top); err != nil {
			t.Fatalf("line %d is not valid JSON: %v\nraw: %s", i, err, line)
		}
		for _, key := range []string{"schema_version", "data", "meta"} {
			if _, ok := top[key]; !ok {
				t.Errorf("line %d is missing %q; every line must be a complete envelope", i, key)
			}
		}
		var envLine output.Envelope
		if err := json.Unmarshal([]byte(line), &envLine); err != nil {
			t.Fatalf("line %d does not decode as an Envelope: %v\nraw: %s", i, err, line)
		}
		if envLine.SchemaVersion != "1" {
			t.Errorf("line %d schema_version = %q, want \"1\" (P-09)", i, envLine.SchemaVersion)
		}
		if len(envLine.Data) != 1 {
			t.Errorf("line %d data has %d items, want exactly one", i, len(envLine.Data))
			continue
		}
		if compactJSON(t, envLine.Data[0]) != fmt.Sprintf(`{"id":%q}`, want[i]) {
			t.Errorf("line %d data = %s", i, envLine.Data[0])
		}
		// Presence via the raw map: a meta omitted from the line must fail,
		// which a decoded zero-value struct could never detect.
		var meta map[string]json.RawMessage
		if err := json.Unmarshal(top["meta"], &meta); err != nil {
			t.Fatalf("line %d meta does not decode as an object: %v", i, err)
		}
		for _, key := range []string{"source", "retrieved_at", "age_seconds", "stale"} {
			if _, ok := meta[key]; !ok {
				t.Errorf("line %d meta is missing %q; a line without meta must fail (P-08)", i, key)
			}
		}
		if envLine.Meta.Source != "SRC-OPO" {
			t.Errorf("line %d meta.source = %q", i, envLine.Meta.Source)
		}
		if envLine.Meta.RetrievedAt != "2026-12-10T09:12:03+01:00" {
			t.Errorf("line %d meta.retrieved_at = %q", i, envLine.Meta.RetrievedAt)
		}
		if envLine.Meta.AgeSeconds == nil || *envLine.Meta.AgeSeconds != 0 {
			t.Errorf("line %d meta.age_seconds = %v, want 0", i, envLine.Meta.AgeSeconds)
		}
		if envLine.Meta.Stale {
			t.Errorf("line %d meta.stale = true, want false", i)
		}
	}
}

func TestJSONLEmptyData(t *testing.T) {
	var buf bytes.Buffer
	if err := output.JSONL(&buf, output.Envelope{Meta: output.Meta{}}); err != nil {
		t.Fatalf("JSONL: %v", err)
	}
	if buf.Len() != 0 {
		t.Errorf("JSONL with no data must write nothing, got %q", buf.String())
	}
}

func TestWithAge(t *testing.T) {
	retrieved := "2026-12-10T09:12:03+01:00"
	loc := time.FixedZone("CET", 3600)
	cases := []struct {
		name string
		now  time.Time
		want *int64
	}{
		{"same instant", time.Date(2026, 12, 10, 9, 12, 3, 0, loc), ptrInt64(0)},
		{"two minutes later", time.Date(2026, 12, 10, 9, 14, 3, 0, loc), ptrInt64(120)},
		{"clock skew clamps to zero", time.Date(2026, 12, 10, 9, 10, 3, 0, loc), ptrInt64(0)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := output.Meta{RetrievedAt: retrieved}.WithAge(c.now)
			if m.AgeSeconds == nil || *m.AgeSeconds != *c.want {
				t.Errorf("age_seconds = %v, want %d", m.AgeSeconds, *c.want)
			}
		})
	}
	t.Run("unparsable retrieved_at gives null", func(t *testing.T) {
		m := output.Meta{RetrievedAt: "not a date"}.WithAge(time.Now())
		if m.AgeSeconds != nil {
			t.Errorf("age_seconds = %d, want null", *m.AgeSeconds)
		}
	})
}

func ptrInt64(v int64) *int64 { return &v }

func TestStdoutCarriesOnlyTheResult(t *testing.T) {
	var stdout, stderr bytes.Buffer
	env := output.Envelope{Data: []json.RawMessage{[]byte(`{"id":"x"}`)}, Meta: exampleMeta()}
	if err := output.JSON(&stdout, env); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	if err := output.Warnf(&stderr, "aviso: caché caducada"); err != nil {
		t.Fatalf("Warnf: %v", err)
	}
	if strings.Contains(stdout.String(), "aviso") {
		t.Errorf("stdout carries diagnostics: %s", stdout.String())
	}
	if strings.Contains(stderr.String(), `{"schema_version"`) {
		t.Errorf("stderr carries the result: %s", stderr.String())
	}
	if !strings.HasSuffix(stderr.String(), "\n") {
		t.Errorf("diagnostic line must end with a newline, got %q", stderr.String())
	}
}

func TestDiagfWritesStderr(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	orig := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = orig }()
	if err := output.Diagf("diag: %d", 42); err != nil {
		t.Fatalf("Diagf: %v", err)
	}
	w.Close()
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		t.Fatalf("read: %v", err)
	}
	if buf.String() != "diag: 42\n" {
		t.Errorf("Diagf wrote %q, want %q", buf.String(), "diag: 42\n")
	}
}

func TestGoldenSuccessShapes(t *testing.T) {
	data := []json.RawMessage{
		[]byte(`{"id":"2025/34","title":"Técnico de Informática","status":"listas_definitivas"}`),
		[]byte(`{"id":"2025/35","title":"Agente de la Policía Local","status":"plazo_instancias"}`),
	}
	meta := exampleMeta()

	var full bytes.Buffer
	if err := output.JSON(&full, output.Envelope{Data: data[:1], Meta: meta}); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	compareGolden(t, "ok_envelope.json", full.Bytes())

	var jsonl bytes.Buffer
	if err := output.JSONL(&jsonl, output.Envelope{Data: data, Meta: meta}); err != nil {
		t.Fatalf("JSONL: %v", err)
	}
	compareGolden(t, "ok_jsonl.jsonl", jsonl.Bytes())

	var empty bytes.Buffer
	if err := output.JSON(&empty, output.Envelope{Meta: meta}); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	compareGolden(t, "ok_empty.json", empty.Bytes())

	var emptyJSONL bytes.Buffer
	if err := output.JSONL(&emptyJSONL, output.Envelope{Meta: meta}); err != nil {
		t.Fatalf("JSONL: %v", err)
	}
	compareGolden(t, "ok_jsonl_empty.jsonl", emptyJSONL.Bytes())
}

// TestGoldenErrorPerExitCode pins one error envelope per exit code of
// ARRANQUE §6.3 (codes 1 to 7; code 130 is an interruption without envelope).
func TestGoldenErrorPerExitCode(t *testing.T) {
	cases := []struct {
		code    int
		typ     errs.Type
		message string
		handoff bool
	}{
		{1, errs.TypeInternal, "this message is never shown", false},
		{2, errs.TypeConfirmationRequired, "Presentar el formulario exige --confirm después de tu sí.", false},
		{3, errs.TypeAuthRequired, "Este trámite exige identificarse.", true},
		{4, errs.TypeNotFound, "No se ha encontrado la convocatoria 2025/34.", false},
		{5, errs.TypeRateLimited, "La sede está limitando las peticiones (429). Reinténtalo dentro de unos minutos.", false},
		{6, errs.TypeNetwork, "No hay conexión y no hay caché para esta fuente.", false},
		{7, errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado de forma. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=La%20web%20ha%20cambiado", false},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("exit_%d", c.code), func(t *testing.T) {
			e := errs.New(c.typ, c.message)
			if c.handoff {
				h := output.NewHandoff(
					"https://sedeelectronica.alicante.es/carpeta",
					"Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
					[]string{"clave", "certificate"},
					output.LevelHigh,
					output.ClaveUnknown,
				)
				h.Alternatives = []output.Alternative{{Method: "certificate", URL: "https://sedeelectronica.alicante.es/certificado"}}
				e.Handoff = &h
			}
			var buf bytes.Buffer
			if err := errs.JSON(&buf, e); err != nil {
				t.Fatalf("JSON: %v", err)
			}
			compareGolden(t, fmt.Sprintf("error_exit%d.json", c.code), buf.Bytes())
		})
	}
}

func TestHandoffShape(t *testing.T) {
	h := output.NewHandoff(
		"https://sedeelectronica.alicante.es/...",
		"Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
		[]string{"clave", "certificate"},
		output.LevelHigh,
		output.ClaveUnknown,
	)
	checked := "2026-12-10T09:12:03+01:00"
	h.CheckedAt = &checked
	b, err := json.Marshal(h)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, key := range []string{"required", "level", "methods", "url", "alternatives", "instructions", "clave_status", "checked_at"} {
		if _, ok := got[key]; !ok {
			t.Errorf("handoff is missing key %q (S5)", key)
		}
	}
	if len(got) != 8 {
		t.Errorf("handoff has %d keys, want 8: %v", len(got), got)
	}
	if got["required"] != true {
		t.Errorf("required = %v, want true", got["required"])
	}
	if got["level"] != "high" {
		t.Errorf("level = %v, want high", got["level"])
	}
	if got["clave_status"] != "unknown" {
		t.Errorf("clave_status = %v, want unknown by default", got["clave_status"])
	}
	methods, ok := got["methods"].([]any)
	if !ok || len(methods) != 2 {
		t.Errorf("methods = %v, want [clave certificate]", got["methods"])
	}
}

func TestHandoffNilSlicesRenderAsEmptyArrays(t *testing.T) {
	h := output.NewHandoff("https://sedeelectronica.alicante.es/...", "Identifícate tú.", nil, output.LevelHigh, output.ClaveUnknown)
	b, err := json.Marshal(h)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	raw := string(b)
	if strings.Contains(raw, `"methods":null`) {
		t.Errorf("methods renders as null: %s", raw)
	}
	if strings.Contains(raw, `"alternatives":null`) {
		t.Errorf("alternatives renders as null: %s", raw)
	}
}

func TestClaveStatusValues(t *testing.T) {
	for _, s := range []string{"ok", "degraded", "down", "unknown"} {
		if !output.IsValidClaveStatus(output.ClaveStatus(s)) {
			t.Errorf("IsValidClaveStatus(%q) = false, want true", s)
		}
	}
	if output.IsValidClaveStatus("maybe") {
		t.Errorf("IsValidClaveStatus(maybe) = true, want false")
	}
}

// TestNewHandoffNormalizesEnums pins that the constructor closes the two
// enums of §6.4: an unrecognised ClaveStatus becomes "unknown" and an
// unrecognised level becomes "high".
func TestNewHandoffNormalizesEnums(t *testing.T) {
	h := output.NewHandoff(
		"https://sedeelectronica.alicante.es/...",
		"Identifícate tú.",
		[]string{"clave"},
		"top secret",
		output.ClaveStatus("maybe"),
	)
	if h.Level != output.LevelHigh {
		t.Errorf("invalid level became %q, want %q", h.Level, output.LevelHigh)
	}
	if h.ClaveStatus != output.ClaveUnknown {
		t.Errorf("invalid clave status became %q, want %q", h.ClaveStatus, output.ClaveUnknown)
	}
	valid := output.NewHandoff(
		"https://sedeelectronica.alicante.es/...",
		"Identifícate tú.",
		[]string{"clave"},
		output.LevelMedium,
		output.ClaveDegraded,
	)
	if valid.Level != output.LevelMedium || valid.ClaveStatus != output.ClaveDegraded {
		t.Errorf("valid values were rewritten: level %q, clave_status %q", valid.Level, valid.ClaveStatus)
	}
}

// TestJSONDoesNotMutateCallerData pins that rendering compacts a copy of the
// data items: the caller's slice and its backing array stay untouched.
func TestJSONDoesNotMutateCallerData(t *testing.T) {
	data := []json.RawMessage{
		[]byte("{  \"id\" : \"a\" , \"extra\": [ 1, 2 ] }"),
		[]byte("{\"id\":\"b\"}"),
	}
	original := make([]json.RawMessage, len(data))
	for i, item := range data {
		original[i] = append([]byte(nil), item...)
	}
	var buf bytes.Buffer
	if err := output.JSON(&buf, output.Envelope{Data: data, Meta: output.Meta{}}); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	for i, item := range data {
		if !bytes.Equal(item, original[i]) {
			t.Errorf("render mutated data[%d]: got %s, want %s", i, item, original[i])
		}
	}
	// The rendered envelope must still be compacted per item.
	if !strings.Contains(buf.String(), `"id": "a"`) {
		t.Errorf("rendered envelope lost the data item: %s", buf.String())
	}
}
