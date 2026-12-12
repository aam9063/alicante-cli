package pdftext

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func mustExtractGo(t *testing.T, data []byte) *Extraction {
	t.Helper()
	ex, err := extractWith(goEngine{}, bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("extractWith: %v", err)
	}
	return ex
}

// T1: the Go engine reads page by page, so a failing page is counted without
// losing the text of the rest.
func TestExtractPageFailureIsCountedWithoutLosingTheRest(t *testing.T) {
	// The second content stream is malformed for the PDF lexer (a bare
	// delimiter where an operand is expected), the shape that silently lost
	// a whole page in the corpus (tasa-residuos, page 1, "unexpected
	// delimiter '>'").
	broken := []byte("BT /F1 12 Tf 72 720 Td > Tj ET")
	good := contentOf(t, "Página sana")
	data := buildPDF(t, [][]byte{good, broken, good})

	ex := mustExtractGo(t, data)

	if ex.Pages != 3 {
		t.Errorf("Pages = %d, want 3", ex.Pages)
	}
	if len(ex.FailedPages) != 1 || ex.FailedPages[0] != 2 {
		t.Errorf("FailedPages = %v, want [2]", ex.FailedPages)
	}
	if ex.Quality != QualityLow {
		t.Errorf("Quality = %q, want low: one page failed without losing the rest", ex.Quality)
	}
	if ex.LowReason == "" {
		t.Error("LowReason is empty: the caller cannot tell why the quality dropped")
	}
	if !strings.Contains(ex.Text, "Página sana") {
		t.Errorf("the healthy pages were lost; Text = %q", ex.Text)
	}
}

// T1: the CSV validation seal (loose vertical letters) is cleaned from the
// text without touching the prose.
func TestExtractCleanSealKeepsProse(t *testing.T) {
	data := buildPDF(t, [][]byte{contentOf(t,
		"Artículo 1.- Objeto",
		"C",
		"S",
		"V",
		"0",
		"1",
		"0",
		"2",
		"3",
		"4",
		"5",
		"6",
		"7",
		"8",
		"9",
		"a",
		"b",
		"Esta Ordenanza tiene por objeto regular el uso de la vía pública.",
	)})
	ex := mustExtractGo(t, data)

	if strings.Contains(ex.Text, "\nC\n") || strings.Contains(ex.Text, "\n0\n") {
		t.Errorf("seal letters survived the cleanup: %q", ex.Text)
	}
	if !strings.Contains(ex.Text, "Esta Ordenanza tiene por objeto") {
		t.Errorf("prose was damaged by the seal cleanup: %q", ex.Text)
	}
	if !strings.Contains(ex.Text, "Artículo 1.- Objeto") {
		t.Errorf("article header was damaged by the seal cleanup: %q", ex.Text)
	}
}

// T2: a PDF without a text layer (only scanned images) answers none with
// ErrNoTextLayer and keeps the metadata (page count).
func TestExtractNoTextLayer(t *testing.T) {
	data := buildPDF(t, [][]byte{[]byte(" "), []byte("")})

	ex, err := extractWith(goEngine{}, bytes.NewReader(data), int64(len(data)))
	if err == nil {
		t.Fatal("want ErrNoTextLayer, got nil error")
	}
	if !errors.Is(err, ErrNoTextLayer) {
		t.Fatalf("err = %v, want ErrNoTextLayer", err)
	}
	if ex.Quality != QualityNone {
		t.Errorf("Quality = %q, want none", ex.Quality)
	}
	if ex.Pages != 2 {
		t.Errorf("Pages = %d, want 2 (metadata survives)", ex.Pages)
	}
}

// T2: quality low when the text comes out without line breaks, measured as
// the proportion of article headers at the start of a line.
func TestExtractQualityLowWhenTextRunsTogether(t *testing.T) {
	headers := []string{}
	for i := 1; i <= 6; i++ {
		headers = append(headers, fmt.Sprintf("Artículo %d.- Renglón número %d", i, i))
	}
	run := contentOfRun(t, append(headers, "Y todo el texto sigue corrido sin un solo salto de línea real.")...)
	data := buildPDF(t, [][]byte{run})

	ex := mustExtractGo(t, data)

	if ex.Quality != QualityLow {
		t.Errorf("Quality = %q, want low: no article header starts a line", ex.Quality)
	}
	if !strings.Contains(ex.LowReason, "salto") {
		t.Errorf("LowReason = %q, want a line-break explanation in Spanish", ex.LowReason)
	}
}

// T2: quality ok when the headers land at the start of the lines.
func TestExtractQualityOKWhenHeadersStartLines(t *testing.T) {
	lines := []string{"TÍTULO I. DISPOSICIONES GENERALES"}
	for i := 1; i <= 6; i++ {
		lines = append(lines, fmt.Sprintf("Artículo %d.- Renglón número %d", i, i),
			fmt.Sprintf("Cuerpo del artículo %d con su texto correspondiente.", i))
	}
	data := buildPDF(t, [][]byte{contentOf(t, lines...)})

	ex := mustExtractGo(t, data)

	if ex.Quality != QualityOK {
		t.Errorf("Quality = %q, want ok", ex.Quality)
	}
}

// T2: quality ok for a document with no article headers at all but with real
// line breaks (the BOP page shape of the corpus).
func TestExtractQualityOKWithoutArticles(t *testing.T) {
	data := buildPDF(t, [][]byte{contentOf(t,
		"BOLETÍN OFICIAL DE LA PROVINCIA DE ALICANTE",
		"Nº 77 de 24/04/2017",
		"Sección: Ayuntamientos",
		"Aviso de la Concejalía de Deportes",
	)})
	ex := mustExtractGo(t, data)

	if ex.Quality != QualityOK {
		t.Errorf("Quality = %q, want ok", ex.Quality)
	}
}

// TestExtractQualityOKWhenOnlyTheIndexRunsTogether: a norm whose table of
// contents came out run together still has its body headers at the start of a
// line, so the reading is usable and the quality must not say otherwise: the
// measurement looks at the headers the partition keeps, not at every mention.
func TestExtractQualityOKWhenOnlyTheIndexRunsTogether(t *testing.T) {
	var lines []string
	for i := 1; i <= 40; i++ {
		lines = append(lines, fmt.Sprintf("Artículo %d. Título del artículo número %d de esta norma.", i, i))
	}
	for i := 1; i <= 6; i++ {
		lines = append(lines, fmt.Sprintf("Artículo %d.- Renglón número %d", i, i),
			fmt.Sprintf("Cuerpo del artículo %d con su texto correspondiente.", i))
	}
	data := buildPDF(t, [][]byte{contentOf(t, lines...)})
	ex := mustExtractGo(t, data)
	if ex.Quality != QualityOK {
		t.Errorf("Quality = %q (%s), want ok: the body headers start a line; only the index runs together", ex.Quality, ex.LowReason)
	}
}

// TestExtractRefusesANegativeSize: the size is the caller's contract, and a
// negative one must answer an error instead of panicking in the slice the
// engines build.
func TestExtractRefusesANegativeSize(t *testing.T) {
	if _, err := Extract(bytes.NewReader(nil), -1); err == nil {
		t.Fatal("want an error for a negative size")
	}
}
