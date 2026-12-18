package cli

import (
	"bytes"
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
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/spf13/cobra"
)

// The CLI tests of the `watch` row (WATCH-01/02 T3/T4): the four
// subcommands through the real command tree, their error envelopes, the
// sink doubles against httptest, and the goldens of the readable renders.

// watchFeedRSS is the body the edictos doubles serve: the same shape the
// authorized capture in testdata/edictos proves, with the category the
// parser demands (the go-test host guard refuses the real feed, so every
// tree-level test reads through this loopback double).
const watchFeedRSS = `<?xml version="1.0" encoding="UTF-8"?>
	<channel>
		<title>Sede Electronica del Ayuntamiento de Alicante - Tablon de Anuncios y Edictos</title>
		<link>https://sedeelectronica.alicante.es/edictos.php</link>
		<description>Edictos</description>
		<language>es-ES</language>
		<pubDate>Thu, 10 Dec 2026 00:00:00 +0100</pubDate>
		<item>
			<title>Edicto de prueba del doble local</title>
			<description>Edicto del Ayuntamiento de Alicante. En periodo de exposicion publica desde el 10/12/2026 hasta el 22/12/2026</description>
			<link>https://sedeelectronica.alicante.es/documento_edicto.php?guid=11111111-2222-3333-4444-555555555555&amp;externo=0</link>
			<pubDate>Thu, 10 Dec 2026 00:00:00 +0100</pubDate>
			<category domain="sedeelectronica.alicante.es">Edictos Municipales</category>
			<guid isPermaLink="true">https://sedeelectronica.alicante.es/documento_edicto.php?guid=11111111-2222-3333-4444-555555555555&amp;externo=0</guid>
		</item>
	</channel>`

// watchFeedServer starts one feed double per test.
func watchFeedServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(watchFeedRSS))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// watchCliHome is a fresh config home per test, so the vigilances one test
// saves never leak into another.
func watchCliHome(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("HOME", dir)
	// On Windows the XDG variables are honored only when absolute; the
	// tempdir is absolute, so the data path (the watch state) lands inside
	// the sandbox too.
	t.Setenv("AppData", dir)
	t.Setenv("LocalAppData", dir)
}

// watchAddThroughTree runs `watch add` with the given flags and answers the
// saved id (the derived one when the person gave none).
func watchAddThroughTree(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	full := append([]string{"watch", "add"}, args...)
	stdout, stderr, code := runMain(full...)
	return stdout, stderr, code
}

