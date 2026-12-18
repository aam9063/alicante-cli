package cli

// This file pins the body of the `urban` row (alias `urbanismo`, URB-01):
// the listing of the 33 fichas of the contents page (T3), the ficha answer
// that reuses the parser of regs (T2), the goldens of the three render modes
// and the usage errors of the filters that cannot apply (T3).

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

// urbanE2EServer serves the committed captures of testdata/urbanismo over
// 127.0.0.1: the tests never touch the network beyond the loopback
// (ARRANQUE §10).
func urbanE2EServer(t *testing.T) *httptest.Server {
	t.Helper()
	listing, err := os.ReadFile(filepath.Join("..", "..", "testdata", "urbanismo", "listado", "normativa-urbanistica-municipal.html"))
	if err != nil {
		t.Fatalf("reading the committed capture of the contents page: %v", err)
	}
	bodies := map[string][]byte{
		"/es/contenidos/normativa-urbanistica-municipal": listing,
	}
	fichas, err := filepath.Glob(filepath.Join("..", "..", "testdata", "urbanismo", "ficha", "*.html"))
	if err != nil || len(fichas) == 0 {
		t.Fatalf("reading the committed ficha captures: %v", err)
	}
	for _, path := range fichas {
		slug := strings.TrimSuffix(filepath.Base(path), ".html")
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading the committed ficha capture %s: %v", slug, err)
		}
		bodies["/es/normativa/"+slug] = b
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		b, ok := bodies[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sampleUrbanResult builds a deterministic result of three norms, one per
// section of the capture, so the goldens never depend on the clock or the
// network.
func sampleUrbanResult() app.UrbanResult {
	notice := app.UrbanNotice
	ret := time.Date(2026, 12, 11, 8, 0, 0, 0, time.FixedZone("CET", 3600))
	norm := func(id, slug, title string, kind model.RegulationKind) model.Regulation {
		return model.Regulation{
			Base: model.Base{
				ID:          "urban-" + slug,
				Source:      "SRC-URB",
				SourceURL:   "https://www.alicante.es/es/normativa/" + slug,
				RetrievedAt: ret,
			},
			Title: title,
			Kind:  kind,
		}
	}
	norms := []model.Regulation{
		norm("urban-ordenanza-municipal-reguladora-instalaciones-publicitarias", "ordenanza-municipal-reguladora-instalaciones-publicitarias", "Ordenanza reguladora de instalaciones publicitarias.", model.KindOrdenanza),
		norm("urban-instruccion-12021-modificacion-proyectos-licencia", "instruccion-12021-modificacion-proyectos-licencia", "Instrucción 1/2021. Modificación proyectos con licencia", model.KindInstruccion),
		norm("urban-criterio-interpretacion-referente-areas-normativa-anterior", "criterio-interpretacion-referente-areas-normativa-anterior", `Criterio de interpretación sobre "Áreas de normativa anterior"`, model.KindCriterioUrb),
	}
	meta := output.Meta{
		Source:      "SRC-URB",
		SourceURL:   "https://www.alicante.es/es/contenidos/normativa-urbanistica-municipal",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 11, 9, 0, 0, 0, time.FixedZone("CET", 3600)))
	return app.UrbanResult{Norms: norms, Meta: meta}
}

// sampleUrbanShowResult builds a deterministic ficha answer: the ICIO
// ordenanza fiscal of the capture, two-level Tipo and two areas.
func sampleUrbanShowResult() app.UrbanShowResult {
	notice := app.UrbanNotice
	ret := time.Date(2026, 12, 11, 8, 0, 0, 0, time.FixedZone("CET", 3600))
	subkind := "impuesto"
	area := "hacienda"
	pdf := "https://www.alicante.es/sites/default/files/documentos/202312/ordenanza-impuesto-construcciones-instalaciones-y-obras.pdf"
	norm := model.Regulation{
		Base: model.Base{
			ID:          "urban-impuesto-construcciones-instalaciones-y-obras",
			Source:      "SRC-URB",
			SourceURL:   "https://www.alicante.es/es/normativa/impuesto-construcciones-instalaciones-y-obras",
			RetrievedAt: ret,
		},
		Title:   "Impuesto sobre construcciones, instalaciones y obras",
		Kind:    model.KindOrdenanzaFiscal,
		Subkind: &subkind,
		Area:    &area,
		PDFURL:  &pdf,
	}
	update := model.NewDate(2023, 12, 22)
	meta := output.Meta{
		Source:      "SRC-URB",
		SourceURL:   norm.Base.SourceURL,
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 11, 9, 0, 0, 0, time.FixedZone("CET", 3600)))
	return app.UrbanShowResult{
		Norm:       norm,
		Areas:      []string{"Hacienda", "Urbanismo y vivienda"},
		Services:   []string{"Secretaría General del Pleno"},
		LastUpdate: &update,
		Meta:       meta,
	}
}

