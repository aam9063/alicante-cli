package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file proves the tool answers with the JSON contract of the CLI
// command and that the SDK server speaks over stdio: a real SDK client
// connects over pipes, lists the tools with their annotations and calls two
// tools against captures served on loopback (ARRANQUE §10: no network
// beyond 127.0.0.1 in tests).

// fixtureServer serves one body at every path of a loopback server, which
// is enough for the two sources of the proof.
func fixtureServer(t *testing.T, contentType string, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func edictosFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "edictos", "edictos.rss"))
	if err != nil {
		t.Fatalf("reading the committed edictos capture: %v", err)
	}
	return body
}

func jobsFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "oposiciones", "listado", "oposiciones.listado.main.html"))
	if err != nil {
		t.Fatalf("reading the committed oposiciones capture: %v", err)
	}
	return body
}

// testAppForFixtures builds an app whose edictos, oposiciones and water
// sources point at loopback captures.
func testAppForFixtures(t *testing.T) *app.App {
	t.Helper()
	edictos := fixtureServer(t, "application/rss+xml", edictosFixture(t))
	jobs := fixtureServer(t, "text/html; charset=utf-8", jobsFixture(t))
	agua := fixtureServer(t, "text/html; charset=utf-8", aguaFixture(t))
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", edictos.URL)
	t.Setenv("ALICANTE_BASE_URL_OPOSICIONES", jobs.URL+"/")
	t.Setenv("ALICANTE_BASE_URL_AGUA", agua.URL+"/")
	// The commands read the local index only through an injected adapter, so
	// the tests never touch the user's store (DIA-02/DIA-04).
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return app.New("test")
}

// aguaFixture loads the committed capture of the concessionaire's cuts page.
func aguaFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "agua", "cortes-programados.html"))
	if err != nil {
		t.Fatalf("reading the water capture: %v", err)
	}
	return body
}

