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
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// contractsGoldenTime is the fetch moment the goldens and the sample result
// pin, so they never depend on the clock.
var contractsGoldenTime = time.Date(2026, 12, 11, 20, 25, 53, 0, time.FixedZone("CET", 3600))

// placspFixtureBytes is the derived capture the repository keeps
// (testdata/publicaciones/placsp/licitaciones.fixture.atom.txt).
func placspFixtureBytes(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "publicaciones", "placsp", "licitaciones.fixture.atom.txt"))
	if err != nil {
		t.Fatalf("reading the derived capture: %v", err)
	}
	return body
}

// placspFixtureServer serves the derived capture over 127.0.0.1: the only
// host a test may touch (ARRANQUE §10). Every path answers the same body —
// the path-insensitive convention the e2e harness of the other rows uses —
// so the tests point the source at it with ALICANTE_BASE_URL_PLACSP.
func placspFixtureServer(t *testing.T, body []byte) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// sampleContractsResult builds a deterministic ContractsResult with the one
// tender of the derived capture that passes the emisor criterion, so the
// goldens never depend on the clock or the network.
func sampleContractsResult() app.ContractsResult {
	return app.ContractsResult{
		Tenders: []app.Tender{sampleAlicanteTender()},
		Meta:    sampleContractsMeta(),
	}
}

func sampleAlicanteTender() app.Tender {
	date, hour := "2026-08-31", "13:00:00"
	typeCode, budget := "2", "42510.69"
	currency := "EUR"
	// El título y el órgano son los bytes de la entrada real del Ayuntamiento
	// de la captura: la copia completa del canal que el propietario descargó
	// después llega en UTF-8 limpio, y el parser sirve los bytes tal cual
	// (P-04). Las cinco entradas de otros órganos conservan, en cambio, la
	// codificación doble de la primera copia («Ã³» = U+00C3 U+00B3).
	return app.Tender{
		ID:           "https://contrataciondelestado.es/sindicacion/licitacionesPerfilContratante/20067846",
		Source:       "EXT-PLACSP",
		SourceURL:    "https://contrataciondelestado.es/sindicacion/sindicacion_643/licitacionesPerfilesContratanteCompleto3.atom",
		RetrievedAt:  contractsGoldenTime,
		Expediente:   "69/26",
		Title:        "Servicio transporte discrecional de autobús con conductor para salidas culturales de los socios/as de los centros municipales de mayores en el municipio de Alicante de la Concejalía de Mayores y de transporte discrecional de participantes en actividades comunitarias organizadas por los servicios sociales de la Concejalía de Bienestar Social del Ayuntamiento de Alicante",
		Organ:        "Junta de Gobierno Local del Ayuntamiento de Alicante",
		DIR3:         "L01030149",
		TypeCode:     &typeCode,
		BudgetAmount: &budget,
		Currency:     &currency,
		Status:       "RES",
		PublishedAt:  "2026-12-11T14:10:14.290+01:00",
		DeadlineDate: &date,
		DeadlineTime: &hour,
		URL:          "https://contrataciondelestado.es/wps/poc?uri=deeplink:detalle_licitacion&idEvl=Ylxvkifs5wQ4NavIWzMcHA%3D%3D",
	}
}

func sampleContractsMeta() output.Meta {
	notice := "Se leyó la primera página del canal de sindicación (la más reciente: ficheros de 500 entradas encadenadas con rel=\"next\"). Fuente de los datos: Plataforma de Contratación del Sector Público (Ministerio de Hacienda). Las licitaciones y adjudicaciones nombran adjudicatarios: se muestran tal como los publica la fuente, al vuelo, y no se guardan en el equipo."
	return output.Meta{
		Source:      "EXT-PLACSP",
		SourceURL:   "https://contrataciondelestado.es/sindicacion/sindicacion_643/licitacionesPerfilesContratanteCompleto3.atom",
		RetrievedAt: contractsGoldenTime.Format(time.RFC3339),
		Attribution: "Plataforma de Contratación del Sector Público · Dirección General del Patrimonio del Estado (Ministerio de Hacienda)",
		Notice:      &notice,
	}.WithAge(contractsGoldenTime.Add(time.Minute))
}

// TestGoldenContractsText pins the readable render of the row: header with
// the count, one block per licitación, footer with the source and the
// freshness.
func TestGoldenContractsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderContractsText(&buf, sampleContractsResult()); err != nil {
		t.Fatalf("renderContractsText: %v", err)
	}
	checkGolden(t, "contracts.txt", buf.String())
}

// TestGoldenContractsJSON pins the §6.1 envelope of the same result.
func TestGoldenContractsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderContractsEnvelope(&buf, sampleContractsResult()); err != nil {
		t.Fatalf("renderContractsEnvelope: %v", err)
	}
	checkGolden(t, "contracts.json", buf.String())
}

