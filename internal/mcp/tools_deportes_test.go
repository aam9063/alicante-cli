package mcp

// This file proves the deportes tools (facilities, account, track,
// calendar, courses, swim, prices, refund and entities) answer with the JSON contract
// over stdio, against the committed captures of testdata/dep-web served on
// loopback (AGENTS.md §10: no network beyond 127.0.0.1 in tests).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// depFixtureServer serves the dep-web captures by path, the way the portal
// serves them: the guide, one ficha per slug, the hours news and the
// sign-up trámite.
func depFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(file string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-web", file))
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", file, err)
		}
		return body
	}
	mux := http.NewServeMux()
	serve := func(file string) http.HandlerFunc {
		body := read(file)
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/es/equipamientos/deportes", serve("guia-deportes.html"))
	mux.HandleFunc("/es/noticias/horario-bano-libre-piscinas-municipales-4", serve("horario-bano-libre.html"))
	mux.HandleFunc("/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes", serve("alta-usuario.html"))
	mux.HandleFunc("/es/equipamientos/", func(w http.ResponseWriter, r *http.Request) {
		serve(strings.TrimPrefix(r.URL.Path, "/es/equipamientos/")+".html")(w, r)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// testAppForDepFixtures builds an app whose dep-web source points at the
// loopback captures, with the data directory in a temp dir so no test
// touches the user's real database.
func testAppForDepFixtures(t *testing.T) *app.App {
	t.Helper()
	srv := depFixtureServer(t)
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", srv.URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return app.New("test")
}

// TestSportsFacilitiesAnswersTheFixture drives the server over stdio and
// calls sports_facilities: the answer is the §6.1 envelope with the 27
// facilities of the capture, open_now null everywhere and the meta of the
// source.
func TestSportsFacilitiesAnswersTheFixture(t *testing.T) {
	session := serverOverPipes(t, testAppForDepFixtures(t))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "sports_facilities",
	})
	if err != nil {
		t.Fatalf("tools/call sports_facilities: %v", err)
	}
	if res.IsError {
		t.Fatalf("sports_facilities answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if env.SchemaVersion != "1" {
		t.Errorf("schema_version = %q, want 1", env.SchemaVersion)
	}
	if len(env.Data) != 27 {
		t.Fatalf("the capture has 27 facilities, the answer carried %d\nTEXT:\n%.600s", len(env.Data), text)
	}
	if env.Meta.Source != "SRC-DEP-WEB" {
		t.Errorf("meta.source = %q, want SRC-DEP-WEB", env.Meta.Source)
	}
	// open_now is null in every item: the source publishes no live state.
	raw, err := json.Marshal(env.Data)
	if err != nil {
		t.Fatalf("marshalling the items: %v", err)
	}
	var items []struct {
		OpenNow *bool `json:"open_now"`
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("the items are not facilities: %v", err)
	}
	for i, item := range items {
		if item.OpenNow != nil {
			t.Errorf("item %d answers open_now %v, want null", i, *item.OpenNow)
		}
	}
}

// TestSportsAccountAnswersTheFixture drives the server over stdio and
// calls sports_account: the answer is the §6.1 envelope with the one
// sign-up item, the platform handoff and the ten in-person points.
func TestSportsAccountAnswersTheFixture(t *testing.T) {
	session := serverOverPipes(t, testAppForDepFixtures(t))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "sports_account",
	})
	if err != nil {
		t.Fatalf("tools/call sports_account: %v", err)
	}
	if res.IsError {
		t.Fatalf("sports_account answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if len(env.Data) != 1 {
		t.Fatalf("the answer carried %d items, want 1\nTEXT:\n%.600s", len(env.Data), text)
	}
	if env.Meta.Source != "SRC-DEP-WEB" {
		t.Errorf("meta.source = %q, want SRC-DEP-WEB", env.Meta.Source)
	}
	raw, err := json.Marshal(env.Data[0])
	if err != nil {
		t.Fatalf("marshalling the item: %v", err)
	}
	var acc struct {
		PlatformURL string   `json:"platform_url"`
		Allows      []string `json:"allows"`
		Points      []string `json:"points_of_service"`
	}
	if err := json.Unmarshal(raw, &acc); err != nil {
		t.Fatalf("the item is not the account: %v", err)
	}
	if acc.PlatformURL != "https://w2.alicante.es/ciudadano/" {
		t.Errorf("platform_url = %q, want the handoff the trámite publishes", acc.PlatformURL)
	}
	if len(acc.Allows) != 5 {
		t.Errorf("allows = %d items, want 5", len(acc.Allows))
	}
	if len(acc.Points) != 10 {
		t.Errorf("points_of_service = %d items, want 10", len(acc.Points))
	}
}

// trackFixtureServer serves the committed captures of the track
// (testdata/dep-pista) on loopback, the way the portal serves them.
func trackFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(file string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-pista", file))
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", file, err)
		}
		return body
	}
	mux := http.NewServeMux()
	serve := func(file, contentType string) http.HandlerFunc {
		body := read(file)
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", contentType)
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/es/equipamientos/estadio-atletismo-joaquin-villar", serve("ficha-estadio.html", "text/html; charset=utf-8"))
	mux.HandleFunc("/es/contenidos/pista-atletismo", serve("pista-contenidos.html", "text/html; charset=utf-8"))
	mux.HandleFunc("/sites/default/files/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf", serve("protocolo-uso.pdf", "application/pdf"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// TestSportsTrackAnswersTheFixture drives the server over stdio and calls
// sports_track: the answer is the §6.1 envelope with the track item,
// open_now null and the tickets of the protocol when asked.
func TestSportsTrackAnswersTheFixture(t *testing.T) {
	srv := trackFixtureServer(t)
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", srv.URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	session := serverOverPipes(t, app.New("test"))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "sports_track",
		Arguments: map[string]any{"section": "tickets"},
	})
	if err != nil {
		t.Fatalf("tools/call sports_track: %v", err)
	}
	if res.IsError {
		t.Fatalf("sports_track answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if env.SchemaVersion != "1" {
		t.Errorf("schema_version = %q, want 1", env.SchemaVersion)
	}
	if len(env.Data) != 1 {
		t.Fatalf("the answer carried %d items, want 1\nTEXT:\n%.600s", len(env.Data), text)
	}
	if !strings.Contains(text, "2026-04-01") {
		t.Errorf("the answer misses the protocol date:\n%.600s", text)
	}
	if !strings.Contains(text, "2.35") {
		t.Errorf("the answer misses the 2.35 entry price:\n%.600s", text)
	}
}

// calendarFixtureServer serves the two calendar captures (testdata/dep-web)
// on loopback.
func calendarFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(file string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-web", file))
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", file, err)
		}
		return body
	}
	mux := http.NewServeMux()
	serve := func(file string) http.HandlerFunc {
		body := read(file)
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas", serve("actividades-deportivas.html"))
	mux.HandleFunc("/es/tramites/deportes", serve("tramites-deportes.html"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// TestSportsCalendarAnswersTheFixture drives the server over stdio and
// calls sports_calendar: the answer is the §6.1 envelope with the timeline.
func TestSportsCalendarAnswersTheFixture(t *testing.T) {
	srv := calendarFixtureServer(t)
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", srv.URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	session := serverOverPipes(t, app.New("test"))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "sports_calendar",
		Arguments: map[string]any{"for": "entidades"},
	})
	if err != nil {
		t.Fatalf("tools/call sports_calendar: %v", err)
	}
	if res.IsError {
		t.Fatalf("sports_calendar answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if env.SchemaVersion != "1" {
		t.Errorf("schema_version = %q, want 1", env.SchemaVersion)
	}
	if len(env.Data) == 0 {
		t.Fatalf("the timeline came empty\nTEXT:\n%.600s", text)
	}
	if !strings.Contains(text, "entidades") {
		t.Errorf("the answer for entidades carries no audience:\n%.600s", text)
	}
}

// coursesFixtureServer serves the three catalogue PDFs (testdata/dep-catalogo)
// on loopback.
func coursesFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(file string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-catalogo", file))
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", file, err)
		}
		return body
	}
	mux := http.NewServeMux()
	serve := func(file string) http.HandlerFunc {
		body := read(file)
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/sites/default/files/documentos/202503/descripcion_actv._acuaticas.pdf", serve("descripcion_actv._acuaticas.pdf"))
	mux.HandleFunc("/sites/default/files/documentos/202503/descripcion_actividades_fisicas.pdf", serve("descripcion_actividades_fisicas.pdf"))
	mux.HandleFunc("/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas", serve("actividades-deportivas-2026-12-23.html"))
	mux.HandleFunc("/sites/default/files/documentos/202405/calendario_precios_gradas_1.cuatrimestre_2026-2027.pdf", serve("calendario_precios_gradas_1.cuatrimestre_2026-2027.pdf"))
	mux.HandleFunc("/sites/default/files/documentos/202406/2o_cuatrimestre.calendario_precios_gradas_2026-2027.pdf", serve("2o_cuatrimestre.calendario_precios_gradas_2026-2027.pdf"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// TestSportsCoursesAnswersTheFixture drives the server over stdio and calls
// sports_courses and sports_swim: the answers are the §6.1 envelope with
// the catalogue item (the prices of the calendar are always there).
func TestSportsCoursesAnswersTheFixture(t *testing.T) {
	srv := coursesFixtureServer(t)
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", srv.URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	session := serverOverPipes(t, app.New("test"))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "sports_courses",
		Arguments: map[string]any{"age": 4},
	})
	if err != nil {
		t.Fatalf("tools/call sports_courses: %v", err)
	}
	if res.IsError {
		t.Fatalf("sports_courses answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if env.SchemaVersion != "1" || len(env.Data) != 1 {
		t.Errorf("envelope shape: version %q, items %d", env.SchemaVersion, len(env.Data))
	}
	if !strings.Contains(text, "2026/2027") {
		t.Errorf("the answer misses the season:\n%.600s", text)
	}
	if !strings.Contains(text, "price_eur") {
		t.Errorf("the answer misses the price table:\n%.600s", text)
	}
	swim, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "sports_swim"})
	if err != nil {
		t.Fatalf("tools/call sports_swim: %v", err)
	}
	if swim.IsError {
		t.Fatalf("sports_swim answered a tool error: %s", swim.Content)
	}
	swimText := textOf(t, swim)
	if strings.Contains(swimText, "\"fisicas\"") {
		t.Errorf("sports_swim answered a physical activity:\n%.600s", swimText)
	}
}

// normaFixtureServer serves the two norm PDFs (testdata/dep-norma) on loopback.
func normaFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(file string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-norma", file))
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", file, err)
		}
		return body
	}
	mux := http.NewServeMux()
	serve := func(file string) http.HandlerFunc {
		body := read(file)
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/sites/default/files/documentos/normativa-municipal/precio-publico-utilizacion-instalaciones-deportivas-municipales/ppinstadep.pdf", serve("ordenanza-precios.pdf"))
	mux.HandleFunc("/sites/default/files/documentos/202201/reglamento-instal-deport-municip.pdf", serve("reglamento-uso.pdf"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// TestSportsPricesAndRefundAnswerTheFixture drives the server over stdio and
// calls sports_prices and sports_refund.
func TestSportsPricesAndRefundAnswerTheFixture(t *testing.T) {
	srv := normaFixtureServer(t)
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", srv.URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	session := serverOverPipes(t, app.New("test"))
	prices, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "sports_prices"})
	if err != nil {
		t.Fatalf("tools/call sports_prices: %v", err)
	}
	if prices.IsError {
		t.Fatalf("sports_prices answered a tool error: %s", prices.Content)
	}
	pTxt := textOf(t, prices)
	if env := decodeEnvelope(t, pTxt); env.SchemaVersion != "1" || len(env.Data) != 1 {
		t.Errorf("prices envelope shape: version %q, items %d", env.SchemaVersion, len(env.Data))
	}
	if !strings.Contains(pTxt, "BOP nº 243") {
		t.Errorf("sports_prices misses the BOP reference:\n%.400s", pTxt)
	}
	refund, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "sports_refund"})
	if err != nil {
		t.Fatalf("tools/call sports_refund: %v", err)
	}
	if refund.IsError {
		t.Fatalf("sports_refund answered a tool error: %s", refund.Content)
	}
	rTxt := textOf(t, refund)
	if !strings.Contains(rTxt, "solicitud-devolucion-precios-publicos") {
		t.Errorf("sports_refund misses the trámite handoff:\n%.400s", rTxt)
	}
}

