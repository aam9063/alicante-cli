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

// TestInitializeListsEveryToolWithReadOnlyHint drives the server over the
// SDK client: initialize (inside Connect), tools/list with every tool and
// its annotation (S2).
func TestInitializeListsEveryToolWithReadOnlyHint(t *testing.T) {
	session := serverOverPipes(t, app.New("test"))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	if len(res.Tools) == 0 {
		t.Fatal("tools/list returned no tools")
	}
	for _, tool := range res.Tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %s does not declare readOnlyHint: true", tool.Name)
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
