package depweb

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// The catalogue parse reads the committed captures of testdata/dep-catalogo
// (2026-12-15 and 2026-12-23) through the repo PDF engine: the same assertions must hold
// with pdftotext and with the Go reader a machine without it has.

const (
	aqCapture     = "../../../testdata/dep-catalogo/descripcion_actv._acuaticas.pdf"
	fisCapture    = "../../../testdata/dep-catalogo/descripcion_actividades_fisicas.pdf"
	prices1PDF    = "../../../testdata/dep-catalogo/calendario_precios_gradas_1.cuatrimestre_2026-2027.pdf"
	prices2PDF    = "../../../testdata/dep-catalogo/2o_cuatrimestre.calendario_precios_gradas_2026-2027.pdf"
	cataloguePage = "../../../testdata/dep-catalogo/actividades-deportivas-2026-12-23.html"
	aqText        = "../../../testdata/dep-catalogo/descripcion_actv._acuaticas.txt"
	fisText       = "../../../testdata/dep-catalogo/descripcion_actividades_fisicas.txt"
	prices1Text   = "../../../testdata/dep-catalogo/calendario_precios_gradas_1.cuatrimestre_2026-2027.txt"
	prices2Text   = "../../../testdata/dep-catalogo/2o_cuatrimestre.calendario_precios_gradas_2026-2027.txt"
)

// readCourseText reads one committed text capture: the text of the PDF
// extracted with pdftotext on the capture day, decoded to UTF-8 and
// scrubbed (phones and e-mails with the scan_pii tokens). The parser tests
// run on these so they are the same on every machine, with or without
// pdftotext.
func readCourseText(t *testing.T, file string) string {
	t.Helper()
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", file, err)
	}
	return string(body)
}

func extractCoursePDF(t *testing.T, file string) string {
	t.Helper()
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", file, err)
	}
	ex, err := pdftext.Extract(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("extract %s: %v", file, err)
	}
	if ex.Quality == pdftext.QualityNone {
		t.Fatalf("%s has no text layer", file)
	}
	return ex.Text
}

func activityByTitle(t *testing.T, list []CourseActivity, title string) CourseActivity {
	t.Helper()
	for _, a := range list {
		if a.Title == title {
			return a
		}
	}
	t.Fatalf("activity %q not in the catalogue", title)
	return CourseActivity{}
}

func TestParseAquaticDescriptionServesTheActivities(t *testing.T) {
	list, err := parseAquaticDescription(readCourseText(t, aqText))
	if err != nil {
		t.Fatalf("parseAquaticDescription: %v", err)
	}
	if len(list) < 9 {
		t.Fatalf("activities = %d, want the nine the description publishes", len(list))
	}
	cases := []struct {
		title   string
		min     int
		max     int // 0 means no maximum
		hasages bool
	}{
		{"Actividad acuática bebés", 12, 36, true},
		{"Natación preescolar", 36, 60, true},
		{"Natación infantil", 72, 108, true},
		{"Natación cadete", 120, 144, true},
		{"Natación juvenil", 156, 180, true},
		{"Natación adultos: inicio y perfeccionamiento", 192, 0, true},
		{"Aquagym", 192, 0, true},
		{"Natación mayores", 756, 0, true},
	}
	for _, c := range cases {
		a := activityByTitle(t, list, c.title)
		if a.MinMonths == nil || *a.MinMonths != c.min {
			t.Errorf("%s: MinMonths = %v, want %d (ages text %q)", c.title, a.MinMonths, c.min, a.AgesText)
		}
		if c.max == 0 {
			if a.MaxMonths != nil {
				t.Errorf("%s: MaxMonths = %v, want none", c.title, *a.MaxMonths)
			}
		} else if a.MaxMonths == nil || *a.MaxMonths != c.max {
			t.Errorf("%s: MaxMonths = %v, want %d", c.title, a.MaxMonths, c.max)
		}
		if a.AgesText == "" {
			t.Errorf("%s carries no ages text", c.title)
		}
		if a.Description == "" {
			t.Errorf("%s carries no description", c.title)
		}
	}
	emb := activityByTitle(t, list, "Natación embarazadas")
	if emb.MinMonths != nil || emb.MaxMonths != nil {
		t.Errorf("Natación embarazadas invents an age bound: %v %v", emb.MinMonths, emb.MaxMonths)
	}
	pre := activityByTitle(t, list, "Natación preescolar")
	if pre.Level != "preescolar" {
		t.Errorf("Natación preescolar level = %q, want preescolar", pre.Level)
	}
}