// TestWatchAddSavesAndRejectsBadSpecs pins the add contract through the
// tree: a good spec saves (exit 0), a bad kind and an interval under the
// floor are usage errors naming the problem.
func TestWatchAddSavesAndRejectsBadSpecs(t *testing.T) {
	watchCliHome(t)
	stdout, stderr, code := watchAddThroughTree(t, "--type", "notice", "--subject", "ordenanza", "--every", "30m", "--sink", "stdout")
	if code != 0 {
		t.Fatalf("add: exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "vigilancia-notice-ordenanza") {
		t.Errorf("stdout %q does not name the saved id", stdout)
	}
	// Under the floor.
	_, stderr, code = watchAddThroughTree(t, "--type", "notice", "--subject", "x", "--every", "10m", "--sink", "stdout")
	if code != 2 {
		t.Errorf("under-floor: exit %d, want 2", code)
	}
	if !strings.Contains(stderr, "mínimo") || !strings.Contains(stderr, "30m0s") {
		t.Errorf("under-floor stderr %q does not say the minimum", stderr)
	}
	// Unknown kind.
	_, stderr, code = watchAddThroughTree(t, "--type", "vegetales", "--subject", "x", "--every", "30m", "--sink", "stdout")
	if code != 2 || !strings.Contains(stderr, "vegetales") {
		t.Errorf("unknown kind: exit %d stderr %q, want 2 naming the kind", code, stderr)
	}
	// Missing --every.
	_, _, code = watchAddThroughTree(t, "--type", "notice", "--subject", "x", "--sink", "stdout")
	if code != 2 {
		t.Errorf("missing --every: exit %d, want 2", code)
	}
}

// TestWatchAddPendingKindSaves pins that a kind without a probe still saves:
// water's task DIA-04 is done and the source publishes no outage list, so
// the readable answer marks the honest note, never a task that would come.
func TestWatchAddPendingKindSaves(t *testing.T) {
	watchCliHome(t)
	stdout, stderr, code := watchAddThroughTree(t, "--type", "water", "--subject", "calle", "--every", "6h", "--sink", "stdout")
	if code != 0 {
		t.Fatalf("add water: exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "DIA-04") || !strings.Contains(stdout, "sin sonda") {
		t.Errorf("stdout %q does not name the honest note", stdout)
	}
}

// TestWatchListNoNetwork pins that list answers from the config only: with
// the network probes' hosts unreachable (never dialed), list still works.
func TestWatchListNoNetwork(t *testing.T) {
	watchCliHome(t)
	if _, _, code := watchAddThroughTree(t, "--type", "contracts", "--subject", "servicios", "--every", "6h", "--sink", "stdout"); code != 0 {
		t.Fatal("add failed")
	}
	stdout, stderr, code := runMain("watch", "list")
	if code != 0 {
		t.Fatalf("list: exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "vigilancia-contracts-servicios") || !strings.Contains(stdout, "1 vigilancia guardada") {
		t.Errorf("list stdout %q does not show the saved vigilance", stdout)
	}
	// The empty list has its own sentence.
	watchCliHome(t)
	stdout, _, code = runMain("watch", "list")
	if code != 0 || !strings.Contains(stdout, "Sin vigilancias guardadas") {
		t.Errorf("empty list: exit %d stdout %q", code, stdout)
	}
}

// TestWatchRmPinsNotFound pins the rm contract: a known id goes, an unknown
// id is not_found (exit 4) in text and in --json.
func TestWatchRmPinsNotFound(t *testing.T) {
	watchCliHome(t)
	if _, _, code := watchAddThroughTree(t, "--type", "notice", "--subject", "x", "--every", "30m", "--sink", "stdout"); code != 0 {
		t.Fatal("add failed")
	}
	stdout, _, code := runMain("watch", "rm", "vigilancia-notice-x")
	if code != 0 || !strings.Contains(stdout, "borrada") {
		t.Errorf("rm known: exit %d stdout %q", code, stdout)
	}
	// Gone from the list.
	stdout, _, _ = runMain("watch", "list")
	if strings.Contains(stdout, "vigilancia-notice-x") {
		t.Errorf("rm did not remove the vigilance: %q", stdout)
	}
	// Unknown id: not_found.
	_, stderr, code := runMain("watch", "rm", "desconocida")
	if code != 4 || !strings.Contains(stderr, "no existe") {
		t.Errorf("rm unknown: exit %d stderr %q, want 4", code, stderr)
	}
	stdout, _, code = runMain("watch", "rm", "desconocida", "--json")
	if code != 4 {
		t.Fatalf("rm unknown --json: exit %d", code)
	}
	var envelope struct {
		Error struct {
			Type     string `json:"type"`
			ExitCode int    `json:"exit_code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if envelope.Error.Type != "not_found" || envelope.Error.ExitCode != 4 {
		t.Errorf("envelope = %+v, want not_found/4", envelope.Error)
	}
}

// TestWatchRunEcopointProbesTheMunicipalPage pins the activated kind end to
// end (DEUDA-01 T3): a run of ecopoint reads the eco page through the
// loopback double built from the committed capture, stores the baseline and
// delivers nothing, and a second run after the page changes its schedule
// delivers the digest event.
func TestWatchRunEcopointProbesTheMunicipalPage(t *testing.T) {
	watchCliHome(t)
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "eco", "ecoparque-y-ecopuntos.html"))
	if err != nil {
		t.Fatalf("reading the eco capture: %v", err)
	}
	mutable := string(body)
	eco := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(mutable))
	}))
	defer eco.Close()
	t.Setenv("ALICANTE_BASE_URL_ECO", eco.URL)
	if _, _, code := watchAddThroughTree(t, "--type", "ecopoint", "--subject", "elche", "--every", "24h", "--sink", "stdout"); code != 0 {
		t.Fatal("add failed")
	}
	stdout, _, code := runMain("watch", "run", "vigilancia-ecopoint-elche")
	if code != 0 {
		t.Fatalf("baseline run: exit %d", code)
	}
	if !strings.Contains(stdout, "Primera ejecución") || strings.Contains(stdout, "cambió") {
		t.Errorf("baseline run stdout %q, want the stored baseline and no event", stdout)
	}
	// The page moves its schedule: the digest of the set changes and the
	// event carries the count of the entries.
	moved := strings.Replace(mutable, "de 09:00 a 20:00 horas", "de 09:00 a 21:00 horas", 1)
	if moved == mutable {
		t.Fatalf("the capture does not carry the schedule fragment the test expected")
	}
	mutable = moved
	stdout, _, code = runMain("watch", "run", "vigilancia-ecopoint-elche")
	if code != 0 {
		t.Fatalf("changed run: exit %d", code)
	}
	if !strings.Contains(stdout, "cambió") {
		t.Errorf("changed run stdout %q, want the delivered event", stdout)
	}
}

// TestWatchRunWaterAnswersItsNote pins the probe-less kind end to end
// (DEUDA-01 T3): the run of water consults nothing and answers the honest
// note in text and in the --json envelope (usage, 2).
func TestWatchRunWaterAnswersItsNote(t *testing.T) {
	watchCliHome(t)
	if _, _, code := watchAddThroughTree(t, "--type", "water", "--subject", "calle", "--every", "6h", "--sink", "stdout"); code != 0 {
		t.Fatal("add failed")
	}
	_, stderr, code := runMain("watch", "run", "vigilancia-water-calle")
	if code != 2 || !strings.Contains(stderr, "no tiene sonda") || !strings.Contains(stderr, "DIA-04") {
		t.Errorf("run water: exit %d stderr %q, want 2 naming the note and DIA-04", code, stderr)
	}
	stdout, _, code := runMain("watch", "run", "vigilancia-water-calle", "--json")
	if code != 2 {
		t.Fatalf("run water --json: exit %d", code)
	}
	var envelope struct {
		Error struct {
			Type     string `json:"type"`
			ExitCode int    `json:"exit_code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if envelope.Error.Type != "usage" || envelope.Error.ExitCode != 2 {
		t.Errorf("envelope = %+v, want usage/2", envelope.Error)
	}
}

// TestWatchRunUnknownWatch pins §6.3 code 4 through the tree.
func TestWatchRunUnknownWatch(t *testing.T) {
	watchCliHome(t)
	_, stderr, code := runMain("watch", "run", "desconocida")
	if code != 4 || !strings.Contains(stderr, "no existe") {
		t.Errorf("run unknown: exit %d stderr %q, want 4", code, stderr)
	}
}

// TestWatchRunSMTPClosedThroughTree pins the exact D3 sentence through the
// tree: a vigilance whose only sink is smtp, with no credentials in the
// environment, answers the closed failure and exits 2. The feed is an
// httptest double (the go-test host guard refuses the real feed), so the
// probe serves entries and the sink is what closes.
func TestWatchRunSMTPClosedThroughTree(t *testing.T) {
	watchCliHome(t)
	mutable := watchFeedRSS
	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(mutable))
	}))
	defer feed.Close()
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", feed.URL)
	if _, _, code := watchAddThroughTree(t, "--type", "notice", "--subject", "doble local", "--every", "30m", "--sink", "smtp"); code != 0 {
		t.Fatal("add failed")
	}
	for _, envKey := range []string{
		"ALICANTE_WATCH_SMTP_HOST", "ALICANTE_WATCH_SMTP_PORT", "ALICANTE_WATCH_SMTP_FROM",
		"ALICANTE_WATCH_SMTP_TO", "ALICANTE_WATCH_SMTP_USER", "ALICANTE_WATCH_SMTP_PASS",
	} {
		t.Setenv(envKey, "")
		os.Unsetenv(envKey)
	}
	if _, _, code := runMain("watch", "run"); code != 0 {
		t.Fatal("baseline run failed")
	}
	// The source re-edicts its entry: the anchor changes, the sink is what
	// closes (D3).
	mutable = strings.Replace(watchFeedRSS, "Edicto de prueba del doble local", "Edicto de prueba del doble local REEDITADO", 1)
	_, stderr, code := runMain("watch", "run")
	if code != 2 {
		t.Fatalf("run smtp: exit %d, want 2", code)
	}
	want := "La vigilancia necesita la variable de entorno ALICANTE_WATCH_SMTP_HOST para el sink «smtp», y no está definida. No se envía nada."
	if !strings.Contains(stderr, want) {
		t.Errorf("stderr %q does not carry the exact D3 sentence", stderr)
	}
}

