package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
)

// tramitesCatalogFixture loads the committed catalog capture for the loopback
// servers of the end-to-end checks (ARRANQUE §10: no network beyond
// 127.0.0.1).
func tramitesCatalogFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "sede", "servicios.html"))
	if err != nil {
		t.Fatalf("reading the catalog capture: %v", err)
	}
	return body
}

// tramitesSheetFixture loads the committed sheet capture of the empadronamiento.
func tramitesSheetFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "sede", "ficha-tramite-empadronamiento.html"))
	if err != nil {
		t.Fatalf("reading the sheet capture: %v", err)
	}
	return body
}

// tramitesE2E points the two bases of the tramites source at loopback servers
// serving the committed captures: the catalog on one, the fichas on the other.
// It returns the total number of requests both servers received, so a test can
// prove how much network a command used (ARRANQUE §10: no network beyond
// 127.0.0.1).
func tramitesE2E(t *testing.T) func() int {
	t.Helper()
	catalog := tramitesCatalogFixture(t)
	sheet := tramitesSheetFixture(t)
	var hits int32
	count := func() int { return int(atomic.LoadInt32(&hits)) }
	catSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "text/html; charset=UTF-8")
		_, _ = w.Write(catalog)
	}))
	portalSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&hits, 1)
		if req.URL.Path != "/es/node/1793" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(sheet)
	}))
	t.Cleanup(catSrv.Close)
	t.Cleanup(portalSrv.Close)
	t.Setenv("ALICANTE_BASE_URL_TRAMITES", catSrv.URL)
	t.Setenv("ALICANTE_BASE_URL_TRAMITES_PORTAL", portalSrv.URL)
	return count
}

// sampleProcedures builds the deterministic result the goldens pin: three
// rows of the committed catalog, one of them a direct tramitador link with
// its handoff, plus the empadronamiento ficha for the show golden.
func sampleProceduresSearch() app.ProceduresResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 10, 12, 48, 0, 0, madrid)
	base := func(id, sourceURL string) model.Base {
		return model.Base{ID: id, Source: "SRC-TRAMITES", SourceURL: sourceURL, RetrievedAt: ret}
	}
	area := func(name string) *string { return &name }
	online := "https://bpm.alicante.es/OAC/TramitadorExt.jsp?useClave=true&texpcod=URBA&idioma=es"
	urbAuth := model.AuthClave
	urbHandoff := output.NewHandoff(online,
		"Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
		[]string{output.MethodClave, output.MethodCertificate}, output.LevelHigh, output.ClaveUnknown)
	procs := []model.Procedure{
		{
			Base:  base("1793", "https://www.alicante.es/es/node/1793"),
			Title: "Altas y modificaciones en el Padrón Municipal de Habitantes",
			Area:  area("Padrón de habitantes"),
		},
		{
			Base:      base("1747", "https://www.alicante.es/es/node/1747"),
			Title:     "Certificado de empadronamiento",
			Area:      area("Padrón de habitantes"),
			OnlineURL: nil,
		},
		{
			Base:      base(online, online),
			Title:     "Trámites Concejalía de Urbanismo",
			Area:      area("Urbanismo"),
			OnlineURL: &online,
			Auth:      &urbAuth,
			Handoff:   &urbHandoff,
		},
	}
	meta := output.Meta{
		Source:      "SRC-TRAMITES",
		SourceURL:   "https://sedeelectronica.alicante.es/servicios.php",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(ret.Add(30 * time.Second))
	return app.ProceduresResult{Procedures: procs, Meta: meta}
}

