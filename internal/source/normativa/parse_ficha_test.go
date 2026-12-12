package normativa

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// fichaFixture loads one committed capture of a norma ficha
// (testdata/normativa/, SPIKE-03 §3).
func fichaFixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "normativa", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// TestParseFichaImpuestoBienesInmuebles pins the concrete expectations of one
// ficha: two-level Tipo, two Clasificación areas, the responsible service,
// the last-update day and the PDF with its size (S4).
func TestParseFichaImpuestoBienesInmuebles(t *testing.T) {
	f, err := parseFicha(fichaFixture(t, "ficha.impuesto-bienes-inmuebles.html"), "impuesto-bienes-inmuebles")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if f.ID != "normativa-90" {
		t.Errorf("ficha id %q, want normativa-90 (node-normativa-90)", f.ID)
	}
	if f.Title != "Impuesto sobre bienes inmuebles" {
		t.Errorf("ficha title %q, want the dc:title of the capture without the outer space", f.Title)
	}
	if f.Type != "Ordenanzas fiscales" || f.Subtype != "Impuestos" {
		t.Errorf("ficha type %q/%q, want Ordenanzas fiscales/Impuestos", f.Type, f.Subtype)
	}
	if len(f.Areas) != 2 || f.Areas[0].Slug != "hacienda" || f.Areas[0].Name != "Hacienda" || f.Areas[1].Slug != "urbanismo-y-vivienda" || f.Areas[1].Name != "Urbanismo y vivienda" {
		t.Errorf("ficha areas %+v, want hacienda + urbanismo-y-vivienda in page order", f.Areas)
	}
	if len(f.Services) != 1 || f.Services[0].Name != "Secretaría General del Pleno" {
		t.Errorf("ficha services %+v, want Secretaría General del Pleno", f.Services)
	}
	if f.LastUpdate.String() != "2026-11-30" {
		t.Errorf("ficha last update %s, want 2026-11-30", f.LastUpdate)
	}
	if len(f.PDFs) != 1 {
		t.Fatalf("ficha pdfs %+v, want exactly one", f.PDFs)
	}
	if f.PDFs[0].URL != "https://www.alicante.es/sites/default/files/documentos/202611/modif-ordenanza-ibi-2026.pdf" {
		t.Errorf("ficha pdf url %q", f.PDFs[0].URL)
	}
	if f.PDFs[0].Length != 117613 {
		t.Errorf("ficha pdf length %d, want 117613 (the size the markup declares)", f.PDFs[0].Length)
	}
}

// TestParseFichaDecretoCarriesTheSecondPDF: the ficha of the decreto carries
// two documents (the original and its later modification); the parser
// answers both, in page order (S4).
func TestParseFichaDecretoCarriesTheSecondPDF(t *testing.T) {
	f, err := parseFicha(fichaFixture(t, "ficha.decreto-que-regula-servicio-estancias-diurnas.html"), "decreto-que-regula-servicio-estancias-diurnas")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if f.Type != "Decretos y acuerdos" || f.Subtype != "" {
		t.Errorf("ficha type %q/%q, want Decretos y acuerdos with no subtype", f.Type, f.Subtype)
	}
	if len(f.PDFs) != 2 {
		t.Fatalf("ficha pdfs = %d, want 2 (the decreto and its modification)", len(f.PDFs))
	}
	if !strings.HasSuffix(f.PDFs[0].URL, "decreto-sed.pdf") {
		t.Errorf("first pdf %q, want the decreto text", f.PDFs[0].URL)
	}
	if !strings.HasSuffix(f.PDFs[1].URL, "modif-decreto-27-4-2015.pdf") {
		t.Errorf("second pdf %q, want the later modification", f.PDFs[1].URL)
	}
	if f.LastUpdate.String() != "2021-04-06" {
		t.Errorf("ficha last update %s, want 2021-04-06", f.LastUpdate)
	}
}

// TestParseFichaVertidosCarriesTwoServices: the Servicio row of the ficha
// can name more than one service; the parser answers them in page order.
func TestParseFichaVertidosCarriesTwoServices(t *testing.T) {
	f, err := parseFicha(fichaFixture(t, "ficha.ordenanza-vertidos-del-servicio-municipal-alcantarillado.html"), "ordenanza-vertidos-del-servicio-municipal-alcantarillado")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if len(f.Services) != 2 || f.Services[0].Name != "Secretaría General del Pleno" || f.Services[1].Name != "Servicio de Medio Ambiente" {
		t.Errorf("ficha services %+v, want the two services of the capture", f.Services)
	}
	if len(f.Areas) != 3 {
		t.Errorf("ficha areas = %d, want 3", len(f.Areas))
	}
}

