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

// jobsShowE2EServer serves the listing and one ficha capture over 127.0.0.1:
// the ficha page answers `oposicion.php`, whatever else is the listing.
func jobsShowE2EServer(t *testing.T) *httptest.Server {
	t.Helper()
	listing := jobsFixtureBytes(t)
	ficha, err := os.ReadFile(filepath.Join("..", "..", "testdata", "oposiciones", "ficha", "oposicion.2025.n18.id37.main.html"))
	if err != nil {
		t.Fatalf("reading the committed ficha capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := listing
		if strings.HasSuffix(r.URL.Path, "oposicion.php") {
			body = ficha
		}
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

// ---- `jobs show` (OPO-02) ----

// sampleJobShowResult builds a deterministic JobResult for the goldens: the
// Intendente ficha, its documents, one earlier observation and the current
// reading, with a fixed clock.
func sampleJobShowResult() app.JobResult {
	madrid := time.FixedZone("CET", 3600)
	retrieved := time.Date(2026, 12, 11, 9, 12, 3, 0, madrid)
	earlier := time.Date(2026, 12, 10, 9, 0, 0, 0, madrid)
	group := "A2"
	shift := model.JobCallShift(model.ShiftPromocionInterna)
	access := model.JobCallAccess(model.AccessConcursoOposicion)
	seats := 2
	nconv := "18"
	idconv := "37"
	fichaURL := "https://w3.alicante.es/rrhh/oposiciones/oposicion.php?anyo=2025&nconv=18&idconv=37"
	base1 := "https://w3.alicante.es/rrhh/oposiciones/bases.php?anyo=2025&idconv=37&nconv=18&tipo=g&numero=1&idioma=es"
	base2 := "https://w3.alicante.es/rrhh/oposiciones/bases.php?anyo=2025&idconv=37&nconv=18&tipo=e&numero=2&idioma=es"
	job := model.JobCall{
		Base: model.Base{
			ID:          "2025/18/37",
			Source:      "SRC-OPO",
			SourceURL:   fichaURL,
			RetrievedAt: retrieved,
		},
		Year:   2025,
		NConv:  &nconv,
		IDConv: &idconv,
		Title:  "Intendente",
		Group:  &group,
		Shift:  &shift,
		Seats:  &seats,
		Access: &access,
		Status: model.JobCallStatePublicacionBases,
		Documents: []model.DocumentRef{
			{Title: "BASES GENÉRICAS", URL: &base1},
			{Title: "V1 Bases especif IVASPE intendent promo interna", URL: &base2},
		},
	}
	meta := output.Meta{
		Source:      "SRC-OPO",
		SourceURL:   fichaURL,
		RetrievedAt: retrieved.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(time.Date(2026, 12, 11, 9, 13, 3, 0, madrid))
	return app.JobResult{
		Job: job,
		History: []app.JobObservation{
			{Status: model.JobCallStatePublicacionBases, ObservedAt: earlier},
		},
		Observed: true,
		Meta:     meta,
	}
}

// TestJobsShowSubcommandRegistered: `jobs show YEAR/NCONV` exists as the
// hidden subcommand of the row (§5.1, S3).
func TestJobsShowSubcommandRegistered(t *testing.T) {
	jobs := findByInvocation(New("0.1.0"), "oposiciones")
	if jobs == nil {
		t.Fatal("the jobs command is not registered")
	}
	show, _, err := jobs.Find([]string{"show"})
	if err != nil || show.Name() != "show" {
		t.Fatalf("the jobs command has no show subcommand: %v", err)
	}
}

// TestGoldenJobsShowText pins the readable render of the ficha: identity,
// state, documents and the observed history that is never presented as
// published data (S5, T4).
func TestGoldenJobsShowText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderJobsShowText(&buf, sampleJobShowResult()); err != nil {
		t.Fatalf("renderJobsShowText: %v", err)
	}
	checkGolden(t, "jobs-show.txt", buf.String())
}

// TestGoldenJobsShowJSON pins the §6.1 envelope of the ficha answer.
func TestGoldenJobsShowJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderJobsShowEnvelope(&buf, sampleJobShowResult()); err != nil {
		t.Fatalf("renderJobsShowEnvelope: %v", err)
	}
	checkGolden(t, "jobs-show.json", buf.String())
}

// TestGoldenJobsShowJSONL pins the one-line-per-envelope variant.
func TestGoldenJobsShowJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderJobsShowJSONL(&buf, sampleJobShowResult()); err != nil {
		t.Fatalf("renderJobsShowJSONL: %v", err)
	}
	checkGolden(t, "jobs-show.jsonl", buf.String())
}

// TestJobsShowEndToEnd: `alicante jobs show 2025/18 --json` against the
// capture served on loopback answers the ficha with its documents and the
// observed history of a first reading (S3, T2, T3).
func TestJobsShowEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsShowE2EServer(t).URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	stdout, stderr, code := runMain("jobs", "show", "2025/18", "--json")
	if code != 0 {
		t.Fatalf("jobs show 2025/18 --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			Job struct {
				ID        string `json:"id"`
				Status    string `json:"status"`
				Title     string `json:"title"`
				Documents []struct {
					Title string  `json:"title"`
					URL   *string `json:"url"`
				} `json:"documents"`
			} `json:"job"`
			History []struct {
				Status     string `json:"status"`
				ObservedAt string `json:"observed_at"`
			} `json:"history"`
			HistoryObserved bool `json:"history_observed"`
		} `json:"data"`
		Meta struct {
			Source    string `json:"source"`
			SourceURL string `json:"source_url"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" || len(envelope.Data) != 1 {
		t.Fatalf("envelope %+v, want one item", envelope)
	}
	item := envelope.Data[0]
	if item.Job.ID != "2025/18/37" || item.Job.Title != "Intendente" {
		t.Errorf("job %+v, want the Intendente ficha", item.Job)
	}
	if item.Job.Status != "publicacion_bases" {
		t.Errorf("status %q, want publicacion_bases", item.Job.Status)
	}
	if len(item.Job.Documents) != 5 {
		t.Errorf("%d documents, want the 5 publication links of the ficha", len(item.Job.Documents))
	}
	if len(item.History) != 1 || item.History[0].Status != "publicacion_bases" {
		t.Errorf("history %+v, want the single observation of this reading", item.History)
	}
	if item.HistoryObserved {
		t.Error("a first reading cannot carry earlier observations")
	}
	if envelope.Meta.Source != "SRC-OPO" || !strings.Contains(envelope.Meta.SourceURL, "oposicion.php") {
		t.Errorf("meta %+v, want the ficha attribution", envelope.Meta)
	}
}

// TestJobsShowTextMode: the readable output names the state, the documents
// and says the history is observed, not published (S5).
func TestJobsShowTextMode(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsShowE2EServer(t).URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	stdout, stderr, code := runMain("jobs", "show", "2025/18")
	if code != 0 {
		t.Fatalf("jobs show 2025/18: exit code %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"Intendente", "publicación de bases", "BASES GENÉRICAS", "observado por este programa"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the text output misses %q:\n%s", want, stdout)
		}
	}
}

// TestJobsShowObservationSurvivesRuns: the observation of a first reading is
// in the local store, so a later reading of the same state reports
// history_observed true with the stored observation dated (S5).
func TestJobsShowObservationSurvivesRuns(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsShowE2EServer(t).URL)
	dataDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataDir)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	stdout, stderr, code := runMain("jobs", "show", "2025/18", "--json")
	if code != 0 {
		t.Fatalf("first reading: exit code %d, stderr %q", code, stderr)
	}
	var first struct {
		Data []struct {
			HistoryObserved bool `json:"history_observed"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &first); err != nil {
		t.Fatalf("first reading: stdout is not an envelope: %v", err)
	}
	if first.Data[0].HistoryObserved {
		t.Error("the first reading cannot carry earlier observations")
	}

	stdout, stderr, code = runMain("jobs", "show", "2025/18", "--json")
	if code != 0 {
		t.Fatalf("second reading: exit code %d, stderr %q", code, stderr)
	}
	var second struct {
		Data []struct {
			HistoryObserved bool `json:"history_observed"`
			History         []struct {
				Status     string `json:"status"`
				ObservedAt string `json:"observed_at"`
			} `json:"history"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &second); err != nil {
		t.Fatalf("second reading: stdout is not an envelope: %v", err)
	}
	if !second.Data[0].HistoryObserved {
		t.Error("the second reading must report the observation of the first")
	}
	if len(second.Data[0].History) != 1 || second.Data[0].History[0].Status != "publicacion_bases" {
		t.Errorf("history %+v, want the single stored observation, unchanged by a same-state reading", second.Data[0].History)
	}
}

// TestJobsShowUnknownExits4: an identifier the listing does not carry exits
// with the not_found code (§6.3) and names what was searched and where; no
// empty object with exit 0 (S9).
func TestJobsShowUnknownExits4(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	stdout, stderr, code := runMain("jobs", "show", "2025/99999")
	if code != 4 {
		t.Fatalf("jobs show 2025/99999: exit code %d, want 4 (not_found), stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "2025/99999") || !strings.Contains(stderr, "w3.alicante.es") {
		t.Errorf("stderr %q does not name what was searched and where", stderr)
	}
	if strings.Contains(stdout, "\"data\"") {
		t.Errorf("stdout %q carries a result envelope for a not-found answer", stdout)
	}
}

// TestJobsShowMalformedExits2: an identifier without the slash or with
// non-numeric parts is a usage error (§6.3), exit 2 (S9).
func TestJobsShowMalformedExits2(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsE2EServer(t).URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, id := range []string{"2025", "abc/12", "2025/12/37"} {
		_, stderr, code := runMain("jobs", "show", id)
		if code != 2 {
			t.Errorf("jobs show %q: exit code %d, want 2 (usage)", id, code)
		}
		if !strings.Contains(stderr, "2025/34") {
			t.Errorf("jobs show %q: stderr %q does not show the expected shape", id, stderr)
		}
	}
}

// TestJobsShowMissingArgExits2: `jobs show` without an identifier is a usage
// error, exit 2.
func TestJobsShowMissingArgExits2(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	_, stderr, code := runMain("jobs", "show")
	if code != 2 {
		t.Fatalf("jobs show without identifier: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "2025/34") {
		t.Errorf("stderr %q does not show the expected shape", stderr)
	}
}

// TestJobsShowOfflineIsAUsageError: the oposiciones source has no persistent
// cache, so --offline in a fresh CLI process can never serve anything.
func TestJobsShowOfflineIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobsShowE2EServer(t).URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	_, stderr, code := runMain("jobs", "show", "2025/18", "--offline")
	if code != 2 {
		t.Fatalf("--offline: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("stderr %q does not say the source has no persistent cache", stderr)
	}
}

// TestJobsShowValidatesAgainstItsSchema: the rendered data item validates
// against schemas/job_show.json, with the history of a first reading and
// with earlier observations (P-09).
func TestJobsShowValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "job_show.json"))
	if err != nil {
		t.Fatalf("reading schemas/job_show.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/job_show.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/job_show.json", doc)
	sch, err := compiler.Compile("schemas/job_show.json")
	if err != nil {
		t.Fatalf("compiling schemas/job_show.json: %v", err)
	}
	for _, observed := range []bool{false, true} {
		res := sampleJobShowResult()
		res.Observed = observed
		if !observed {
			// The variant of S5: a first reading carries exactly one entry.
			res.History = res.History[:1]
		}
		var buf bytes.Buffer
		if err := renderJobsShowEnvelope(&buf, res); err != nil {
			t.Fatalf("renderJobsShowEnvelope: %v", err)
		}
		var envelope struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
			t.Fatalf("stdout is not an envelope: %v", err)
		}
		item, err := jsonschema.UnmarshalJSON(bytes.NewReader(envelope.Data[0]))
		if err != nil {
			t.Fatalf("parsing the data item: %v", err)
		}
		if err := sch.Validate(item); err != nil {
			t.Errorf("history_observed=%v: the answer does not validate against schemas/job_show.json: %v", observed, err)
		}
	}
}

// ---- `jobs cross` (OPO-04) ----

// sampleJobsCrossResult builds a deterministic JobCrossResult for the
// goldens: one call, its three bulletin references classified from the
// ficha, the BOE part consulted with no match, the DOGV part unable to
// answer (degraded, S6) and the tablon matching by title.
func sampleJobsCrossResult() app.JobCrossResult {
	madrid := time.FixedZone("CET", 3600)
	retrieved := time.Date(2026, 12, 11, 9, 12, 3, 0, madrid)
	bop := "https://www.dip-alicante.es/bop2/pdftotal/2026/09/03_167/bop.pdf"
	boe := "https://www.boe.es/boe/dias/2025/11/22/"
	dogv := "http://www.dogv.gva.es/datos/2025/11/13/pdf/docv_10237.pdf"
	bopDate := model.NewDate(2025, 9, 3)
	boeDate := model.NewDate(2025, 11, 22)
	dogvDate := model.NewDate(2025, 11, 13)
	bopNum := "167"
	boeNum := "281"
	dogvNum := "10237"
	item := app.JobCrossItem{
		Year:     2024,
		NConv:    "35",
		Title:    "Bombero",
		Status:   model.JobCallStateFechaPrimerExamen,
		FichaURL: "https://w3.alicante.es/rrhh/oposiciones/oposicion.php?anyo=2024&nconv=35&idconv=31",
		Links: []app.JobCrossLink{
			{Bulletin: "bop", Reference: "B.O.P. nº 167 (03/09/2025)", Number: &bopNum, Date: &bopDate, URL: bop},
			{Bulletin: "boe", Reference: "B.O.E. nº 281 (22/11/2025)", Number: &boeNum, Date: &boeDate, URL: boe},
			{Bulletin: "dogv", Reference: "D.O.G.V. nº10237 (13/11/2025)", Number: &dogvNum, Date: &dogvDate, URL: dogv},
		},
		Checks: []app.JobCrossCheck{
			{
				Source:    "EXT-BOE",
				Checked:   true,
				Consulted: []string{"2025-11-22"},
				Matches:   []app.JobCrossMatch{},
				Note:      ptrNoticeText("Se consultó el sumario del BOE del 2025-11-22: ningún anuncio del Ayuntamiento de Alicante casa por identificador o título con la convocatoria."),
			},
			{
				Source:  "EXT-DOGV",
				Checked: false,
				Matches: []app.JobCrossMatch{},
				Note:    ptrNoticeText("No se pudo consultar el número del DOGV (upstream_unavailable): esa parte del cruce no se pudo comprobar."),
			},
			{
				Source:  "SRC-EDICTOS",
				Checked: true,
				Matches: []app.JobCrossMatch{
					{
						Source:      "SRC-EDICTOS",
						ID:          "guid-edicto",
						Title:       "Anuncio n. 33 de apertura de sobres de identidad de los aspirantes en el quinto ejercicio de las pruebas selectivas de Bombero, turno libre",
						URL:         "https://sedeelectronica.alicante.es/documento_edicto.php?guid=edicto&externo=0",
						PublishedAt: ptrNoticeTime("2026-12-09"),
						MatchedBy:   "titulo",
						Detail:      "el título del edicto contiene todos los términos del título de la convocatoria (bombero)",
					},
				},
			},
		},
	}
	meta := output.Meta{
		Source:      "SRC-OPO",
		SourceURL:   item.FichaURL,
		RetrievedAt: retrieved.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      ptrNoticeText("El BOP no se consulta: el cruce solo muestra los enlaces que la ficha de la convocatoria ya publica. Se consultó el sumario del BOE del 2025-11-22. El DOGV no respondió (upstream_unavailable): esa parte del cruce no se pudo comprobar. Se leyó el tablón de anuncios. Los anuncios y edictos se muestran al vuelo y no se guardan en el equipo."),
	}.WithAge(time.Date(2026, 12, 11, 9, 13, 3, 0, madrid))
	return app.JobCrossResult{Items: []app.JobCrossItem{item}, Meta: meta}
}

func ptrNoticeText(s string) *string { return &s }

func ptrNoticeTime(s string) *string { return &s }

// TestJobsCrossSubcommandRegistered: `jobs cross` exists as the hidden
// subcommand of the row, reachable also from the alias (S8).
func TestJobsCrossSubcommandRegistered(t *testing.T) {
	jobs := findByInvocation(New("0.1.0"), "oposiciones")
	if jobs == nil {
		t.Fatal("the jobs command is not registered")
	}
	cross, _, err := jobs.Find([]string{"cross"})
	if err != nil || cross.Name() != "cross" {
		t.Fatalf("the jobs command has no cross subcommand: %v", err)
	}
}

// TestGoldenJobsCrossText pins the readable render of the cross: the ficha's
// bulletin references with date and number, one line per checked part
// telling what was consulted and how each match matched (S2).
func TestGoldenJobsCrossText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderJobsCrossText(&buf, sampleJobsCrossResult()); err != nil {
		t.Fatalf("renderJobsCrossText: %v", err)
	}
	checkGolden(t, "jobs-cross.txt", buf.String())
}

// TestGoldenJobsCrossJSON pins the §6.1 envelope of the cross answer.
func TestGoldenJobsCrossJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderJobsCrossEnvelope(&buf, sampleJobsCrossResult()); err != nil {
		t.Fatalf("renderJobsCrossEnvelope: %v", err)
	}
	checkGolden(t, "jobs-cross.json", buf.String())
}

// TestGoldenJobsCrossJSONL pins the one-line-per-envelope variant.
func TestGoldenJobsCrossJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderJobsCrossJSONL(&buf, sampleJobsCrossResult()); err != nil {
		t.Fatalf("renderJobsCrossJSONL: %v", err)
	}
	checkGolden(t, "jobs-cross.jsonl", buf.String())
}

// TestGoldenJobsCrossBatchText pins the readable render of the batch mode
// (S7): one block per call, with the cap and the unread fichas in the note.
func TestGoldenJobsCrossBatchText(t *testing.T) {
	res := sampleJobsCrossResult()
	failed := res.Items[0]
	failed.Year = 2025
	failed.NConv = "41"
	failed.Err = ptrNoticeText("upstream_unavailable: la ficha no respondió")
	batch := app.JobCrossResult{
		Items: []app.JobCrossItem{res.Items[0], failed},
		Meta: output.Meta{
			Source:      "SRC-OPO",
			SourceURL:   "https://w3.alicante.es/rrhh/oposiciones/",
			RetrievedAt: res.Meta.RetrievedAt,
			Attribution: "Ayuntamiento de Alicante",
			Notice:      ptrNoticeText("El lote se acota a 5 convocatorias. 1 convocatoria del lote no pudo leer su ficha. El BOP no se consulta: el cruce solo muestra los enlaces que la ficha de la convocatoria ya publica."),
		},
	}
	var buf bytes.Buffer
	if err := renderJobsCrossText(&buf, batch); err != nil {
		t.Fatalf("renderJobsCrossText: %v", err)
	}
	checkGolden(t, "jobs-cross-batch.txt", buf.String())
}

// TestGoldenJobsCrossBatchJSON pins the batch envelope.
func TestGoldenJobsCrossBatchJSON(t *testing.T) {
	res := sampleJobsCrossResult()
	failed := res.Items[0]
	failed.Year = 2025
	failed.NConv = "41"
	failed.Err = ptrNoticeText("upstream_unavailable: la ficha no respondió")
	batch := app.JobCrossResult{
		Items: []app.JobCrossItem{res.Items[0], failed},
		Meta: output.Meta{
			Source:      "SRC-OPO",
			SourceURL:   "https://w3.alicante.es/rrhh/oposiciones/",
			RetrievedAt: res.Meta.RetrievedAt,
			Attribution: "Ayuntamiento de Alicante",
			Notice:      ptrNoticeText("El lote se acota a 5 convocatorias. 1 convocatoria del lote no pudo leer su ficha."),
		},
	}
	var buf bytes.Buffer
	if err := renderJobsCrossEnvelope(&buf, batch); err != nil {
		t.Fatalf("renderJobsCrossEnvelope: %v", err)
	}
	checkGolden(t, "jobs-cross-batch.json", buf.String())
}

// jobsCrossE2EServer serves the captures the cross needs over 127.0.0.1:
// the listing at the root, one ficha at oposicion.php, the BOE sumario and
// its department catalogue, the DOGV day and the tablon feed. Without the
// BOE branch (withBOE false) the sumario answers 404, the degradation case
// of S6.
func jobsCrossE2EServer(t *testing.T, withBOE bool) string {
	t.Helper()
	listing := jobsFixtureBytes(t)
	ficha, err := os.ReadFile(filepath.Join("..", "..", "testdata", "oposiciones", "ficha", "oposicion.2024.n35.id31.main.html"))
	if err != nil {
		t.Fatalf("reading the committed ficha capture: %v", err)
	}
	sumario, err := os.ReadFile(filepath.Join("..", "..", "testdata", "publicaciones", "boe", "sumario20261014.raw.json"))
	if err != nil {
		t.Fatalf("reading the committed sumario capture: %v", err)
	}
	deps, err := os.ReadFile(filepath.Join("..", "..", "testdata", "publicaciones", "boe", "departamentos.json"))
	if err != nil {
		t.Fatalf("reading the committed departamentos capture: %v", err)
	}
	day, err := os.ReadFile(filepath.Join("..", "..", "testdata", "publicaciones", "dogv", "api_dogv_date.json"))
	if err != nil {
		t.Fatalf("reading the committed DOGV capture: %v", err)
	}
	rss, err := os.ReadFile(filepath.Join("..", "..", "testdata", "edictos", "edictos.rss"))
	if err != nil {
		t.Fatalf("reading the committed edictos capture: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/oposicion.php", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(ficha)
	})
	mux.HandleFunc("/dogv-portal/dogv", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json;charset=UTF-8")
		_, _ = w.Write(day)
	})
	mux.HandleFunc("/edictos.rss", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml; charset=iso-8859-1")
		_, _ = w.Write(rss)
	})
	mux.HandleFunc("/datosabiertos/api/datos-auxiliares/departamentos", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(deps)
	})
	if withBOE {
		mux.HandleFunc("/datosabiertos/api/boe/sumario/", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(sumario)
		})
	} else {
		mux.HandleFunc("/datosabiertos/api/boe/sumario/", func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "not found", http.StatusNotFound)
		})
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(listing)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

// TestJobsCrossEndToEnd: `alicante jobs cross 2024/35` against the captures
// served on loopback classifies the ficha's bulletin references, consults
// the BOE day the ficha links, and matches the tablon by title, saying how
// (S2, S3, S4, S5).
func TestJobsCrossEndToEnd(t *testing.T) {
	base := jobsCrossE2EServer(t, true)
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", base)
	t.Setenv("ALICANTE_BASE_URL_BOE", base)
	t.Setenv("ALICANTE_BASE_URL_DOGV", base)
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", base+"/edictos.rss")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	stdout, stderr, code := runMain("jobs", "cross", "2024/35", "--json")
	if code != 0 {
		t.Fatalf("jobs cross 2024/35 --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			Year     int    `json:"year"`
			NConv    string `json:"nconv"`
			Title    string `json:"title"`
			FichaURL string `json:"ficha_url"`
			Links    []struct {
				Bulletin  string  `json:"bulletin"`
				Reference string  `json:"reference"`
				Number    *string `json:"number"`
				Date      *string `json:"date"`
				URL       string  `json:"url"`
			} `json:"links"`
			Checks []struct {
				Source    string   `json:"source"`
				Checked   bool     `json:"checked"`
				Consulted []string `json:"consulted"`
				Matches   []struct {
					MatchedBy string `json:"matched_by"`
					Detail    string `json:"detail"`
					Title     string `json:"title"`
				} `json:"matches"`
				Note *string `json:"note"`
			} `json:"checks"`
		} `json:"data"`
		Meta struct {
			Source string  `json:"source"`
			Notice *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" || len(envelope.Data) != 1 {
		t.Fatalf("envelope %+v, want one item", envelope)
	}
	item := envelope.Data[0]
	if item.Title != "Bombero" || item.NConv != "35" {
		t.Errorf("item %+v, want the Bombero call", item)
	}
	var bopLinks, boeLinks, dogvLinks int
	for _, l := range item.Links {
		switch l.Bulletin {
		case "bop":
			bopLinks++
		case "boe":
			boeLinks++
		case "dogv":
			dogvLinks++
		}
		if l.Date == nil || l.Number == nil || l.Reference == "" {
			t.Errorf("link %+v misses its date, number or reference", l)
		}
	}
	if bopLinks != 3 || boeLinks != 1 || dogvLinks != 1 {
		t.Errorf("links bop=%d boe=%d dogv=%d, want 3/1/1 of the ficha capture", bopLinks, boeLinks, dogvLinks)
	}
	var matched, boeChecked, dogvChecked bool
	for _, c := range item.Checks {
		if c.Source == "SRC-EDICTOS" {
			if len(c.Matches) != 1 || c.Matches[0].MatchedBy != "titulo" {
				t.Errorf("edictos checks %+v, want the title match of the Bombero edicto", c)
			}
			if !strings.Contains(c.Matches[0].Detail, "bombero") {
				t.Errorf("detail %q does not say how it matched (S2)", c.Matches[0].Detail)
			}
			matched = true
		}
		if c.Source == "EXT-BOE" {
			boeChecked = c.Checked && len(c.Consulted) == 1 && c.Consulted[0] == "2025-11-22"
		}
		if c.Source == "EXT-DOGV" {
			dogvChecked = c.Checked && len(c.Consulted) == 1 && c.Consulted[0] == "2025-11-13"
		}
	}
	if !matched {
		t.Error("the tablon did not answer its part")
	}
	if !boeChecked {
		t.Error("the BOE part must be checked for the day the ficha links (S4)")
	}
	if !dogvChecked {
		t.Error("the DOGV part must be checked for the day the ficha links (S4)")
	}
	if envelope.Meta.Source != "SRC-OPO" {
		t.Errorf("meta source %q, want SRC-OPO", envelope.Meta.Source)
	}
	if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "BOP no se consulta") {
		t.Errorf("meta.notice %+v must say the BOP is never asked (S3)", envelope.Meta.Notice)
	}
}

// TestJobsCrossSourceDownStillAnswers (S6): with the BOE serving 404 the
// cross answers exit 0, the BOE part says it could not be checked, and
// meta.notice names the part that was not verified.
func TestJobsCrossSourceDownStillAnswers(t *testing.T) {
	base := jobsCrossE2EServer(t, false)
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", base)
	t.Setenv("ALICANTE_BASE_URL_BOE", base)
	t.Setenv("ALICANTE_BASE_URL_DOGV", base)
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", base+"/edictos.rss")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	stdout, stderr, code := runMain("jobs", "cross", "2024/35", "--json")
	if code != 0 {
		t.Fatalf("a down BOE must not fail the cross: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Checks []struct {
				Source  string  `json:"source"`
				Checked bool    `json:"checked"`
				Note    *string `json:"note"`
			} `json:"checks"`
		} `json:"data"`
		Meta struct {
			Notice *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	var boeCheck *struct {
		Source  string  `json:"source"`
		Checked bool    `json:"checked"`
		Note    *string `json:"note"`
	}
	for i := range envelope.Data[0].Checks {
		if envelope.Data[0].Checks[i].Source == "EXT-BOE" {
			boeCheck = &envelope.Data[0].Checks[i]
		}
	}
	if boeCheck == nil || boeCheck.Checked {
		t.Errorf("the BOE part %+v must report it could not be checked", boeCheck)
	}
	if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "BOE") {
		t.Errorf("meta.notice %+v must name the unchecked part (S6)", envelope.Meta.Notice)
	}
}

// TestJobsCrossTextModeSaysHow: the readable render of the cross names the
// references with date and number and says how the tablon matched (S2).
func TestJobsCrossTextModeSaysHow(t *testing.T) {
	base := jobsCrossE2EServer(t, true)
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", base)
	t.Setenv("ALICANTE_BASE_URL_BOE", base)
	t.Setenv("ALICANTE_BASE_URL_DOGV", base)
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", base+"/edictos.rss")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	stdout, stderr, code := runMain("jobs", "cross", "2024/35")
	if code != 0 {
		t.Fatalf("jobs cross 2024/35: exit code %d, stderr %q", code, stderr)
	}
	for _, want := range []string{
		"Bombero",
		"B.O.P. nº",
		"el BOP no se consulta",
		"casó por título",
	} {
		if !strings.Contains(strings.ToLower(stdout), strings.ToLower(want)) {
			t.Errorf("the text output misses %q:\n%s", want, stdout)
		}
	}
}

// TestJobsCrossBatchEndToEnd (S7): the batch answers one item per call with
// the same --limit the rest of the CLI uses.
func TestJobsCrossBatchEndToEnd(t *testing.T) {
	base := jobsCrossE2EServer(t, true)
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", base)
	t.Setenv("ALICANTE_BASE_URL_BOE", base)
	t.Setenv("ALICANTE_BASE_URL_DOGV", base)
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", base+"/edictos.rss")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	stdout, stderr, code := runMain("oposiciones", "cross", "--year", "2025", "--limit", "3", "--json")
	if code != 0 {
		t.Fatalf("jobs cross --year 2025 --limit 3: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Year  int    `json:"year"`
			NConv string `json:"nconv"`
		} `json:"data"`
		Meta struct {
			Notice *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 3 {
		t.Errorf("batch produced %d items, want the 3 of --limit", len(envelope.Data))
	}
	if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "3") {
		t.Errorf("meta.notice %+v must state the batch bound (S7)", envelope.Meta.Notice)
	}
}

// TestJobsCrossWithoutScopeExits2 (S10): a cross with neither an identifier
// nor the batch filters is a usage error, never the whole listing crossed.
func TestJobsCrossWithoutScopeExits2(t *testing.T) {
	base := jobsCrossE2EServer(t, true)
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", base)
	t.Setenv("ALICANTE_BASE_URL_BOE", base)
	t.Setenv("ALICANTE_BASE_URL_DOGV", base)
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", base+"/edictos.rss")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	_, stderr, code := runMain("jobs", "cross")
	if code != 2 {
		t.Fatalf("jobs cross without scope: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "2025/34") {
		t.Errorf("stderr %q does not show the expected shape", stderr)
	}
}

// TestJobsCrossWithArgAndBatchTogetherExits2 (S10): an identifier and the
// batch mode at once are a usage error.
func TestJobsCrossWithArgAndBatchTogetherExits2(t *testing.T) {
	base := jobsCrossE2EServer(t, true)
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", base)
	t.Setenv("ALICANTE_BASE_URL_BOE", base)
	t.Setenv("ALICANTE_BASE_URL_DOGV", base)
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", base+"/edictos.rss")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	_, _, code := runMain("jobs", "cross", "2024/35", "--open")
	if code != 2 {
		t.Fatalf("identifier + --open: exit code %d, want 2 (usage)", code)
	}
}

// TestJobsCrossOfflineIsAUsageError: the oposiciones source has no
// persistent cache, so --offline can never serve anything (same rule as
// `jobs show`).
func TestJobsCrossOfflineIsAUsageError(t *testing.T) {
	base := jobsCrossE2EServer(t, true)
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", base)
	t.Setenv("ALICANTE_BASE_URL_BOE", base)
	t.Setenv("ALICANTE_BASE_URL_DOGV", base)
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", base+"/edictos.rss")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	_, stderr, code := runMain("jobs", "cross", "2024/35", "--offline")
	if code != 2 {
		t.Fatalf("--offline: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("stderr %q does not say the source has no persistent cache", stderr)
	}
}

// TestJobsCrossValidatesAgainstItsSchema (P-09): the data item of the cross
// validates against schemas/job_cross.json, with and without a match, and
// with the batch item that carries a failed ficha.
func TestJobsCrossValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "job_cross.json"))
	if err != nil {
		t.Fatalf("reading schemas/job_cross.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/job_cross.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/job_cross.json", doc)
	sch, err := compiler.Compile("schemas/job_cross.json")
	if err != nil {
		t.Fatalf("compiling schemas/job_cross.json: %v", err)
	}
	res := sampleJobsCrossResult()
	failed := app.JobCrossItem{
		Year: 2025, NConv: "41", Title: "Otra convocatoria", Status: model.JobCallStatePublicacionBases,
		FichaURL: "https://w3.alicante.es/rrhh/oposiciones/oposicion.php?anyo=2025&nconv=41&idconv=44",
		Links:    []app.JobCrossLink{},
		Checks:   []app.JobCrossCheck{},
		Err:      ptrNoticeText("upstream_unavailable: la ficha no respondió"),
	}
	for _, item := range []app.JobCrossItem{res.Items[0], failed} {
		var buf bytes.Buffer
		if err := renderJobsCrossEnvelope(&buf, app.JobCrossResult{Items: []app.JobCrossItem{item}, Meta: res.Meta}); err != nil {
			t.Fatalf("renderJobsCrossEnvelope: %v", err)
		}
		var envelope struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
			t.Fatalf("stdout is not an envelope: %v", err)
		}
		raw, err := jsonschema.UnmarshalJSON(bytes.NewReader(envelope.Data[0]))
		if err != nil {
			t.Fatalf("parsing the data item: %v", err)
		}
		if err := sch.Validate(raw); err != nil {
			t.Errorf("item %+v does not validate against schemas/job_cross.json: %v", item, err)
		}
	}
}