func TestParsePhysicalDescriptionServesTheActivities(t *testing.T) {
	list, err := parsePhysicalDescription(readCourseText(t, fisText))
	if err != nil {
		t.Fatalf("parsePhysicalDescription: %v", err)
	}
	if len(list) < 8 {
		t.Fatalf("activities = %d, want the eight the description publishes", len(list))
	}
	titles := map[string]bool{}
	for _, a := range list {
		titles[a.Title] = true
	}
	for _, want := range []string{"Ritmos Energy", "Pilates", "Yoga"} {
		if !titles[want] {
			t.Errorf("activity %q not parsed", want)
		}
	}
	ritmos := activityByTitle(t, list, "Ritmos Energy")
	if ritmos.MinMonths == nil || *ritmos.MinMonths != 192 {
		t.Errorf("Ritmos Energy MinMonths = %v, want 192 (the 16 the description's header names)", ritmos.MinMonths)
	}
	mayores := activityByTitle(t, list, "Mayores en activo")
	if mayores.MinMonths == nil || *mayores.MinMonths != 756 {
		t.Errorf("Mayores en activo MinMonths = %v, want 756 (the 63 the sentence names)", mayores.MinMonths)
	}
}

// TestParsePriceCalendarServesThePrices reads both calendars with the text
// pdftotext gives and with the engine of this machine: every price belongs to
// its own column. The text of the 2nd cuatrimestre interleaves the two
// columns, and a parser that follows the runs served the aquatic price
// (126.15) as the «seco» one of Tuesday and Thursday.
func TestParsePriceCalendarServesThePrices(t *testing.T) {
	const url = "https://www.alicante.es/sites/default/files/documentos/x.pdf"
	type row struct {
		sessions int
		price    float64
	}
	first := map[string]row{
		"acuatica|LUNES Y MIÉRCOLES": {23, 100.05},
		"acuatica|MARTES Y JUEVES":   {23, 100.05},
		"acuatica|VIERNES":           {12, 52.20},
		"acuatica|SÁBADO":            {12, 52.20},
		"seco|LUNES Y MIÉRCOLES":     {23, 54.05},
		"seco|MARTES Y JUEVES":       {23, 54.05},
		"seco|VIERNES":               {12, 28.20},
	}
	second := map[string]row{
		"acuatica|LUNES Y MIÉRCOLES": {29, 126.15},
		"acuatica|MARTES Y JUEVES":   {29, 126.15},
		"acuatica|VIERNES":           {12, 52.20},
		"acuatica|SÁBADO":            {12, 52.20},
		"seco|LUNES Y MIÉRCOLES":     {29, 68.15},
		"seco|MARTES Y JUEVES":       {29, 68.15},
		"seco|VIERNES":               {12, 28.20},
	}
	for _, c := range []struct {
		name string
		text string
		want map[string]row
	}{
		{"1º, pdftotext", readCourseText(t, prices1Text), first},
		{"1º, this engine", extractCoursePDF(t, prices1PDF), first},
		{"2º, pdftotext", readCourseText(t, prices2Text), second},
		{"2º, this engine", extractCoursePDF(t, prices2PDF), second},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, prices, _ := parsePriceCalendar(c.text, url)
			if len(prices) != len(c.want) {
				t.Fatalf("prices = %+v, want %d rows", prices, len(c.want))
			}
			for _, p := range prices {
				if got := (row{p.Sessions, p.PriceEur}); got != c.want[p.Kind+"|"+p.Days] {
					t.Errorf("%s %s = %+v, want %+v", p.Kind, p.Days, got, c.want[p.Kind+"|"+p.Days])
				}
				if p.SourceURL != url {
					t.Errorf("source = %q, want the calendar it was read from", p.SourceURL)
				}
			}
		})
	}
	season, _, adapted := parsePriceCalendar(readCourseText(t, prices1Text), url)
	if season != "2026/2027" {
		t.Errorf("season = %q, want 2026/2027", season)
	}
	if adapted == nil || !strings.Contains(adapted.Title, "adaptada") {
		t.Fatalf("adapted activity = %+v, want the one the footer names", adapted)
	}
	if strings.Contains(adapted.Description, "@") || strings.Contains(adapted.Description, "OCULTO") {
		t.Errorf("the adapted activity serves a mailbox: %q", adapted.Description)
	}
}

