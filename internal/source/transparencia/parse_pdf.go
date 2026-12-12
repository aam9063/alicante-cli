package transparencia

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// The shape of a chapter-summary PDF (captures
// `testdata/transparencia/ingresos-resumen-capitulos-2025.pdf` and
// `gastos-resumen-capitulos-2025.pdf`, read live on 2026-12-12): a one-page
// table that opens with «PRESUPUESTO MUNICIPAL DE INGRESOS/GASTOS Ejercicio
// Económico del Año AAAA», lists one chapter number and name per row, states
// the total as «TOTAL PRESUPUESTO DE INGRESOS/GASTOS:», and prints the
// amounts after the «Euros» header, one per chapter and the total last. The
// extracted text order pairs chapter rows and amounts positionally; a PDF
// whose rows the parser cannot pair stops with source_changed instead of
// inventing or mispairing an amount.

// pdfYearRe marks the header the PDF publishes for its exercise.
var pdfYearRe = regexp.MustCompile(`Ejercicio Económico del Año (\d{4})`)

// pdfTotalRe marks the total row the PDF publishes.
var pdfTotalRe = regexp.MustCompile(`TOTAL PRESUPUESTO DE (INGRESOS|GASTOS)`)

// eurosRe marks the amounts header; everything after it is amounts.
var eurosRe = regexp.MustCompile(`\bEuros\b`)

// amountRe matches one Spanish amount the PDF publishes («133.176.863,60»).
var amountRe = regexp.MustCompile(`\d{1,3}(?:\.\d{3})*,\d{2}`)

// numberLineRe matches a chapter-number line: one digit of its own.
var numberLineRe = regexp.MustCompile(`^([1-9])$`)

// pdfNoiseRe matches the structural words of the table the chapter names
// never start with.
var pdfNoiseRe = regexp.MustCompile(`^(Capítulo|Capitulo|Descripcion|Descripción|Euros|Página .*)$`)

// parseChapterPDF reads one chapter-summary PDF into its chapter rows and
// its published total. The amounts are served verbatim: no conversion, no
// rounding, no derived figure (S6).
func parseChapterPDF(body []byte, side string, year int) ([]Chapter, *string, error) {
	ex, err := pdftext.Extract(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, nil, changed(fmt.Sprintf("el PDF de %s del ejercicio %d ya no se puede leer: %v", side, year, err))
	}
	if ex == nil {
		return nil, nil, changed(fmt.Sprintf("el PDF de %s del ejercicio %d no lleva capa de texto", side, year))
	}
	if len(ex.FailedPages) > 0 {
		return nil, nil, changed(fmt.Sprintf("el PDF de %s del ejercicio %d perdió la página %s: los capítulos podrían estar incompletos", side, year, ex.LowReason))
	}
	text := ex.Text
	if m := pdfYearRe.FindStringSubmatch(text); m != nil {
		got, _ := strconv.Atoi(m[1])
		if got != year {
			return nil, nil, changed(fmt.Sprintf("el PDF de %s declara el ejercicio %d, no el %d que la página del ejercicio enlaza", side, got, year))
		}
	} else {
		return nil, nil, changed(fmt.Sprintf("el PDF de %s ya no declara el ejercicio con la forma capturada", side))
	}
	if m := pdfTotalRe.FindStringSubmatch(text); m == nil {
		return nil, nil, changed(fmt.Sprintf("el PDF de %s ya no lleva su fila de total", side))
	} else if sideOfPDF(m[1]) != side {
		return nil, nil, changed(fmt.Sprintf("el PDF enlazado como %s declara ser de %s", side, strings.ToLower(m[1])))
	}
	chapters, err := chaptersOf(text, side)
	if err != nil {
		return nil, nil, err
	}
	amounts, ok := amountsAfterEuros(text)
	if !ok {
		return nil, nil, changed(fmt.Sprintf("el PDF de %s ya no lleva su bloque de importes tras «Euros»", side))
	}
	if len(amounts) != len(chapters)+1 {
		return nil, nil, changed(fmt.Sprintf("el PDF de %s publica %d capítulos y %d importes: ya no se pueden emparejar sin inventar", side, len(chapters), len(amounts)))
	}
	for i := range chapters {
		chapters[i].Amount = amounts[i]
	}
	total := amounts[len(amounts)-1]
	return chapters, &total, nil
}

// sideOfPDF maps the side word the total row publishes onto the side
// vocabulary of the documents.
func sideOfPDF(word string) string {
	if strings.HasPrefix(word, "INGRESOS") {
		return SideIngresos
	}
	return SideGastos
}

// chaptersOf collects the chapter rows of the extracted text, in print
// order: one digit line per chapter number followed by the chapter name
// line. The digits after the «Euros» header belong to the amounts and stop
// the collection. A digit whose name never arrives stops the parse.
func chaptersOf(text, side string) ([]Chapter, error) {
	loc := eurosRe.FindStringIndex(text)
	lines := strings.Split(text, "\n")
	var offset int
	var chapters []Chapter
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		start := offset
		offset += len(line) + 1
		trimmed := strings.TrimSpace(line)
		if loc != nil && start >= loc[0] {
			// Past the amounts header: everything from here is amounts.
			break
		}
		m := numberLineRe.FindStringSubmatch(trimmed)
		if m == nil {
			continue
		}
		name := ""
		for j := i + 1; j < len(lines); j++ {
			next := strings.TrimSpace(lines[j])
			if next == "" {
				continue
			}
			if pdfNoiseRe.MatchString(next) {
				continue
			}
			if numberLineRe.MatchString(next) {
				return nil, changed(fmt.Sprintf("el PDF de %s lleva un número de capítulo sin su nombre", side))
			}
			name = next
			break
		}
		if name == "" {
			return nil, changed(fmt.Sprintf("el PDF de %s lleva un número de capítulo sin su nombre", side))
		}
		number, _ := strconv.Atoi(m[1])
		chapters = append(chapters, Chapter{Side: side, Number: number, Name: name})
	}
	if len(chapters) == 0 {
		return nil, changed(fmt.Sprintf("el PDF de %s ya no lleva filas de capítulo legibles", side))
	}
	return chapters, nil
}

// amountsAfterEuros collects the amounts the PDF prints after its «Euros»
// header, in print order. Without the header, or without amounts after it,
// the parse stops: the amounts are never taken from anywhere else.
func amountsAfterEuros(text string) ([]string, bool) {
	loc := eurosRe.FindStringIndex(text)
	if loc == nil {
		return nil, false
	}
	amounts := amountRe.FindAllString(text[loc[1]:], -1)
	if len(amounts) == 0 {
		return nil, false
	}
	return amounts, true
}
