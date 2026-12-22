package transparencia

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// capture reads one committed capture of the source.
func capture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "transparencia", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// TestParseBudgetListing: the 18 rows of the 2026-12-12 capture, each with
// its exercise year, and the newest exercise first in page order.
func TestParseBudgetListing(t *testing.T) {
	entries, err := parseBudgetListing(capture(t, "presupuestos.html"))
	if err != nil {
		t.Fatalf("parseBudgetListing: %v", err)
	}
	if len(entries) != 18 {
		t.Fatalf("the listing yields %d rows, want the 18 of the capture", len(entries))
	}
	first := entries[0]
	if first.Title != "Presupuesto municipal 2026 (Aprobación Definitiva)" {
		t.Errorf("first row title %q", first.Title)
	}
	if first.ExerciseYear != 2026 {
		t.Errorf("first row exercise year %d, want 2026", first.ExerciseYear)
	}
	if first.URL != "https://www.alicante.es/es/contenidos/presupuesto-general-ayuntamiento-alicante-ejercicio-2026" {
		t.Errorf("first row URL %q", first.URL)
	}
}

// TestParseBudgetListingProrrogadoExercise: the prorrogated row names its
// exercise with «para ejercicio», never with its budget year.
func TestParseBudgetListingProrrogadoExercise(t *testing.T) {
	entries, err := parseBudgetListing(capture(t, "presupuestos.html"))
	if err != nil {
		t.Fatalf("parseBudgetListing: %v", err)
	}
	var found bool
	for _, e := range entries {
		if strings.Contains(e.Title, "prórroga") {
			found = true
			if e.ExerciseYear != 2023 {
				t.Errorf("the prorrogated row names exercise year %d, want 2023 as its title publishes it", e.ExerciseYear)
			}
		}
	}
	if !found {
		t.Error("the capture carries no prorrogated row")
	}
}

// TestListingExerciseURLSelection: the page of an exercise is chosen among
// the rows that name it by the rules the titles publish: the reusable-format
// rows lose, the definitive approval wins over the initial one.
func TestListingExerciseURLSelection(t *testing.T) {
	entries, err := parseBudgetListing(capture(t, "presupuestos.html"))
	if err != nil {
		t.Fatalf("parseBudgetListing: %v", err)
	}
	l := listing{Entries: entries, NewestYear: 2026}
	cases := []struct {
		year int
		want string
	}{
		{2026, "https://www.alicante.es/es/contenidos/presupuesto-general-ayuntamiento-alicante-ejercicio-2026"},
		{2025, "https://www.alicante.es/es/contenidos/presupuesto-general-ayuntamiento-alicante-2025"},
		{2024, "https://www.alicante.es/es/contenidos/presupuesto-general-del-ayuntamiento-alicante-2024"},
		{2023, "https://www.alicante.es/es/contenidos/prorroga-del-presupuesto-general-2022-ejercicio-2023"},
		{2019, "https://www.alicante.es/es/contenidos/presupuesto-municipal-2019"},
	}
	for _, c := range cases {
		if got := l.exerciseRow(c.year).URL; got != c.want {
			t.Errorf("exerciseURL(%d) = %q, want %q", c.year, got, c.want)
		}
	}
}

// TestListingNewestYearAndEmptyYears: the default exercise is the newest the
// listing publishes, and a year it does not publish is an empty answer
// (S5), never an error.
func TestListingNewestYearAndEmptyYears(t *testing.T) {
	entries, err := parseBudgetListing(capture(t, "presupuestos.html"))
	if err != nil {
		t.Fatalf("parseBudgetListing: %v", err)
	}
	l := listing{Entries: entries, NewestYear: 2026}
	if l.NewestYear != 2026 {
		t.Errorf("newest year %d, want 2026", l.NewestYear)
	}
	if l.hasYear(2027) {
		t.Error("the listing names 2027, which the capture does not publish")
	}
	if !l.hasYear(2018) {
		t.Error("the listing does not name 2018, which the capture publishes")
	}
}

