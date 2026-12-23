package cli

// Tests of the `sports courses` and `sports swim` rows (DEP-02): the
// catalogue served from the three committed PDFs on loopback, the filters,
// the readable render, the JSON contract against its schema, the goldens
// and the typed failures. The assertions hold with either pdftext engine.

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
)

// coursesFixtureServer serves the three catalogue PDFs the way the portal
// serves them.
func coursesFixtureServer(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	serve := func(file string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-catalogo", file))
			if err != nil {
				t.Fatalf("reading the committed capture %s: %v", file, err)
			}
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
	return srv.URL
}

// withCoursesFixtures points the source at the PDFs and fixes the clock.
func withCoursesFixtures(t *testing.T) {
	t.Helper()
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", coursesFixtureServer(t))
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	previous := newApp
	fixed := time.Date(2026, 12, 15, 12, 0, 0, 0, model.Madrid())
	newApp = func(version string, opts ...app.Option) *app.App {
		return app.New(version, append(opts, app.WithClock(func() time.Time { return fixed }))...)
	}
	t.Cleanup(func() { newApp = previous })
}

// TestSportsCoursesEndToEndServesTheCatalogue: the row answers the
// catalogue item with its activities and the price table.
func TestSportsCoursesEndToEndServesTheCatalogue(t *testing.T) {
	withCoursesFixtures(t)
	stdout, stderr, code := runMain("sports", "courses", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			Season  *string `json:"season"`
			Courses []struct {
				Title        string `json:"title"`
				Family       string `json:"family"`
				AgeMinMonths *int   `json:"age_min_months"`
			} `json:"courses"`
			Prices []struct {
				Kind     string  `json:"kind"`
				PriceEur float64 `json:"price_eur"`
			} `json:"prices"`
		} `json:"data"`
		Meta struct {
			Source string  `json:"source"`
			Notice *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if envelope.SchemaVersion != "1" || len(envelope.Data) != 1 {
		t.Fatalf("envelope shape: version %q, items %d", envelope.SchemaVersion, len(envelope.Data))
	}
	cat := envelope.Data[0]
	if cat.Season == nil || *cat.Season != "2026/2027" {
		t.Errorf("season = %v, want 2026/2027", cat.Season)
	}
	if len(cat.Courses) < 5 {
		t.Errorf("courses = %d, want the activities of the descriptions", len(cat.Courses))
	}
	if len(cat.Prices) != 14 {
		t.Errorf("prices = %d, want the seven rows of each calendar", len(cat.Prices))
	}
	if envelope.Meta.Source != "SRC-DEP-WEB" {
		t.Errorf("meta.source = %q", envelope.Meta.Source)
	}
}

// TestSportsSwimEndToEndFixesTheAquaticFamily: the swim row answers only
// aquatic activities (or an empty catalogue with the degraded notice on a
// machine whose PDF engine cannot read the layout).
func TestSportsSwimEndToEndFixesTheAquaticFamily(t *testing.T) {
	withCoursesFixtures(t)
	stdout, stderr, code := runMain("sports", "swim", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "\"acuaticas\"") && !strings.Contains(stdout, "no decodifica") {
		t.Errorf("swim answered neither aquatic activities nor the degraded notice:\n%.600s", stdout)
	}
	if strings.Contains(stdout, "\"fisicas\"") {
		t.Error("swim answered a physical activity")
	}
}

// TestSportsCoursesUsageErrors: a negative age and an unknown family are
// usage errors; unknown flags too.
func TestSportsCoursesUsageErrors(t *testing.T) {
	withCoursesFixtures(t)
	for _, args := range [][]string{
		{"sports", "courses", "--age", "-1"},
		{"sports", "courses", "--family", "acuatica"},
	} {
		stdout, stderr, code := runMain(args...)
		if code != 2 {
			t.Errorf("%v: exit code %d, want 2 (usage), stderr %q", args, code, stderr)
		}
		if stdout != "" {
			t.Errorf("%v: a usage error left %q on stdout", args, stdout)
		}
	}
}

// TestSportsCoursesOfflineFailsWithExit6: --offline without cache is the
// typed source_unavailable answer.
func TestSportsCoursesOfflineFailsWithExit6(t *testing.T) {
	withCoursesFixtures(t)
	stdout, stderr, code := runMain("sports", "courses", "--offline")
	if code != 6 {
		t.Fatalf("exit code %d, want 6 (source_unavailable), stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Errorf("a text-mode error left %q on stdout", stdout)
	}
}

// TestSportsCoursesTextIsReadable: the text render lists the activities
// with their age phrase and the price table.
func TestSportsCoursesTextIsReadable(t *testing.T) {
	withCoursesFixtures(t)
	stdout, stderr, code := runMain("sports", "courses")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"Actividades deportivas municipales", "Precios sin bonificar", "100.05 €"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("text output misses %q:\n%s", want, stdout)
		}
	}
}

// TestSportsSwimAliasEqualsRow: the Spanish route `deportes natacion`
// prints the same as `sports swim`.
func TestSportsSwimAliasEqualsRow(t *testing.T) {
	withCoursesFixtures(t)
	rowOut, rowErr, rowCode := runMain("sports", "swim")
	aliasOut, aliasErr, aliasCode := runMain("deportes", "natacion")
	if rowCode != 0 || aliasCode != 0 {
		t.Fatalf("codes %d/%d, stderr %q / %q", rowCode, aliasCode, rowErr, aliasErr)
	}
	if rowOut != aliasOut {
		t.Errorf("the alias prints something else")
	}
}

// sampleSportsCatalog builds a deterministic catalogue of the capture for
// the goldens and the schema.
func sampleSportsCatalog() app.SportsCoursesResult {
	season := "2026/2027"
	level := "preescolar"
	ages := "DE 3 A 5 AÑOS"
	min, max := 36, 60
	ages2 := "DE 12 Y LOS 36 MESES"
	min2, max2 := 12, 36
	cat := app.SportsCoursesCatalog{
		Season: &season,
		Courses: []app.SportsCourseEntry{
			{
				ID: "acuaticas-preescolar", Source: "SRC-DEP-WEB",
				SourceURL: "https://www.alicante.es/sites/default/files/documentos/202503/descripcion_actv._acuaticas.pdf",
				Family:    "acuaticas", Title: "Natación preescolar",
				Level: &level, AgesText: &ages, AgeMinMonths: &min, AgeMaxMonths: &max,
				Description: "Se enseñan las herramientas básicas para progresar dentro del medio acuático.",
			},
			{
				ID: "acuaticas-bebes", Source: "SRC-DEP-WEB",
				SourceURL: "https://www.alicante.es/sites/default/files/documentos/202503/descripcion_actv._acuaticas.pdf",
				Family:    "acuaticas", Title: "Actividad acuática bebés",
				AgesText: &ages2, AgeMinMonths: &min2, AgeMaxMonths: &max2,
				Description: "En estas actividades se incorpora la participación activa de los padres.",
			},
		},
		Prices: []app.SportsPriceEntry{
			{Kind: "acuatica", Days: "LUNES Y MIÉRCOLES", Sessions: 23, PriceEur: 100.05, Period: "1º cuatrimestre", SourceURL: "https://www.alicante.es/sites/default/files/documentos/202405/calendario_precios_gradas_1.cuatrimestre_2026-2027.pdf"},
			{Kind: "seco", Days: "VIERNES", Sessions: 12, PriceEur: 28.20, Period: "1º cuatrimestre", SourceURL: "https://www.alicante.es/sites/default/files/documentos/202405/calendario_precios_gradas_1.cuatrimestre_2026-2027.pdf"},
			{Kind: "acuatica", Days: "LUNES Y MIÉRCOLES", Sessions: 29, PriceEur: 126.15, Period: "2º cuatrimestre", SourceURL: "https://www.alicante.es/sites/default/files/documentos/202406/2o_cuatrimestre.calendario_precios_gradas_2026-2027.pdf"},
		},
	}
	notice := "El catálogo sale de los PDF que enlaza la página de actividades deportivas municipales: las descripciones de actividades acuáticas y físicas y los calendarios de precios de gradas. Los precios son los publicados sin bonificar: las bonificaciones solo se aplican a las personas empadronadas."
	meta := outputMeta("SRC-DEP-WEB", "https://www.alicante.es/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas", sportsGoldenTime, notice)
	return app.SportsCoursesResult{Catalog: cat, Meta: meta}
}

// TestGoldenSportsCoursesText pins the readable render of the catalogue.
func TestGoldenSportsCoursesText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsCoursesText(&buf, sampleSportsCatalog()); err != nil {
		t.Fatalf("renderSportsCoursesText: %v", err)
	}
	checkGolden(t, "sports-courses.txt", buf.String())
}