// TestUrbanRowRegistered: the row exists under its English name and its
// Spanish alias, and its bare body is the listing.
func TestUrbanRowRegistered(t *testing.T) {
	root := New("0.1.0")
	for _, name := range []string{"urban", "urbanismo"} {
		if findByInvocation(root, name) == nil {
			t.Errorf("the urban row is not reachable as %q", name)
		}
	}
}

// TestGoldenUrbanListText pins the readable render of the listing: header
// with the count, one block per norm (title, group and type, ficha URL) and
// a footer with the source, the freshness and the P-05 notice.
func TestGoldenUrbanListText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderUrbanListText(&buf, sampleUrbanResult()); err != nil {
		t.Fatalf("renderUrbanListText: %v", err)
	}
	checkGolden(t, "urban-list.txt", buf.String())
}

// TestGoldenUrbanListJSON pins the §6.1 envelope of the same result.
func TestGoldenUrbanListJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderUrbanListEnvelope(&buf, sampleUrbanResult()); err != nil {
		t.Fatalf("renderUrbanListEnvelope: %v", err)
	}
	checkGolden(t, "urban-list.json", buf.String())
}

// TestGoldenUrbanListJSONL pins the one-envelope-per-line render.
func TestGoldenUrbanListJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderUrbanListJSONL(&buf, sampleUrbanResult()); err != nil {
		t.Fatalf("renderUrbanListJSONL: %v", err)
	}
	checkGolden(t, "urban-list.jsonl", buf.String())
}

// TestGoldenUrbanShowText pins the readable render of the ficha: the type,
// the publication reminder (P-05), the Clasificación, the service, the
// last-update day and the official PDF.
func TestGoldenUrbanShowText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderUrbanShowText(&buf, sampleUrbanShowResult()); err != nil {
		t.Fatalf("renderUrbanShowText: %v", err)
	}
	checkGolden(t, "urban-show.txt", buf.String())
}

// TestGoldenUrbanShowJSON pins the §6.1 envelope of the ficha answer.
func TestGoldenUrbanShowJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderUrbanShowEnvelope(&buf, sampleUrbanShowResult()); err != nil {
		t.Fatalf("renderUrbanShowEnvelope: %v", err)
	}
	checkGolden(t, "urban-show.json", buf.String())
}

// TestGoldenUrbanShowJSONL pins the one-envelope-per-line render of the
// ficha answer.
func TestGoldenUrbanShowJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderUrbanShowJSONL(&buf, sampleUrbanShowResult()); err != nil {
		t.Fatalf("renderUrbanShowJSONL: %v", err)
	}
	checkGolden(t, "urban-show.jsonl", buf.String())
}