// TestParsePriceCalendarRefusesAHalfReadTable: a calendar that loses one
// price serves none, because the columns can no longer be told apart (P-04).
func TestParsePriceCalendarRefusesAHalfReadTable(t *testing.T) {
	text := strings.Replace(readCourseText(t, prices1Text), "28.20", "", 1)
	if _, prices, _ := parsePriceCalendar(text, "x"); len(prices) != 0 {
		t.Errorf("prices = %+v, want none from an incomplete table", prices)
	}
}

// TestParseCatalogueLinksFollowsThePage: the documents of the catalogue are
// the ones the page links, each once, with the cuatrimestre its link names.
func TestParseCatalogueLinksFollowsThePage(t *testing.T) {
	links := parseCatalogueLinks([]byte(readCourseText(t, cataloguePage)))
	want := []priceCalendarLink{
		{"https://www.alicante.es/sites/default/files/documentos/202405/calendario_precios_gradas_1.cuatrimestre_2026-2027.pdf", "1º cuatrimestre"},
		{"https://www.alicante.es/sites/default/files/documentos/202406/2o_cuatrimestre.calendario_precios_gradas_2026-2027.pdf", "2º cuatrimestre"},
	}
	if !slices.Equal(links.Prices, want) {
		t.Errorf("price calendars = %+v, want %+v", links.Prices, want)
	}
	if links.Aquatic != AqDescriptionURL || links.Physical != FisDescriptionURL {
		t.Errorf("descriptions = %q and %q", links.Aquatic, links.Physical)
	}
	moved := parseCatalogueLinks([]byte(`<a href="https://www.alicante.es/sites/default/files/documentos/202709/descripcion_actv._acuaticas_1.pdf">x</a>
<a href="https://otro.example/sites/default/files/documentos/calendario_precios.pdf">2º cuatrimestre</a>`))
	if !strings.HasSuffix(moved.Aquatic, "202709/descripcion_actv._acuaticas_1.pdf") {
		t.Errorf("aquatic = %q, want the link of the page", moved.Aquatic)
	}
	if len(moved.Prices) != 0 {
		t.Errorf("a calendar of another host was followed: %+v", moved.Prices)
	}
}

// catalogueServer serves the page and the catalogue PDFs, with status
// replacing the answer of the paths it names, and counts the requests.
func catalogueServer(t *testing.T, status map[string]int) (*Client, *[]string) {
	t.Helper()
	var hits []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits = append(hits, path.Base(r.URL.Path))
		if code, ok := status[path.Base(r.URL.Path)]; ok {
			w.WriteHeader(code)
			return
		}
		file := path.Join("../../../testdata/dep-catalogo", path.Base(r.URL.Path))
		if r.URL.Path == ActivitiesPath {
			file = cataloguePage
		}
		body, err := os.ReadFile(file)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return NewWithClient(srv.URL, httpx.New(httpx.Options{
		TestMode: true, Version: "test", Cache: httpx.NewCache(nil),
		Sleep: func(context.Context, time.Duration) error { return nil },
	})), &hits
}

// TestCatalogueSurvivesALostCalendar: the 404 of a price calendar took the
// whole catalogue down (2026-12-23). The activities and the other calendar
// are served, and the lost one is reported.
func TestCatalogueSurvivesALostCalendar(t *testing.T) {
	c, _ := catalogueServer(t, map[string]int{path.Base(prices1PDF): http.StatusNotFound})
	cat, err := c.FetchCoursesCatalog(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchCoursesCatalog: %v", err)
	}
	if len(cat.Activities) == 0 {
		t.Error("the activities were lost with the calendar")
	}
	if len(cat.Prices) != 7 || cat.Prices[0].Period != "2º cuatrimestre" {
		t.Errorf("prices = %+v, want the seven of the 2nd cuatrimestre", cat.Prices)
	}
	if len(cat.PricesMissing) != 1 || !strings.HasSuffix(cat.PricesMissing[0], path.Base(prices1PDF)) {
		t.Errorf("missing = %v, want the lost calendar", cat.PricesMissing)
	}
}

