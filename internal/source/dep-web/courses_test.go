package depweb

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// The catalogue parse reads the three committed captures of testdata/dep-catalogo
// (2026-12-15) through the repo PDF engine: the same assertions must hold
// with pdftotext and with the Go reader a machine without it has.

const (
	aqCapture     = "../../../testdata/dep-catalogo/descripcion_actv._acuaticas.pdf"
	fisCapture    = "../../../testdata/dep-catalogo/descripcion_actividades_fisicas.pdf"
	pricesCapture = "../../../testdata/dep-catalogo/_calendario_precios_gradas_2026-2027.pdf"
	aqText        = "../../../testdata/dep-catalogo/descripcion_actv._acuaticas.txt"
	fisText       = "../../../testdata/dep-catalogo/descripcion_actividades_fisicas.txt"
	pricesText    = "../../../testdata/dep-catalogo/_calendario_precios_gradas_2026-2027.txt"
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

func TestParsePriceCalendarServesThePrices(t *testing.T) {
	season, prices, adapted := parsePriceCalendar(readCourseText(t, pricesText))
	if season != "2026/2027" {
		t.Errorf("season = %q, want 2026/2027", season)
	}
	if len(prices) != 7 {
		t.Fatalf("prices = %d, want the 4 aquatic and 3 seco rows", len(prices))
	}
	want := map[string]float64{
		"acuatica|LUNES Y MIÉRCOLES": 100.05,
		"acuatica|MARTES Y JUEVES":   100.05,
		"acuatica|VIERNES":           52.20,
		"acuatica|SÁBADO":            52.20,
		"seco|LUNES Y MIÉRCOLES":     54.05,
		"seco|MARTES Y JUEVES":       54.05,
		"seco|VIERNES":               28.20,
	}
	for _, p := range prices {
		key := p.Kind + "|" + p.Days
		if w, ok := want[key]; !ok || w != p.PriceEur {
			t.Errorf("price %s = %v, want %v", key, p.PriceEur, w)
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Errorf("missing price rows: %v", want)
	}
	for _, p := range prices {
		if p.Sessions == 0 {
			t.Errorf("price %s/%s has no sessions", p.Kind, p.Days)
		}
	}
	if adapted == nil || !strings.Contains(adapted.Title, "adaptada") {
		t.Errorf("adapted activity = %+v, want the one the footer names", adapted)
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