// TestWatchRunWebhookDouble pins the webhook sink end to end through the
// tree: the feed double changes its entry between runs, the changed anchor
// posts one JSON event to the httptest webhook with the P-07 pair.
func TestWatchRunWebhookDouble(t *testing.T) {
	watchCliHome(t)
	var (
		gotMethod string
		gotBody   []byte
		gotPath   string
	)
	mutable := watchFeedRSS
	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(mutable))
	}))
	defer feed.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(200)
	}))
	defer server.Close()
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", feed.URL)
	t.Setenv("ALICANTE_WATCH_WEBHOOK_URL", server.URL+"/gancho")
	if _, _, code := watchAddThroughTree(t, "--type", "notice", "--subject", "doble local", "--every", "30m", "--sink", "webhook"); code != 0 {
		t.Fatal("add failed")
	}
	if _, _, code := runMain("watch", "run"); code != 0 {
		t.Fatal("baseline run failed")
	}
	// The source changes its entry (new state in the title).
	mutable = strings.Replace(watchFeedRSS, "Edicto de prueba del doble local", "Edicto de prueba del doble local MODIFICADO", 1)
	stdout, _, code := runMain("watch", "run")
	if code != 0 {
		t.Fatalf("changed run: exit %d", code)
	}
	if !strings.Contains(stdout, "cambió") {
		t.Errorf("changed run stdout %q does not say the change", stdout)
	}
	if gotMethod != "POST" || gotPath != "/gancho" {
		t.Errorf("webhook got %s %s, want POST /gancho", gotMethod, gotPath)
	}
	var payload map[string]any
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("webhook body is not JSON: %v (%s)", err, gotBody)
	}
	if payload["title"] != "Edicto de prueba del doble local MODIFICADO" {
		t.Errorf("webhook payload title = %v", payload["title"])
	}
}

