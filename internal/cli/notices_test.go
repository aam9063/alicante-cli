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
)

// fixtureBytes loads the committed capture for the loopback server the e2e
// check uses: no network beyond 127.0.0.1 (ARRANQUE §10).
func fixtureBytes(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "edictos", "edictos.rss"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// sampleResult builds a deterministic NoticesResult with two notices of the
// capture, so the goldens never depend on the clock or the network.
func sampleResult() app.NoticesResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 10, 9, 12, 3, 0, madrid)
	pub := time.Date(2026, 12, 10, 0, 0, 0, 0, madrid)
	expediente := "A01-2026000023"
	notes := []model.Notice{
		{
			Base: model.Base{
				ID:          "https://sedeelectronica.alicante.es/documento_edicto.php?guid=1ce7fe74-b342-4b52-a1d9-ee8a6f40cad9&externo=0",
				Source:      "SRC-EDICTOS",
				SourceURL:   "https://sedeelectronica.alicante.es/rss/rss20/edictos.rss",
				RetrievedAt: ret,
			},
			Title:       "Anuncio de rectificación de error en el anuncio relativo a la convocatoria",
			Category:    model.CategoryMunicipal,
			PublishedAt: &pub,
			URL:         "https://sedeelectronica.alicante.es/documento_edicto.php?guid=1ce7fe74-b342-4b52-a1d9-ee8a6f40cad9&externo=0",
			RawTitle:    "Anuncio de rectificación de error en el anuncio relativo a la convocatoria",
		},
		{
			Base: model.Base{
				ID:          "https://sedeelectronica.alicante.es/documento_edicto.php?guid=59b0b25a-ef62-4028-9d8c-d7db230def60&externo=0",
				Source:      "SRC-EDICTOS",
				SourceURL:   "https://sedeelectronica.alicante.es/rss/rss20/edictos.rss",
				RetrievedAt: ret,
			},
			Title:       "Anuncio de solicitud de autorización para ejercer la actividad de lavadero de vehículos en C/ Hnos. Bernard, 26. Expte. A01-2026000023",
			Category:    model.CategoryMunicipal,
			PublishedAt: &pub,
			URL:         "https://sedeelectronica.alicante.es/documento_edicto.php?guid=59b0b25a-ef62-4028-9d8c-d7db230def60&externo=0",
			Expediente:  &expediente,
			RawTitle:    "Anuncio de solicitud de autorización para ejercer la actividad de lavadero de vehículos en C/ Hnos. Bernard, 26. Expte. A01-2026000023",
		},
	}
	notice := "Los edictos pueden contener nombres y documentos de terceros: se muestran al vuelo y no se guardan."
	meta := output.Meta{
		Source:      "SRC-EDICTOS",
		SourceURL:   "https://sedeelectronica.alicante.es/rss/rss20/edictos.rss",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 10, 9, 13, 3, 0, madrid))
	return app.NoticesResult{Notices: notes, Meta: meta}
}

// TestNoticesTextSingularCount pins Spanish agreement: one notice reads
// «1 edicto», zero and more read «N edictos».
func TestNoticesTextSingularCount(t *testing.T) {
	res := sampleResult()
	res.Notices = res.Notices[:1]
	var buf bytes.Buffer
	if err := renderNoticesText(&buf, res); err != nil {
		t.Fatalf("renderNoticesText: %v", err)
	}
	if !strings.Contains(buf.String(), "· 1 edicto\n") {
		t.Errorf("the header %q does not use the singular", buf.String())
	}
	if strings.Contains(buf.String(), "1 edictos") {
		t.Errorf("the header %q pluralizes one notice", buf.String())
	}
}

// TestGoldenNoticesText pins the readable render of §5.4/UX-04: header with
// the count, one block per notice, footer with source and freshness.
func TestGoldenNoticesText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderNoticesText(&buf, sampleResult()); err != nil {
		t.Fatalf("renderNoticesText: %v", err)
	}
	checkGolden(t, "notices.txt", buf.String())
}

// TestGoldenNoticesJSON pins the §6.1 envelope of the same result.
func TestGoldenNoticesJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderNoticesEnvelope(&buf, sampleResult()); err != nil {
		t.Fatalf("renderNoticesEnvelope: %v", err)
	}
	checkGolden(t, "notices.json", buf.String())
}

// TestNoticesOfflineIsAUsageError: the edictos source has no persistent
// cache (P-07 forbids storing edict bodies), so --offline in a fresh CLI
// process can never serve anything. It must fail as a usage error that says
// exactly that and tells what to do, never with the misleading
// source_unavailable network error.
func TestNoticesOfflineIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", e2eServer(t).URL)
	_, stderr, code := runMain("edictos", "--offline")
	if code != 2 {
		t.Fatalf("--offline: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("stderr %q does not say the source has no persistent cache", stderr)
	}
	if !strings.Contains(stderr, "sin --offline") {
		t.Errorf("stderr %q does not say what to do", stderr)
	}
}