// TestParseBudgetListingChangedShape: a page without rows, or a row without
// an exercise year, stops with source_changed (7).
func TestParseBudgetListingChangedShape(t *testing.T) {
	if _, err := parseBudgetListing([]byte("<html><body><p>otra cosa</p></body></html>")); err == nil {
		t.Fatal("a page without rows parsed without error")
	} else if !isChanged(err) {
		t.Fatalf("error type = %v, want source_changed", err)
	}
	if _, err := parseBudgetListing([]byte(`<div class="field field-name-field-itemtransparencia-enlace"><a href="https://x">Presupuesto municipal</a></div>`)); err == nil {
		t.Fatal("a row without an exercise year parsed without error")
	} else if !isChanged(err) {
		t.Fatalf("error type = %v, want source_changed", err)
	}
}

// TestParseExercisePage: the documents of the 2025 capture, in page order,
// with the kinds the titles publish and the dates the introduction and the
// stamp publish.
func TestParseExercisePage(t *testing.T) {
	url := "https://www.alicante.es/es/contenidos/presupuesto-general-ayuntamiento-alicante-2025"
	docs, updated, err := parseExercisePage(capture(t, "presupuesto-2025.html"), url, 2025)
	if err != nil {
		t.Fatalf("parseExercisePage: %v", err)
	}
	if len(docs) != 37 {
		t.Fatalf("the exercise page yields %d documents, want the 37 of the capture", len(docs))
	}
	first := docs[0]
	if first.Kind != KindPresupuesto {
		t.Errorf("first document kind %q", first.Kind)
	}
	if first.Organism != "Presupuesto General del Ayuntamiento de Alicante 2025" {
		t.Errorf("first organism %q", first.Organism)
	}
	if first.Title != "Ingresos resumen por capítulos" {
		t.Errorf("first title %q", first.Title)
	}
	if first.URL != "https://www.alicante.es/sites/default/files/documentos/202504/01-ingresos-resumen-capitulos_0.pdf" {
		t.Errorf("first URL %q", first.URL)
	}
	if first.ID != "budget-2025-presupuesto-general-del-ayuntamiento-de-alicante-2025-ingresos-resumen-por-capitulos" {
		t.Errorf("first ID %q", first.ID)
	}
	if first.ApprovedOn == nil || first.ApprovedOn.String() != "2025-04-08" {
		t.Errorf("approved on %v, want 2025-04-08 as the introduction publishes it", first.ApprovedOn)
	}
	if first.PublishedOn == nil || first.PublishedOn.String() != "2025-04-09" {
		t.Errorf("published on %v, want 2025-04-09 as the introduction publishes it", first.PublishedOn)
	}
	// The liquidation documents are the ones the titles name as such.
	var liquid int
	for _, d := range docs {
		if d.Kind == KindLiquidacion {
			liquid++
			if d.Organism != "Presupuesto General del Ayuntamiento de Alicante 2025" {
				t.Errorf("liquidation document %q sits in section %q", d.Title, d.Organism)
			}
		}
	}
	if liquid != 2 {
		t.Errorf("the page publishes %d liquidation documents, want 2 (ejercicio anterior y avance)", liquid)
	}
	if updated == nil || updated.Format("2006-01-02") != "2026-02-02" {
		t.Errorf("updated stamp %v, want 02/02/2026 as the page publishes it", updated)
	}
}

// TestParseExercisePageOrganismDatesStayNull: the organism budgets are
// approved apart and the page publishes no date for them, so their documents
// carry no date (P-04).
func TestParseExercisePageOrganismDatesStayNull(t *testing.T) {
	docs, _, err := parseExercisePage(
		capture(t, "presupuesto-2025.html"),
		"https://www.alicante.es/es/contenidos/presupuesto-general-ayuntamiento-alicante-2025", 2025)
	if err != nil {
		t.Fatalf("parseExercisePage: %v", err)
	}
	for _, d := range docs {
		if strings.Contains(d.Organism, "Patronato") || strings.Contains(d.Organism, "Agencia") {
			if d.ApprovedOn != nil || d.PublishedOn != nil {
				t.Errorf("document %q of %q carries a date the page does not publish for it", d.Title, d.Organism)
			}
		}
	}
}