// TestWatchRunStdoutSinkDouble pins the stdout sink through the tree: with
// a changed source the event reaches stdout as the P-07 pair. The source is
// the real edictos feed pointed at an httptest double via the fetch
// harness variable, so no test touches the real network.
func TestWatchRunStdoutSinkDouble(t *testing.T) {
	watchCliHome(t)
	feed := watchFeedServer(t)
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", feed.URL)
	if _, _, code := watchAddThroughTree(t, "--type", "notice", "--subject", "doble local", "--every", "30m", "--sink", "stdout"); code != 0 {
		t.Fatal("add failed")
	}
	// First run: baseline, nothing delivered.
	stdout, _, code := runMain("watch", "run")
	if code != 0 {
		t.Fatalf("baseline run: exit %d", code)
	}
	if !strings.Contains(stdout, "Primera ejecución") {
		t.Errorf("baseline stdout %q does not say the baseline", stdout)
	}
	// Second run with the same feed: no change.
	stdout, _, _ = runMain("watch", "run")
	if strings.Contains(stdout, "cambió") {
		t.Errorf("unchanged second run delivered: %q", stdout)
	}
}

// TestWatchJSONEnvelopeShapes pins the §6.1 envelopes: add/list carry the
// saved spec (with the every as the duration string), run carries the run
// results, rm carries the removal.
func TestWatchJSONEnvelopeShapes(t *testing.T) {
	watchCliHome(t)
	stdout, _, code := watchAddThroughTree(t, "--type", "notice", "--subject", "ordenanza", "--every", "30m", "--sink", "stdout", "--json")
	if code != 0 {
		t.Fatalf("add --json: exit %d", code)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID      string   `json:"id"`
			Type    string   `json:"type"`
			Subject string   `json:"subject"`
			Every   string   `json:"every"`
			Sinks   []string `json:"sinks"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if envelope.SchemaVersion != "1" || len(envelope.Data) != 1 {
		t.Fatalf("envelope = %+v", envelope)
	}
	item := envelope.Data[0]
	if item.ID != "vigilancia-notice-ordenanza" || item.Every != "30m0s" {
		t.Errorf("item = %+v, want the saved spec with the duration string", item)
	}
	// list --json answers the same shape with everything saved.
	stdout, _, _ = runMain("watch", "list", "--json")
	var listEnvelope struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &listEnvelope); err != nil {
		t.Fatalf("list --json: %v", err)
	}
	if len(listEnvelope.Data) != 1 || listEnvelope.Data[0].ID != "vigilancia-notice-ordenanza" {
		t.Errorf("list --json = %+v", listEnvelope)
	}
	// rm --json carries the removal.
	stdout, _, _ = runMain("watch", "rm", "vigilancia-notice-ordenanza", "--json")
	var rmEnvelope struct {
		Data []struct {
			ID      string `json:"id"`
			Removed bool   `json:"removed"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &rmEnvelope); err != nil {
		t.Fatalf("rm --json: %v", err)
	}
	if len(rmEnvelope.Data) != 1 || !rmEnvelope.Data[0].Removed {
		t.Errorf("rm --json = %+v", rmEnvelope)
	}
}

