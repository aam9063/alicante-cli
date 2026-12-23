package app

// Tests of the `sports courses` and `sports swim` use cases (DEP-02) over
// the three committed catalogue PDFs served on loopback. The assertions
// hold with either pdftext engine: the physical description reads the same
// on both, and the aquatic one either parses or is reported as a layout the
// engine cannot read (dropped with a notice, never misattributed).

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// coursesTestApp serves the three catalogue PDFs the way the portal does.
func coursesTestApp(t *testing.T) *App {
	t.Helper()
	return coursesTestAppWithout(t, "")
}

// coursesTestAppWithout is the same portal answering 404 for one file.
func coursesTestAppWithout(t *testing.T, lost string) *App {
	t.Helper()
	mux := http.NewServeMux()
	serve := func(file string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			if file == lost {
				w.WriteHeader(http.StatusNotFound)
				return
			}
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
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", srv.URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return New("test")
}

// TestSportsCoursesNamesTheCuatrimestreOfALoneCalendar: with one calendar
// lost, the notice says which cuatrimestre the served prices belong to and
// which document is missing.
func TestSportsCoursesNamesTheCuatrimestreOfALoneCalendar(t *testing.T) {
	const lost = "calendario_precios_gradas_1.cuatrimestre_2026-2027.pdf"
	res, err := coursesTestAppWithout(t, lost).SportsCourses(context.Background(), SportsCoursesQuery{})
	if err != nil {
		t.Fatalf("SportsCourses: %v", err)
	}
	notice := *res.Meta.Notice
	if len(res.Catalog.Prices) != 7 || !strings.Contains(notice, "2º cuatrimestre (https://") {
		t.Errorf("prices %d, notice %q: the cuatrimestre served is not named", len(res.Catalog.Prices), notice)
	}
	if !res.Incomplete || !strings.Contains(notice, "Faltan precios") || !strings.Contains(notice, lost) {
		t.Errorf("incomplete %v, notice %q: the lost calendar is not named", res.Incomplete, notice)
	}
}

func courseTitles(res SportsCoursesResult) map[string]bool {
	out := map[string]bool{}
	for _, c := range res.Catalog.Courses {
		out[c.Title] = true
	}
	return out
}

// TestSportsCoursesServesTheCatalogue: the physical activities and the
// prices, with the aquatic ones when the engine can read their layout.
func TestSportsCoursesServesTheCatalogue(t *testing.T) {
	a := coursesTestApp(t)
	res, err := a.SportsCourses(context.Background(), SportsCoursesQuery{})
	if err != nil {
		t.Fatalf("SportsCourses: %v", err)
	}
	titles := courseTitles(res)
	for _, want := range []string{"Ritmos Energy", "Pilates", "Yoga"} {
		if !titles[want] {
			t.Errorf("activity %q is not in the catalogue", want)
		}
	}
	if len(res.Catalog.Prices) != 14 {
		t.Errorf("prices = %d, want the seven rows of each calendar", len(res.Catalog.Prices))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "1º cuatrimestre (https://") || !strings.Contains(*res.Meta.Notice, "2º cuatrimestre (https://") {
		t.Errorf("meta.notice = %v, want the calendar of each price", res.Meta.Notice)
	}
	if res.Catalog.Season == nil || *res.Catalog.Season != "2026/2027" {
		t.Errorf("season = %v, want 2026/2027", res.Catalog.Season)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "sin bonificar") {
		t.Errorf("meta.notice = %v, want the price note", res.Meta.Notice)
	}
	// Aquatic: parsed with pdftotext, degraded (notice + link) with the Go
	// reader; never a description served to the wrong activity.
	hasAquatic := titles["Natación preescolar"]
	degraded := res.Meta.Notice != nil && strings.Contains(*res.Meta.Notice, "no decodifica")
	if hasAquatic == degraded {
		t.Errorf("aquatic=%v degraded=%v: exactly one must hold", hasAquatic, degraded)
	}
}

// TestSportsCoursesAgeFilter: --age 4 (48 months) answers the preescolar
// level the description publishes (3 to 5 years) and nothing above it.
func TestSportsCoursesAgeFilter(t *testing.T) {
	a := coursesTestApp(t)
	res, err := a.SportsCourses(context.Background(), SportsCoursesQuery{Age: 4})
	if err != nil {
		t.Fatalf("SportsCourses(age 4): %v", err)
	}
	for _, c := range res.Catalog.Courses {
		if c.AgeMinMonths == nil {
			t.Errorf("%s answered --age without a published range", c.Title)
			continue
		}
		if 48 < *c.AgeMinMonths || (c.AgeMaxMonths != nil && 48 > *c.AgeMaxMonths) {
			t.Errorf("%s (min %d, max %v) answered --age 4", c.Title, *c.AgeMinMonths, c.AgeMaxMonths)
		}
	}
}

// TestSportsCoursesUsageErrors: a negative age or an unknown family is a
// usage error; --facility answers empty with the notice that the source
// attributes no facility per activity.
func TestSportsCoursesUsageErrors(t *testing.T) {
	a := coursesTestApp(t)
	for _, q := range []SportsCoursesQuery{{Age: -1}, {Family: "acuatica"}} {
		if _, err := a.SportsCourses(context.Background(), q); err == nil {
			t.Errorf("%+v answered success, want a usage error", q)
		} else {
			var e *errs.Error
			if !errors.As(err, &e) || e.Type != errs.TypeUsage {
				t.Errorf("%+v: %v, want a usage error", q, err)
			}
		}
	}
	res, err := a.SportsCourses(context.Background(), SportsCoursesQuery{Facility: "Monte Tossal"})
	if err != nil {
		t.Fatalf("SportsCourses(facility): %v", err)
	}
	if len(res.Catalog.Courses) != 0 {
		t.Errorf("--facility answered %d courses, want none (the source attributes no facility)", len(res.Catalog.Courses))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "no atribuye instalación") {
		t.Errorf("meta.notice = %v, want the facility note", res.Meta.Notice)
	}
}

// TestSportsSwimFixesTheAquaticFamily: the swim shortcut answers only
// aquatic activities and never a physical one.
func TestSportsSwimFixesTheAquaticFamily(t *testing.T) {
	a := coursesTestApp(t)
	res, err := a.SportsSwim(context.Background(), SportsCoursesQuery{})
	if err != nil {
		t.Fatalf("SportsSwim: %v", err)
	}
	for _, c := range res.Catalog.Courses {
		if c.Family != "acuaticas" {
			t.Errorf("swim answered %q of family %q", c.Title, c.Family)
		}
	}
}