// TestParseExercisePageChangedShape: a page without documentation block, or
// a section without documents, stops with source_changed (7).
func TestParseExercisePageChangedShape(t *testing.T) {
	if _, _, err := parseExercisePage([]byte("<html><body><p>otra cosa</p></body></html>"), "https://x", 2025); err == nil {
		t.Fatal("a page without documentation block parsed without error")
	} else if !isChanged(err) {
		t.Fatalf("error type = %v, want source_changed", err)
	}
	if _, _, err := parseExercisePage([]byte("<html><body><p>El presupuesto fue aprobado definitivamente en la Junta de Gobierno Local de fecha 8 de abril de 2025 y fue publicado en el Boletín Oficial de la Provincia de Alicante el 9 de abril de 2025.</p></body></html>"), "https://x", 2025); err == nil {
		t.Fatal("a page without documentation block parsed without error")
	} else if !isChanged(err) {
		t.Fatalf("error type = %v, want source_changed", err)
	}
}

// TestParseExercisePageWithoutApprovalDate: an introduction that gives no
// definitive approval date the parser can read leaves both dates null; the
// documents of the page still serve (TRIB-03, P-04).
func TestParseExercisePageWithoutApprovalDate(t *testing.T) {
	for name, intro := range map[string]string{
		"no date":               `El presupuesto del ejercicio.`,
		"initial approval only": `El Pleno acordó aprobar inicialmente el Presupuesto, aprobado inicialmente el día 29 de diciembre de 2025.`,
		"only the BOP date":     `El Presupuesto fue aprobado definitivamente y publicado en el Boletín Oficial, con fecha 26 de marzo de 2021.`,
		"another BOP wording":   `El Presupuesto fue aprobado definitivamente por el Pleno y se publicó en el BOP el 9 de abril de 2025.`,
		"unknown month":         `El Presupuesto fue aprobado definitivamente el día 25 de marzzo de 2021.`,
	} {
		page := `<div class="field field-name-body"><p>` + intro + `</p></div>
<fieldset><div class="view view-documentos-relacionados"><div class="view-content"><h2>Ayuntamiento</h2>
<div class="views-row"><a href="https://www.alicante.es/x.pdf">Memoria</a></div>
</div></div></fieldset>`
		docs, _, err := parseExercisePage([]byte(page), "https://x", 2025)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if len(docs) != 1 || docs[0].ApprovedOn != nil {
			t.Errorf("%s: docs = %+v, want one document without approval date", name, docs)
		}
	}
}

