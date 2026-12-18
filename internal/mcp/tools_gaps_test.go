package mcp

// This file proves the read tools that close the CLI ↔ MCP parity gaps of
// MCP-05 (S1, S7) over stdio: grants_list, air, tram_stops, tram_arrivals,
// pools_list, recycling_ecoparks, recycling_bulky and pharmacies. Every
// answer is the §6.1 envelope of its CLI command against the committed
// captures served on loopback (AGENTS.md §10: no network beyond 127.0.0.1).

import (
	"context"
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
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// gapCapture reads one committed testdata capture.
func gapCapture(t *testing.T, parts ...string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(append([]string{"..", "..", "testdata"}, parts...)...))
	if err != nil {
		t.Fatalf("reading the capture %v: %v", parts, err)
	}
	return body
}

// gapBdnsServer serves the two pages of the BDNS search capture.
func gapBdnsServer(t *testing.T) *httptest.Server {
	t.Helper()
	pages := map[string][]byte{
		"0": gapCapture(t, "bdns", "convocatorias_page0.raw.json"),
		"1": gapCapture(t, "bdns", "convocatorias_page1.raw.json"),
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/bdnstrans/api/convocatorias/busqueda":
			if page, ok := pages[r.URL.Query().Get("page")]; ok {
				_, _ = w.Write(page)
				return
			}
			_, _ = w.Write([]byte(`{"content":[],"last":true}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// gapFixtureApp builds an app whose sources point at the loopback captures
// and whose data/config directories live in temp dirs.
func gapFixtureApp(t *testing.T, env map[string]string, opts ...app.Option) *app.App {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for name, value := range env {
		t.Setenv(name, value)
	}
	base := []app.Option{app.WithClock(func() time.Time {
		return time.Date(2026, 12, 13, 12, 0, 0, 0, model.Madrid())
	})}
	return app.New("test", append(base, opts...)...)
}

// gapBodyFixture is a flapping fixture server that serves one body.
func gapBodyFixture(t *testing.T, contentType string, body []byte) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestGrantsListAnswersTheFixture(t *testing.T) {
	srv := gapBdnsServer(t)
	session := serverOverPipes(t, gapFixtureApp(t, map[string]string{"ALICANTE_BASE_URL_BDNS": srv.URL}))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "grants_list",
		Arguments: map[string]any{"limit": 5},
	})
	if err != nil {
		t.Fatalf("tools/call grants_list: %v", err)
	}
	if res.IsError {
		t.Fatalf("grants_list answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if env.SchemaVersion != "1" {
		t.Errorf("schema_version = %q, want 1", env.SchemaVersion)
	}
	if env.Meta.Source != "EXT-BDNS" {
		t.Errorf("meta.source = %q, want EXT-BDNS", env.Meta.Source)
	}
}

func TestAirAnswersTheFixture(t *testing.T) {
	url := gapBodyFixture(t, "text/csv; charset=utf-8", gapCapture(t, "aire", "mediciones-ultimos-2000.csv"))
	session := serverOverPipes(t, gapFixtureApp(t, map[string]string{"ALICANTE_BASE_URL_AIRE": url}))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "air"})
	if err != nil {
		t.Fatalf("tools/call air: %v", err)
	}
	if res.IsError {
		t.Fatalf("air answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if env.Meta.Source != "EXT-AIRE" {
		t.Errorf("meta.source = %q, want EXT-AIRE", env.Meta.Source)
	}
	if len(env.Data) != 200 {
		t.Errorf("air carried %d readings, want the 200 of the capture", len(env.Data))
	}
}

func TestTramStopsAndArrivalsAnswerTheFixture(t *testing.T) {
	url := gapBodyFixture(t, "application/zip", gapCapture(t, "tram", "google_transit.zip"))
	session := serverOverPipes(t, gapFixtureApp(t, map[string]string{"ALICANTE_BASE_URL_TRAM": url}))

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "tram_stops"})
	if err != nil {
		t.Fatalf("tools/call tram_stops: %v", err)
	}
	if res.IsError {
		t.Fatalf("tram_stops answered a tool error: %s", res.Content)
	}
	env := decodeEnvelope(t, textOf(t, res))
	if len(env.Data) != 70 {
		t.Errorf("tram_stops carried %d stops, want the 70 of the capture", len(env.Data))
	}
	if env.Meta.Source != "SRC-MOV" {
		t.Errorf("meta.source = %q, want SRC-MOV", env.Meta.Source)
	}

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tram_arrivals",
		Arguments: map[string]any{"stop": "luceros", "at": "12:00"},
	})
	if err != nil {
		t.Fatalf("tools/call tram_arrivals: %v", err)
	}
	if res.IsError {
		t.Fatalf("tram_arrivals answered a tool error: %s", res.Content)
	}
	var arrivals struct {
		Data []struct {
			StopID        string `json:"stop_id"`
			Line          string `json:"line"`
			DepartureTime string `json:"departure_time"`
		} `json:"data"`
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	text := textOf(t, res)
	if err := json.Unmarshal([]byte(text), &arrivals); err != nil {
		t.Fatalf("tram_arrivals answer is not an envelope: %v\n%s", err, text)
	}
	if len(arrivals.Data) == 0 {
		t.Fatal("tram_arrivals served no arrival")
	}
	first := arrivals.Data[0]
	if first.StopID != "2" || first.Line != "4" || first.DepartureTime != "12:01" {
		t.Errorf("first arrival %+v, want the 12:01 of line 4 at stop 2", first)
	}
	if !strings.Contains(arrivals.Meta.Notice, "La hora de referencia es 12:00 (la pedida con --at)") {
		t.Errorf("the notice does not name the at hour: %q", arrivals.Meta.Notice)
	}
}

func TestPoolsListAnswersTheFixture(t *testing.T) {
	listing := gapCapture(t, "oposiciones", "bolsas", "bolsas.listado.main.html")
	ficha := gapCapture(t, "oposiciones", "bolsas", "bolsa.2026.n501.id1.main.html")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if strings.HasSuffix(r.URL.Path, "bolsa.php") {
			_, _ = w.Write(ficha)
			return
		}
		_, _ = w.Write(listing)
	}))
	t.Cleanup(srv.Close)
	session := serverOverPipes(t, gapFixtureApp(t, map[string]string{"ALICANTE_BASE_URL_BOLSAS": srv.URL}))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "pools_list"})
	if err != nil {
		t.Fatalf("tools/call pools_list: %v", err)
	}
	if res.IsError {
		t.Fatalf("pools_list answered a tool error: %s", res.Content)
	}
	env := decodeEnvelope(t, textOf(t, res))
	if len(env.Data) != 1 {
		t.Errorf("pools_list carried %d bolsas, want the one of the capture", len(env.Data))
	}
	if env.Meta.Source != "SRC-BOLSAS" {
		t.Errorf("meta.source = %q, want SRC-BOLSAS", env.Meta.Source)
	}
}

func TestRecyclingToolsAnswerTheFixture(t *testing.T) {
	url := gapBodyFixture(t, "text/html; charset=utf-8", gapCapture(t, "eco", "ecoparque-y-ecopuntos.html"))
	session := serverOverPipes(t, gapFixtureApp(t, map[string]string{"ALICANTE_BASE_URL_ECO": url}))

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "recycling_ecoparks"})
	if err != nil {
		t.Fatalf("tools/call recycling_ecoparks: %v", err)
	}
	if res.IsError {
		t.Fatalf("recycling_ecoparks answered a tool error: %s", res.Content)
	}
	env := decodeEnvelope(t, textOf(t, res))
	if len(env.Data) != 2 {
		t.Errorf("recycling_ecoparks carried %d parks, want the two of the capture", len(env.Data))
	}
	if env.Meta.Source != "SRC-ECO" {
		t.Errorf("meta.source = %q, want SRC-ECO", env.Meta.Source)
	}

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{Name: "recycling_bulky"})
	if err != nil {
		t.Fatalf("tools/call recycling_bulky: %v", err)
	}
	if res.IsError {
		t.Fatalf("recycling_bulky answered a tool error: %s", res.Content)
	}
	env = decodeEnvelope(t, textOf(t, res))
	if len(env.Data) != 1 {
		t.Fatalf("recycling_bulky carried %d items, want the one enseres handoff", len(env.Data))
	}
	item, ok := env.Data[0].(map[string]any)
	if !ok || item["kind"] != "enseres" {
		t.Errorf("recycling_bulky item is not the enseres handoff: %v", env.Data[0])
	}
}

func TestPharmaciesAnswersTheHandoff(t *testing.T) {
	session := serverOverPipes(t, gapFixtureApp(t, nil))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "pharmacies"})
	if err != nil {
		t.Fatalf("tools/call pharmacies: %v", err)
	}
	if res.IsError {
		t.Fatalf("pharmacies answered a tool error: %s", res.Content)
	}
	text := textOf(t, res)
	env := decodeEnvelope(t, text)
	if env.Meta.Source != "EXT-FARMA" {
		t.Errorf("meta.source = %q, want EXT-FARMA", env.Meta.Source)
	}
	if len(env.Data) != 1 {
		t.Fatalf("pharmacies carried %d items, want the one handoff", len(env.Data))
	}
	if !strings.Contains(text, app.FarmaciasURL) {
		t.Errorf("the handoff does not name the official searcher:\n%s", text)
	}
}

// TestGapReadToolsRefuseUnknownArguments: every new read tool inherits the
// shared argument refusal (a misspelled filter is a usage error, never a
// different question answered silently).
func TestGapReadToolsRefuseUnknownArguments(t *testing.T) {
	url := gapBodyFixture(t, "text/html; charset=utf-8", gapCapture(t, "eco", "ecoparque-y-ecopuntos.html"))
	session := serverOverPipes(t, gapFixtureApp(t, map[string]string{"ALICANTE_BASE_URL_ECO": url}))
	for _, name := range []string{"grants_list", "air", "tram_stops", "tram_arrivals", "pools_list", "recycling_ecoparks", "recycling_bulky", "pharmacies"} {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      name,
			Arguments: map[string]any{"desconocido": true},
		})
		if err != nil {
			t.Fatalf("tools/call %s: %v", name, err)
		}
		if !res.IsError {
			t.Errorf("%s accepted an unknown argument", name)
			continue
		}
		eType, eCode := decodeErrorEnvelope(t, textOf(t, res))
		if eType != "usage" || eCode != 2 {
			t.Errorf("%s unknown argument = %s/%d, want usage/2", name, eType, eCode)
		}
	}
}