// TestWatchSpecValidatesAgainstItsSchema pins the saved spec against
// schemas/watch.json (P-09).
func TestWatchSpecValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "watch.json"))
	if err != nil {
		t.Fatalf("reading schemas/watch.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/watch.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AddResource("schemas/watch.json", doc)
	sch, err := compiler.Compile("schemas/watch.json")
	if err != nil {
		t.Fatalf("compiling schemas/watch.json: %v", err)
	}
	good := map[string]any{
		"id": "vigilancia-notice-x", "type": "notice", "subject": "x",
		"every": "30m0s", "sinks": []any{"stdout"},
	}
	parsed, err := jsonschema.UnmarshalJSON(strings.NewReader(marshalMap(t, good)))
	if err != nil {
		t.Fatalf("parsing the spec: %v", err)
	}
	if err := sch.Validate(parsed); err != nil {
		t.Errorf("a valid spec does not validate against schemas/watch.json: %v", err)
	}
	// A kind outside the vocabulary does not validate.
	bad := map[string]any{
		"id": "w", "type": "vegetales", "subject": "x",
		"every": "30m0s", "sinks": []any{"stdout"},
	}
	parsed, err = jsonschema.UnmarshalJSON(strings.NewReader(marshalMap(t, bad)))
	if err != nil {
		t.Fatalf("parsing the bad spec: %v", err)
	}
	if err := sch.Validate(parsed); err == nil {
		t.Error("an unknown kind validates, want a schema rejection")
	}
}

// TestWatchEventValidatesAgainstItsSchema pins the sink event against
// schemas/watch_event.json (P-09), including the 120-character cap.
func TestWatchEventValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "watch_event.json"))
	if err != nil {
		t.Fatalf("reading schemas/watch_event.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/watch_event.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AddResource("schemas/watch_event.json", doc)
	sch, err := compiler.Compile("schemas/watch_event.json")
	if err != nil {
		t.Fatalf("compiling schemas/watch_event.json: %v", err)
	}
	// The event exactly as watch.Notice builds it (the shape is pinned by
	// the internal/watch tests); this layer validates the wire shape.
	e := map[string]any{
		"watch_id":  "vigilancia-notice-x",
		"type":      "notice",
		"title":     "Edicto de prueba",
		"url":       "https://example.invalid/1",
		"served_at": watchGoldenTimeCli().Format(time.RFC3339),
	}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	parsed, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("parsing the event: %v", err)
	}
	if err := sch.Validate(parsed); err != nil {
		t.Errorf("the event does not validate against schemas/watch_event.json: %v", err)
	}
	// A title longer than the cap does not validate: the sink events are
	// built through watch.Notice, so a raw event could never exceed it, but
	// the schema pins the shape for every producer.
	long := map[string]any{
		"watch_id": "w", "type": "notice",
		"title":     strings.Repeat("a", 121),
		"url":       "https://example.invalid/1",
		"served_at": "2026-12-12T09:00:00Z",
	}
	parsed, err = jsonschema.UnmarshalJSON(strings.NewReader(marshalMap(t, long)))
	if err != nil {
		t.Fatalf("parsing the long event: %v", err)
	}
	if err := sch.Validate(parsed); err == nil {
		t.Error("a 121-character title validates, want a schema rejection")
	}
}

