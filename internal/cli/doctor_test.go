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
			{ID: "tramitar-sessions", Status: app.DoctorOK, Detail: "No hay sesiones de tramitar abiertas.", Path: "/home/persona/.local/share/alicante-cli/sesiones"},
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

// doctorTestBase points the local paths of the process at a scratch tree and
// answers its base: the app dir is <base>/alicante-cli for config, data and
// cache alike.
func doctorTestBase(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", base)
	t.Setenv("XDG_DATA_HOME", base)
	t.Setenv("XDG_CACHE_HOME", base)
	t.Setenv("ALICANTE_BROWSER_CDP", "")
	return base
}

// placeCLITramitarSession lays out one session the way a real session leaves
// it: 0700 directories with 0600 files, a profile and a nested capture.
func placeCLITramitarSession(t *testing.T, appDir, id string) string {
	t.Helper()
	dir := filepath.Join(appDir, "sesiones", id)
	if err := os.MkdirAll(filepath.Join(dir, "perfil"), 0o700); err != nil {
		t.Fatalf("creating the profile dir: %v", err)
	}
	nested := filepath.Join(dir, "capturas", "anidada")
	if err := os.MkdirAll(nested, 0o700); err != nil {
		t.Fatalf("creating the nested captures dir: %v", err)
	}
	record := `{"id":"` + id + `","tramite_id":"empadronamiento","tramite_name":"Certificado de empadronamiento","provider":"cdp","created_at":"2026-12-21T10:00:00Z","expires_at":"2026-12-21T10:20:00Z","ttl_minutes":20,"phase":"form","sede_domains":["sede.ejemplo.es"]}`
	if err := os.WriteFile(filepath.Join(dir, "sesion.json"), []byte(record), 0o600); err != nil {
		t.Fatalf("writing the record: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "conexion"), []byte("ws://127.0.0.1:9222/devtools/browser/fake-id\n"), 0o600); err != nil {
		t.Fatalf("writing the connection file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nested, "captura-1.png"), []byte("png"), 0o600); err != nil {
		t.Fatalf("writing the nested capture: %v", err)
	}
	return dir
}

// TestDoctorCleanRemovesTheTramitarSessions: `doctor --clean` deletes the
// whole sesiones tree and leaves the config, the cache and the data DB alone.
func TestDoctorCleanRemovesTheTramitarSessions(t *testing.T) {
	base := doctorTestBase(t)
	appDir := filepath.Join(base, "alicante-cli")
	if err := os.MkdirAll(appDir, 0o700); err != nil {
		t.Fatalf("creating the app dir: %v", err)
	}
	configPath := filepath.Join(appDir, "config.toml")
	dataPath := filepath.Join(appDir, "alicante.db")
	cachePath := filepath.Join(appDir, "cache.json")
	for p, body := range map[string]string{configPath: "lang = \"es\"\n", dataPath: "sqlite", cachePath: `{"cache":true}`} {
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatalf("writing %s: %v", p, err)
		}
	}
	placeCLITramitarSession(t, appDir, strings.Repeat("d", 32))

	stdout, stderr, code := runMain("doctor", "--clean")
	if code != 0 {
		t.Fatalf("doctor --clean: exit %d, want 0\nstderr: %s", code, stderr)
	}
	if !strings.Contains(stdout, "tramitar-sessions") {
		t.Errorf("the diagnosis does not name the tramitar-sessions check: %s", stdout)
	}
	if strings.Contains(stdout, "Con problemas") {
		t.Errorf("the diagnosis reports a problem after --clean: %s", stdout)
	}
	if _, err := os.Stat(filepath.Join(appDir, "sesiones")); !os.IsNotExist(err) {
		t.Errorf("the sessions root still exists after doctor --clean: %v", err)
	}
	for label, p := range map[string]string{"config": configPath, "data": dataPath, "cache": cachePath} {
		if data, err := os.ReadFile(p); err != nil {
			t.Errorf("doctor --clean touched the %s path %s: %v", label, p, err)
		} else if len(data) == 0 {
			t.Errorf("doctor --clean emptied the %s path %s", label, p)
		}
	}
}

// TestDoctorCleanJSONAndJSONLRenderTheDiagnosis: --clean also works with the
// two contracts, and still deletes the sessions tree.
func TestDoctorCleanJSONAndJSONLRenderTheDiagnosis(t *testing.T) {
	for _, flag := range []string{"--json", "--jsonl"} {
		base := doctorTestBase(t)
		appDir := filepath.Join(base, "alicante-cli")
		if err := os.MkdirAll(appDir, 0o700); err != nil {
			t.Fatalf("creating the app dir: %v", err)
		}
		placeCLITramitarSession(t, appDir, strings.Repeat("e", 32))
		stdout, stderr, code := runMain("doctor", "--clean", flag)
		if code != 0 {
			t.Fatalf("doctor --clean %s: exit %d, want 0\nstderr: %s", flag, code, stderr)
		}
		var parsed any
		if err := json.NewDecoder(strings.NewReader(stdout)).Decode(&parsed); err != nil {
			t.Fatalf("doctor --clean %s: the answer is not JSON: %v\noutput: %s", flag, err, stdout)
		}
		if !strings.Contains(stdout, "tramitar-sessions") {
			t.Errorf("doctor --clean %s does not name the tramitar-sessions check: %s", flag, stdout)
		}
		if _, err := os.Stat(filepath.Join(appDir, "sesiones")); !os.IsNotExist(err) {
			t.Errorf("the sessions root still exists after doctor --clean %s: %v", flag, err)
		}
	}
}

// TestDoctorCleanWithNoSessionsDirIsFine: an absent sesiones root is fine
// and the diagnosis says so.
func TestDoctorCleanWithNoSessionsDirIsFine(t *testing.T) {
	doctorTestBase(t)
	stdout, stderr, code := runMain("doctor", "--clean")
	if code != 0 {
		t.Fatalf("doctor --clean: exit %d, want 0\nstderr: %s", code, stderr)
	}
	if !strings.Contains(stdout, "tramitar-sessions") {
		t.Errorf("the diagnosis does not name the tramitar-sessions check: %s", stdout)
	}
}

// TestDoctorCleanRefusesArguments: --clean still refuses a positional
// argument with usage (2).
func TestDoctorCleanRefusesArguments(t *testing.T) {
	stdout, stderr, code := runMain("doctor", "--clean", "algo")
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

// TestDoctorCleanReportsAFailedCleanInsideTheDiagnosis pins JD-A-006 from the
// CLI: a clean that cannot run is reported as a problem in the
// tramitar-sessions check and the rest of the diagnosis still prints, with the
// same exit code as any other doctor check (0); nothing is deleted.
func TestDoctorCleanReportsAFailedCleanInsideTheDiagnosis(t *testing.T) {
	base := doctorTestBase(t)
	appDir := filepath.Join(base, "alicante-cli")
	if err := os.MkdirAll(appDir, 0o700); err != nil {
		t.Fatalf("creating the app dir: %v", err)
	}
	root := filepath.Join(appDir, "sesiones")
	if err := os.WriteFile(root, []byte("no es una carpeta"), 0o600); err != nil {
		t.Fatalf("writing a file where sesiones goes: %v", err)
	}
	stdout, stderr, code := runMain("doctor", "--clean")
	if code != 0 {
		t.Fatalf("doctor --clean with a failed clean: exit %d, want 0 as any other check\nstderr: %s", code, stderr)
	}
	if !strings.Contains(stdout, "Con problemas") {
		t.Errorf("the diagnosis does not report the clean problem: %s", stdout)
	}
	if !strings.Contains(stdout, "tramitar-sessions") || !strings.Contains(stdout, "no es una carpeta") {
		t.Errorf("the tramitar-sessions check does not carry the clean failure: %s", stdout)
	}
	if !strings.Contains(stdout, "version") {
		t.Errorf("the rest of the diagnosis was not rendered: %s", stdout)
	}
	if _, err := os.Stat(root); err != nil {
		t.Errorf("the path that is not a directory was deleted: %v", err)
	}
}