// TestContractsValidatesAgainstItsSchema: the rendered data item validates
// against schemas/tender.json (P-09).
func TestContractsValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "placsp_tender.json"))
	if err != nil {
		t.Fatalf("reading schemas/tender.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/tender.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/tender.json", doc)
	sch, err := compiler.Compile("schemas/tender.json")
	if err != nil {
		t.Fatalf("compiling schemas/tender.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderContractsEnvelope(&buf, sampleContractsResult()); err != nil {
		t.Fatalf("renderContractsEnvelope: %v", err)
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
		t.Errorf("the answer does not validate against schemas/tender.json: %v", err)
	}
}

// TestContractsFlagsRegistered: the row is a real body, not the
// not-implemented stub of the registration table.
func TestContractsFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "contracts")
	if cmd == nil {
		t.Fatal("the contracts command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the contracts row is still marked not-implemented")
	}
	for _, flag := range []string{"open", "min-budget", "type"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("the contracts row does not carry --%s", flag)
		}
	}
	if findByInvocation(New("0.1.0"), "contratos") == nil {
		t.Error("the contratos alias does not resolve")
	}
}

// TestContractsAliasEqualsRow: `alicante contratos` and `alicante contracts`
// print the same thing, byte for byte (S1: contratos is the top-level alias).
func TestContractsAliasEqualsRow(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLACSP", placspFixtureServer(t, placspFixtureBytes(t)))
	aliasOut, aliasErr, aliasCode := runMain("contratos")
	rowOut, rowErr, rowCode := runMain("contracts")
	if aliasCode != 0 || rowCode != 0 {
		t.Fatalf("exit codes alias=%d row=%d, stderr %q %q", aliasCode, rowCode, aliasErr, rowErr)
	}
	if aliasOut != rowOut {
		t.Errorf("the alias and the row disagree:\n--- alias ---\n%s\n--- row ---\n%s", aliasOut, rowOut)
	}
}