// TestParseFichaInstruccionDecodesTheQuotedTitle: the dc:title of the
// instrucción carries &quot; entities; the parser decodes them (P-04).
func TestParseFichaInstruccionDecodesTheQuotedTitle(t *testing.T) {
	f, err := parseFicha(fichaFixture(t, "ficha.instruccion-22017-definicion-del-concepto-patio-ingles.html"), "instruccion-22017-definicion-del-concepto-patio-ingles")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if !strings.Contains(f.Title, `"patio ingles"`) {
		t.Errorf("ficha title %q does not decode the quoted concept", f.Title)
	}
	if f.Type != "Instrucciones" || f.Subtype != "" {
		t.Errorf("ficha type %q/%q, want Instrucciones", f.Type, f.Subtype)
	}
	if f.LastUpdate.String() != "2025-02-05" {
		t.Errorf("ficha last update %s, want 2025-02-05", f.LastUpdate)
	}
}

// TestParseFichaContribucionesEspeciales: single-node classification with
// the oldest update day of the sample (24/02/2015).
func TestParseFichaContribucionesEspeciales(t *testing.T) {
	f, err := parseFicha(fichaFixture(t, "ficha.contribuciones-especiales.html"), "contribuciones-especiales")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if f.Type != "Ordenanzas fiscales" || f.Subtype != "Contribuciones especiales" {
		t.Errorf("ficha type %q/%q, want Ordenanzas fiscales/Contribuciones especiales", f.Type, f.Subtype)
	}
	if f.LastUpdate.String() != "2015-02-24" {
		t.Errorf("ficha last update %s, want 2015-02-24", f.LastUpdate)
	}
	if f.ID != "normativa-101" {
		t.Errorf("ficha id %q, want normativa-101", f.ID)
	}
}

// TestParseFichaEstatutosPatronatoTurismo: the estatutos ficha pins the
// one-area shape and its 2025 update.
func TestParseFichaEstatutosPatronatoTurismo(t *testing.T) {
	f, err := parseFicha(fichaFixture(t, "ficha.estatutos-del-patronato-municipal-turismo-y-playas-alicante.html"), "estatutos-del-patronato-municipal-turismo-y-playas-alicante")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if f.Type != "Estatutos" {
		t.Errorf("ficha type %q, want Estatutos", f.Type)
	}
	if len(f.Areas) != 1 || f.Areas[0].Slug != "turismo" {
		t.Errorf("ficha areas %+v, want turismo", f.Areas)
	}
	if f.LastUpdate.String() != "2025-06-19" {
		t.Errorf("ficha last update %s, want 2025-06-19", f.LastUpdate)
	}
}

// TestParseFichaEveryCaptureAnswersTheDocumentedShape: each of the 15
// committed fichas carries its node id, its title, a full Tipo, at least one
// Clasificación area, the last-update day and at least one PDF (S4).
func TestParseFichaEveryCaptureAnswersTheDocumentedShape(t *testing.T) {
	names, err := filepath.Glob(filepath.Join("..", "..", "..", "testdata", "normativa", "ficha.*.html"))
	if err != nil || len(names) == 0 {
		t.Fatalf("finding the committed fichas: %v (%d files)", err, len(names))
	}
	if len(names) != 15 {
		t.Errorf("found %d fichas, want the 15 of the capture", len(names))
	}
	for _, name := range names {
		base := filepath.Base(name)
		slug := strings.TrimPrefix(strings.TrimSuffix(base, ".html"), "ficha.")
		t.Run(slug, func(t *testing.T) {
			f, err := parseFicha(fichaFixture(t, base), slug)
			if err != nil {
				var e *errs.Error
				if errors.As(err, &e) {
					t.Fatalf("parseFicha: %v [%s]", err, e.Detail)
				}
				t.Fatalf("parseFicha: %v", err)
			}
			if f.ID == "" {
				t.Error("the ficha lost its node id")
			}
			if f.Title == "" {
				t.Error("the ficha lost its title")
			}
			if f.Type == "" {
				t.Error("the ficha lost its full Tipo")
			}
			if len(f.Areas) == 0 {
				t.Error("the ficha lost its Clasificación areas")
			}
			if f.LastUpdate.String() == "0001-01-01" {
				t.Error("the ficha lost its last-update day")
			}
			if len(f.PDFs) == 0 {
				t.Error("the ficha lost its PDF")
			}
			for _, pdf := range f.PDFs {
				if pdf.URL == "" || pdf.Length == 0 {
					t.Errorf("pdf %+v lost its url or declared size", pdf)
				}
			}
		})
	}
}