// serverOverPipes serves the registry over pipes the way the CLI runs it,
// and returns the client session the test drives.
func serverOverPipes(t *testing.T, a *app.App, opts ...Option) *mcp.ClientSession {
	t.Helper()
	r, err := NewRegistry(a, opts...)
	if err != nil {
		t.Fatalf("building the registry: %v", err)
	}
	// The server reads what the client writes and vice versa: inR feeds the
	// server's reader, outR drains its protocol output (S7: nothing else
	// may reach it).
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancel()
		_ = inW.Close()
		_ = inR.Close()
		_ = outW.Close()
		_ = outR.Close()
	})
	go func() { _ = Run(ctx, r, "test", inR, outW, io.Discard) }()
	client := mcp.NewClient(&mcp.Implementation{Name: "probe", Version: "0"}, nil)
	session, err := client.Connect(ctx, &mcp.IOTransport{Reader: outR, Writer: inW}, nil)
	if err != nil {
		t.Fatalf("connecting the client: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// envelope decodes the §6.1 success envelope of a tool answer.
type envelope struct {
	SchemaVersion string `json:"schema_version"`
	Data          []any  `json:"data"`
	Meta          struct {
		Source      string `json:"source"`
		RetrievedAt string `json:"retrieved_at"`
	} `json:"meta"`
}

func decodeEnvelope(t *testing.T, text string) envelope {
	t.Helper()
	var env envelope
	if err := json.Unmarshal([]byte(text), &env); err != nil {
		t.Fatalf("the tool answer is not the §6.1 envelope: %v\n%s", err, text)
	}
	return env
}

func decodeErrorEnvelope(t *testing.T, text string) (string, int) {
	t.Helper()
	var body struct {
		Error struct {
			Type     string `json:"type"`
			ExitCode int    `json:"exit_code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(text), &body); err != nil {
		t.Fatalf("the tool answer is not the §6.3 envelope: %v\n%s", err, text)
	}
	return body.Error.Type, body.Error.ExitCode
}

// TestInitializeListsEveryToolWithItsAnnotations drives the server over the
// SDK client: initialize (inside Connect), tools/list with every tool and
// its annotation (S1, S2). Without the flag the five documented mutating
// tools declare destructiveHint and readOnlyHint false; every other tool is
// read-only.
func TestInitializeListsEveryToolWithItsAnnotations(t *testing.T) {
	session := serverOverPipes(t, app.New("test"))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	if len(res.Tools) == 0 {
		t.Fatal("tools/list returned no tools")
	}
	mutatingSeen := map[string]bool{}
	for _, tool := range res.Tools {
		if tool.Annotations == nil {
			t.Errorf("tool %s carries no annotations", tool.Name)
			continue
		}
		if plainMutatingTools[tool.Name] {
			mutatingSeen[tool.Name] = true
			if tool.Annotations.ReadOnlyHint {
				t.Errorf("mutating tool %s declares readOnlyHint: true", tool.Name)
			}
			if tool.Annotations.DestructiveHint == nil || !*tool.Annotations.DestructiveHint {
				t.Errorf("mutating tool %s does not declare destructiveHint: true", tool.Name)
			}
			continue
		}
		if !tool.Annotations.ReadOnlyHint {
			t.Errorf("read tool %s does not declare readOnlyHint: true", tool.Name)
		}
		if tool.Annotations.DestructiveHint != nil && *tool.Annotations.DestructiveHint {
			t.Errorf("read tool %s declares destructiveHint: true", tool.Name)
		}
	}
	for name := range plainMutatingTools {
		if !mutatingSeen[name] {
			t.Errorf("mutating tool %s is not in tools/list without --allow-tramitar", name)
		}
	}
}

// TestInitializeInstructionsMatchTheRegistry: the instructions of
// initialize describe the registry the server serves — the cita writes and
// watch subcommands with their safeguards in the plain server, and the
// tramitar tools added only when --allow-tramitar opened their door.
func TestInitializeInstructionsMatchTheRegistry(t *testing.T) {
	tramitarTestEnv(t)
	plain := serverOverPipes(t, app.New("test"))
	without := plain.InitializeResult().Instructions
	if strings.Contains(without, "solo lectura") {
		t.Errorf("the instructions of a server with the cita and watch writes claim solo lectura: %q", without)
	}
	if strings.Contains(without, "tramitar") {
		t.Errorf("the plain instructions name the tramitar tools: %q", without)
	}
	for _, want := range []string{"appointments_book", "appointments_cancel", "watch_add", "watch_run", "watch_remove", "elicitation"} {
		if !strings.Contains(without, want) {
			t.Errorf("the plain instructions do not name %s: %q", want, without)
		}
	}

	withFlag := serverOverPipes(t, app.New("test"), WithAllowTramitar(true))
	with := withFlag.InitializeResult().Instructions
	for _, want := range []string{"appointments_book", "appointments_cancel", "tramitar_plan", "tramitar_status", "tramitar_shot", "tramitar_start", "tramitar_fill", "tramitar_click", "destructiveHint", "elicitation"} {
		if !strings.Contains(with, want) {
			t.Errorf("the instructions of a server with --allow-tramitar do not name %s: %q", want, with)
		}
	}
}

// TestNoticesListAnswersTheFixture calls notices_list over stdio against
// the committed capture: the answer is the §6.1 envelope with the ten
// edictos of the capture and the meta of the source.
func TestNoticesListAnswersTheFixture(t *testing.T) {
	session := serverOverPipes(t, testAppForFixtures(t))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "notices_list",
	})
	if err != nil {
		t.Fatalf("tools/call notices_list: %v", err)
	}
	if res.IsError {
		t.Fatalf("notices_list answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if env.SchemaVersion != "1" {
		t.Errorf("schema_version = %q, want 1", env.SchemaVersion)
	}
	if len(env.Data) != 10 {
		t.Errorf("the capture has 10 edictos, the answer carried %d\nTEXT:\n%s", len(env.Data), text)
	}
	if env.Meta.Source != "SRC-EDICTOS" {
		t.Errorf("meta.source = %q, want SRC-EDICTOS", env.Meta.Source)
	}
	if _, err := time.Parse(time.RFC3339, env.Meta.RetrievedAt); err != nil {
		t.Errorf("meta.retrieved_at %q is not RFC3339: %v", env.Meta.RetrievedAt, err)
	}
}

// TestJobsListAnswersTheFixture calls jobs_list over stdio against the
// committed capture of the oposiciones listing.
func TestJobsListAnswersTheFixture(t *testing.T) {
	session := serverOverPipes(t, testAppForFixtures(t))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "jobs_list",
		Arguments: map[string]any{
			"open": true,
		},
	})
	if err != nil {
		t.Fatalf("tools/call jobs_list: %v", err)
	}
	if res.IsError {
		t.Fatalf("jobs_list answered a tool error: %s", res.Content)
	}
	env := decodeEnvelope(t, textOf(t, res))
	if len(env.Data) == 0 {
		t.Fatal("jobs_list answered no convocatoria for a capture that carries calls")
	}
	if env.Meta.Source != "SRC-OPO" {
		t.Errorf("meta.source = %q, want SRC-OPO", env.Meta.Source)
	}
}

// TestToolRefusalCarriesTheErrorEnvelope: a bad argument is a §6.3 error of
// type usage with exit code 2, as IsError — the same contract the CLI
// reports (§6.3).
func TestToolRefusalCarriesTheErrorEnvelope(t *testing.T) {
	session := serverOverPipes(t, testAppForFixtures(t))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "notices_list",
		Arguments: map[string]any{
			"municipal": true,
			"others":    true,
		},
	})
	if err != nil {
		t.Fatalf("tools/call notices_list: %v", err)
	}
	if !res.IsError {
		t.Fatal("municipal and others together must answer a tool error")
	}
	eType, eCode := decodeErrorEnvelope(t, textOf(t, res))
	if eType != "usage" {
		t.Errorf("error type = %q, want usage", eType)
	}
	if eCode != 2 {
		t.Errorf("exit_code = %d, want 2", eCode)
	}
}

// textOf returns the text content of a tool result.
func textOf(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	var texts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			texts = append(texts, tc.Text)
		}
	}
	if len(texts) != 1 {
		t.Fatalf("the result carries %d text contents, want exactly one: %v", len(texts), res.Content)
	}
	return strings.TrimSpace(texts[0])
}

// TestWaterOutagesAnswersTheFixture calls water_outages over stdio against
// the committed capture of the concessionaire's page: the answer is the §6.1
// envelope with the single handoff item, the source of the page and the
// freshness stamp — the passthrough is proven, not just the registration
// (DIA-04, JD-A-005).
func TestWaterOutagesAnswersTheFixture(t *testing.T) {
	session := serverOverPipes(t, testAppForFixtures(t))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "water_outages",
	})
	if err != nil {
		t.Fatalf("tools/call water_outages: %v", err)
	}
	if res.IsError {
		t.Fatalf("water_outages answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if len(env.Data) != 1 {
		t.Fatalf("water_outages carries %d items, want the single handoff\nTEXT:\n%s", len(env.Data), text)
	}
	if env.Meta.Source != "EXT-AGUA" {
		t.Errorf("meta.source = %q, want EXT-AGUA", env.Meta.Source)
	}
	if _, err := time.Parse(time.RFC3339, env.Meta.RetrievedAt); err != nil {
		t.Errorf("meta.retrieved_at %q is not RFC3339: %v", env.Meta.RetrievedAt, err)
	}
	if !strings.Contains(text, "amaem.maps.arcgis.com") {
		t.Errorf("the handoff does not carry the published map:\n%s", text)
	}
}

// censoMCPFixtureServer serves the five census sheets of testdata/censo
// the way the portal serves them; the host is 127.0.0.1, the only host a
// test may touch (ARRANQUE §10). The alta is testdata/censo/
// inscripcion.html, the capture VIV-02 unified with the copy VIV-01
// used to keep in testdata/vivienda (JD-A-004): every fixture reads one
// file.
func censoMCPFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(name string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "censo", name))
		if err != nil {
			t.Fatalf("reading the committed census capture %s: %v", name, err)
		}
		return body
	}
	sheets := map[string]string{
		// The five real slugs of the portal, as the table of
		// internal/source/pmva pins them.
		"/es/tramites/inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal":  "inscripcion.html",
		"/es/tramites/renovacion-inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato": "renovacion.html",
		"/es/tramites/modificacion-datos-inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del":   "modificacion.html",
		"/es/tramites/baja-persona-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal": "baja-persona.html",
		"/es/tramites/baja-toda-unidad-convivencial-censo-demandantes-viviendas-publicas-arrendamiento-del":    "baja-unidad.html",
	}
	mux := http.NewServeMux()
	for path, name := range sheets {
		body := read(name)
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(body)
		})
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// TestHousingCensusAnswersTheFixture drives the housing_census tool over
// stdio against the five census sheets of testdata/censo (JD-A-002):
// without an inscription date the reminder carries the published rule
// and no dates for anyone; with one, it carries the arithmetic end; a
// bad date answers the §6.3 usage error envelope, never a silent
// rule-only reminder. The isolated XDG directories of the run stay
// empty: the census opens no store and writes nothing (S3).
func TestHousingCensusAnswersTheFixture(t *testing.T) {
	dataDir, configDir := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("ALICANTE_BASE_URL_PMVA", censoMCPFixtureServer(t).URL)
	session := serverOverPipes(t, app.New("test"))

	typed := func(t *testing.T, text string) struct {
		Data []struct {
			Kind            string `json:"kind"`
			RenewalReminder *struct {
				Rule            string `json:"rule"`
				InscriptionDate string `json:"inscription_date"`
				ValidityUntil   string `json:"validity_until"`
			} `json:"renewal_reminder"`
		} `json:"data"`
		Meta struct {
			Source string `json:"source"`
		} `json:"meta"`
	} {
		t.Helper()
		var typedEnv struct {
			Data []struct {
				Kind            string `json:"kind"`
				RenewalReminder *struct {
					Rule            string `json:"rule"`
					InscriptionDate string `json:"inscription_date"`
					ValidityUntil   string `json:"validity_until"`
				} `json:"renewal_reminder"`
			} `json:"data"`
			Meta struct {
				Source string `json:"source"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(text), &typedEnv); err != nil {
			t.Fatalf("the tool answer is not an envelope with typed items: %v\n%s", err, text)
		}
		return typedEnv
	}

	// Without a date: the rule-only reminder over the five steps.
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "housing_census"})
	if err != nil {
		t.Fatalf("tools/call housing_census: %v", err)
	}
	if res.IsError {
		t.Fatalf("housing_census answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if len(env.Data) != 5 {
		t.Fatalf("housing_census carries %d items, want the five procedures\nTEXT:\n%s", len(env.Data), text)
	}
	if env.Meta.Source != "SRC-PMVA" {
		t.Errorf("meta.source = %q, want SRC-PMVA", env.Meta.Source)
	}
	noDate := typed(t, text)
	var reminders int
	for _, item := range noDate.Data {
		if item.Kind != "renovacion" {
			if item.RenewalReminder != nil {
				t.Errorf("the item %s carries a reminder that belongs to the renovación", item.Kind)
			}
			continue
		}
		reminders++
		if item.RenewalReminder == nil {
			t.Fatal("the renovación item carries no renewal reminder")
		}
		if item.RenewalReminder.Rule == "" {
			t.Error("the rule-only reminder lost the published rule")
		}
		if item.RenewalReminder.InscriptionDate != "" || item.RenewalReminder.ValidityUntil != "" {
			t.Errorf("without a date the reminder computed dates anyway: %q / %q", item.RenewalReminder.InscriptionDate, item.RenewalReminder.ValidityUntil)
		}
	}
	if reminders != 1 {
		t.Fatalf("the answer carries %d reminders, want 1\nTEXT:\n%s", reminders, text)
	}

	// With a date: the arithmetic end appears in the answer.
	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "housing_census",
		Arguments: map[string]any{
			"inscription_date": "2025-03-14",
		},
	})
	if err != nil {
		t.Fatalf("tools/call housing_census with a date: %v", err)
	}
	if res.IsError {
		t.Fatalf("housing_census with a date answered a tool error: %s", res.Content)
	}
	withDate := typed(t, textOf(t, res))
	var dated bool
	for _, item := range withDate.Data {
		if item.Kind != "renovacion" || item.RenewalReminder == nil {
			continue
		}
		dated = true
		if got, want := item.RenewalReminder.InscriptionDate, "2025-03-14"; got != want {
			t.Errorf("inscription_date = %q, want %q", got, want)
		}
		if got, want := item.RenewalReminder.ValidityUntil, "2027-03-14"; got != want {
			t.Errorf("validity_until = %q, want %q (the arithmetic end of the passed date)", got, want)
		}
	}
	if !dated {
		t.Fatal("the dated answer lost the renovación reminder: a broken argument plumbing answers a rule-only reminder")
	}

	// A bad date: the §6.3 usage error envelope, never a silent
	// rule-only reminder.
	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "housing_census",
		Arguments: map[string]any{
			"inscription_date": "14-03-2025",
		},
	})
	if err != nil {
		t.Fatalf("tools/call housing_census with a bad date: %v", err)
	}
	if !res.IsError {
		t.Fatal("a bad inscription_date must answer a tool error, not a silent rule-only reminder")
	}
	eType, eCode := decodeErrorEnvelope(t, textOf(t, res))
	if eType != "usage" {
		t.Errorf("error type = %q, want usage", eType)
	}
	if eCode != 2 {
		t.Errorf("exit_code = %d, want 2", eCode)
	}

	// Nothing was stored: the isolated XDG directories carry no file
	// before or after the three calls (S3: the date is never written).
	for _, dir := range []string{dataDir, configDir} {
		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				t.Errorf("the MCP run wrote a file where nothing may be stored: %s", path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walking %s: %v", dir, err)
		}
	}
}