// TestCatalogueStopsAtABlockedCalendar: a portal that blocks is not asked for
// the next calendar, and the block keeps its own error.
func TestCatalogueStopsAtABlockedCalendar(t *testing.T) {
	c, hits := catalogueServer(t, map[string]int{path.Base(prices1PDF): http.StatusForbidden})
	_, err := c.FetchCoursesCatalog(context.Background(), Query{})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeBlocked {
		t.Fatalf("error = %v, want blocked", err)
	}
	if slices.Contains(*hits, path.Base(prices2PDF)) {
		t.Errorf("requests = %v: the second calendar was requested after a block", *hits)
	}
}

// TestCatalogueOfflineServesTheCachedCalendar: the calendar that was lost
// online is not in the cache either; the other one is still served.
func TestCatalogueOfflineServesTheCachedCalendar(t *testing.T) {
	c, _ := catalogueServer(t, map[string]int{path.Base(prices1PDF): http.StatusNotFound})
	if _, err := c.FetchCoursesCatalog(context.Background(), Query{}); err != nil {
		t.Fatalf("online: %v", err)
	}
	cat, err := c.FetchCoursesCatalog(context.Background(), Query{Offline: true})
	if err != nil {
		t.Fatalf("offline: %v", err)
	}
	if len(cat.Prices) != 7 || len(cat.PricesMissing) != 1 {
		t.Errorf("prices %d, missing %v, want the cached calendar and the lost one named", len(cat.Prices), cat.PricesMissing)
	}
}

// TestParsePriceCalendarRefusesSwappedColumns: prices whose columns came in
// the other order are not served.
func TestParsePriceCalendarRefusesSwappedColumns(t *testing.T) {
	text := strings.NewReplacer("100.05", "54.05", "54.05", "100.05").Replace(readCourseText(t, prices1Text))
	if _, prices, _ := parsePriceCalendar(text, "x"); len(prices) != 0 {
		t.Errorf("prices = %+v, want none", prices)
	}
}

// TestCatalogueWaitsTheCrawlDelay: five documents, four waits (P-06).
func TestCatalogueWaitsTheCrawlDelay(t *testing.T) {
	c, hits := catalogueServer(t, nil)
	waits := 0
	c.WithSleep(func(time.Duration) { waits++ })
	if _, err := c.FetchCoursesCatalog(context.Background(), Query{}); err != nil {
		t.Fatalf("FetchCoursesCatalog: %v", err)
	}
	if len(*hits) != 5 || waits != 4 {
		t.Errorf("requests %v with %d waits, want 5 and 4", *hits, waits)
	}
}

// TestCoursePDFsExtractOrDegrade pins the pipeline on the committed PDFs:
// every engine of internal/pdftext either yields the layout the parser
// reads or is reported as a layout it cannot read, never a description
// served to the wrong activity.
func TestCoursePDFsExtractOrDegrade(t *testing.T) {
	for _, c := range []struct {
		file  string
		parse func(string) ([]CourseActivity, error)
	}{
		{aqCapture, parseAquaticDescription},
		{fisCapture, parsePhysicalDescription},
	} {
		text := extractCoursePDF(t, c.file)
		list, err := c.parse(text)
		if err == nil {
			// A parsed list must carry the same facts the text capture
			// tests pin: a silence-only assertion would pass a misattributed
			// age on an engine whose layout differs.
			if c.file == aqCapture {
				pre := activityByTitle(t, list, "Natación preescolar")
				if pre.MinMonths == nil || *pre.MinMonths != 36 || pre.MaxMonths == nil || *pre.MaxMonths != 60 {
					t.Errorf("%s: preescolar ages %v..%v, want 36..60", c.file, pre.MinMonths, pre.MaxMonths)
				}
			} else {
				ritmos := activityByTitle(t, list, "Ritmos Energy")
				if ritmos.MinMonths == nil || *ritmos.MinMonths != 192 {
					t.Errorf("%s: Ritmos Energy min %v, want 192", c.file, ritmos.MinMonths)
				}
				mayores := activityByTitle(t, list, "Mayores en activo")
				if mayores.MinMonths == nil || *mayores.MinMonths != 756 {
					t.Errorf("%s: Mayores en activo min %v, want 756", c.file, mayores.MinMonths)
				}
			}
			continue
		}
		if !errors.Is(err, errCourseLayout) {
			t.Errorf("%s: %v, want the layout sentinel or a parsed list", c.file, err)
		}
	}
}
