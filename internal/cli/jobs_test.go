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
)

// jobsFixtureBytes loads the committed capture of the listing for the
// loopback server: no network beyond 127.0.0.1 (ARRANQUE §10).
func jobsFixtureBytes(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "oposiciones", "listado", "oposiciones.listado.main.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// jobsE2EServer serves the capture over 127.0.0.1 for the end-to-end checks.
func jobsE2EServer(t *testing.T) *httptest.Server {
	t.Helper()
	body := jobsFixtureBytes(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sampleJobsResult builds a deterministic JobsResult with two calls of the
// capture (the Intendente card and the Aparejador card, whose section
// header lied about its turno), so the goldens never depend on the clock or
// the network.
func sampleJobsResult() app.JobsResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 10, 9, 12, 3, 0, madrid)
	group := func(g string) *string { return &g }
	shift := func(s model.JobCallShift) *model.JobCallShift { return &s }
	access := func(a model.JobCallAccess) *model.JobCallAccess { return &a }
	seats := func(n int) *int { return &n }
	jobs := []model.JobCall{
		{
			Base: model.Base{
				ID:          "2025/18/37",
				Source:      "SRC-OPO",
				SourceURL:   "https://w3.alicante.es/rrhh/oposiciones/",
				RetrievedAt: ret,
			},
			Year:   2025,
			NConv:  group("18"),
			IDConv: group("37"),
			Title:  "Intendente",
			Group:  group("A2"),
			Shift:  shift(model.ShiftPromocionInterna),
			Seats:  seats(2),
			Access: access(model.AccessConcursoOposicion),
			Status: model.JobCallStatePublicacionBases,
		},
		{
			Base: model.Base{
				ID:          "2024/27/25",
				Source:      "SRC-OPO",
				SourceURL:   "https://w3.alicante.es/rrhh/oposiciones/",
				RetrievedAt: ret,
			},
			Year:   2024,
			NConv:  group("27"),
			IDConv: group("25"),
			Title:  "Aparejador/a",
			Group:  group("A2"),
			Shift:  shift(model.ShiftLibre),
			Seats:  seats(1),
			Access: access(model.AccessOposicion),
			Status: model.JobCallStateCalificacionOposicion,
		},
	}
	meta := output.Meta{
		Source:      "SRC-OPO",
		SourceURL:   "https://w3.alicante.es/rrhh/oposiciones/",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(time.Date(2026, 12, 10, 9, 13, 3, 0, madrid))
	return app.JobsResult{Jobs: jobs, Meta: meta}
}

// TestJobsFlagsRegistered: the row-level flags of §5.1 exist so the body
// reads them, on the row (`oposiciones --year`) and on the nested path
// (`jobs list --year`).
func TestJobsFlagsRegistered(t *testing.T) {
	jobs := findByInvocation(New("0.1.0"), "oposiciones")
	if jobs == nil {
		t.Fatal("the jobs command is not registered")
	}
	for _, name := range []string{"year", "status", "group", "shift", "open"} {
		if jobs.LocalFlags().Lookup(name) == nil {
			t.Errorf("the jobs command misses its --%s flag", name)
		}
	}
	list, _, err := jobs.Find([]string{"list"})
	if err != nil || list.Name() != "list" {
		t.Fatalf("the jobs command has no list subcommand: %v", err)
	}
	for _, name := range []string{"year", "status", "group", "shift", "open"} {
		if list.InheritedFlags().Lookup(name) == nil {
			t.Errorf("the jobs list subcommand misses --%s", name)
		}
	}
}

// TestGoldenJobsListText pins the readable render of §5.4/UX-04: header with
// the count, one block per call, footer with source and freshness.
func TestGoldenJobsListText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderJobsText(&buf, sampleJobsResult()); err != nil {
		t.Fatalf("renderJobsText: %v", err)
	}
	checkGolden(t, "jobs-list.txt", buf.String())
}

// TestGoldenJobsListJSON pins the §6.1 envelope of the same result.
func TestGoldenJobsListJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderJobsEnvelope(&buf, sampleJobsResult()); err != nil {
		t.Fatalf("renderJobsEnvelope: %v", err)
	}
	checkGolden(t, "jobs-list.json", buf.String())
}