func sampleProcedureShow() app.ProcedureResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 10, 12, 48, 0, 0, madrid)
	description := "Inscripción en el Padrón Municipal de Habitantes (tanto procedentes de otro municipio como por primera vez), y cambios de domicilio de personas ya empadronadas en Alicante. TRÁMITE POR MEDIOS ELECTRÓNICOS: la Ley 39/2015 generaliza los medios electrónicos."
	online := "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES03&useClave=true"
	auth := model.AuthClave
	handoff := output.NewHandoff(online,
		"Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
		[]string{output.MethodClave, output.MethodCertificate}, output.LevelHigh, output.ClaveUnknown)
	p := model.Procedure{
		Base: model.Base{
			ID:          "1793",
			Source:      "SRC-TRAMITES",
			SourceURL:   "https://www.alicante.es/es/tramites/altas-y-cambios-domicilio-padron-municipal-habitantes",
			RetrievedAt: ret,
		},
		Title:       "Altas y cambios de domicilio en el Padrón Municipal de Habitantes",
		Area:        strPtr("Padrón de habitantes"),
		Description: &description,
		Documents: []model.DocumentRef{
			{Title: "Todos los documentos a presentar tienen que estar en vigor y deben ser originales, salvo que se indique lo contrario."},
			{Title: "D.N.I., Pasaporte o Permiso de Conducir (teniendo que acreditar el resto de datos obligatorios mediante otro documento)."},
		},
		Places: []string{
			"Oficina de Atención Ciudadana (OAC) 'Séneca'",
			"Oficina de Atención Ciudadana (OAC) 'Labradores'",
		},
		OnlineURL: &online,
		Auth:      &auth,
		Handoff:   &handoff,
	}
	meta := output.Meta{
		Source:      "SRC-TRAMITES",
		SourceURL:   p.Base.SourceURL,
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(ret.Add(30 * time.Second))
	return app.ProcedureResult{Procedure: p, Meta: meta}
}

func strPtr(s string) *string { return &s }