// ---- VIV-04: the housing_calls stdio call test ----

// bonoBDNSFixtureServer serves the two endpoints the BDNS client touches:
// the first search page, whose content is built in the test (the Bono
// convocatoria of SPIKE-14 narrowed in by its published title, one
// non-housing convocatoria of the same emisor and one row of another
// municipio the emisor criterion leaves out), and one detail per kept
// convocatoria. Nothing is committed and nothing is real network.
func bonoBDNSFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	search := `{"content":[` +
		`{"id":700001,"numeroConvocatoria":"904546","descripcion":"AYUDAS DESTINADAS AL ALQUILER DE VIVIENDA HABITUAL PARA JÓVENES DEL MUNICIPIO DE ALICANTE EN 2026","fechaRecepcion":"2026-05-11","nivel1":"LOCAL","nivel2":"ALICANTE","nivel3":"AYUNTAMIENTO DE ALICANTE"},` +
		`{"id":700002,"numeroConvocatoria":"904547","descripcion":"SUBVENCIONES A ASOCIACIONES DE FESTIVALES DE LA CIUDAD","fechaRecepcion":"2026-05-12","nivel1":"LOCAL","nivel2":"ALICANTE","nivel3":"AYUNTAMIENTO DE ALICANTE"},` +
		`{"id":700003,"numeroConvocatoria":"904548","descripcion":"AYUDAS PARA EL MANTENIMIENTO DE VIVIENDAS EN BENISSA","fechaRecepcion":"2026-05-12","nivel1":"LOCAL","nivel2":"BENISSA","nivel3":"AYUNTAMIENTO DE BENISSA"}` +
		`],"last":true}`
	details := map[string]string{
		"904546": `{"codigoBDNS":"904546","descripcion":"AYUDAS DESTINADAS AL ALQUILER DE VIVIENDA HABITUAL PARA JÓVENES DEL MUNICIPIO DE ALICANTE EN 2026","presupuestoTotal":248000.0,"fechaInicioSolicitud":"2026-12-01","fechaFinSolicitud":"2027-01-31","tiposBeneficiarios":[{"descripcion":"Personas físicas"}]}`,
		"904547": `{"codigoBDNS":"904547","descripcion":"SUBVENCIONES A ASOCIACIONES DE FESTIVALES DE LA CIUDAD"}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/bdnstrans/api/convocatorias/busqueda":
			_, _ = w.Write([]byte(search))
		case "/bdnstrans/api/convocatorias":
			detail, ok := details[r.URL.Query().Get("numConv")]
			if !ok {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(detail))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// bonoDOGVFixtureServer serves one day of the DOGV built in the test: two
// announcements of the Ayuntamiento, one of them a housing one by its
// published title. The date the client asks for never changes the body:
// the day is what the fixture says, and the fixed fechaSumario stamps it.
func bonoDOGVFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	day := `{"cabecera":{"numeroDogv":10511,"fecha":"14-12-2026","any":"2026"},"disposiciones":[` +
		`{"id":1,"titulo":"RESOLUCIÓN DE 8 DE MAYO DE 2026, SOBRE AYUDAS AL ALQUILER DE VIVIENDA PARA JÓVENES","seccion":{"id":1,"descripcion":"I. DISPOSICIONES GENERALES"},"subseccion":{"id":2,"descripcion":"Ayuntamiento de Alicante"},"paginaInicial":"1234","organismo":"Ayuntamiento de Alicante","consolidacion":false,"fechaPublicacion":"14/12/2026","codigoInsercion":"2026/11234","numOrden":1,"urlPdf":"","borrador":false},` +
		`{"id":2,"titulo":"ANUNCIO DE LICITACIÓN DEL SERVICIO DE LIMPIEZA VIARIA","seccion":{"id":1,"descripcion":"III. CONVENIOS Y ACUERDOS"},"subseccion":{"id":2,"descripcion":"Ayuntamiento de Alicante"},"paginaInicial":"1240","organismo":"Ayuntamiento de Alicante","consolidacion":false,"fechaPublicacion":"14/12/2026","codigoInsercion":"2026/11235","numOrden":2,"urlPdf":"","borrador":false}` +
		`],"fechaSumario":"14-12-2026"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(day))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestHousingCallsAnswersTheFixture drives the housing_calls tool over
// stdio (the lesson of VIV-02: pinning a name is not enough), with the
// BDNS, DOGV and pmva clients over loopback fixtures built in the test —
// the news and the bases are the committed captures of the call, the BDNS
// and DOGV bodies are built here and never real network. The answer is
// the §6.1 envelope with the three kinds, the narrowing is said in
// meta.notice and the handler really runs.
func TestHousingCallsAnswersTheFixture(t *testing.T) {
	dataDir, configDir := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	news, err := os.ReadFile(filepath.Join("..", "..", "testdata", "convocatorias", "bono-noticia.html"))
	if err != nil {
		t.Fatalf("reading the committed news capture: %v", err)
	}
	bases, err := os.ReadFile(filepath.Join("..", "..", "testdata", "convocatorias", "bases-bono-2026.pdf"))
	if err != nil {
		t.Fatalf("reading the committed bases capture: %v", err)
	}
	pmvaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/es/noticias/bases-ayudas-destinadas-al-alquiler-vivienda":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(news)
		case "/sites/default/files/documentos/202605/bases-aprobadas-jgl-28-04-2026.pdf":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(bases)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(pmvaSrv.Close)
	t.Setenv("ALICANTE_BASE_URL_PMVA", pmvaSrv.URL)
	t.Setenv("ALICANTE_BASE_URL_BDNS", bonoBDNSFixtureServer(t).URL)
	t.Setenv("ALICANTE_BASE_URL_DOGV", bonoDOGVFixtureServer(t).URL)
	session := serverOverPipes(t, app.New("test"))

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "housing_calls"})
	if err != nil {
		t.Fatalf("tools/call housing_calls: %v", err)
	}
	if res.IsError {
		t.Fatalf("housing_calls answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if len(env.Data) != 3 {
		t.Fatalf("housing_calls carries %d items, want the three kinds (bono, bdns, dogv)\nTEXT:\n%s", len(env.Data), text)
	}
	if env.Meta.Source != "SRC-PMVA" {
		t.Errorf("meta.source = %q, want SRC-PMVA", env.Meta.Source)
	}
	if !strings.Contains(text, "904546") {
		t.Error("the answer lost the BDNS convocatoria of the fixture")
	}
	if !strings.Contains(text, "se acotó por el título publicado") {
		t.Error("meta.notice does not say how the crossing was narrowed")
	}
	if strings.Contains(strings.ToLower(text), "cumples") || strings.Contains(strings.ToLower(text), "tienes derecho") {
		t.Error("the answer asserts eligibility")
	}
	// The --open argument reaches the handler: only the convocatoria whose
	// published window covers today survives the filter, and the tool
	// still answers an envelope.
	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "housing_calls",
		Arguments: map[string]any{
			"open": true,
		},
	})
	if err != nil {
		t.Fatalf("tools/call housing_calls with open: %v", err)
	}
	if res.IsError {
		t.Fatalf("housing_calls with open answered a tool error: %s", res.Content)
	}
	opened := decodeEnvelope(t, textOf(t, res))
	if len(opened.Data) != 1 {
		t.Fatalf("housing_calls with open carries %d items, want the one whose published window covers today\nTEXT:\n%s", len(opened.Data), textOf(t, res))
	}
}