// TestUrbanEndToEnd: `alicante urban --json` and its alias and nested paths
// against the captures served on loopback answer the §6.1 envelope with the
// 33 norms of the contents page, each marked unverified_publication (T3,
// T4, S6).
func TestUrbanEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", urbanE2EServer(t).URL)
	for _, args := range [][]string{{"urban", "--json"}, {"urbanismo", "--json"}, {"urban", "list", "--json"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			SchemaVersion string `json:"schema_version"`
			Data          []struct {
				ID                    string  `json:"id"`
				Title                 string  `json:"title"`
				Kind                  string  `json:"kind"`
				Area                  *string `json:"area"`
				PDFURL                *string `json:"pdf_url"`
				Bulletin              *string `json:"bulletin"`
				UnverifiedPublication bool    `json:"unverified_publication"`
				SourceURL             string  `json:"source_url"`
			} `json:"data"`
			Meta struct {
				Source    string  `json:"source"`
				Notice    *string `json:"notice"`
				SourceURL string  `json:"source_url"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", args, err, stdout)
		}
		if envelope.SchemaVersion != "1" {
			t.Errorf("alicante %v: schema_version %q, want 1", args, envelope.SchemaVersion)
		}
		if len(envelope.Data) != 33 {
			t.Errorf("alicante %v: data holds %d norms, want the 33 of the capture", args, len(envelope.Data))
		}
		if envelope.Meta.Source != "SRC-URB" {
			t.Errorf("alicante %v: meta source %q, want SRC-URB", args, envelope.Meta.Source)
		}
		if envelope.Meta.SourceURL != "https://www.alicante.es/es/contenidos/normativa-urbanistica-municipal" {
			t.Errorf("alicante %v: meta source_url %q", args, envelope.Meta.SourceURL)
		}
		// P-04 and P-05 through the binary: every row carries its id, its
		// title and its kind, the ficha URL as source_url, no invented area,
		// no PDF the listing does not give and the unverified mark, because
		// the listing gives no bulletin.
		for i, norm := range envelope.Data {
			if norm.ID == "" || norm.Title == "" || norm.Kind == "" {
				t.Errorf("alicante %v: norm %+v lost its id, title or kind", args, norm)
			}
			if !strings.HasSuffix(norm.SourceURL, "/es/normativa/"+strings.TrimPrefix(norm.ID, "urban-")) {
				t.Errorf("alicante %v: norm %d source_url %q is not its ficha URL", args, i, norm.SourceURL)
			}
			if norm.Area != nil {
				t.Errorf("alicante %v: norm %s carries area %q without the page giving one", args, norm.ID, *norm.Area)
			}
			if norm.PDFURL != nil {
				t.Errorf("alicante %v: norm %s carries pdf_url %q without the page giving one", args, norm.ID, *norm.PDFURL)
			}
			if !norm.UnverifiedPublication {
				t.Errorf("alicante %v: norm %s is not marked unverified_publication (P-05)", args, norm.ID)
			}
		}
		if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "boletín") {
			t.Errorf("alicante %v: the meta must carry the P-05 notice: %v", args, envelope.Meta.Notice)
		}
	}
}

// TestUrbanEndToEndPageOrder: the first and last rows of the answer are the
// first and last rows of the contents page.
func TestUrbanEndToEndPageOrder(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", urbanE2EServer(t).URL)
	stdout, _, code := runMain("urbanismo", "--json")
	if code != 0 {
		t.Fatalf("urbanismo --json: exit %d", code)
	}
	var envelope struct {
		Data []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
			Kind  string `json:"kind"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if got := envelope.Data[0].ID; got != "urban-bases-rehabilitacion-del-patrimonio-edilicio" {
		t.Errorf("first row %q, want the first of the page", got)
	}
	if got := envelope.Data[0].Kind; got != "ordenanza" {
		t.Errorf("first row kind %q, want ordenanza (the section of the page)", got)
	}
	last := envelope.Data[len(envelope.Data)-1]
	if last.ID != "urban-criterio-interpretacion-referente-condiciones-locales-destinados-al-alquiler-consignas" {
		t.Errorf("last row %q, want the last criterio of the page", last.ID)
	}
	if last.Kind != "criterio_urbanistico" {
		t.Errorf("last row kind %q, want criterio_urbanistico", last.Kind)
	}
}

// TestUrbanEndToEndKindFilter: `urban --kind instruccion --json` keeps the
// 14 instrucciones of the contents page.
func TestUrbanEndToEndKindFilter(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", urbanE2EServer(t).URL)
	stdout, stderr, code := runMain("urban", "--kind", "instruccion", "--json")
	if code != 0 {
		t.Fatalf("urban --kind instruccion: exit %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Kind string `json:"kind"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 14 {
		t.Fatalf("got %d norms, want the 14 instrucciones of the capture", len(envelope.Data))
	}
	for _, norm := range envelope.Data {
		if norm.Kind != "instruccion" {
			t.Errorf("kind %q, want instruccion", norm.Kind)
		}
	}
}

// TestUrbanEndToEndShow: `urban show SLUG --json` answers the ficha of one
// urban norm with the type, the subtype, the area, the official PDF and the
// unverified mark (T2, T4).
func TestUrbanEndToEndShow(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", urbanE2EServer(t).URL)
	stdout, stderr, code := runMain("urbanismo", "show", "impuesto-construcciones-instalaciones-y-obras", "--json")
	if code != 0 {
		t.Fatalf("urbanismo show: exit %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			ID                    string  `json:"id"`
			Title                 string  `json:"title"`
			Kind                  string  `json:"kind"`
			Subkind               *string `json:"subkind"`
			Area                  *string `json:"area"`
			PDFURL                *string `json:"pdf_url"`
			UnverifiedPublication bool    `json:"unverified_publication"`
		} `json:"data"`
		Meta struct {
			Source string `json:"source"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("got %d norms, want the one ficha", len(envelope.Data))
	}
	norm := envelope.Data[0]
	if norm.ID != "urban-impuesto-construcciones-instalaciones-y-obras" {
		t.Errorf("norm id %q", norm.ID)
	}
	if norm.Kind != "ordenanza_fiscal" || norm.Subkind == nil || *norm.Subkind != "impuesto" {
		t.Errorf("norm kind/subkind %q/%v, want ordenanza_fiscal/impuesto (the two-level Tipo of the ficha)", norm.Kind, norm.Subkind)
	}
	if norm.Area == nil || *norm.Area != "hacienda" {
		t.Errorf("norm area %v, want the first Clasificación of the ficha", norm.Area)
	}
	if norm.PDFURL == nil || !strings.HasSuffix(*norm.PDFURL, "ordenanza-impuesto-construcciones-instalaciones-y-obras.pdf") {
		t.Errorf("norm pdf_url %v, want the official PDF of the ficha", norm.PDFURL)
	}
	if !norm.UnverifiedPublication {
		t.Error("the ficha gives no bulletin, so the norm must stay unverified (P-05, T4)")
	}
	if envelope.Meta.Source != "SRC-URB" {
		t.Errorf("meta source %q, want SRC-URB", envelope.Meta.Source)
	}
}

// TestUrbanShowTextModeNamesTheFichaData: the readable mode shows the
// service, the last-update day and the areas the §4 model has no column
// for, and never JSON garbage.
func TestUrbanShowTextModeNamesTheFichaData(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", urbanE2EServer(t).URL)
	stdout, stderr, code := runMain("urban", "show", "criterio-interpretacion-referente-areas-normativa-anterior")
	if code != 0 {
		t.Fatalf("urban show: exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"Secretaría General del Pleno", "Expediente URCI2024000001", "18 de febrero de 2025", "Urbanismo y vivienda"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the readable ficha does not name %q: %q", want, stdout[:min(400, len(stdout))])
		}
	}
	if strings.Contains(stdout, "schema_version") {
		t.Error("the readable output carries JSON garbage")
	}
}

// TestUrbanUsageErrors pins the usage failures of the row (§6.3, exit 2):
// the filters that cannot apply (no area pages, no dates in the listing),
// --offline without a persistent cache, --json with --jsonl, and an unknown
// --kind (T3).
func TestUrbanUsageErrors(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", urbanE2EServer(t).URL)
	for _, args := range [][]string{
		{"urban", "--area", "hacienda", "--json"},
		{"urban", "--year", "2025", "--json"},
		{"urban", "--since", "2026-01-01", "--json"},
		{"urban", "--until", "2026-01-01", "--json"},
		{"urban", "--offline", "--json"},
		{"urban", "--json", "--jsonl"},
		{"urban", "--kind", "reglamento", "--json"},
		{"urban", "show", "--json"},
		{"urban", "show", "--offline", "--json"},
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
	// The refusals must say why, never a silent no-op.
	stdout, _, _ := runMain("urban", "--area", "hacienda", "--json")
	if !strings.Contains(stdout, "area") {
		t.Errorf("--area refusal does not name the option: %s", stdout)
	}
	stdout, _, _ = runMain("urban", "--offline", "--json")
	if !strings.Contains(stdout, "caché persistente") {
		t.Errorf("--offline does not say it has no persistent cache: %s", stdout)
	}
}

// TestUrbanTextModeHasNoJSONGarbage: the readable listing answers with the
// header, the norms and the footer.
func TestUrbanTextModeHasNoJSONGarbage(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_NORMATIVA", urbanE2EServer(t).URL)
	stdout, stderr, code := runMain("urban")
	if code != 0 {
		t.Fatalf("urban: exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "Normativa urbanística") {
		t.Errorf("the readable output does not carry the header: %q", stdout[:min(200, len(stdout))])
	}
	if strings.Contains(stdout, "schema_version") {
		t.Error("the readable output carries JSON garbage")
	}
}

// TestUrbanHelpNamesTheBodies: the help of the row names the listing and
// the ficha, and exits 0.
func TestUrbanHelpNamesTheBodies(t *testing.T) {
	stdout, _, code := runMain("urbanismo", "--help")
	if code != 0 {
		t.Fatalf("urbanismo --help: exit code %d", code)
	}
	if !strings.Contains(stdout, "show") {
		t.Errorf("the help of the row does not name the ficha body: %s", stdout)
	}
	if !strings.Contains(stdout, "criterios de interpretación") {
		t.Errorf("the help of the row does not name the criterios: %s", stdout)
	}
}

// TestUrbanListTextCarriesTheAnnotation: the readable listing shows the
// plain-text annotation the contents page writes after each link —the BOP
// reference, the entry into force sentence, the URCI expediente—. The parser
// extracts it and the render must not drop it: it is the only official
// reference the listing gives (S3).
func TestUrbanListTextCarriesTheAnnotation(t *testing.T) {
	res := sampleUrbanResult()
	if len(res.Norms) == 0 {
		t.Fatal("the sample carries no norm")
	}
	if res.Notes == nil {
		res.Notes = map[string]string{}
	}
	res.Notes[res.Norms[0].ID] = "Expediente URCI2024000001."
	var buf bytes.Buffer
	if err := renderUrbanListText(&buf, res); err != nil {
		t.Fatalf("renderUrbanListText: %v", err)
	}
	if !strings.Contains(buf.String(), "Expediente URCI2024000001") {
		t.Errorf("the listing text drops the annotation of the page:\n%s", buf.String())
	}
}
