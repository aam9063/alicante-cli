package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/output"
)

// UX-03 tests of the `search` row (alias `buscar`): the readable grouped
// answer, the --json and --jsonl contracts, the goldens and the honest
// notice of the blocks without an index yet.

// sampleSearchResult builds the deterministic answer of the goldens: one
// command hit with its shortcut and one article hit, with a fixed freshness
// so the goldens never depend on the clock.
func sampleSearchResult() app.SearchResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 11, 12, 0, 0, 0, madrid)
	meta := output.Meta{
		Source:      "SRC-NORMA",
		SourceURL:   "https://www.alicante.es/es/normativa",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(time.Date(2026, 12, 11, 12, 5, 0, 0, madrid))
	return app.SearchResult{Text: "cita", Hits: []app.SearchHit{{
		Type:    app.SearchHitCommand,
		Key:     "cita",
		Name:    "appointments",
		Row:     "cita",
		Group:   "CITAS Y TRÁMITES",
		Number:  1,
		Aliases: []string{"cita"},
		Short:   "Cita previa: huecos, reservar, anular",
	}, {
		Type:         app.SearchHitArticle,
		RegulationID: "normativa-120",
		Title:        "Ordenanza reguladora de la contaminación acústica",
		Kind:         "ordenanza",
		Area:         "medio-ambiente",
		Article:      "23",
		Heading:      "Terrazas y veladores",
		Path:         "Título III > Capítulo II",
		Fragment:     "…las terrazas no podrán superar los límites de ruido…",
	}}, Meta: meta}
}

// TestGoldenSearchText pins the readable answer: the two blocks in order,
// the shortcut of the command row and the command that opens the article.
func TestGoldenSearchText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSearchText(&buf, sampleSearchResult()); err != nil {
		t.Fatalf("renderSearchText: %v", err)
	}
	checkGolden(t, "search.txt", buf.String())
}

// TestGoldenSearchJSON pins the §6.1 envelope of the hits.
func TestGoldenSearchJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSearchEnvelope(&buf, sampleSearchResult()); err != nil {
		t.Fatalf("renderSearchEnvelope: %v", err)
	}
	checkGolden(t, "search.json", buf.String())
}

// TestGoldenSearchJSONL pins the one-hit-per-line render of the answer.
func TestGoldenSearchJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSearchJSONL(&buf, sampleSearchResult()); err != nil {
		t.Fatalf("renderSearchJSONL: %v", err)
	}
	checkGolden(t, "search.jsonl", buf.String())
}

// TestSearchCommandHitEndToEnd runs the real tree against an empty local
// index: `search cita` finds the cita row of the real command index, and the
// empty normativa block answers with the `regs sync` notice (T5).
func TestSearchCommandHitEndToEnd(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	stdout, stderr, code := runMain("search", "cita")
	if code != 0 {
		t.Fatalf("alicante search cita: exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "CITAS Y TRÁMITES") {
		t.Errorf("stdout %q does not show the command hit with its group", stdout)
	}
	if !strings.Contains(stdout, "Cita previa: huecos, reservar, anular") {
		t.Errorf("stdout %q does not show the description of the hit", stdout)
	}
	// The empty local index names the sync that fills it.
	if !strings.Contains(stdout, "regs sync") {
		t.Errorf("stdout %q does not carry the regs sync notice of the empty index", stdout)
	}
}

// TestSearchCommandHitJSONEndToEnd: the same answer under --json is the
// envelope with the command hit first.
func TestSearchCommandHitJSONEndToEnd(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	stdout, _, code := runMain("search", "cita", "--json")
	if code != 0 {
		t.Fatalf("alicante search cita --json: exit %d", code)
	}
	var envelope struct {
		Data []struct {
			Type     string `json:"type"`
			Key      string `json:"key"`
			Group    string `json:"group"`
			Shortcut int    `json:"shortcut"`
		} `json:"data"`
		Meta struct {
			Notice *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", stdout)
	}
	if len(envelope.Data) == 0 || envelope.Data[0].Type != "command" || envelope.Data[0].Key != "cita" {
		t.Fatalf("data %+v does not carry the cita command hit first", envelope.Data)
	}
	if envelope.Data[0].Shortcut != 1 || envelope.Data[0].Group == "" {
		t.Errorf("hit %+v does not carry its shortcut and its group", envelope.Data[0])
	}
	if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "regs sync") {
		t.Errorf("the empty index must name regs sync: %v", envelope.Meta.Notice)
	}
}

// TestSearchInCouncilNamesTheMissingIndex: `--in council` accepts the scope
// and answers that the plenos have no index yet, searching nothing else
// (T5).
func TestSearchInCouncilNamesTheMissingIndex(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	stdout, _, code := runMain("search", "cita", "--in", "council", "--json")
	if code != 0 {
		t.Fatalf("alicante search cita --in council --json: exit %d", code)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
		Meta struct {
			Notice *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", stdout)
	}
	if len(envelope.Data) != 0 {
		t.Errorf("--in council answered %d hits; the plenos have no index yet", len(envelope.Data))
	}
	if envelope.Meta.Notice == nil {
		t.Fatal("the answer carries no notice")
	}
	if !strings.Contains(*envelope.Meta.Notice, "plenos") {
		t.Errorf("notice %q does not name the plenos", *envelope.Meta.Notice)
	}
}

// TestSearchRejectsScopeOutsideTheVocabulary: a --in value outside the
// closed vocabulary of §5.1 is a usage error that lists the valid values.
func TestSearchRejectsScopeOutsideTheVocabulary(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	_, stderr, code := runMain("search", "cita", "--in", "vegetales")
	if code != 2 {
		t.Errorf("alicante search cita --in vegetales: exit %d, want 2", code)
	}
	if !strings.Contains(stderr, "vocabulario cerrado") {
		t.Errorf("stderr %q does not name the closed vocabulary", stderr)
	}
	for _, scope := range []string{"commands", "regs", "procedures", "jobs", "notices", "council"} {
		if !strings.Contains(stderr, scope) {
			t.Errorf("stderr %q does not list the valid scope %q", stderr, scope)
		}
	}
}

// TestSearchRequiresText: the row needs the text to search.
func TestSearchRequiresText(t *testing.T) {
	_, stderr, code := runMain("search")
	if code != 2 {
		t.Errorf("alicante search without text: exit %d, want 2", code)
	}
	if !strings.Contains(stderr, "Falta el texto a buscar") {
		t.Errorf("stderr %q does not ask for the text", stderr)
	}
}

// TestSearchRefusesFlagsItCannotApply: --grep, --since and --until cannot
// narrow a search whose argument is already the text.
func TestSearchRefusesFlagsItCannotApply(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, args := range [][]string{
		{"search", "cita", "--grep", "pleno"},
		{"search", "cita", "--since", "2020-01-01"},
		{"search", "cita", "--until", "2020-01-01"},
	} {
		_, stderr, code := runMain(args...)
		if code != 2 {
			t.Errorf("alicante %v: exit %d, want 2 (usage)", args, code)
		}
		if !strings.Contains(stderr, "no filtra la búsqueda") {
			t.Errorf("alicante %v: stderr %q must say the flag cannot filter the search", args, stderr)
		}
	}
}

// TestSearchJSONAndJSONLAreExcluding keeps the contract of the other rows.
func TestSearchJSONAndJSONLAreExcluding(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	stdout, _, code := runMain("search", "cita", "--json", "--jsonl")
	if code != 2 || !strings.Contains(stdout, "excluyentes") {
		t.Errorf("search --json --jsonl: exit %d, stdout %q", code, stdout)
	}
}