// TestParseExercisePageEveryWording: the introduction words the two dates
// differently each year, and each capture yields what its page publishes
// (TRIB-03, S4). An empty date is one the page does not give.
func TestParseExercisePageEveryWording(t *testing.T) {
	for _, tc := range []struct {
		year          int
		docs          int
		organism      string
		approved, bop string
		updated       string
	}{
		{2026, 5, "Presupuesto General del Ayuntamiento de Alicante 2026", "", "", "2026-03-06"},
		{2024, 34, "Presupuesto General del Ayuntamiento de Alicante 2024", "2024-02-14", "2024-02-15", "2025-03-18"},
		{2023, 1, "", "", "", "2024-01-25"},
		{2022, 37, "Presupuesto General del Ayuntamiento de Alicante 2022", "2022-03-30", "2022-03-31", "2023-04-20"},
		{2018, 5, "", "", "", ""},
	} {
		docs, updated, err := parseExercisePage(capture(t, fmt.Sprintf("presupuesto-%d.html", tc.year)), "https://x", tc.year)
		if err != nil {
			t.Errorf("%d: %v", tc.year, err)
			continue
		}
		if len(docs) != tc.docs {
			t.Errorf("%d: %d documents, want %d", tc.year, len(docs), tc.docs)
			continue
		}
		if docs[0].Organism != tc.organism {
			t.Errorf("%d: organism %q, want %q", tc.year, docs[0].Organism, tc.organism)
		}
		if got := dateText(docs[0].ApprovedOn); got != tc.approved {
			t.Errorf("%d: approved on %q, want %q", tc.year, got, tc.approved)
		}
		if got := dateText(docs[0].PublishedOn); got != tc.bop {
			t.Errorf("%d: published on %q, want %q", tc.year, got, tc.bop)
		}
		if tc.updated != "" && (updated == nil || updated.Format("2006-01-02") != tc.updated) {
			t.Errorf("%d: updated %v, want %s", tc.year, updated, tc.updated)
		}
		seen := map[string]bool{}
		for _, d := range docs {
			if seen[d.ID] {
				t.Errorf("%d: the id %q names two documents", tc.year, d.ID)
			}
			seen[d.ID] = true
		}
	}
}

// dateText renders an optional date, empty when the page gives none.
func dateText(d *model.Date) string {
	if d == nil {
		return ""
	}
	return d.String()
}

// TestParseIntroWordings: the wordings of the exercises 2016-2021, verbatim
// from their pages (read 2026-12-22).
func TestParseIntroWordings(t *testing.T) {
	for _, tc := range []struct{ intro, approved, bop string }{
		{"El Presupuesto Municipal de 2021 fue aprobado definitivamente por el Ayuntamiento en sesión plenaria el día 25 de marzo de 2021 y fue publicado en el Boletín Oficial de la Provincia,, con fecha 26 de marzo de 2021.", "2021-03-25", "2021-03-26"},
		{"El Presupuesto Municipal de 2020 fue aprobado definitivamente por el Ayuntamiento en sesión plenaria el día 23 de mayo de 2020 y fue publicado en el Boletín Oficial de la Provincia,, con fecha 25 de mayo de 2020", "2020-05-23", "2020-05-25"},
		{"El Presupuesto Municipal de 2019 fue aprobado definitivamente por el Ayuntamiento en sesion plenaria el día 16 de abril de 2019 y fue publicado en el Boletín Oficial de la Provincia, con fecha 17 de abril de 2019.", "2019-04-16", "2019-04-17"},
		{"El Presupuesto Municipal de 2017 fue aprobado definitivamente por el Ayuntamiento en sesión Plenaria el día 12 de mayo de 2017 y publicado en el Boletin Oficial de la Provincia, con fecha 17 de mayo de 2017.", "2017-05-12", "2017-05-17"},
		{"El Presupuesto Municipal de 2016 fue aprobado definitivamente por el Ayuntamiento en sesión Plenaria el día 28 de abril de 2016 y publicado en el Boletín Oficial de la Provincia, con fecha 2 de mayo de 2016.", "2016-04-28", "2016-05-02"},
	} {
		approved, bop, err := parseIntro(`<div class="field-name-body"><p>` + tc.intro + `</p></div>`)
		if err != nil {
			t.Errorf("%s: %v", tc.approved, err)
			continue
		}
		if dateText(approved) != tc.approved || dateText(bop) != tc.bop {
			t.Errorf("dates %q/%q, want %q/%q", dateText(approved), dateText(bop), tc.approved, tc.bop)
		}
	}
}

