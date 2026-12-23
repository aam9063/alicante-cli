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

// grantsGoldenTime is the fetch moment the goldens and the sample result
// pin, so they never depend on the clock.
var grantsGoldenTime = time.Date(2026, 12, 10, 9, 0, 0, 0, time.FixedZone("CET", 3600))

// sampleGrantsResult builds a deterministic GrantsResult with one grant of
// the emisor. The authorized capture window (SUBV-01 S4) pinned the shape
// of the source and the towns that must stay out; it carried no convocatoria
// of the Ayuntamiento, so the golden sample carries a constructed one with
// the same shape the captures prove: the row fields and the detail fields,
// with the published window filled.
func sampleGrantsResult() app.GrantsResult {
	return app.GrantsResult{
		Grants: []app.Grant{sampleAlicanteGrant()},
		Meta:   sampleGrantsMeta(),
	}
}

func sampleAlicanteGrant() app.Grant {
	budget := 25000.5
	beneficiaries := []string{"ENTIDADES SIN ÁNIMO DE LUCRO"}
	return app.Grant{
		ID:            "999001",
		Source:        "EXT-BDNS",
		SourceURL:     "https://www.infosubvenciones.es/bdnstrans/api/convocatorias/busqueda",
		RetrievedAt:   grantsGoldenTime,
		BDNSCode:      "948001",
		Title:         "Convocatoria de subvenciones a proyectos culturales del Ayuntamiento de Alicante",
		Organ:         "AYUNTAMIENTO DE ALICANTE",
		Municipality:  "ALICANTE",
		ReceivedAt:    "2026-12-10",
		Budget:        &budget,
		OpenFrom:      strPtr("2026-12-15"),
		OpenTo:        strPtr("2027-01-31"),
		Beneficiaries: beneficiaries,
		URL:           "https://www.infosubvenciones.es/bdnstrans/GE/es/convocatorias/948001",
	}
}

func sampleGrantsMeta() output.Meta {
	notice := "Se leyeron las dos primeras páginas de la búsqueda de convocatorias (las más recientes). Fuente de los datos: Base de Datos Nacional de Subvenciones (SNPSAP). El API advierte que la información es dinámica: los datos pueden corregirse, modificarse o eliminarse después de su extracción."
	return output.Meta{
		Source:      "EXT-BDNS",
		SourceURL:   "https://www.infosubvenciones.es/bdnstrans/api/convocatorias/busqueda",
		RetrievedAt: grantsGoldenTime.Format(time.RFC3339),
		Attribution: "Origen de los datos: Intervención General de la Administración del Estado",
		Notice:      &notice,
	}.WithAge(grantsGoldenTime.Add(time.Minute))
}

// TestGoldenGrantsText pins the readable render of the row: header with the
// count, one block per convocatoria with what the source publishes, footer
// with the citation the reuse conditions prescribe and the freshness.
func TestGoldenGrantsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderGrantsText(&buf, sampleGrantsResult()); err != nil {
		t.Fatalf("renderGrantsText: %v", err)
	}
	checkGolden(t, "grants.txt", buf.String())
}

// TestGoldenGrantsJSON pins the §6.1 envelope of the same result.
func TestGoldenGrantsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderGrantsEnvelope(&buf, sampleGrantsResult()); err != nil {
		t.Fatalf("renderGrantsEnvelope: %v", err)
	}
	checkGolden(t, "grants.json", buf.String())
}

// TestGrantsValidatesAgainstItsSchema: the rendered data item validates
// against schemas/bdns_grant.json (P-09). The charter schemas/grant.json is
// the marker of the §4 Grant entity, whose shape cannot carry the órgano
// fields the emisor criterion is pinned to (S5), so the row carries its own
// schema.
func TestGrantsValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "bdns_grant.json"))
	if err != nil {
		t.Fatalf("reading schemas/bdns_grant.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/bdns_grant.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/bdns_grant.json", doc)
	sch, err := compiler.Compile("schemas/bdns_grant.json")
	if err != nil {
		t.Fatalf("compiling schemas/bdns_grant.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderGrantsEnvelope(&buf, sampleGrantsResult()); err != nil {
		t.Fatalf("renderGrantsEnvelope: %v", err)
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
		t.Errorf("the answer does not validate against schemas/bdns_grant.json: %v", err)
	}
}

// TestGrantsFlagsRegistered: the row is a real body, not the
// not-implemented stub of the registration table.
func TestGrantsFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "grants")
	if cmd == nil {
		t.Fatal("the grants command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the grants row is still marked not-implemented")
	}
	if cmd.Flags().Lookup("open") == nil {
		t.Error("the grants row does not carry --open")
	}
	if findByInvocation(New("0.1.0"), "subvenciones") == nil {
		t.Error("the subvenciones alias does not resolve")
	}
}