// TestContractsEndToEndJSON: over the fixture served on loopback, the
// envelope carries the one tender that passes the DIR3 criterion — the real
// Alicante entry 69/26 —, its meta names the source and the P-07 rule (S8).
func TestContractsEndToEndJSON(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLACSP", placspFixtureServer(t, placspFixtureBytes(t)))
	stdout, stderr, code := runMain("contracts", "--json")
	if code != 0 {
		t.Fatalf("contracts --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			Expediente string  `json:"expediente"`
			DIR3       string  `json:"dir3"`
			Status     string  `json:"status"`
			TypeCode   *string `json:"type_code"`
			Budget     *string `json:"budget_amount"`
		} `json:"data"`
		Meta struct {
			Source      string `json:"source"`
			Attribution string `json:"attribution"`
			Notice      string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" {
		t.Errorf("schema_version %q, want 1", envelope.SchemaVersion)
	}
	if len(envelope.Data) != 1 || envelope.Data[0].Expediente != "69/26" {
		t.Fatalf("data %+v, want only the real Alicante entry", envelope.Data)
	}
	td := envelope.Data[0]
	if td.DIR3 != "L01030149" || td.Status != "RES" || td.TypeCode == nil || *td.TypeCode != "2" || td.Budget == nil || *td.Budget != "42510.69" {
		t.Errorf("the tender fields are not what the capture publishes: %+v", td)
	}
	if envelope.Meta.Source != "EXT-PLACSP" {
		t.Errorf("meta source %q, want EXT-PLACSP", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.Notice, "no se guardan") {
		t.Errorf("notice %q misses the P-07 rule", envelope.Meta.Notice)
	}
}

// TestContractsEmisorCriterionPinned (S5): of the six entries the fixture
// carries — five real of other órganos (Chillón, Ejército, Écija, Carmona,
// Lozoyuela) and the real Alicante one (69/26, de la copia completa del
// canal) — only the one with DIR3 L01030149 enters, and the name of its
// órgano is untouched: the criterion is the DIR3, never the name.
func TestContractsEmisorCriterionPinned(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLACSP", placspFixtureServer(t, placspFixtureBytes(t)))
	stdout, stderr, code := runMain("contracts", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Expediente string `json:"expediente"`
			DIR3       string `json:"dir3"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 1 || envelope.Data[0].Expediente != "69/26" || envelope.Data[0].DIR3 != "L01030149" {
		t.Fatalf("data %+v, want only 69/26 with DIR3 L01030149", envelope.Data)
	}
	for _, foreign := range []string{"349/2026-2", "2026/ETSAE0921/00001111E", "13831/2026", "2026/000662-PeN", "681/2026"} {
		if strings.Contains(stdout, foreign) {
			t.Errorf("the foreign expediente %s entered the answer", foreign)
		}
	}
}

// TestContractsFlagsFilterOverWhatWasRead (S7): --open, --min-budget and
// --type apply over the read page; an empty result is exit 0 with its meta.
func TestContractsFlagsFilterOverWhatWasRead(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLACSP", placspFixtureServer(t, placspFixtureBytes(t)))
	// The one Alicante tender of the fixture is RES, 42510.69 EUR, type 2:
	// RES is not en plazo, so --open answers the empty list with its meta.
	stdout, _, code := runMain("contracts", "--open")
	if code != 0 {
		t.Fatalf("--open: exit code %d", code)
	}
	if !strings.Contains(stdout, "0 licitaciones") {
		t.Errorf("--open let the RES entry in: %s", stdout)
	}
	stdout, _, code = runMain("contracts", "--min-budget", "10000", "--json")
	if code != 0 {
		t.Fatalf("--min-budget: exit code %d", code)
	}
	if !strings.Contains(stdout, "69/26") {
		t.Errorf("--min-budget 10000 lost the 42510.69 entry: %s", stdout)
	}
	for _, args := range [][]string{{"--type", "99"}, {"--type", "1"}, {"--min-budget", "50000"}} {
		stdout, _, code = runMain(append([]string{"contracts"}, args...)...)
		if code != 0 {
			t.Fatalf("%v: exit code %d", args, code)
		}
		if !strings.Contains(stdout, "0 licitaciones") {
			t.Errorf("%v: the output %q does not announce the empty result", args, stdout)
		}
	}
	stdout, _, code = runMain("contracts", "--type", "2", "--json")
	if code != 0 {
		t.Fatalf("--type 2: exit code %d", code)
	}
	if !strings.Contains(stdout, "69/26") {
		t.Errorf("--type 2 lost the type-2 entry: %s", stdout)
	}
}

// TestContractsNoticeSaysTheFiltersWereApplied (S7): a filter the feed
// cannot apply is applied over what was read and meta.notice says so.
func TestContractsNoticeSaysTheFiltersWereApplied(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLACSP", placspFixtureServer(t, placspFixtureBytes(t)))
	stdout, _, code := runMain("contracts", "--type", "99", "--json")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if !strings.Contains(stdout, "sobre lo leído") {
		t.Errorf("the notice does not say the filter was applied over what was read: %s", stdout)
	}
}

// TestContractsMinBudgetNotANumberIsUsage (S11): a --min-budget that is not
// an import is usage, exit 2, before any fetch.
func TestContractsMinBudgetNotANumberIsUsage(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLACSP", placspFixtureServer(t, placspFixtureBytes(t)))
	_, stderr, code := runMain("contracts", "--min-budget", "mucho")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "--min-budget") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestContractsMinBudgetNegativeIsUsage (S11).
func TestContractsMinBudgetNegativeIsUsage(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLACSP", placspFixtureServer(t, placspFixtureBytes(t)))
	_, stderr, code := runMain("contracts", "--min-budget", "-1")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "--min-budget") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestContractsNegativeLimitIsAUsageError.
func TestContractsNegativeLimitIsAUsageError(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLACSP", placspFixtureServer(t, placspFixtureBytes(t)))
	_, stderr, code := runMain("contracts", "--limit", "-5")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "--limit") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestContractsOfflineIsAUsageError: the source keeps nothing on disk (S8),
// so --offline in a fresh CLI process can never serve anything.
func TestContractsOfflineIsAUsageError(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLACSP", placspFixtureServer(t, placspFixtureBytes(t)))
	_, stderr, code := runMain("contratos", "--offline")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("stderr %q does not say the source has no persistent cache", stderr)
	}
}

// TestContractsSourceDownIsUpstreamUnavailable (S11): a 5xx of the channel
// exits 5.
func TestContractsSourceDownIsUpstreamUnavailable(t *testing.T) {
	withFixedClock(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_PLACSP", srv.URL)
	_, stderr, code := runMain("contracts")
	if code != 5 {
		t.Fatalf("exit code %d, want 5, stderr %q", code, stderr)
	}
}

// TestContractsUnknownPageIsSourceChanged (S11): a 404 on the documented
// channel exits 7 with the pre-filled issue link.
func TestContractsUnknownPageIsSourceChanged(t *testing.T) {
	withFixedClock(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_PLACSP", srv.URL)
	stdout, _, code := runMain("contracts", "--json")
	if code != 7 {
		t.Fatalf("exit code %d, want 7", code)
	}
	if !strings.Contains(stdout, "issues/new") {
		t.Errorf("the error envelope %q does not carry the pre-filled issue link", stdout)
	}
}

// TestContractsUnexpectedShapeIsSourceChanged (S11): the WAF rejection page
// the portal answered to the live read of 2026-12-12 is not the feed:
// parsing stops with source_changed, exit 7, never a guess.
func TestContractsUnexpectedShapeIsSourceChanged(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_PLACSP", placspFixtureServer(t, []byte("<html>The requested URL was rejected</html>")))
	_, _, code := runMain("contracts", "--json")
	if code != 7 {
		t.Fatalf("exit code %d, want 7", code)
	}
}