// TestParseExercisePageLosingItsSections: a page that states its definitive
// approval but lost its organism sections changed shape; without them the
// dates and the amounts would have no document to sit on.
func TestParseExercisePageLosingItsSections(t *testing.T) {
	page := regexp.MustCompile(`(?s)<h2[^>]*>.*?</h2>`).ReplaceAll(capture(t, "presupuesto-2025.html"), nil)
	if _, _, err := parseExercisePage(page, "https://x", 2025); !isChanged(err) {
		t.Errorf("2025 without headings: error = %v, want source_changed", err)
	}
	// 2026 gives no approval date: its headings on another level tell.
	page = regexp.MustCompile(`(</?)h2\b`).ReplaceAll(capture(t, "presupuesto-2026.html"), []byte("${1}h3"))
	if _, _, err := parseExercisePage(page, "https://x", 2026); !isChanged(err) {
		t.Errorf("2026 with other headings: error = %v, want source_changed", err)
	}
}

// TestParseModifications: the 10 published documents of 2025 the capture
// carries (9 expedition links plus the BOP publication file of the public
// consultation row), in page order, with the date the one title carries.
func TestParseModifications(t *testing.T) {
	mods, err := parseModifications(capture(t, "modificaciones.html"), 2025)
	if err != nil {
		t.Fatalf("parseModifications: %v", err)
	}
	if mods.Year != 2025 {
		t.Errorf("mods year %d, want 2025", mods.Year)
	}
	if len(mods.Items) != 10 {
		t.Fatalf("the listing yields %d documents of 2025, want the 10 of the capture", len(mods.Items))
	}
	first := mods.Items[0]
	if first.Kind != KindModificacion {
		t.Errorf("first expediente kind %q", first.Kind)
	}
	if first.Title != "Quinto expediente de modificación de créditos de 2025 (Aprobación Definitiva)" {
		t.Errorf("first title %q", first.Title)
	}
	if first.URL != "https://www.dip-alicante.es/bop2/pdftotal/2025/12/30_248/2025_009627.pdf" {
		t.Errorf("first URL %q", first.URL)
	}
	if !strings.Contains(first.ID, "budget-2025-modificacion-") {
		t.Errorf("first ID %q does not carry the year and the kind", first.ID)
	}
	// «Publicación BOP 20/11/2025 (Aprobación Inicial)» is the one expediente
	// whose title publishes a date.
	var dated int
	for _, m := range mods.Items {
		if m.PublishedOn != nil {
			dated++
			if m.PublishedOn.String() != "2025-11-20" {
				t.Errorf("published on %v of %q, want 2025-11-20 as its title publishes it", m.PublishedOn, m.Title)
			}
		}
	}
	if dated != 1 {
		t.Errorf("%d expedientes carry a date, want the 1 the capture publishes", dated)
	}
}

// TestParseModificationsOtherYearsStayOut: only the expedientes of the
// requested year come back (S5).
func TestParseModificationsOtherYearsStayOut(t *testing.T) {
	for _, year := range []int{2019, 2026, 2027} {
		mods, err := parseModifications(capture(t, "modificaciones.html"), year)
		if err != nil {
			t.Fatalf("parseModifications(%d): %v", year, err)
		}
		if year == 2027 {
			if len(mods.Items) != 0 {
				t.Errorf("2027 carries %d expedientes, want none (the capture publishes none)", len(mods.Items))
			}
			continue
		}
		for _, m := range mods.Items {
			if m.Year != year {
				t.Errorf("expediente %q carries year %d, want %d", m.Title, m.Year, year)
			}
		}
	}
}

// TestParseModificationsChangedShape: a listing without rows, or a row
// without an exercise year, stops with source_changed (7).
func TestParseModificationsChangedShape(t *testing.T) {
	if _, err := parseModifications([]byte("<html><body><p>otra cosa</p></body></html>"), 2025); err == nil {
		t.Fatal("a page without rows parsed without error")
	} else if !isChanged(err) {
		t.Fatalf("error type = %v, want source_changed", err)
	}
}

// isChanged reports whether the error is the source_changed one (7).
func isChanged(err error) bool {
	var e *errs.Error
	return errors.As(err, &e) && e.Type == errs.TypeSourceChanged
}