// bdnsFixtureServer serves the captures over 127.0.0.1, dispatched the way
// the API dispatches: the search by its page number, the detail by its
// numConv. The tests point the source at it with ALICANTE_BASE_URL_BDNS.
type bdnsFixtureServer struct {
	URL    string
	search map[string][]byte
	detail map[string][]byte
	status int
}

func newBdnsFixtureServer(t *testing.T, page0 []byte) *bdnsFixtureServer {
	t.Helper()
	s := &bdnsFixtureServer{
		search: map[string][]byte{"0": page0},
		detail: map[string][]byte{},
		status: http.StatusOK,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := []byte(`{"content":[],"last":true}`)
		if r.URL.Path == "/bdnstrans/api/convocatorias/busqueda" {
			if page, ok := s.search[r.URL.Query().Get("page")]; ok {
				body = page
			}
		} else if r.URL.Path == "/bdnstrans/api/convocatorias" {
			if code, ok := s.detail[r.URL.Query().Get("numConv")]; ok {
				body = code
			} else {
				s.status = http.StatusNotFound
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(s.status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	s.URL = srv.URL
	return s
}

// bdnsCaptureBytes reads one capture of testdata/bdns.
func bdnsCaptureBytes(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "bdns", name))
	if err != nil {
		t.Fatalf("reading the capture %s: %v", name, err)
	}
	return body
}

// TestGrantsAliasEqualsRow: `alicante subvenciones` and `alicante grants`
// print the same thing, byte for byte (S1: subvenciones is the top-level
// alias). Over the real captures the answer is the empty result, and the
// two paths must still agree.
func TestGrantsAliasEqualsRow(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BDNS", newBdnsFixtureServer(t, bdnsCaptureBytes(t, "convocatorias_page0.raw.json")).URL)
	aliasOut, aliasErr, aliasCode := runMain("subvenciones")
	rowOut, rowErr, rowCode := runMain("grants")
	if aliasCode != 0 || rowCode != 0 {
		t.Fatalf("exit codes alias=%d row=%d, stderr %q %q", aliasCode, rowCode, aliasErr, rowErr)
	}
	if aliasOut != rowOut {
		t.Errorf("the alias and the row disagree:\n--- alias ---\n%s\n--- row ---\n%s", aliasOut, rowOut)
	}
}

// TestGrantsEndToEndKeepsTheTownsOfTheProvinceOut (S5): over the two real
// captures — ten towns and órganos of the whole country, among them
// Almoradí and Benissa, towns of the province of Alicante — the answer is
// the empty result, exit 0, with the meta that says what was read. A town
// of the province entering this test means the criterion loosened.
func TestGrantsEndToEndKeepsTheTownsOfTheProvinceOut(t *testing.T) {
	withFixedClock(t)
	srv := newBdnsFixtureServer(t, bdnsCaptureBytes(t, "convocatorias_page0.raw.json"))
	srv.search["1"] = bdnsCaptureBytes(t, "convocatorias_page1.raw.json")
	t.Setenv("ALICANTE_BASE_URL_BDNS", srv.URL)
	stdout, stderr, code := runMain("grants", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			BDNSCode string `json:"bdns_code"`
		} `json:"data"`
		Meta struct {
			Source string `json:"source"`
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" {
		t.Errorf("schema_version %q, want 1", envelope.SchemaVersion)
	}
	if len(envelope.Data) != 0 {
		t.Fatalf("data %+v, want the empty result: the towns of the province must stay out", envelope.Data)
	}
	for _, town := range []string{"ALMORADÍ", "BENISSA", "CASTELLDEFELS"} {
		if strings.Contains(stdout, town) {
			t.Errorf("the town %s entered the answer", town)
		}
	}
	if envelope.Meta.Source != "EXT-BDNS" {
		t.Errorf("meta source %q, want EXT-BDNS", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.Notice, "dinámica") {
		t.Errorf("notice %q misses the dynamic-data warning", envelope.Meta.Notice)
	}
}

// alicanteSearchPage is a synthetic first page with the one row the emisor
// keeps, shaped like the capture rows.
const alicanteSearchPage = `{"content":[
	{"id":999001,"numeroConvocatoria":"948001","descripcion":"Convocatoria de subvenciones a proyectos culturales del Ayuntamiento de Alicante","fechaRecepcion":"2026-12-10","nivel1":"LOCAL","nivel2":"ALICANTE","nivel3":"AYUNTAMIENTO DE ALICANTE"},
	{"id":1149835,"numeroConvocatoria":"948274","descripcion":"EXP. 9691/2026.- CERTAMEN FOTOGRÁFICO","fechaRecepcion":"2026-12-10","nivel1":"LOCAL","nivel2":"ALMORADÍ","nivel3":"AYUNTAMIENTO DE ALMORADÍ"}
],"pageable":{},"last":false,"totalElements":670822,"totalPages":67083,"number":0,"size":10}`

// alicanteDetailPage is the synthetic detail of that row, with the window,
// the budget and the beneficiarios the captures prove the detail publishes.
const alicanteDetailPage = `{"id":999001,"codigoBDNS":"948001","descripcion":"Convocatoria de subvenciones a proyectos culturales del Ayuntamiento de Alicante","presupuestoTotal":25000.5,"fechaRecepcion":"2026-12-10","fechaInicioSolicitud":"2026-12-15","fechaFinSolicitud":"2027-01-31","tiposBeneficiarios":[{"descripcion":"ENTIDADES SIN ÁNIMO DE LUCRO"}]}`

// TestGrantsEndToEndServesTheEmisorRow: over a page that carries an emisor
// row, the answer carries the merged convocatoria — the row fields and the
// detail fields — with the meta of the bounded read; the Almoradí row
// beside it stays out and its detail is never fetched.
func TestGrantsEndToEndServesTheEmisorRow(t *testing.T) {
	withFixedClock(t)
	srv := newBdnsFixtureServer(t, []byte(alicanteSearchPage))
	srv.detail["948001"] = []byte(alicanteDetailPage)
	t.Setenv("ALICANTE_BASE_URL_BDNS", srv.URL)
	stdout, stderr, code := runMain("grants", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			BDNSCode     string   `json:"bdns_code"`
			Title        string   `json:"title"`
			Organ        string   `json:"organ"`
			Municipality string   `json:"municipality"`
			ReceivedAt   string   `json:"received_at"`
			Budget       *float64 `json:"budget"`
			OpenFrom     *string  `json:"open_from"`
			OpenTo       *string  `json:"open_to"`
			URL          string   `json:"url"`
		} `json:"data"`
		Meta struct {
			Source      string `json:"source"`
			Attribution string `json:"attribution"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 1 || envelope.Data[0].BDNSCode != "948001" {
		t.Fatalf("data %+v, want only the emisor row", envelope.Data)
	}
	g := envelope.Data[0]
	if g.Organ != "AYUNTAMIENTO DE ALICANTE" || g.Municipality != "ALICANTE" || g.ReceivedAt != "2026-12-10" {
		t.Errorf("the row fields are not what the source publishes: %+v", g)
	}
	if g.Budget == nil || *g.Budget != 25000.5 || g.OpenFrom == nil || *g.OpenFrom != "2026-12-15" || g.OpenTo == nil || *g.OpenTo != "2027-01-31" {
		t.Errorf("the detail fields are not what the source publishes: %+v", g)
	}
	if g.URL != "https://www.infosubvenciones.es/bdnstrans/GE/es/convocatorias/948001" {
		t.Errorf("url %q, want the page of the convocatoria in the portal", g.URL)
	}
	if envelope.Meta.Attribution != "Origen de los datos: Intervención General de la Administración del Estado" {
		t.Errorf("attribution %q, want the citation the reuse conditions prescribe", envelope.Meta.Attribution)
	}
}

// TestGrantsOpenEndToEnd (S6): --open keeps the convocatorias whose
// published window covers the day the clock fixes (2026-12-10); the
// convocatoria whose window the source does not publish stays out and
// meta.notice says so instead of inventing an opening date.
func TestGrantsOpenEndToEnd(t *testing.T) {
	withFixedClock(t)
	srv := newBdnsFixtureServer(t, []byte(alicanteSearchPage))
	srv.detail["948001"] = []byte(alicanteDetailPage)
	t.Setenv("ALICANTE_BASE_URL_BDNS", srv.URL)
	// The published window of the sample starts 2026-12-15: not open yet on
	// the fixed day, so --open answers the empty result.
	stdout, stderr, code := runMain("grants", "--open", "--json")
	if code != 0 {
		t.Fatalf("--open: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 0 {
		t.Errorf("--open kept a convocatoria whose window does not cover today: %s", stdout)
	}
	// The same read without --open serves it.
	stdout, _, code = runMain("grants", "--json")
	if code != 0 || !strings.Contains(stdout, "948001") {
		t.Fatalf("plain read lost the emisor row: code %d, %s", code, stdout)
	}
}

// TestGrantsOpenWithoutDeadlineSaysSo (S6): the capture proves a
// convocatoria whose window the source publishes only as prose; --open
// leaves it out and the notice counts it.
func TestGrantsOpenWithoutDeadlineSaysSo(t *testing.T) {
	withFixedClock(t)
	noWindow := `{"id":999001,"codigoBDNS":"948001","descripcion":"Convocatoria de subvenciones a proyectos culturales del Ayuntamiento de Alicante","presupuestoTotal":25000.5,"fechaRecepcion":"2026-12-10","fechaInicioSolicitud":null,"fechaFinSolicitud":null}`
	srv := newBdnsFixtureServer(t, []byte(alicanteSearchPage))
	srv.detail["948001"] = []byte(noWindow)
	t.Setenv("ALICANTE_BASE_URL_BDNS", srv.URL)
	stdout, stderr, code := runMain("grants", "--open", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 0 {
		t.Errorf("the convocatoria without a published deadline entered --open: %s", stdout)
	}
	if !strings.Contains(envelope.Meta.Notice, "no publica el plazo de solicitud de 1 convocatorias") {
		t.Errorf("notice %q does not count the convocatorias without a published deadline", envelope.Meta.Notice)
	}
}

// TestGrantsLimitCapsTheRead: --limit caps the convocatorias the command
// serves and the notice says the read stopped there.
func TestGrantsLimitCapsTheRead(t *testing.T) {
	withFixedClock(t)
	twoRows := `{"content":[
		{"id":1,"numeroConvocatoria":"948001","descripcion":"a","fechaRecepcion":"2026-12-10","nivel1":"LOCAL","nivel2":"ALICANTE","nivel3":"AYUNTAMIENTO DE ALICANTE"},
		{"id":2,"numeroConvocatoria":"948002","descripcion":"b","fechaRecepcion":"2026-12-10","nivel1":"LOCAL","nivel2":"ALICANTE","nivel3":"AYUNTAMIENTO DE ALICANTE"}
	],"last":false}`
	srv := newBdnsFixtureServer(t, []byte(twoRows))
	srv.detail["948001"] = []byte(alicanteDetailPage)
	t.Setenv("ALICANTE_BASE_URL_BDNS", srv.URL)
	stdout, stderr, code := runMain("grants", "--limit", "1", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if strings.Contains(stdout, "948002") {
		t.Errorf("--limit 1 served more than one convocatoria: %s", stdout)
	}
	if !strings.Contains(stdout, "--limit 1") {
		t.Errorf("the notice does not say the read stopped at the limit: %s", stdout)
	}
}

// TestGrantsNegativeLimitIsAUsageError.
func TestGrantsNegativeLimitIsAUsageError(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BDNS", newBdnsFixtureServer(t, []byte(alicanteSearchPage)).URL)
	_, stderr, code := runMain("grants", "--limit", "-5")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "--limit") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestGrantsOfflineIsAUsageError: the source keeps nothing on disk, so
// --offline in a fresh CLI process can never serve anything.
func TestGrantsOfflineIsAUsageError(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BDNS", newBdnsFixtureServer(t, []byte(alicanteSearchPage)).URL)
	_, stderr, code := runMain("subvenciones", "--offline")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("stderr %q does not say the source has no persistent cache", stderr)
	}
}

// TestGrantsSourceDownIsUpstreamUnavailable (S7): a 5xx of the API exits 5.
func TestGrantsSourceDownIsUpstreamUnavailable(t *testing.T) {
	withFixedClock(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_BDNS", srv.URL)
	_, stderr, code := runMain("grants")
	if code != 5 {
		t.Fatalf("exit code %d, want 5, stderr %q", code, stderr)
	}
}

// TestGrantsUnknownPageIsSourceChanged (S7): a 404 on the documented
// endpoint exits 7 with the pre-filled issue link.
func TestGrantsUnknownPageIsSourceChanged(t *testing.T) {
	withFixedClock(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_BDNS", srv.URL)
	stdout, _, code := runMain("grants", "--json")
	if code != 7 {
		t.Fatalf("exit code %d, want 7", code)
	}
	if !strings.Contains(stdout, "issues/new") {
		t.Errorf("the error envelope %q does not carry the pre-filled issue link", stdout)
	}
}

// TestGrantsNotJSONIsUpstreamUnavailable (S7): the WAF rejection page the
// host answers with a 200 is not the API: exit 5 and no invitation to report
// a change of shape.
func TestGrantsNotJSONIsUpstreamUnavailable(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BDNS", newBdnsFixtureServer(t, bdnsCaptureBytes(t, "robots.txt")).URL)
	stdout, _, code := runMain("grants", "--json")
	if code != 5 {
		t.Fatalf("exit code %d, want 5", code)
	}
	if !strings.Contains(stdout, "upstream_unavailable") || strings.Contains(stdout, "ha cambiado de forma") {
		t.Errorf("stdout = %s, want upstream_unavailable without a change of shape", stdout)
	}
}