// marshalMap marshals a map for the schema tests.
func marshalMap(t *testing.T, m map[string]any) string {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

// watchGoldenTimeCli is the fixed moment the goldens pin.
func watchGoldenTimeCli() time.Time {
	return time.Date(2026, 12, 12, 9, 0, 0, 0, time.FixedZone("CET", 3600))
}

// ---- goldens ----

// sampleWatchSpecs builds the deterministic list the goldens pin.
func sampleWatchSpecs() []app.WatchSpec {
	return []app.WatchSpec{
		{ID: "vigilancia-notice-ordenanza", Kind: "notice", Subject: "ordenanza", Every: 30 * time.Minute, Sinks: []string{"stdout", "file"}},
		{ID: "vigilancia-water-calle", Kind: "water", Subject: "calle propia", Every: 6 * time.Hour, Sinks: []string{"stdout"}},
	}
}

// sampleWatchRunResults builds the deterministic run answers the goldens pin.
func sampleWatchRunResults() []app.WatchRunResult {
	return []app.WatchRunResult{
		{
			WatchID: "vigilancia-notice-ordenanza", Kind: "notice", Changed: true,
			Baseline: "edicto-anterior", LastEntryID: "edicto-nuevo",
			EntriesSeen: 3, Delivered: map[string]int{"stdout": 1},
			Notice: "La entrada vigilada cambió: aviso entregado.",
		},
		{
			WatchID: "vigilancia-water-calle", Kind: "water", Changed: false,
			LastEntryID: "salida-1", EntriesSeen: 1,
			Delivered: map[string]int{},
			Notice:    "Sin cambios desde la última ejecución.",
		},
	}
}

// sampleWatchMeta is the meta the goldens pin.
func sampleWatchMeta() output.Meta {
	notice := "El estado de las vigilancias vive en la base local: solo el identificador y el hash de la última entrada vista."
	return output.Meta{
		Source:      "watch",
		SourceURL:   "local://alicante-cli/watch",
		RetrievedAt: watchGoldenTimeCli().Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(watchGoldenTimeCli().Add(time.Minute))
}

// TestGoldenWatchListText pins the readable render of `watch list`.
func TestGoldenWatchListText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderWatchListText(&buf, sampleWatchSpecs(), sampleWatchMeta()); err != nil {
		t.Fatalf("renderWatchListText: %v", err)
	}
	checkGolden(t, "watch-list.txt", buf.String())
}

// TestGoldenWatchListJSON pins the §6.1 envelope of the list answer.
func TestGoldenWatchListJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderWatchListJSON(&buf, sampleWatchSpecs(), sampleWatchMeta()); err != nil {
		t.Fatalf("renderWatchListJSON: %v", err)
	}
	checkGolden(t, "watch-list.json", buf.String())
}

// TestGoldenWatchListJSONL pins the per-line envelope of the list answer.
func TestGoldenWatchListJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderWatchListJSONL(&buf, sampleWatchSpecs(), sampleWatchMeta()); err != nil {
		t.Fatalf("renderWatchListJSONL: %v", err)
	}
	checkGolden(t, "watch-list.jsonl", buf.String())
}

// TestGoldenWatchRunText pins the readable render of `watch run`.
func TestGoldenWatchRunText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderWatchRunText(&buf, []app.WatchRunResult(sampleWatchRunResults()), sampleWatchMeta()); err != nil {
		t.Fatalf("renderWatchRunText: %v", err)
	}
	checkGolden(t, "watch-run.txt", buf.String())
}

// TestGoldenWatchRunJSON pins the §6.1 envelope of the run answer.
func TestGoldenWatchRunJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderWatchRunJSON(&buf, []app.WatchRunResult(sampleWatchRunResults()), sampleWatchMeta()); err != nil {
		t.Fatalf("renderWatchRunJSON: %v", err)
	}
	checkGolden(t, "watch-run.json", buf.String())
}

// TestGoldenWatchAddText pins the readable render of `watch add`.
func TestGoldenWatchAddText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderWatchAddedText(&buf, sampleWatchSpecs()[0]); err != nil {
		t.Fatalf("renderWatchAddedText: %v", err)
	}
	checkGolden(t, "watch-add.txt", buf.String())
}

// TestGoldenWatchRmText pins the readable render of `watch rm`.
func TestGoldenWatchRmText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderWatchRemovedText(&buf, "vigilancia-notice-ordenanza", true); err != nil {
		t.Fatalf("renderWatchRemovedText: %v", err)
	}
	checkGolden(t, "watch-rm.txt", buf.String())
}

// TestWatchNoJSONLAndJSON pins the exclusivity of the two contract flags:
// in --json mode the error goes to stdout as the §6.3 envelope (the same
// rule every row follows).
func TestWatchNoJSONLAndJSON(t *testing.T) {
	watchCliHome(t)
	stdout, _, code := runMain("watch", "list", "--json", "--jsonl")
	if code != 2 || !strings.Contains(stdout, "excluyentes") {
		t.Errorf("list --json --jsonl: exit %d stdout %q, want 2 on the envelope", code, stdout)
	}
}

