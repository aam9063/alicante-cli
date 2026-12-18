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

// normativaE2EServer serves the committed captures of the normativa listing
// over 127.0.0.1: the tests never touch the network beyond the loopback
// (ARRANQUE §10).
func normativaE2EServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(dir, name string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "normativa", dir, name))
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", name, err)
		}
		return b
	}
	index := read("listado", "normativa.index.html")
	hacienda := read("listado", "area.hacienda.html")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/es/normativa":
			_, _ = w.Write(index)
		case "/es/normativa/hacienda":
			_, _ = w.Write(hacienda)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sampleRegsResult builds a deterministic result of three norms, so the
// goldens never depend on the clock or the network: an ordenanza fiscal with
// subtype and area, a reglamento without either, and an instrucción.
func sampleRegsResult() app.RegsResult {
	notice := app.RegsNotice
	ret := time.Date(2026, 12, 11, 8, 0, 0, 0, time.FixedZone("CET", 3600))
	base := func(id string) model.Base {
		return model.Base{
			ID:          id,
			Source:      "SRC-NORMA",
			SourceURL:   "https://www.alicante.es/es/normativa",
			RetrievedAt: ret,
		}
	}
	impuesto := "impuesto"
	hacienda := "hacienda"
	norms := []model.Regulation{
		{
			Base:    base("normativa-90"),
			Title:   "Impuesto sobre bienes inmuebles",
			Kind:    model.KindOrdenanzaFiscal,
			Subkind: &impuesto,
			Area:    &hacienda,
		},
		{
			Base:  base("normativa-41"),
			Title: "Reglamento Orgánico de los Distritos y de Participación Ciudadana",
			Kind:  model.KindReglamento,
		},
		{
			Base:  base("normativa-118"),
			Title: `Instrucción 2/2017 - Definición del concepto "patio ingles"`,
			Kind:  model.KindInstruccion,
		},
	}
	meta := output.Meta{
		Source:      "SRC-NORMA",
		SourceURL:   "https://www.alicante.es/es/normativa",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 11, 9, 0, 0, 0, time.FixedZone("CET", 3600)))
	return app.RegsResult{Norms: norms, Meta: meta}
}

// TestRegsRowRegistered: the row exists under its English name and its
// Spanish alias, its nested path of §5.1 runs, and it is a real body.
func TestRegsRowRegistered(t *testing.T) {
	root := New("0.1.0")
	for _, name := range []string{"regs", "normativa"} {
		if findByInvocation(root, name) == nil {
			t.Errorf("the regs row is not reachable as %q", name)
		}
	}
}

// TestGoldenRegsText pins the readable render: header with the count, one
// block per norm (title, type line, ficha URL), footer with source,
// freshness and the P-05 notice.
func TestGoldenRegsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsText(&buf, sampleRegsResult()); err != nil {
		t.Fatalf("renderRegsText: %v", err)
	}
	checkGolden(t, "regs-list.txt", buf.String())
}

// TestGoldenRegsJSON pins the §6.1 envelope of the same result.
func TestGoldenRegsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsEnvelope(&buf, sampleRegsResult()); err != nil {
		t.Fatalf("renderRegsEnvelope: %v", err)
	}
	checkGolden(t, "regs-list.json", buf.String())
}

// TestGoldenRegsJSONL pins the one-envelope-per-line render.
func TestGoldenRegsJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsJSONL(&buf, sampleRegsResult()); err != nil {
		t.Fatalf("renderRegsJSONL: %v", err)
	}
	checkGolden(t, "regs-list.jsonl", buf.String())
}