// TestHousingPromotionsAnswersTheFixture drives the housing_promotions
// tool over stdio (VIV-03, the VIV-02/VIV-04 lesson: pinning a name in
// the registry is not enough): the curated list is repository data, so
// no fixture server is needed — the answer must carry the four entries
// (one per physical promotion, El Portón unified with its two
// evidences), each with its status_date and an evidence URL, and the
// filters must reach the use case. The isolated XDG directories of the
// run stay empty: the promotions row opens no store and writes nothing
// (S3).
func TestHousingPromotionsAnswersTheFixture(t *testing.T) {
	dataDir, configDir := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	session := serverOverPipes(t, app.New("test"))

	// Without filters: the five curated entries, each with its hard-rule
	// fields.
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "housing_promotions"})
	if err != nil {
		t.Fatalf("tools/call housing_promotions: %v", err)
	}
	if res.IsError {
		t.Fatalf("housing_promotions answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if len(env.Data) != 4 {
		t.Fatalf("housing_promotions carries %d items, want the four curated promotions (El Portón unified)\nTEXT:\n%s", len(env.Data), text)
	}
	if env.Meta.Source != "SRC-PROMO" {
		t.Errorf("meta.source = %q, want SRC-PROMO", env.Meta.Source)
	}
	var typedEnv struct {
		Data []struct {
			ID         string `json:"id"`
			Status     string `json:"status"`
			StatusDate string `json:"status_date"`
			Evidence   []struct {
				URL string `json:"url"`
			} `json:"evidence"`
		} `json:"data"`
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(text), &typedEnv); err != nil {
		t.Fatalf("the tool answer is not an envelope with typed items: %v\n%s", err, text)
	}
	seen := 0
	portonEvidences := 0
	for _, item := range typedEnv.Data {
		if item.StatusDate == "" {
			t.Errorf("the tool served %s without its status_date (AGENTS §5.1)", item.ID)
		}
		if len(item.Evidence) == 0 || item.Evidence[0].URL == "" {
			t.Errorf("the tool served %s without an evidence URL (AGENTS §5.1)", item.ID)
		}
		if item.ID == "porton-entrega" {
			portonEvidences = len(item.Evidence)
		}
		if item.ID != "" {
			seen++
		}
	}
	if seen != 4 {
		t.Errorf("the tool served %d identified items, want 4", seen)
	}
	if portonEvidences != 2 {
		t.Errorf("the tool served %d evidences for El Portón, want 2 (works finished as history, keys handed over as the state served)", portonEvidences)
	}
	if !strings.Contains(typedEnv.Meta.Notice, "curada y versionada") {
		t.Error("meta.notice does not say the list is curated and versioned")
	}

	// With a filter: only the promotions whose published state matches.
	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "housing_promotions",
		Arguments: map[string]any{
			"status": "entregada",
		},
	})
	if err != nil {
		t.Fatalf("tools/call housing_promotions with status: %v", err)
	}
	if res.IsError {
		t.Fatalf("housing_promotions with status answered a tool error: %s", res.Content)
	}
	filtered := decodeEnvelope(t, textOf(t, res))
	if len(filtered.Data) != 1 {
		t.Fatalf("housing_promotions with status=entregada carries %d items, want the one El Portón entry\nTEXT:\n%s", len(filtered.Data), textOf(t, res))
	}

	// An unknown token: the §6.3 usage error envelope, never an empty
	// answer that looks like data.
	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "housing_promotions",
		Arguments: map[string]any{
			"status": "derribada",
		},
	})
	if err != nil {
		t.Fatalf("tools/call housing_promotions with a bad token: %v", err)
	}
	if !res.IsError {
		t.Fatal("an unknown --status must answer a tool error, not an empty answer")
	}
	eType, eCode := decodeErrorEnvelope(t, textOf(t, res))
	if eType != "usage" {
		t.Errorf("error type = %q, want usage", eType)
	}
	if eCode != 2 {
		t.Errorf("exit_code = %d, want 2", eCode)
	}

	// Nothing was stored: the isolated XDG directories carry no file
	// after the three calls (S3).
	for _, dir := range []string{dataDir, configDir} {
		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				t.Errorf("the MCP run wrote a file where nothing may be stored: %s", path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walking %s: %v", dir, err)
		}
	}
}
