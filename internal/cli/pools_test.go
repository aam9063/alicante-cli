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
	"github.com/spf13/cobra"
)

// poolsFixtureBytes loads the committed captures of the bolsas source for
// the loopback server: no network beyond 127.0.0.1 (ARRANQUE §10).
func poolsFixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "oposiciones", "bolsas", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// poolsE2EServer serves the listing and the ficha capture over 127.0.0.1:
// the ficha page answers `bolsa.php`, whatever else is the listing.
func poolsE2EServer(t *testing.T) *httptest.Server {
	t.Helper()
	listing := poolsFixtureBytes(t, "bolsas.listado.main.html")
	ficha := poolsFixtureBytes(t, "bolsa.2026.n501.id1.main.html")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := listing
		if strings.HasSuffix(r.URL.Path, "bolsa.php") {
			body = ficha
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// samplePoolsResult builds a deterministic JobPoolsResult with the one bolsa
// of the capture, so the goldens never depend on the clock or the network.
func samplePoolsResult() app.JobPoolsResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 10, 9, 12, 3, 0, madrid)
	group := "A2"
	shift := model.JobCallShift(model.ShiftLibre)
	access := model.JobCallAccess(model.AccessOposicion)
	nconv := "501"
	idconv := "1"
	fichaURL := "https://w3.alicante.es/rrhh/bolsas/bolsa.php?anyo=2026&nconv=501&idconv=1"
	base := "https://w3.alicante.es/rrhh/bolsas/bases.php?anyo=2026&idconv=1&nconv=501&tipo=g&numero=5&idioma=es"
	pool := model.JobCall{
		Base: model.Base{
			ID:          "2026/501/1",
			Source:      "SRC-BOLSAS",
			SourceURL:   fichaURL,
			RetrievedAt: ret,
		},
		Year:   2026,
		NConv:  &nconv,
		IDConv: &idconv,
		Title:  "Técnico de Gestión Cultural",
		Group:  &group,
		Shift:  &shift,
		Access: &access,
		Status: model.JobCallStateFinPlazoInstancias,
		Documents: []model.DocumentRef{
			{Title: "RECTIFICACION 9-02-2021 BASES NORMAS BOLSAS EMPLEO TEMPORAL", URL: &base},
		},
	}
	meta := output.Meta{
		Source:      "SRC-BOLSAS",
		SourceURL:   "https://w3.alicante.es/rrhh/bolsas/",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(time.Date(2026, 12, 10, 9, 13, 3, 0, madrid))
	return app.JobPoolsResult{Pools: []model.JobCall{pool}, Meta: meta}
}

// TestPoolsFlagsRegistered: the row-level flags of the body exist so the
// body reads them, on the row and on the nested family path. The lookup
// walks the tree itself: the family route under `jobs` carries the same
// name and aliases but does not parse flags (§5.1), so the test pins the
// command that really runs.
func TestPoolsFlagsRegistered(t *testing.T) {
	var pools *cobra.Command
	everyCommand(New("0.1.0"), func(c *cobra.Command) {
		if pools == nil && c.Name() == "pools" && !c.DisableFlagParsing {
			pools = c
		}
	})
	if pools == nil {
		t.Fatal("the pools command is not registered")
	}
	if pools.LocalFlags().Lookup("year") == nil {
		t.Error("the pools command misses its --year flag")
	}
	for _, name := range []string{"grep", "limit", "refresh", "offline"} {
		if pools.InheritedFlags().Lookup(name) == nil {
			t.Errorf("the pools command misses the common --%s flag", name)
		}
	}
}

// TestGoldenPoolsListText pins the readable render of §5.4/UX-04: header
// with the count, one block per convocatoria with its documents, footer
// with source and freshness.
func TestGoldenPoolsListText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPoolsText(&buf, samplePoolsResult()); err != nil {
		t.Fatalf("renderPoolsText: %v", err)
	}
	checkGolden(t, "pools-list.txt", buf.String())
}

// TestGoldenPoolsListJSON pins the §6.1 envelope of the same result.
func TestGoldenPoolsListJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPoolsEnvelope(&buf, samplePoolsResult()); err != nil {
		t.Fatalf("renderPoolsEnvelope: %v", err)
	}
	checkGolden(t, "pools-list.json", buf.String())
}

// TestGoldenPoolsListJSONL pins the one-line-per-envelope variant.
func TestGoldenPoolsListJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPoolsJSONL(&buf, samplePoolsResult()); err != nil {
		t.Fatalf("renderPoolsJSONL: %v", err)
	}
	checkGolden(t, "pools-list.jsonl", buf.String())
}