// TestNoticesNegativeLimitIsAUsageError: --limit -5 is not silently ignored;
// it is a usage error with a clear message.
func TestNoticesNegativeLimitIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", e2eServer(t).URL)
	_, stderr, code := runMain("edictos", "--limit", "-5")
	if code != 2 {
		t.Fatalf("--limit -5: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "--limit") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestNoticesJSONAndJSONLTogetherIsAUsageError: --json and --jsonl together
// is a usage error, not a silent preference for --jsonl.
func TestNoticesJSONAndJSONLTogetherIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", e2eServer(t).URL)
	// With --json the §6.3 error envelope goes to stdout, not stderr.
	stdout, _, code := runMain("edictos", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("--json --jsonl: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stdout, "excluyentes") {
		t.Errorf("the error envelope %q does not explain the exclusion", stdout)
	}
}

// TestNoticesFlagsRegistered: the row-specific flags exist so the body reads
// them (§5.1).
func TestNoticesFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "edictos")
	if cmd == nil {
		t.Fatal("the notices command is not registered")
	}
	for _, name := range []string{"municipal", "others"} {
		if cmd.Flags().Lookup(name) == nil {
			t.Errorf("the notices command misses its --%s flag", name)
		}
	}
}

// e2eServer serves the capture over 127.0.0.1 for the end-to-end checks.
func e2eServer(t *testing.T) *httptest.Server {
	t.Helper()
	body := fixtureBytes(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml; charset=iso-8859-1")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestNoticesEndToEnd: `alicante edictos --json` against the capture served
// on loopback returns the §6.1 envelope with the ten notices normalized.
func TestNoticesEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", e2eServer(t).URL)
	stdout, stderr, code := runMain("edictos", "--json")
	if code != 0 {
		t.Fatalf("alicante edictos --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID       string `json:"id"`
			Category string `json:"category"`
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
	if len(envelope.Data) != 10 {
		t.Errorf("data holds %d notices, want 10", len(envelope.Data))
	}
	if envelope.Meta.Source != "SRC-EDICTOS" {
		t.Errorf("meta source %q, want SRC-EDICTOS", envelope.Meta.Source)
	}
}

// TestNoticesTextModeShowsAccents: the readable mode decodes the ISO-8859-1
// feed: the titles carry their accents, no mojibake anywhere.
func TestNoticesTextModeShowsAccents(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", e2eServer(t).URL)
	stdout, stderr, code := runMain("edictos")
	if code != 0 {
		t.Fatalf("alicante edictos: exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "rectificación") {
		t.Errorf("the text output %q does not decode the accents of the feed", stdout)
	}
	if strings.Contains(stdout, "Ã³") {
		t.Errorf("the text output %q is mojibake", stdout)
	}
}

// TestNoticesGrepWithoutHitsExitsZero: a --grep with no hits prints the empty
// result and exits 0, it is not an error.
func TestNoticesGrepWithoutHitsExitsZero(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", e2eServer(t).URL)
	stdout, stderr, code := runMain("edictos", "--grep", "ESTO-NO-ESTA-EN-EL-FEED")
	if code != 0 {
		t.Fatalf("grep without hits: exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "0 edictos") {
		t.Errorf("the output %q does not announce the empty result", stdout)
	}
}

// TestNoticesExclusiveCategoryFlags: --municipal and --others together are a
// usage error, exit code 2.
func TestNoticesExclusiveCategoryFlags(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", e2eServer(t).URL)
	_, stderr, code := runMain("edictos", "--municipal", "--others")
	if code != 2 {
		t.Fatalf("aliased filters: exit code %d, want 2", code)
	}
	if !strings.Contains(stderr, "excluyentes") {
		t.Errorf("stderr %q does not explain the exclusion", stderr)
	}
}

// TestNoticesMunicipalGrepFilters: --municipal --grep filters by category and
// plain text together.
func TestNoticesMunicipalGrepFilters(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", e2eServer(t).URL)
	stdout, stderr, code := runMain("edictos", "--municipal", "--grep", "lavadero")
	if code != 0 {
		t.Fatalf("municipal grep: exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "lavadero") {
		t.Errorf("the output %q does not show the filtered notice", stdout)
	}
	if strings.Contains(stdout, "herencia") {
		t.Errorf("the others-organism edicto leaked through the --municipal filter")
	}
}