// entitiesFixtureServer serves the trámites listing, the bases PDF and the
// hub of subsidies on loopback.
func entitiesFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(dir, file string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", dir, file))
		if err != nil {
			t.Fatalf("reading the committed capture %s/%s: %v", dir, file, err)
		}
		return body
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/es/tramites/deportes", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(read("dep-web", "tramites-deportes.html"))
	})
	mux.HandleFunc("/es/contenidos/subvenciones-ambito-del-deporte", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(read("dep-ent", "subvenciones-hub.html"))
	})
	mux.HandleFunc("/sites/default/files/documentos/202603/bases-reservas-instalaciones-deportivas-municipales-temporada-2026-2027.pdf", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(read("dep-ent", "bases-reservas-2026-2027.pdf"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// TestSportsEntitiesAnswersTheFixture drives the server over stdio and calls
// sports_entities.
func TestSportsEntitiesAnswersTheFixture(t *testing.T) {
	srv := entitiesFixtureServer(t)
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", srv.URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	session := serverOverPipes(t, app.New("test"))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "sports_entities",
		Arguments: map[string]any{"section": "grants"},
	})
	if err != nil {
		t.Fatalf("tools/call sports_entities: %v", err)
	}
	if res.IsError {
		t.Fatalf("sports_entities answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if env.SchemaVersion != "1" || len(env.Data) != 1 {
		t.Errorf("envelope shape: version %q, items %d", env.SchemaVersion, len(env.Data))
	}
	raw, err := json.Marshal(env.Data[0])
	if err != nil {
		t.Fatalf("marshalling the item: %v", err)
	}
	var item struct {
		Hub *struct {
			Grants []struct {
				Label string `json:"label"`
			} `json:"grants"`
		} `json:"hub"`
	}
	if err := json.Unmarshal(raw, &item); err != nil {
		t.Fatalf("the item is not the entities hub: %v", err)
	}
	if item.Hub == nil || len(item.Hub.Grants) != 9 {
		t.Errorf("hub grants = %v, want the nine lines of the hub", item.Hub)
	}
}