// TestPoolsEndToEnd: `alicante pools --json` against the captures served on
// loopback returns the §6.1 envelope with the convocatoria of the capture,
// its ficha state and its documents.
func TestPoolsEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_BOLSAS", poolsE2EServer(t).URL)
	stdout, stderr, code := runMain("pools", "--json")
	if code != 0 {
		t.Fatalf("pools --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID        string `json:"id"`
			Title     string `json:"title"`
			Year      int    `json:"year"`
			Status    string `json:"status"`
			Documents []struct {
				Title string `json:"title"`
			} `json:"documents"`
		} `json:"data"`
		Meta struct {
			Source string `json:"source"`
			Stale  bool   `json:"stale"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" {
		t.Errorf("schema_version %q, want 1", envelope.SchemaVersion)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("data holds %d items, want the 1 bolsa of the capture", len(envelope.Data))
	}
	item := envelope.Data[0]
	if item.ID != "2026/501/1" || item.Title != "Técnico de Gestión Cultural" {
		t.Errorf("item %+v, want the Técnico de Gestión Cultural bolsa", item)
	}
	if item.Status != "fin_plazo_instancias" {
		t.Errorf("status %q, want fin_plazo_instancias (the ficha state)", item.Status)
	}
	if len(item.Documents) != 5 {
		t.Errorf("%d documents, want the 5 bases of the ficha", len(item.Documents))
	}
	if envelope.Meta.Source != "SRC-BOLSAS" {
		t.Errorf("meta source %q, want SRC-BOLSAS", envelope.Meta.Source)
	}
}

// TestPoolsRowAliasAndFamilyPathPrintTheSame pins S1: `jobs pools`,
// `pools` and `bolsas` are the same order and print the same thing.
func TestPoolsRowAliasAndFamilyPathPrintTheSame(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_BOLSAS", poolsE2EServer(t).URL)
	row, stderr, code := runMain("pools", "--json")
	if code != 0 {
		t.Fatalf("pools --json: exit code %d, stderr %q", code, stderr)
	}
	alias, _, code := runMain("bolsas", "--json")
	if code != 0 {
		t.Fatalf("bolsas --json: exit code %d", code)
	}
	family, _, code := runMain("jobs", "pools", "--json")
	if code != 0 {
		t.Fatalf("jobs pools --json: exit code %d", code)
	}
	// Two invocations are two readings: compare what they answer, not the
	// freshness stamps (reviews CHORE-01; same fix as the calendar test).
	if !sameAnswerWithoutFreshness(t, row, alias) || !sameAnswerWithoutFreshness(t, row, family) {
		t.Errorf("the three ways to call the command disagree (S1):\nrow:     %s\nalias:   %s\nfamily:  %s", row, alias, family)
	}
	// The readable mode agrees too, on the nested path.
	text, _, code := runMain("jobs", "pools")
	if code != 0 {
		t.Fatalf("jobs pools: exit code %d", code)
	}
	if !strings.Contains(text, "Bolsas de empleo temporal") || !strings.Contains(text, "Técnico de Gestión Cultural") {
		t.Errorf("the readable output does not name the group or the bolsa:\n%s", text)
	}
}

// TestPoolsYearFilterEndToEnd: --year filters on the anyo of the card link,
// on the row and on the nested path.
func TestPoolsYearFilterEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_BOLSAS", poolsE2EServer(t).URL)
	stdout, stderr, code := runMain("bolsas", "--json", "--year", "2026")
	if code != 0 {
		t.Fatalf("--year 2026: exit code %d, stderr %q", code, stderr)
	}
	if n := countEnvelopeItems(t, stdout); n != 1 {
		t.Errorf("--year 2026 returned %d bolsas, want 1", n)
	}
	stdout, _, code = runMain("jobs", "pools", "--json", "--year", "2025")
	if code != 0 {
		t.Fatalf("--year 2025: exit code %d", code)
	}
	if n := countEnvelopeItems(t, stdout); n != 0 {
		t.Errorf("--year 2025 returned %d bolsas, want an empty list with exit 0 (S8)", n)
	}
}

// TestPoolsGrepAndLimitEndToEnd: the text filter and the limit of §5.2 work
// through the binary.
func TestPoolsGrepAndLimitEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_BOLSAS", poolsE2EServer(t).URL)
	stdout, stderr, code := runMain("bolsas", "--json", "--grep", "Gestión")
	if code != 0 {
		t.Fatalf("--grep GESTION: exit code %d, stderr %q", code, stderr)
	}
	if n := countEnvelopeItems(t, stdout); n != 1 {
		t.Errorf("--grep GESTION returned %d bolsas, want 1", n)
	}
	stdout, _, code = runMain("bolsas", "--json", "--limit", "1")
	if code != 0 {
		t.Fatalf("--limit 1: exit code %d", code)
	}
	if n := countEnvelopeItems(t, stdout); n != 1 {
		t.Errorf("--limit 1 returned %d bolsas, want 1", n)
	}
}

// TestPoolsEmptyListingExitsZero pins S8: a listing with no active bolsa is
// a valid empty answer with exit 0, its meta and no invented data.
func TestPoolsEmptyListingExitsZero(t *testing.T) {
	listing := poolsFixtureBytes(t, "bolsas.listado.main.html")
	s := string(listing)
	start := strings.Index(s, `<div class="convocatoria`)
	stop := strings.Index(s[start:], "</div>")
	stop += start + len("</div>")
	empty := s[:start] + s[stop:]
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(empty))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_BOLSAS", srv.URL)
	stdout, stderr, code := runMain("bolsas", "--json")
	if code != 0 {
		t.Fatalf("empty listing: exit code %d, want 0, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string            `json:"schema_version"`
		Data          []json.RawMessage `json:"data"`
		Meta          struct {
			Source string `json:"source"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 0 {
		t.Errorf("data holds %d items, want an empty list", len(envelope.Data))
	}
	if envelope.Meta.Source != "SRC-BOLSAS" {
		t.Errorf("meta %+v, want the source and its freshness even when empty", envelope.Meta)
	}
}

// TestPoolsUpstreamDownExitsFive pins S8: a source that is down is the
// upstream_unavailable envelope with the message of the source (exit 5),
// never a silent empty list.
func TestPoolsUpstreamDownExitsFive(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_BOLSAS", srv.URL)
	stdout, stderr, code := runMain("bolsas", "--json")
	if code != 5 {
		t.Fatalf("down source: exit code %d, want 5, stderr %q, stdout %q", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "servidor de empleo") {
		t.Errorf("stdout %q does not carry the message of the source", stdout)
	}
}

// TestPoolsOfflineIsAUsageError: the bolsas source has no persistent cache,
// so --offline in a fresh CLI process can never serve anything.
func TestPoolsOfflineIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_BOLSAS", poolsE2EServer(t).URL)
	_, stderr, code := runMain("bolsas", "--offline")
	if code != 2 {
		t.Fatalf("--offline: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("stderr %q does not say the source has no persistent cache", stderr)
	}
}

// TestPoolsNegativeLimitIsAUsageError: --limit -5 is a usage error, exit 2.
func TestPoolsNegativeLimitIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_BOLSAS", poolsE2EServer(t).URL)
	_, stderr, code := runMain("bolsas", "--limit", "-5")
	if code != 2 {
		t.Fatalf("--limit -5: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "--limit") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestPoolsJSONAndJSONLTogetherIsAUsageError: --json and --jsonl together is
// a usage error, not a silent preference.
func TestPoolsJSONAndJSONLTogetherIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_BOLSAS", poolsE2EServer(t).URL)
	stdout, _, code := runMain("bolsas", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("--json --jsonl: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stdout, "excluyentes") {
		t.Errorf("the error envelope %q does not explain the exclusion", stdout)
	}
}

// TestPoolsOutputCarriesNoPeopleKeys pins S4 at the output contract: the
// JSON keys of a rendered convocatoria are exactly the model keys of a
// convocatoria, never a field that could hold a person of the pool, their
// marks or their identifiers.
func TestPoolsOutputCarriesNoPeopleKeys(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPoolsEnvelope(&buf, samplePoolsResult()); err != nil {
		t.Fatalf("renderPoolsEnvelope: %v", err)
	}
	var envelope struct {
		Data []map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	allowed := map[string]bool{
		"id": true, "source": true, "source_url": true, "retrieved_at": true,
		"year": true, "nconv": true, "idconv": true, "title": true,
		"group": true, "shift": true, "seats": true, "access": true,
		"status": true, "status_history": true, "documents": true,
	}
	for k := range envelope.Data[0] {
		if !allowed[k] {
			t.Errorf("the output carries the unexpected key %q (S4: a bolsa is a list of people, this command serves convocatorias)", k)
		}
	}
}

// TestPoolsValidatesAgainstItsSchema: the rendered data item validates
// against schemas/job_pool.json (P-09).
func TestPoolsValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "job_pool.json"))
	if err != nil {
		t.Fatalf("reading schemas/job_pool.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/job_pool.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/job_pool.json", doc)
	sch, err := compiler.Compile("schemas/job_pool.json")
	if err != nil {
		t.Fatalf("compiling schemas/job_pool.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderPoolsEnvelope(&buf, samplePoolsResult()); err != nil {
		t.Fatalf("renderPoolsEnvelope: %v", err)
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
		t.Errorf("the answer does not validate against schemas/job_pool.json: %v", err)
	}
}