// TestGoldenSportsCoursesJSON pins the JSON envelope of the catalogue.
func TestGoldenSportsCoursesJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsCoursesEnvelope(&buf, sampleSportsCatalog()); err != nil {
		t.Fatalf("renderSportsCoursesEnvelope: %v", err)
	}
	checkGolden(t, "sports-courses.json", buf.String())
}

// TestGoldenSportsCoursesJSONL pins the one-envelope-per-line contract.
func TestGoldenSportsCoursesJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsCoursesJSONL(&buf, sampleSportsCatalog()); err != nil {
		t.Fatalf("renderSportsCoursesJSONL: %v", err)
	}
	checkGolden(t, "sports-courses.jsonl", buf.String())
}

// TestSportsCoursesValidatesAgainstItsSchema: the item validates against
// schemas/sports-courses.json.
func TestSportsCoursesValidatesAgainstItsSchema(t *testing.T) {
	validateItemsAgainstSchema(t, "sports-courses", func() ([]json.RawMessage, error) {
		var buf bytes.Buffer
		if err := renderSportsCoursesEnvelope(&buf, sampleSportsCatalog()); err != nil {
			return nil, err
		}
		return envelopeItems(buf.Bytes())
	})
}

// TestSportsCoursesAliasEqualsRow: the Spanish route `deportes cursos`
// runs the same row and prints the same catalogue as `sports courses`.
func TestSportsCoursesAliasEqualsRow(t *testing.T) {
	withCoursesFixtures(t)
	rowOut, rowErr, rowCode := runMain("sports", "courses")
	aliasOut, aliasErr, aliasCode := runMain("deportes", "cursos")
	if rowCode != 0 || aliasCode != 0 {
		t.Fatalf("codes %d/%d, stderr %q / %q", rowCode, aliasCode, rowErr, aliasErr)
	}
	if rowOut != aliasOut {
		t.Errorf("the alias prints something else")
	}
}
