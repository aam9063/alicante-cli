package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// doctorGoldenTime is the fixed moment the goldens pin.
func doctorGoldenTime() time.Time {
	return time.Date(2026, 12, 13, 9, 0, 0, 0, time.FixedZone("CET", 3600))
}

// sampleDoctorResult builds the deterministic diagnosis the goldens pin: one
// check of each status, the way the four groups render.
func sampleDoctorResult() app.DoctorResult {
	size := int64(972 * 1024)
	return app.DoctorResult{
		Version: "0.1.0",
		GOOS:    "linux",
		GOARCH:  "amd64",
		Go:      "go1.26.12",
		Checks: []app.DoctorCheck{
			{ID: "version", Status: app.DoctorOK, Detail: "Binario alicante-cli 0.1.0"},
			{ID: "runtime", Status: app.DoctorOK, Detail: "Compilado para linux/amd64 con go1.26.12"},
			{ID: "config", Status: app.DoctorOK, Detail: "La configuración local: existe (712 B).", Path: "/home/persona/.config/alicante-cli/config.toml", Bytes: intPtr(712)},
			{ID: "profiles", Status: app.DoctorMissing, Detail: "Los perfiles de cita (opcional): no existe todavía; se crea cuando haga falta.", Path: "/home/persona/.config/alicante-cli/profiles.toml"},
			{ID: "data", Status: app.DoctorOK, Detail: "La base local (índice de normativa y estado de las vigilancias): existe (972.0 KB).", Path: "/home/persona/.local/share/alicante-cli/alicante.db", Bytes: &size},
			{ID: "clave", Status: app.DoctorUnchecked, Detail: "Cl@ve no se comprueba desde aquí: el CLI nunca la consulta por su cuenta."},
			{ID: "schemas", Status: app.DoctorOK, Detail: "El binario lleva 48 esquemas del contrato (`alicante schema NOMBRE`)."},
		},
		Meta: output.Meta{
			Source:      "doctor",
			SourceURL:   "local://alicante-cli/doctor",
			RetrievedAt: doctorGoldenTime().Format(time.RFC3339),
			Attribution: "Ayuntamiento de Alicante",
		}.WithAge(doctorGoldenTime()),
	}
}

func intPtr(n int64) *int64 { return &n }

// TestGoldenDoctorText pins the readable diagnosis: the groups in the order a
// person reads them (problems first) and one line per check.
func TestGoldenDoctorText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderDoctorTextR(&buf, sampleDoctorResult()); err != nil {
		t.Fatalf("renderDoctorText: %v", err)
	}
	checkGolden(t, "doctor.txt", buf.String())
}

// TestGoldenDoctorJSON pins the envelope with the diagnosis as the item.
func TestGoldenDoctorJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderDoctorJSON(&buf, sampleDoctorResult()); err != nil {
		t.Fatalf("renderDoctorJSON: %v", err)
	}
	checkGolden(t, "doctor.json", buf.String())
}

// TestDoctorValidatesAgainstItsSchema: the item validates against
// schemas/doctor.json (P-09).
func TestDoctorValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "doctor.json"))
	if err != nil {
		t.Fatalf("reading schemas/doctor.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/doctor.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AddResource("schemas/doctor.json", doc)
	sch, err := compiler.Compile("schemas/doctor.json")
	if err != nil {
		t.Fatalf("compiling schemas/doctor.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderDoctorJSON(&buf, sampleDoctorResult()); err != nil {
		t.Fatalf("renderDoctorJSON: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("the answer is not an envelope: %v", err)
	}
	for i, raw := range envelope.Data {
		parsed, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("parsing item %d: %v", i, err)
		}
		if err := sch.Validate(parsed); err != nil {
			t.Errorf("item %d does not validate against schemas/doctor.json: %v", i, err)
		}
	}
}

// TestDoctorRefusesArguments: the row takes none.
func TestDoctorRefusesArguments(t *testing.T) {
	stdout, stderr, code := runMain("doctor", "algo")
	if code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "algo") {
		t.Errorf("stderr = %q, want the argument it refused", stderr)
	}
}