// TestJobsListEndToEnd: `alicante jobs list --json` and the bare alias
// `alicante oposiciones --json` against the capture served on loopback
// return the §6.1 envelope with the 126 calls normalized.
func TestJobsListEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	for _, args := range [][]string{{"jobs", "list", "--json"}, {"oposiciones", "--json"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			SchemaVersion string `json:"schema_version"`
			Data          []struct {
				ID     string `json:"id"`
				Title  string `json:"title"`
				Year   int    `json:"year"`
				Status string `json:"status"`
			} `json:"data"`
			Meta struct {
				Source string `json:"source"`
				Stale  bool   `json:"stale"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", args, err, stdout)
		}
		if envelope.SchemaVersion != "1" {
			t.Errorf("alicante %v: schema_version %q, want 1", args, envelope.SchemaVersion)
		}
		if len(envelope.Data) != 126 {
			t.Errorf("alicante %v: data holds %d calls, want 126", args, len(envelope.Data))
		}
		if envelope.Meta.Source != "SRC-OPO" {
			t.Errorf("alicante %v: meta source %q, want SRC-OPO", args, envelope.Meta.Source)
		}
	}
}

// TestJobsFiltersEndToEnd: the filters of §5.1 work through the binary
// against the capture, on the row and on the nested path.
func TestJobsFiltersEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)

	stdout, stderr, code := runMain("oposiciones", "--json", "--year", "2025", "--group", "A1")
	if code != 0 {
		t.Fatalf("oposiciones --year 2025 --group A1: exit code %d, stderr %q", code, stderr)
	}
	if n := countEnvelopeItems(t, stdout); n != 7 {
		t.Errorf("--year 2025 --group A1 returned %d calls, want 7", n)
	}

	stdout, _, code = runMain("oposiciones", "--json", "--open")
	if code != 0 {
		t.Fatalf("oposiciones --open: exit code %d", code)
	}
	if n := countEnvelopeItems(t, stdout); n != 12 {
		t.Errorf("--open returned %d calls, want 12 (the capture holds 12 in plazo de instancias)", n)
	}

	stdout, _, code = runMain("jobs", "list", "--json", "--status", "fecha_primer_examen")
	if code != 0 {
		t.Fatalf("jobs list --status fecha_primer_examen: exit code %d", code)
	}
	if n := countEnvelopeItems(t, stdout); n != 38 {
		t.Errorf("--status fecha_primer_examen returned %d calls, want 38", n)
	}

	stdout, _, code = runMain("oposiciones", "--json", "--shift", "libre_diversidad_funcional")
	if code != 0 {
		t.Fatalf("oposiciones --shift libre_diversidad_funcional: exit code %d", code)
	}
	if n := countEnvelopeItems(t, stdout); n != 11 {
		t.Errorf("--shift libre_diversidad_funcional returned %d calls, want 11", n)
	}
}

// countEnvelopeItems counts the items of a §6.1 envelope printed to stdout.
func countEnvelopeItems(t *testing.T, stdout string) int {
	t.Helper()
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	return len(envelope.Data)
}

// TestJobsIdentityAcrossYearsThroughTheBinary: two cards of different years
// that reuse idconv 11 both appear in the JSON output with distinct ids (T3,
// seen from the binary).
func TestJobsIdentityAcrossYearsThroughTheBinary(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	stdout, stderr, code := runMain("oposiciones", "--json")
	if code != 0 {
		t.Fatalf("oposiciones --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			ID     string `json:"id"`
			IDConv string `json:"idconv"`
			Title  string `json:"title"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	var sanidad, deportivas bool
	seen := map[string]bool{}
	for _, item := range envelope.Data {
		if seen[item.ID] {
			t.Errorf("the id %s appears twice in the listing (T3)", item.ID)
		}
		seen[item.ID] = true
		if item.ID == "2025/5/11" && item.IDConv == "11" {
			sanidad = true
		}
		if item.ID == "2021/1/11" && item.IDConv == "11" {
			deportivas = true
		}
	}
	if !sanidad || !deportivas {
		t.Errorf("the calls that share idconv 11 did not both survive: sanidad=%v deportivas=%v (T3)", sanidad, deportivas)
	}
}

// TestJobsTextModeShowsAccents: the readable mode prints the accents of the
// source, no mojibake anywhere.
func TestJobsTextModeShowsAccents(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	stdout, stderr, code := runMain("oposiciones")
	if code != 0 {
		t.Fatalf("alicante oposiciones: exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "Técnico Auxiliar en Sanidad Ambiental") {
		cut := stdout
		if len(cut) > 600 {
			cut = cut[:600]
		}
		t.Errorf("the text output does not decode the accents of the source:\n%s", cut)
	}
	if strings.Contains(stdout, "Ã³") {
		t.Error("the text output is mojibake")
	}
}

// TestJobsUnknownStatusExits2: an unknown --status value is a usage error
// with exit code 2 that names the valid states.
func TestJobsUnknownStatusExits2(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	_, stderr, code := runMain("oposiciones", "--status", "fase_inventada")
	if code != 2 {
		t.Fatalf("--status fase_inventada: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "publicacion_bases") {
		t.Errorf("stderr %q does not name the valid states", stderr)
	}
}

// TestJobsUnknownShiftExits2: an unknown --shift value is a usage error with
// exit code 2 that names the valid shifts.
func TestJobsUnknownShiftExits2(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	_, stderr, code := runMain("oposiciones", "--shift", "turno_inventado")
	if code != 2 {
		t.Fatalf("--shift turno_inventado: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "libre") {
		t.Errorf("stderr %q does not name the valid shifts", stderr)
	}
}

// TestJobsUnknownGroupExits2: an unknown --group value is a usage error
// with exit code 2 that names the valid groups, never a silent zero
// result.
func TestJobsUnknownGroupExits2(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	_, stderr, code := runMain("oposiciones", "--group", "A9")
	if code != 2 {
		t.Fatalf("--group A9: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "OAP") {
		t.Errorf("stderr %q does not name the valid groups", stderr)
	}
}

// TestJobsDiversidadFuncionalShiftExits2: the model keeps the token
// diversidad_funcional for the future pools source (bolsas, OPO-03), but
// the convocatorias listing never publishes it, so --shift
// diversidad_funcional is a usage error (exit 2), not a filter that can
// only return zero.
func TestJobsDiversidadFuncionalShiftExits2(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	_, stderr, code := runMain("oposiciones", "--shift", "diversidad_funcional")
	if code != 2 {
		t.Fatalf("--shift diversidad_funcional: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "libre_diversidad_funcional") {
		t.Errorf("stderr %q does not name the valid shifts", stderr)
	}
}

// TestJobsOfflineIsAUsageError: the oposiciones source has no persistent
// cache, so --offline in a fresh CLI process can never serve anything. It
// must fail as a usage error that says so, never with the misleading
// source_unavailable network error.
func TestJobsOfflineIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	_, stderr, code := runMain("oposiciones", "--offline")
	if code != 2 {
		t.Fatalf("--offline: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("stderr %q does not say the source has no persistent cache", stderr)
	}
}

// TestJobsNegativeLimitIsAUsageError: --limit -5 is a usage error, exit
// code 2.
func TestJobsNegativeLimitIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	_, stderr, code := runMain("oposiciones", "--limit", "-5")
	if code != 2 {
		t.Fatalf("--limit -5: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "--limit") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestJobsJSONAndJSONLTogetherIsAUsageError: --json and --jsonl together is
// a usage error, not a silent preference.
func TestJobsJSONAndJSONLTogetherIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	stdout, _, code := runMain("oposiciones", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("--json --jsonl: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stdout, "excluyentes") {
		t.Errorf("the error envelope %q does not explain the exclusion", stdout)
	}
}

// TestJobsGrepWithoutHitsExitsZero: a --grep with no hits prints the empty
// result and exits 0, it is not an error.
func TestJobsGrepWithoutHitsExitsZero(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	stdout, stderr, code := runMain("oposiciones", "--grep", "ESTO-NO-ESTA-EN-LA-LISTA")
	if code != 0 {
		t.Fatalf("grep without hits: exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "0 convocatorias") {
		t.Errorf("the output %q does not announce the empty result", stdout)
	}
}