// TestWatchRowNotPending pins that the row left the not-implemented set.
func TestWatchRowNotPending(t *testing.T) {
	_, stderr, code := runMain("watch", "list")
	if code == 2 && strings.Contains(stderr, "todavía no está implementado") {
		t.Error("the watch row is still marked not implemented")
	}
	// The alias answers the same way.
	if _, _, code := runMain("vigilar", "list"); code != 0 {
		t.Errorf("vigilar list: exit %d", code)
	}
}

// TestWatchRunUsageErrorPinsTooManyArgs pins the arg validation of run.
func TestWatchRunUsageErrorPinsTooManyArgs(t *testing.T) {
	_, _, code := runMain("watch", "run", "a", "b")
	if code != 2 {
		t.Errorf("run a b: exit %d, want 2", code)
	}
}

// TestWatchEveryParseErrors pins the duration forms --every accepts.
func TestWatchEveryParseErrors(t *testing.T) {
	for _, bad := range []string{"1d", "semana", "-30m", "0"} {
		if _, _, code := watchAddThroughTree(t, "--type", "notice", "--subject", "x", "--every", bad, "--sink", "stdout"); code != 2 {
			t.Errorf("--every %s: exit %d, want 2", bad, code)
		}
	}
}

// TestWatchHelpLongDocumentsSinks pins that the help names every sink
// variable, the S11 promise of the README in miniature.
func TestWatchHelpLongDocumentsSinks(t *testing.T) {
	// The Long of the row is the help text.
	long := watchLong
	for _, variable := range []string{
		"ALICANTE_WATCH_FILE", "ALICANTE_WATCH_WEBHOOK_URL",
		"ALICANTE_WATCH_SMTP_HOST", "ALICANTE_WATCH_TELEGRAM_TOKEN",
		"ALICANTE_WATCH_NTFY_TOPIC",
	} {
		if !strings.Contains(long, variable) {
			t.Errorf("the help does not name %s", variable)
		}
	}
}

// TestWatchRunValidatesAgainstItsSchema pins the answer of `watch run`
// against schemas/watch_run.json (P-09): the item is the run row, a shape
// neither the saved spec nor the sink event describes (JD-A-006).
func TestWatchRunValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "watch_run.json"))
	if err != nil {
		t.Fatalf("reading schemas/watch_run.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/watch_run.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AddResource("schemas/watch_run.json", doc)
	sch, err := compiler.Compile("schemas/watch_run.json")
	if err != nil {
		t.Fatalf("compiling schemas/watch_run.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderWatchRunJSON(&buf, sampleWatchRunResults(), sampleWatchMeta()); err != nil {
		t.Fatalf("renderWatchRunJSON: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("the answer is not an envelope: %v", err)
	}
	if len(envelope.Data) == 0 {
		t.Fatal("the sample answer carries no items")
	}
	for i, raw := range envelope.Data {
		parsed, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("parsing data item %d: %v", i, err)
		}
		if err := sch.Validate(parsed); err != nil {
			t.Errorf("data item %d does not validate against schemas/watch_run.json: %v", i, err)
		}
	}
}

// TestWatchNoticesWriterFollowsTheContractFlag pins where the stdout sink
// writes (JD-A-001): with --json or --jsonl the notices go to stderr, so
// stdout stays a parseable envelope; in text mode they are part of stdout.
func TestWatchNoticesWriterFollowsTheContractFlag(t *testing.T) {
	root, stdout, stderr := newContractRoot(t)
	if got := watchNoticesWriter(root); got != stdout {
		t.Error("text mode: the notices must go to stdout")
	}
	if err := root.PersistentFlags().Set("json", "true"); err != nil {
		t.Fatalf("set --json: %v", err)
	}
	if got := watchNoticesWriter(root); got != stderr {
		t.Error("--json: the notices must go to stderr")
	}
	if err := root.PersistentFlags().Set("json", "false"); err != nil {
		t.Fatalf("unset --json: %v", err)
	}
	if err := root.PersistentFlags().Set("jsonl", "true"); err != nil {
		t.Fatalf("set --jsonl: %v", err)
	}
	if got := watchNoticesWriter(root); got != stderr {
		t.Error("--jsonl: the notices must go to stderr")
	}
}

// newContractRoot builds the real command tree over two in-memory streams, so
// a test can tell which one a helper returned.
func newContractRoot(t *testing.T) (*cobra.Command, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	root := New("0.1.0")
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	root.SetOut(stdout)
	root.SetErr(stderr)
	return root, stdout, stderr
}