// TestProceduresShowTramitadorEntryMakesZeroFichaRequests is the blocker
// proof at the command surface: `tramites show` on the Urbanismo row, whose
// id is the tramitador link itself, must succeed with the handoff built from
// what the catalog already gives and must never request the ficha of it. The
// only request the row needs is the catalog lookup that finds it; nothing is
// sent to the tramitador or to any other host.
func TestProceduresShowTramitadorEntryMakesZeroFichaRequests(t *testing.T) {
	hits := tramitesE2E(t)
	id := "https://bpm.alicante.es/OAC/TramitadorExt.jsp?useClave=true&texpcod=URBA&idioma=es"
	stdout, stderr, code := runMain("tramites", "show", id, "--json")
	if code != 0 {
		t.Fatalf("tramites show on the tramitador row: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			ID        string  `json:"id"`
			Title     string  `json:"title"`
			OnlineURL *string `json:"online_url"`
			Auth      *string `json:"auth"`
			Handoff   *struct {
				URL          string `json:"url"`
				Instructions string `json:"instructions"`
			} `json:"handoff"`
		} `json:"data"`
		Meta struct {
			RetrievedAt string `json:"retrieved_at"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("data holds %d procedures, want the one row", len(envelope.Data))
	}
	p := envelope.Data[0]
	if p.ID != id || p.OnlineURL == nil || *p.OnlineURL != id {
		t.Errorf("row id/online_url %q / %v, want the tramitador link as data", p.ID, p.OnlineURL)
	}
	if p.Handoff == nil || p.Handoff.URL != id {
		t.Errorf("handoff %v, want it built from the catalog row with its link", p.Handoff)
	}
	if p.Handoff != nil && p.Handoff.Instructions != "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti." {
		t.Errorf("handoff instructions %q are not the verbatim §6.4 text", p.Handoff.Instructions)
	}
	if p.Auth == nil || *p.Auth != "clave" {
		t.Errorf("auth %v, want clave for a tramitador row", p.Auth)
	}
	if envelope.Meta.RetrievedAt == "" || strings.HasPrefix(envelope.Meta.RetrievedAt, "0001-") {
		t.Errorf("meta retrieved_at %q, want the catalog fetch time: a row the ficha never asked for is dated by the catalog", envelope.Meta.RetrievedAt)
	}
	if got := hits(); got != 1 {
		t.Errorf("the show used %d requests, want 1 (the catalog lookup only): the ficha of a tramitador row is never fetched", got)
	}
}

// TestProceduresAreaFlagRegistered: the --area flag of §5.1 exists on the row
// so the body can read it.
func TestProceduresAreaFlagRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "tramites")
	if cmd == nil {
		t.Fatal("the procedures command is not registered")
	}
	if cmd.Flags().Lookup("area") == nil {
		t.Error("the procedures command misses its --area flag")
	}
}

// TestProceduresSearchEndToEnd: `alicante tramites search --json` against the
// captures served on loopback returns the §6.1 envelope with the 17
// procedures of the catalog, grouped by epigrafe.
func TestProceduresSearchEndToEnd(t *testing.T) {
	tramitesE2E(t)
	stdout, stderr, code := runMain("tramites", "search", "--json")
	if code != 0 {
		t.Fatalf("tramites search --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID    string           `json:"id"`
			Title string           `json:"title"`
			Area  *string          `json:"area"`
			Auth  *string          `json:"auth"`
			Docs  *json.RawMessage `json:"documents"`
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
	if len(envelope.Data) != 17 {
		t.Fatalf("data holds %d procedures, want 17", len(envelope.Data))
	}
	if envelope.Meta.Source != "SRC-TRAMITES" {
		t.Errorf("meta source %q, want SRC-TRAMITES", envelope.Meta.Source)
	}
	// A catalog row the ficha was never asked about stays null everywhere
	// (P-04): no invented documents, no invented auth.
	row := envelope.Data[0]
	if row.Auth != nil {
		t.Errorf("catalog row auth %q, want null: the ficha was not consulted", *row.Auth)
	}
	if row.Docs != nil {
		t.Errorf("catalog row documents %s, want null (P-04)", row.Docs)
	}
	var padron int
	for _, d := range envelope.Data {
		if d.Area != nil && *d.Area == "Padrón de habitantes" {
			padron++
		}
	}
	if padron != 10 {
		t.Errorf("%d procedures in the Padrón de habitantes epigrafe, want 10", padron)
	}
}

// TestProceduresSearchTextFilter: `tramites search TEXT` is a plain contains
// over the title (§5.2).
func TestProceduresSearchTextFilter(t *testing.T) {
	tramitesE2E(t)
	stdout, stderr, code := runMain("tramites", "search", "empadronamiento", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Title string `json:"title"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 5 {
		t.Fatalf("text filter got %d procedures, want the 5 whose title says empadronamiento", len(envelope.Data))
	}
	for _, d := range envelope.Data {
		if !strings.Contains(strings.ToLower(d.Title), "empadronamiento") {
			t.Errorf("title %q leaked through the text filter", d.Title)
		}
	}
}

// TestProceduresAreaFilterEndToEnd: --area filters by the epigrafe of the
// catalog.
func TestProceduresAreaFilterEndToEnd(t *testing.T) {
	tramitesE2E(t)
	stdout, stderr, code := runMain("tramites", "search", "--area", "padrón", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Area *string `json:"area"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 10 {
		t.Fatalf("--area padrón got %d procedures, want 10", len(envelope.Data))
	}
	for _, d := range envelope.Data {
		if d.Area == nil || *d.Area != "Padrón de habitantes" {
			t.Errorf("area %v leaked through the --area filter", d.Area)
		}
	}
}

// TestProceduresShowEndToEnd pins the whole ficha contract of
// `tramites show 1793 --json`: the observed ES03 tramitador link (L5), the
// handoff of §6.4 with both identification methods, the places of the sheet
// and the documents of the documentacion field.
func TestProceduresShowEndToEnd(t *testing.T) {
	tramitesE2E(t)
	stdout, stderr, code := runMain("tramites", "show", "1793", "--json")
	if code != 0 {
		t.Fatalf("tramites show 1793 --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			ID          string  `json:"id"`
			Title       string  `json:"title"`
			Area        *string `json:"area"`
			Description *string `json:"description"`
			Documents   []struct {
				Title string  `json:"title"`
				URL   *string `json:"url"`
			} `json:"documents"`
			Places    []string `json:"places"`
			OnlineURL *string  `json:"online_url"`
			Auth      *string  `json:"auth"`
			Handoff   *struct {
				Required     bool     `json:"required"`
				Level        string   `json:"level"`
				Methods      []string `json:"methods"`
				URL          string   `json:"url"`
				Instructions string   `json:"instructions"`
				ClaveStatus  string   `json:"clave_status"`
				CheckedAt    *string  `json:"checked_at"`
			} `json:"handoff"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("data holds %d procedures, want the one ficha", len(envelope.Data))
	}
	p := envelope.Data[0]
	if p.ID != "1793" || p.Title != "Altas y cambios de domicilio en el Padrón Municipal de Habitantes" {
		t.Errorf("ficha id/title %q / %q", p.ID, p.Title)
	}
	if p.Area == nil || *p.Area != "Padrón de habitantes" {
		t.Errorf("area %v, want the epigrafe of the catalog", p.Area)
	}
	if p.Description == nil || !strings.Contains(*p.Description, "Inscripción en el Padrón Municipal de Habitantes") {
		t.Errorf("description %v misses the observed text", p.Description)
	}
	if len(p.Documents) != 30 {
		t.Errorf("documents %d, want the 30 items of the documentacion field", len(p.Documents))
	}
	if len(p.Places) != 2 {
		t.Errorf("places %d, want the two OAC of the sheet", len(p.Places))
	}
	online := "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES03&useClave=true"
	if p.OnlineURL == nil || *p.OnlineURL != online {
		t.Errorf("online_url %v, want %q (texpcod ES03 observed, not ES02)", p.OnlineURL, online)
	}
	if p.Auth == nil || *p.Auth != "clave" {
		t.Errorf("auth %v, want clave", p.Auth)
	}
	if p.Handoff == nil {
		t.Fatal("a tramitador ficha must carry the handoff")
	}
	h := p.Handoff
	if !h.Required || h.Level != "high" {
		t.Errorf("handoff required %v level %q", h.Required, h.Level)
	}
	if len(h.Methods) != 2 || h.Methods[0] != "clave" || h.Methods[1] != "certificate" {
		t.Errorf("handoff methods %v, want [clave certificate]", h.Methods)
	}
	if h.URL != online {
		t.Errorf("handoff url %q, want the observed link", h.URL)
	}
	if h.Instructions != "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti." {
		t.Errorf("handoff instructions %q are not the verbatim §6.4 text", h.Instructions)
	}
	if h.ClaveStatus != "unknown" || h.CheckedAt != nil {
		t.Errorf("clave_status %q checked_at %v, want unknown and null: the program never checks Cl@ve", h.ClaveStatus, h.CheckedAt)
	}
}

// TestProceduresShowNotFound: an id outside the catalog is a typed not_found
// with exit code 4.
func TestProceduresShowNotFound(t *testing.T) {
	tramitesE2E(t)
	stdout, _, code := runMain("tramites", "show", "999999", "--json")
	if code != 4 {
		t.Fatalf("show 999999: exit code %d, want 4 (not_found)", code)
	}
	if !strings.Contains(stdout, "not_found") {
		t.Errorf("error envelope %q does not name the type", stdout)
	}
}

// TestProceduresShowNeedsAnID: `tramites show` without an id is a usage error
// that names the way out, exit code 2.
func TestProceduresShowNeedsAnID(t *testing.T) {
	tramitesE2E(t)
	_, stderr, code := runMain("tramites", "show")
	if code != 2 {
		t.Fatalf("show without id: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "show ID") && !strings.Contains(stderr, "show") {
		t.Errorf("stderr %q does not name the usage", stderr)
	}
}

// TestProceduresUnknownSubcommand: anything that is not search or show is a
// usage error with the two ways of the row, exit code 2.
func TestProceduresUnknownSubcommand(t *testing.T) {
	tramitesE2E(t)
	_, stderr, code := runMain("tramites", "fichar")
	if code != 2 {
		t.Fatalf("tramites fichar: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "search") || !strings.Contains(stderr, "show") {
		t.Errorf("stderr %q does not name the two subcommands", stderr)
	}
}

// TestProceduresBareListsTheCatalog: `alicante tramites` with no subcommand
// lists the whole catalog, the way the index row reads (search without text).
func TestProceduresBareListsTheCatalog(t *testing.T) {
	tramitesE2E(t)
	stdout, stderr, code := runMain("tramites")
	if code != 0 {
		t.Fatalf("alicante tramites: exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "Catálogo de trámites") {
		t.Errorf("output %q does not open with the catalog header", stdout)
	}
	if !strings.Contains(stdout, "Padrón") {
		t.Errorf("output %q does not show the epigrafe areas", stdout)
	}
}

// TestProceduresOfflineIsAUsageError: the catalog has only the in-process
// cache, so --offline in a fresh CLI process can never serve anything (same
// honesty as `edictos`).
func TestProceduresOfflineIsAUsageError(t *testing.T) {
	tramitesE2E(t)
	_, stderr, code := runMain("tramites", "search", "--offline")
	if code != 2 {
		t.Fatalf("--offline: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("stderr %q does not say the source has no persistent cache", stderr)
	}
}

// TestProceduresNegativeLimitIsAUsageError: --limit -5 is a usage error that
// names the flag.
func TestProceduresNegativeLimitIsAUsageError(t *testing.T) {
	tramitesE2E(t)
	_, stderr, code := runMain("tramites", "search", "--limit", "-5")
	if code != 2 {
		t.Fatalf("--limit -5: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "--limit") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestProceduresJSONAndJSONLTogetherIsAUsageError: --json and --jsonl
// together is a usage error, not a silent preference (§6.3).
func TestProceduresJSONAndJSONLTogetherIsAUsageError(t *testing.T) {
	tramitesE2E(t)
	stdout, _, code := runMain("tramites", "search", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("--json --jsonl: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stdout, "excluyentes") {
		t.Errorf("the error envelope %q does not explain the exclusion", stdout)
	}
}

// TestProceduresAliasWorks: the English name and the Spanish alias reach the
// same body (D-01).
func TestProceduresAliasWorks(t *testing.T) {
	tramitesE2E(t)
	stdout, stderr, code := runMain("procedures", "search", "--json")
	if code != 0 {
		t.Fatalf("procedures search --json: exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "SRC-TRAMITES") {
		t.Errorf("output %q is not the catalog envelope", stdout)
	}
}

// TestProceduresTextShowsAccents: the readable mode of the catalog decodes
// the epigrafe names with their accents (UTF-8 HTML of the sede, SPIKE-02).
func TestProceduresTextShowsAccents(t *testing.T) {
	tramitesE2E(t)
	stdout, stderr, code := runMain("tramites")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "Padrón de habitantes") {
		t.Errorf("the text output %q does not show the accented area", stdout)
	}
	if strings.Contains(stdout, "Ã³") {
		t.Errorf("the text output %q is mojibake", stdout)
	}
}

// TestGoldenProceduresSearchText pins the readable render of the catalog.
func TestGoldenProceduresSearchText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderProceduresSearchText(&buf, sampleProceduresSearch()); err != nil {
		t.Fatalf("renderProceduresSearchText: %v", err)
	}
	checkGolden(t, "procedures-search.txt", buf.String())
}

// TestGoldenProceduresSearchJSON pins the §6.1 envelope of the catalog.
func TestGoldenProceduresSearchJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderProceduresSearchEnvelope(&buf, sampleProceduresSearch()); err != nil {
		t.Fatalf("renderProceduresSearchEnvelope: %v", err)
	}
	checkGolden(t, "procedures-search.json", buf.String())
}

// TestGoldenProceduresShowText pins the readable render of the ficha.
func TestGoldenProceduresShowText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderProcedureShowText(&buf, sampleProcedureShow()); err != nil {
		t.Fatalf("renderProcedureShowText: %v", err)
	}
	checkGolden(t, "procedures-show.txt", buf.String())
}

// TestGoldenProceduresShowJSON pins the §6.1 envelope of the ficha.
func TestGoldenProceduresShowJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderProcedureShowEnvelope(&buf, sampleProcedureShow()); err != nil {
		t.Fatalf("renderProcedureShowEnvelope: %v", err)
	}
	checkGolden(t, "procedures-show.json", buf.String())
}