// TestParseFichaStopsWithoutTheTipoField: a ficha without the taxonomy field
// is a changed page: the parse stops instead of answering a ficha without a
// type (P-04).
func TestParseFichaStopsWithoutTheTipoField(t *testing.T) {
	body := stripFichaBlock(fichaFixture(t, "ficha.impuesto-bienes-inmuebles.html"), "field-name-field-normativa-tipo")
	_, err := parseFicha(body, "impuesto-bienes-inmuebles")
	if err == nil {
		t.Fatal("a ficha without the Tipo field parsed as data")
	}
	assertSourceChanged(t, err)
}

// TestParseFichaStopsWithoutTheUpdateDay: the last-update day is part of the
// documented shape (S4); a ficha without it stops the parse.
func TestParseFichaStopsWithoutTheUpdateDay(t *testing.T) {
	body := stripFichaBlock(fichaFixture(t, "ficha.impuesto-bienes-inmuebles.html"), "views-field views-field-changed")
	_, err := parseFicha(body, "impuesto-bienes-inmuebles")
	if err == nil {
		t.Fatal("a ficha without the update day parsed as data")
	}
	assertSourceChanged(t, err)
}

// TestParseFichaStopsWithoutAPDF: the ficha gives the URL of the document
// (S4); a ficha with no PDF stops the parse instead of answering a norma
// nobody can open.
func TestParseFichaStopsWithoutAPDF(t *testing.T) {
	body := stripFichaBlock(fichaFixture(t, "ficha.impuesto-bienes-inmuebles.html"), "field-name-field-normativa-documento")
	_, err := parseFicha(body, "impuesto-bienes-inmuebles")
	if err == nil {
		t.Fatal("a ficha without any PDF parsed as data")
	}
	assertSourceChanged(t, err)
}

// TestParseFichaRejectsAMismatchedSlug: the slug the ficha was fetched for
// must be the slug of the node div (`about`); anything else is a changed
// page or a wrong fetch, never a silent swap.
func TestParseFichaRejectsAMismatchedSlug(t *testing.T) {
	_, err := parseFicha(fichaFixture(t, "ficha.impuesto-bienes-inmuebles.html"), "otra-norma")
	if err == nil {
		t.Fatal("a ficha fetched under another slug parsed as data")
	}
	assertSourceChanged(t, err)
}

func assertSourceChanged(t *testing.T, err error) {
	t.Helper()
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("%v is not a source_changed error", err)
	}
	if errs.ExitCode(e.Type) != 7 {
		t.Errorf("exit code %d, want 7", errs.ExitCode(e.Type))
	}
}

// stripFichaBlock removes the first HTML block that carries the marker, by
// cutting from the marker to the next sibling field boundary, so a test can
// prove the parser stops when a documented field disappears.
func stripFichaBlock(body []byte, marker string) []byte {
	s := string(body)
	i := strings.Index(s, marker)
	if i < 0 {
		return body
	}
	if strings.HasPrefix(marker, "field-name-") {
		// The field blocks of the ficha body end with three closing divs.
		if j := strings.Index(s[i:], "</div></div></div>"); j >= 0 {
			return []byte(s[:i] + s[i+j+len("</div></div></div>"):])
		}
	}
	// The views-field blocks of the categorización view run until the next
	// block with the same prefix; the search starts after the marker, which
	// carries the prefix itself.
	if end := strings.Index(s[i+len(marker):], "views-field views-field-"); end >= 0 {
		return []byte(s[:i] + s[i+len(marker)+end:])
	}
	return []byte(s[:i])
}

// TestCapturedFichasKeepEveryPDFInsideTheDocumentFields: the parser reads the
// document links of the whole ficha, so the shape it relies on is that every
// PDF of the captures lives in the documento or the anexos field. This test
// guards that premise: a stray PDF anywhere else in a ficha is a shape the
// parser must learn about, not a document of the norm it may pick up.
func TestCapturedFichasKeepEveryPDFInsideTheDocumentFields(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "..", "testdata", "normativa", "ficha.*.html"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no ficha captures: %v", err)
	}
	fieldMarks := []string{"field-normativa-documento", "field-normativa-anexos"}
	for _, path := range paths {
		body, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatalf("reading %s: %v", path, readErr)
		}
		page := string(body)
		for _, loc := range pdfLink.FindAllStringIndex(page, -1) {
			if !insideDocumentField(page, loc[0], fieldMarks) {
				t.Errorf("%s: a PDF link at byte %d sits outside the document fields", filepath.Base(path), loc[0])
			}
		}
	}
}

// insideDocumentField reports whether offset falls inside a block that starts
// at a field boundary naming one of the document fields and ends at the next
// field boundary.
func insideDocumentField(page string, offset int, marks []string) bool {
	const boundary = "field field-name-"
	start := strings.LastIndex(page[:offset], boundary)
	if start < 0 {
		return false
	}
	header := page[start:min(len(page), start+200)]
	for _, mark := range marks {
		if strings.Contains(header, mark) {
			return true
		}
	}
	return false
}