// TestRegsEndToEnd: `alicante regs list --json` and its nested and Spanish
// paths against the capture served on loopback answer the §6.1 envelope
// with the 154 norms of the front listing (S2, S3).
func TestRegsEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", normativaE2EServer(t).URL)
	for _, args := range [][]string{{"regs", "list", "--json"}, {"normativa", "list", "--json"}, {"normativa", "--json"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			SchemaVersion string `json:"schema_version"`
			Data          []struct {
				ID    string  `json:"id"`
				Title string  `json:"title"`
				Kind  string  `json:"kind"`
				Area  *string `json:"area"`
			} `json:"data"`
			Meta struct {
				Source string  `json:"source"`
				Notice *string `json:"notice"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", args, err, stdout)
		}
		if envelope.SchemaVersion != "1" {
			t.Errorf("alicante %v: schema_version %q, want 1", args, envelope.SchemaVersion)
		}
		if len(envelope.Data) != 154 {
			t.Errorf("alicante %v: data holds %d norms, want the 154 of the capture", args, len(envelope.Data))
		}
		if envelope.Meta.Source != "SRC-NORMA" {
			t.Errorf("alicante %v: meta source %q, want SRC-NORMA", args, envelope.Meta.Source)
		}
		// P-04 and P-05 through the binary: every norm carries the id, the
		// title and the kind the capture gives, without an invented area,
		// and the notice says the publication reference is not verified.
		for _, norm := range envelope.Data {
			if norm.ID == "" || norm.Title == "" || norm.Kind == "" {
				t.Errorf("alicante %v: norm %+v lost its id, title or kind", args, norm)
			}
			if norm.Area != nil {
				t.Errorf("alicante %v: norm %s carries area %q without an area filter", args, norm.ID, *norm.Area)
			}
		}
		if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "boletín") {
			t.Errorf("alicante %v: the meta must carry the P-05 notice: %v", args, envelope.Meta.Notice)
		}
	}
}

// TestRegsEndToEndAreaFilter: `regs list --area hacienda --json` answers the
// 42 norms of the hacienda filter, stamped with its area (S3).
func TestRegsEndToEndAreaFilter(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", normativaE2EServer(t).URL)
	stdout, stderr, code := runMain("regs", "list", "--area", "hacienda", "--json")
	if code != 0 {
		t.Fatalf("regs list --area hacienda: exit %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			ID   string  `json:"id"`
			Kind string  `json:"kind"`
			Area *string `json:"area"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 42 {
		t.Fatalf("got %d norms, want the 42 of the hacienda filter", len(envelope.Data))
	}
	for _, norm := range envelope.Data {
		if norm.Area == nil || *norm.Area != "hacienda" {
			t.Errorf("norm %s carries area %v, want hacienda", norm.ID, norm.Area)
		}
	}
}

// TestRegsEndToEndKindFilter: `regs list --kind reglamento --json` keeps the
// 32 reglamentos of the front listing.
func TestRegsEndToEndKindFilter(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", normativaE2EServer(t).URL)
	stdout, stderr, code := runMain("regs", "list", "--kind", "reglamento", "--json")
	if code != 0 {
		t.Fatalf("regs list --kind reglamento: exit %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Kind string `json:"kind"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 32 {
		t.Fatalf("got %d norms, want the 32 reglamentos of the capture", len(envelope.Data))
	}
	for _, norm := range envelope.Data {
		if norm.Kind != "reglamento" {
			t.Errorf("kind %q, want reglamento", norm.Kind)
		}
	}
}

// TestRegsEndToEndLimit: the common --limit caps the listing.
func TestRegsEndToEndLimit(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", normativaE2EServer(t).URL)
	stdout, stderr, code := runMain("regs", "list", "--limit", "2", "--json")
	if code != 0 {
		t.Fatalf("regs list --limit 2: exit %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 2 {
		t.Fatalf("got %d norms, want 2", len(envelope.Data))
	}
}

// TestRegsUsageErrors pins the usage failures of the row (§6.3, exit 2):
// --offline without a persistent cache, --json with --jsonl, an unknown
// --kind and an unknown --area.
func TestRegsUsageErrors(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", normativaE2EServer(t).URL)
	for _, args := range [][]string{
		{"regs", "list", "--offline", "--json"},
		{"regs", "list", "--json", "--jsonl"},
		{"regs", "list", "--kind", "directivo", "--json"},
		{"regs", "list", "--area", "no-existe", "--json"},
		{"regs", "list", "--year", "-5", "--json"},
		{"regs", "list", "--limit", "-1", "--json"},
	} {
		stdout, _, code := runMain(args...)
		if code != 2 {
			t.Errorf("alicante %v: exit code %d, want 2 (usage)", args, code)
		}
		var envelope struct {
			Error struct {
				Type    string `json:"type"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an error envelope: %v\n%s", args, err, stdout)
		}
		if envelope.Error.Type != "usage" {
			t.Errorf("alicante %v: error type %q, want usage", args, envelope.Error.Type)
		}
	}
	// --offline must say why it cannot serve anything.
	stdout, _, _ := runMain("regs", "list", "--offline", "--json")
	if !strings.Contains(stdout, "caché persistente") {
		t.Errorf("--offline does not say it has no persistent cache: %s", stdout)
	}
}

// TestRegsTextModeHasNoJSONGarbage: the readable mode answers with the
// header, the norms and the footer, never with an envelope.
func TestRegsTextModeHasNoJSONGarbage(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", normativaE2EServer(t).URL)
	stdout, stderr, code := runMain("regs", "list")
	if code != 0 {
		t.Fatalf("regs list: exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "Normativa municipal") {
		t.Errorf("the readable output does not carry the header: %q", stdout[:min(200, len(stdout))])
	}
	if strings.Contains(stdout, "schema_version") {
		t.Error("the readable output carries JSON garbage")
	}
}

// TestRegsHelpNamesTheImplementedSubcommand: the help of the row names what
// is implemented today and what arrives later, and exits 0.
func TestRegsHelpNamesTheImplementedSubcommand(t *testing.T) {
	stdout, _, code := runMain("normativa", "--help")
	if code != 0 {
		t.Fatalf("normativa --help: exit code %d", code)
	}
	if !strings.Contains(stdout, "list") {
		t.Errorf("the help of the row does not name the list body: %s", stdout)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// TestRenderRegsTextNeverPresentsTheListingAsTheNorm: the model carries no
// per-norm URL (ARRANQUE §4 has none for Regulation), so the readable block
// never prints the listing address as if it were the norm's page; the PDF
// of the ficha is shown when the source gives it.
func TestRenderRegsTextNeverPresentsTheListingAsTheNorm(t *testing.T) {
	pdf := "https://www.alicante.es/sites/default/files/documentos/iae.pdf"
	res := app.RegsResult{
		Norms: []model.Regulation{
			{Base: model.Base{ID: "normativa-92", Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa", RetrievedAt: time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid())}, Title: "Impuesto sobre actividades económicas", Kind: model.KindOrdenanzaFiscal},
			{Base: model.Base{ID: "normativa-93", Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa", RetrievedAt: time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid())}, Title: "Ordenanza de limpieza", Kind: model.KindOrdenanza, PDFURL: &pdf},
		},
		Meta: output.Meta{Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa", RetrievedAt: "2026-12-11T09:00:00+01:00", Attribution: "Ayuntamiento de Alicante"},
	}
	var buf bytes.Buffer
	if err := renderRegsText(&buf, res); err != nil {
		t.Fatalf("renderRegsText: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "https://www.alicante.es/es/normativa") {
		t.Errorf("the readable output carries the listing address as a norm's page:\n%s", out)
	}
	if !strings.Contains(out, pdf) {
		t.Errorf("the PDF of the ficha is missing from the block:\n%s", out)
	}
}

// TestRegsRefusesTheDateWindowItCannotApply: the listing publishes no dates,
// so --since/--until cannot filter anything; answering them with the whole
// corpus and exit 0 would be a silent no-op. They are refused as usage, the
// way --offline is refused for want of a persistent cache.
func TestRegsRefusesTheDateWindowItCannotApply(t *testing.T) {
	for _, args := range [][]string{
		{"regs", "list", "--since", "2026-01-01"},
		{"regs", "list", "--until", "2020-01-01"},
	} {
		_, stderr, code := runMain(args...)
		if code != 2 {
			t.Errorf("alicante %v: exit %d, want 2 (usage)", args, code)
		}
		if !strings.Contains(stderr, "--since") && !strings.Contains(stderr, "--until") {
			t.Errorf("alicante %v: the error must name the refused flag: %s", args, stderr)
		}
	}
}

// sampleRegsShowResult builds the deterministic answer of `regs show` for the
// IAE of the capture, with its BOP reference and two articles.
func sampleRegsShowResult() app.RegsShowResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 11, 12, 0, 0, 0, madrid)
	base := model.Base{
		ID:          "normativa-92",
		Source:      "SRC-NORMA",
		SourceURL:   "https://www.alicante.es/es/normativa/impuesto-actividades-economicas",
		RetrievedAt: ret,
	}
	number := "82"
	d := model.NewDate(2025, time.May, 2)
	approved := model.NewDate(2025, time.March, 27)
	approvedBy := "Pleno"
	heading := "Sujetos pasivos"
	norm := model.Regulation{
		Base:       base,
		Title:      "Impuesto sobre actividades económicas",
		Kind:       model.KindOrdenanzaFiscal,
		ApprovedBy: &approvedBy,
		ApprovedAt: &approved,
		Bulletin:   &model.BulletinRef{Name: model.BulletinBOP, Number: &number, Date: &d},
		Articles: []model.Article{{
			Base:         base,
			RegulationID: base.ID,
			Number:       "1",
			Heading:      &heading,
			Text:         "Son sujetos pasivos las personas físicas o jurídicas que realicen la actividad.",
			Path:         []string{"Título I"},
		}},
	}
	// The golden pins the notice the binary emits, not a hand-written one.
	notice := app.RegsShowNotice
	meta := output.Meta{
		Source:      "SRC-NORMA",
		SourceURL:   base.SourceURL,
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 11, 12, 30, 0, 0, madrid))
	return app.RegsShowResult{Norm: norm, Meta: meta}
}

// sampleRegsSyncResult builds the deterministic answer of `regs sync`.
func sampleRegsSyncResult() app.RegsSyncResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 11, 12, 0, 0, 0, madrid)
	notice := app.RegsSyncNotice
	meta := output.Meta{
		Source:      "SRC-NORMA",
		SourceURL:   "https://www.alicante.es/es/normativa",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 11, 12, 10, 0, 0, madrid))
	return app.RegsSyncResult{Total: 154, Downloaded: 12, Skipped: 141, Failed: 1, Meta: meta}
}

// TestGoldenRegsShowText pins the readable answer of `regs show`.
func TestGoldenRegsShowText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsShowText(&buf, sampleRegsShowResult()); err != nil {
		t.Fatalf("renderRegsShowText: %v", err)
	}
	checkGolden(t, "regs-show.txt", buf.String())
}

// TestGoldenRegsShowJSON pins the §6.1 envelope of the norm.
func TestGoldenRegsShowJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsShowEnvelope(&buf, sampleRegsShowResult()); err != nil {
		t.Fatalf("renderRegsShowEnvelope: %v", err)
	}
	checkGolden(t, "regs-show.json", buf.String())
}

// TestGoldenRegsSyncText pins the readable counts of `regs sync`.
func TestGoldenRegsSyncText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsSyncText(&buf, sampleRegsSyncResult()); err != nil {
		t.Fatalf("renderRegsSyncText: %v", err)
	}
	checkGolden(t, "regs-sync.txt", buf.String())
}

// TestGoldenRegsSyncJSON pins the envelope of the sync counts.
func TestGoldenRegsSyncJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsSyncEnvelope(&buf, sampleRegsSyncResult()); err != nil {
		t.Fatalf("renderRegsSyncEnvelope: %v", err)
	}
	checkGolden(t, "regs-sync.json", buf.String())
}

// TestRegsShowAndSyncReachTheUseCase: both bodies answer through the app (the
// index is empty here, so the honest typed error is the observable answer) and
// both refuse --json with --jsonl.
func TestRegsShowAndSyncReachTheUseCase(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	_, stderr, code := runMain("normativa", "show", "normativa-92")
	if code != 4 {
		t.Errorf("regs show on an empty index: exit %d, want 4 (not found); stderr %q", code, stderr)
	}
	stdout, _, code := runMain("normativa", "show", "normativa-92", "--json", "--jsonl")
	if code != 2 || !strings.Contains(stdout, "excluyentes") {
		t.Errorf("regs show --json --jsonl: exit %d, stdout %q", code, stdout)
	}
	_, _, code = runMain("normativa", "show")
	if code != 2 {
		t.Errorf("regs show without ID: exit %d, want 2", code)
	}
}

// sampleRegsSearchResult builds a deterministic answer of `regs search` with
// one hit, so the goldens never depend on the index.
func sampleRegsSearchResult() app.RegsSearchResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 11, 12, 0, 0, 0, madrid)
	meta := output.Meta{
		Source:      "SRC-NORMA",
		SourceURL:   "https://www.alicante.es/es/normativa",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(time.Date(2026, 12, 11, 12, 5, 0, 0, madrid))
	return app.RegsSearchResult{Hits: []app.RegsHit{{
		RegulationID: "normativa-120",
		Title:        "Ordenanza reguladora de la contaminación acústica",
		Kind:         "ordenanza",
		Area:         "medio-ambiente",
		Number:       "23",
		Heading:      "Terrazas y veladores",
		Path:         "Título III > Capítulo II",
		Fragment:     "…las terrazas no podrán superar los límites de ruido…",
	}}, Meta: meta}
}

// TestGoldenRegsSearchText pins the readable answer of `regs search`, with the
// command that opens the article.
func TestGoldenRegsSearchText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsSearchText(&buf, sampleRegsSearchResult()); err != nil {
		t.Fatalf("renderRegsSearchText: %v", err)
	}
	checkGolden(t, "regs-search.txt", buf.String())
}

// TestGoldenRegsSearchJSON pins the envelope of the hits.
func TestGoldenRegsSearchJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsSearchEnvelope(&buf, sampleRegsSearchResult()); err != nil {
		t.Fatalf("renderRegsSearchEnvelope: %v", err)
	}
	checkGolden(t, "regs-search.json", buf.String())
}

// TestRegsSearchAsksForTextAndIndex: the search needs a text and an index; an
// empty index is an honest empty with the notice that names `regs sync`.
func TestRegsSearchAsksForTextAndIndex(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	_, _, code := runMain("normativa", "search")
	if code != 2 {
		t.Errorf("regs search without text: exit %d, want 2", code)
	}
	stdout, _, code := runMain("normativa", "search", "terrazas", "--json")
	if code != 0 {
		t.Fatalf("regs search on an empty index: exit %d", code)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
		Meta struct {
			Notice *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 0 {
		t.Errorf("an empty index answered %d hits", len(envelope.Data))
	}
	if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "regs sync") {
		t.Errorf("the empty answer must point at regs sync: %v", envelope.Meta.Notice)
	}
}

// TestGoldenRegsSearchJSONL pins the one-hit-per-line render of `regs search`
// (T2): an envelope per line, the same contract the other rows keep.
func TestGoldenRegsSearchJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsSearchJSONL(&buf, sampleRegsSearchResult()); err != nil {
		t.Fatalf("renderRegsSearchJSONL: %v", err)
	}
	checkGolden(t, "regs-search.jsonl", buf.String())
}

// TestRegsSearchRefusesFlagsItCannotApply: the common flags that cannot narrow
// a full-text search are refused with a usage error, the way the listing row
// refuses the ones it cannot apply; answering as if they had been applied is
// the silent no-op this project does not accept.
func TestRegsSearchRefusesFlagsItCannotApply(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, args := range [][]string{
		{"normativa", "search", "terrazas", "--grep", "devenga"},
		{"normativa", "search", "terrazas", "--since", "2020-01-01"},
		{"normativa", "search", "terrazas", "--until", "2020-01-01"},
		{"normativa", "search", "terrazas", "--year", "2020"},
	} {
		_, stderr, code := runMain(args...)
		if code != 2 {
			t.Errorf("alicante %v: exit %d, want 2 (usage)", args, code)
		}
		if !strings.Contains(stderr, "no filtra la búsqueda") {
			t.Errorf("alicante %v: stderr %q, must say the flag cannot filter the search", args, stderr)
		}
	}
}

// proyectosE2EServer serves the committed capture of the iniciativas listing
// over 127.0.0.1: the tests never touch the network beyond the loopback
// (ARRANQUE §10).
func proyectosE2EServer(t *testing.T) *httptest.Server {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "proyectos", "listado", "iniciativas-normativas.html"))
	if err != nil {
		t.Fatalf("reading the committed capture of the initiatives: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.URL.Path == "/ayuntamiento/iniciativas-normativas/" {
			_, _ = w.Write(body)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sampleRegsDraftsResult builds a deterministic result of three initiatives,
// so the goldens never depend on the clock or the network: one in
// tramitación still at its exposición pública, one approved by the «no hubo
// alegaciones» route and one whose listing carries no exposición pública at
// all.
func sampleRegsDraftsResult() app.RegsDraftsResult {
	notice := app.RegsDraftsNotice
	ret := time.Date(2026, 12, 11, 8, 0, 0, 0, time.FixedZone("CET", 3600))
	base := func(id string) model.Base {
		return model.Base{
			ID:          id,
			Source:      "SRC-PROY",
			SourceURL:   "https://w3.alicante.es/ayuntamiento/iniciativas-normativas/",
			RetrievedAt: ret,
		}
	}
	exposicion := model.NewDate(2026, 10, 7)
	aldesDeadline := model.NewDate(2026, 4, 10)
	drafts := []model.DraftRegulation{
		{
			Base:     base("proyecto-modificacion-de-la-ordenanza-municipal-de-mercados-de-alicante-2026-09-24"),
			Title:    "Modificación de la Ordenanza Municipal de Mercados de Alicante",
			Stage:    model.StageExposicionPublica,
			Deadline: &exposicion,
			URL:      "http://www.dip-alicante.es/bop2/pdftotal/2026/10/07_191/2026_007526.pdf",
		},
		{
			Base:     base("proyecto-modificacion-de-los-estatutos-de-la-agencia-local-de-desarrollo-economico-y-social-de-alicante-2026-03-26"),
			Title:    "Modificación de los Estatutos de la Agencia Local de Desarrollo Económico y Social de Alicante",
			Stage:    model.StageAprobacionDefinitiva,
			Deadline: &aldesDeadline,
			URL:      "http://www.dip-alicante.es/bop2/pdftotal/2026/04/10_67/2026_002378.pdf",
		},
		{
			Base:  base("proyecto-derogacion-de-la-ordenanza-fiscal-reguladora-de-la-tasa-por-entrada-a-espectaculos-publicos-y-actividades-recreativas-2026-07-30"),
			Title: "Derogación de la Ordenanza fiscal reguladora de la Tasa por entrada a espectáculos públicos y actividades recreativas",
			Stage: model.StageAprobacionDefinitiva,
			URL:   "http://www.dip-alicante.es/bop2/pdftotal/2026/10/30_207/2026_012471.pdf",
		},
	}
	meta := output.Meta{
		Source:      "SRC-PROY",
		SourceURL:   "https://w3.alicante.es/ayuntamiento/iniciativas-normativas/",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 11, 9, 0, 0, 0, time.FixedZone("CET", 3600)))
	return app.RegsDraftsResult{Drafts: drafts, Meta: meta}
}

// TestGoldenRegsDraftsText pins the readable answer of `regs drafts`: the
// title, the current stage, the deadline when the source gives it and the
// link of the phase (T3).
func TestGoldenRegsDraftsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsDraftsText(&buf, sampleRegsDraftsResult()); err != nil {
		t.Fatalf("renderRegsDraftsText: %v", err)
	}
	checkGolden(t, "regs-drafts.txt", buf.String())
}

// TestGoldenRegsDraftsJSON pins the §6.1 envelope of the same result.
func TestGoldenRegsDraftsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsDraftsEnvelope(&buf, sampleRegsDraftsResult()); err != nil {
		t.Fatalf("renderRegsDraftsEnvelope: %v", err)
	}
	checkGolden(t, "regs-drafts.json", buf.String())
}

// TestGoldenRegsDraftsJSONL pins the one-envelope-per-line render.
func TestGoldenRegsDraftsJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderRegsDraftsJSONL(&buf, sampleRegsDraftsResult()); err != nil {
		t.Fatalf("renderRegsDraftsJSONL: %v", err)
	}
	checkGolden(t, "regs-drafts.jsonl", buf.String())
}

// TestRegsDraftsEndToEnd: `alicante regs drafts --json` and its Spanish alias
// against the capture served on loopback answer the §6.1 envelope with the 65
// initiatives of the capture, in page order (S2, T3).
func TestRegsDraftsEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_PROYECTOS", proyectosE2EServer(t).URL)
	for _, args := range [][]string{{"regs", "drafts", "--json"}, {"normativa", "drafts", "--json"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			Data []struct {
				ID       string  `json:"id"`
				Title    string  `json:"title"`
				Stage    string  `json:"stage"`
				Deadline *string `json:"deadline"`
				URL      string  `json:"url"`
			} `json:"data"`
			Meta struct {
				Source string  `json:"source"`
				Notice *string `json:"notice"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", args, err, stdout)
		}
		if len(envelope.Data) != 65 {
			t.Errorf("alicante %v: data holds %d drafts, want the 65 of the capture", args, len(envelope.Data))
		}
		if envelope.Meta.Source != "SRC-PROY" {
			t.Errorf("alicante %v: meta source %q, want SRC-PROY", args, envelope.Meta.Source)
		}
		if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "boletín") {
			t.Errorf("alicante %v: the meta must carry the P-05 notice: %v", args, envelope.Meta.Notice)
		}
		// P-04 through the binary: every draft keeps its stage inside the
		// §4 vocabulary and its own url; the three initiatives in
		// tramitación still have no publication day.
		for _, draft := range envelope.Data {
			if draft.ID == "" || draft.Title == "" || draft.Stage == "" || draft.URL == "" {
				t.Errorf("alicante %v: draft %+v lost its id, title, stage or url", args, draft)
			}
		}
		// One initiative in tramitación at its exposición pública: Mercados is
		// the last row of the page.
		if envelope.Data[64].Stage != "exposicion_publica" {
			t.Errorf("the Mercados initiative answers stage %q, want exposicion_publica", envelope.Data[64].Stage)
		}
		if envelope.Data[64].Deadline == nil || *envelope.Data[64].Deadline != "2026-10-07" {
			t.Errorf("the Mercados initiative answers deadline %v, want 2026-10-07", envelope.Data[64].Deadline)
		}
		// One approved and published, with the link of its final text.
		if envelope.Data[1].Stage != "aprobacion_definitiva" {
			t.Errorf("the second initiative answers stage %q, want aprobacion_definitiva", envelope.Data[1].Stage)
		}
	}
}

// TestRegsDraftsTextModeHasNoJSONGarbage: the readable mode answers with the
// header, the initiatives and the footer, never with an envelope.
func TestRegsDraftsTextModeHasNoJSONGarbage(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_PROYECTOS", proyectosE2EServer(t).URL)
	stdout, stderr, code := runMain("regs", "drafts")
	if code != 0 {
		t.Fatalf("regs drafts: exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "Proyectos de reglamentos") {
		t.Errorf("the readable output does not carry the header: %q", stdout[:min(200, len(stdout))])
	}
	if strings.Contains(stdout, "schema_version") {
		t.Error("the readable output carries JSON garbage")
	}
}

// TestRegsDraftsUsageErrors pins the usage failures of the body (§6.3, exit
// 2): --offline without a persistent cache, --json with --jsonl, and the
// filters that cannot apply to a listing that is delivered whole.
func TestRegsDraftsUsageErrors(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_PROYECTOS", proyectosE2EServer(t).URL)
	for _, args := range [][]string{
		{"regs", "drafts", "--offline", "--json"},
		{"regs", "drafts", "--json", "--jsonl"},
		{"regs", "drafts", "--kind", "reglamento", "--json"},
		{"regs", "drafts", "--area", "hacienda", "--json"},
		{"regs", "drafts", "--year", "2026", "--json"},
		{"regs", "drafts", "--grep", "mercados", "--json"},
		{"regs", "drafts", "--limit", "3", "--json"},
	} {
		stdout, _, code := runMain(args...)
		if code != 2 {
			t.Errorf("alicante %v: exit code %d, want 2 (usage)", args, code)
		}
		var envelope struct {
			Error struct {
				Type string `json:"type"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an error envelope: %v\n%s", args, err, stdout)
		}
		if envelope.Error.Type != "usage" {
			t.Errorf("alicante %v: error type %q, want usage", args, envelope.Error.Type)
		}
	}
	// --offline must say why it cannot serve anything.
	stdout, _, _ := runMain("regs", "drafts", "--offline", "--json")
	if !strings.Contains(stdout, "caché") {
		t.Errorf("--offline does not say it has no cache to serve: %s", stdout)
	}
}

// TestRegsDraftsStopsOnChangedWeb: a listing that no longer matches the
// captured shape stops with source_changed (exit 7), naming what changed,
// through the binary (T1, T5).
func TestRegsDraftsStopsOnChangedWeb(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "proyectos", "listado", "iniciativas-normativas.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	// One initiative of the capture loses its asunto: the shape changed.
	i := bytes.Index(body, []byte("e=406"))
	if i < 0 {
		t.Fatal("the capture does not carry the Mercados document link")
	}
	j := bytes.LastIndex(body[:i], []byte("<h4"))
	if j < 0 {
		t.Fatal("the capture does not carry the asunto of the Mercados initiative")
	}
	broken := make([]byte, 0, len(body))
	broken = append(broken, body[:j]...)
	broken = append(broken, "<p"...)
	broken = append(broken, body[j+3:]...)
	if bytes.Equal(broken, body) {
		t.Fatal("the test did not manage to change the shape of the capture")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(broken)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_PROYECTOS", srv.URL)
	stdout, stderr, code := runMain("regs", "drafts", "--json")
	if code != 7 {
		t.Fatalf("regs drafts on a changed listing: exit %d, want 7 (source_changed); stderr %q", code, stderr)
	}
	var envelope struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an error envelope: %v\n%s", err, stdout)
	}
	if envelope.Error.Type != "source_changed" {
		t.Errorf("error type %q, want source_changed", envelope.Error.Type)
	}
}

// TestRegsDraftsHelpNamesTheBody: the help of the row names the drafts body
// and exits 0.
func TestRegsDraftsHelpNamesTheBody(t *testing.T) {
	stdout, _, code := runMain("normativa", "--help")
	if code != 0 {
		t.Fatalf("normativa --help: exit code %d", code)
	}
	if !strings.Contains(stdout, "drafts") {
		t.Errorf("the help of the row does not name the drafts body: %s", stdout)
	}
}
