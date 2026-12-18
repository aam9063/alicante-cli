// Package pdftext turns a municipal regulation PDF into text, articles and a
// quality mark (ARRANQUE §15, Ola 3, NORM-02; the decision of SPIKE-03 §5).
//
// The package is pure in the sense of AGENTS.md §5.1: it receives bytes and
// returns text, articles and quality; it knows no source package, imports no
// network and, with the optional pdftotext binary, launches no subprocess
// except the one it detects. The layered engine is the decision of SPIKE-03
// §5: pdftotext (xpdf or poppler) is the preferred engine when the binary is
// on the machine, and the pure Go reader is the fallback; either way the
// answer records which engine produced the text. OCR is out of scope: a PDF
// without a text layer answers QualityNone with ErrNoTextLayer and the caller
// links the original (SPIKE-03 §5, point 5).
//
// The article partition is never trusted to the engine: it is done a
// posteriori by regular expressions over the text (Partition), so both
// engines make the whole corpus usable.
package pdftext

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
)

// Quality is the quality mark of an extraction (SPIKE-03 §5).
type Quality string

// The quality marks of an extraction.
const (
	// QualityOK: the text carries the article structure of the document.
	QualityOK Quality = "ok"
	// QualityLow: the text is usable but the engine lost something
	// measurable (line breaks, or a page it did not lose the rest over).
	QualityLow Quality = "low"
	// QualityNone: the PDF has no text layer, only metadata (scanned).
	QualityNone Quality = "none"
)

// Engine identifiers recorded in Extraction.Engine: which extractor
// answered. The pdftotext variant is detected from the version banner of the
// binary (xpdf prints Glyph & Cog, poppler prints The Poppler Authors).
const (
	EngineGo               = "go"
	EnginePDFToText        = "pdftotext"
	EnginePDFToTextXPDF    = "pdftotext-xpdf"
	EnginePDFToTextPoppler = "pdftotext-poppler"
)

// Extraction is the result of reading one PDF: the text, the page health and
// the article partition made on top of the text.
type Extraction struct {
	// Text is the extracted text, with the CSV validation seal cleaned.
	Text string `json:"text"`
	// Pages is the number of pages of the PDF.
	Pages int `json:"pages"`
	// FailedPages lists, 1-based, the pages whose text the engine could not
	// read without losing the rest of the document.
	FailedPages []int `json:"failed_pages,omitempty"`
	// Quality is the quality mark (SPIKE-03 §5): ok, low or none.
	Quality Quality `json:"extraction_quality"`
	// LowReason explains a low quality mark, in Spanish for the caller.
	LowReason string `json:"extraction_quality_reason,omitempty"`
	// Engine is the engine identifier that produced the text.
	Engine string `json:"extraction_engine"`
	// Articles is the a posteriori partition of the text (Partition).
	Articles []Article `json:"articles"`
}

// ErrNoTextLayer is the typed error of a PDF without a text layer (only
// scanned pages): the caller recognises it with errors.Is and links the
// original instead of inventing text (SPIKE-03 §5, point 5).
var ErrNoTextLayer = errors.New("pdftext: el PDF no tiene capa de texto (solo metadatos); enlaza el original")

// Extract reads one PDF and returns its text, page health, quality and
// article partition. It is the entry point of the layered engine of
// SPIKE-03 §5: pdftotext (xpdf or poppler) when the binary is on the
// machine, the pure Go reader as the fallback; a failed pdftotext falls back
// to the Go engine with QualityLow and the reason.
func Extract(in io.ReaderAt, size int64) (*Extraction, error) {
	if size < 0 {
		return nil, fmt.Errorf("pdftext: tamaño de entrada inválido: %d", size)
	}
	return extractWithFallback(newPDFTotextEngine(), in, size)
}

// extractWithFallback runs the primary engine when there is one and the Go
// engine otherwise; a primary failure falls back to Go with QualityLow.
func extractWithFallback(primary textExtractor, in io.ReaderAt, size int64) (*Extraction, error) {
	var primaryErr error
	if primary != nil {
		ex, err := extractWith(primary, in, size)
		if ex != nil {
			// A real extraction: err is only ever ErrNoTextLayer here.
			return ex, err
		}
		primaryErr = err
	}
	ex, err := extractWith(goEngine{}, in, size)
	if err != nil {
		if primaryErr != nil {
			return nil, fmt.Errorf("%v; the Go fallback also failed: %w", primaryErr, err)
		}
		return nil, err
	}
	if primaryErr != nil && ex.Quality != QualityNone {
		ex.Quality = QualityLow
		ex.LowReason = fmt.Sprintf("pdftotext falló (%v); texto extraído con el motor Go de reserva", primaryErr)
	}
	return ex, err
}

// extractWith runs one engine and builds the extraction on top of its page
// texts: seal cleanup, quality mark and article partition.
func extractWith(e textExtractor, in io.ReaderAt, size int64) (*Extraction, error) {
	pages, failed, err := e.extract(in, size)
	if err != nil {
		return nil, fmt.Errorf("pdftext: %s: %w", e.name(), err)
	}
	var text strings.Builder
	for _, page := range pages {
		text.WriteString(cleanSeal(page))
	}
	ex := &Extraction{
		Text:        text.String(),
		Pages:       len(pages),
		FailedPages: failed,
		Quality:     QualityOK,
		Engine:      e.name(),
	}
	if strings.IndexFunc(ex.Text, func(r rune) bool { return !unicode.IsSpace(r) }) < 0 {
		ex.Quality = QualityNone
		return ex, ErrNoTextLayer
	}
	if len(ex.FailedPages) > 0 {
		// One page failed without losing the rest: the quality drops and
		// the reason names the pages (SPIKE-03 §5, point 2b).
		ex.Quality = QualityLow
		ex.LowReason = fmt.Sprintf("no se pudo leer la página %s sin perder el resto del documento", pageList(ex.FailedPages))
	}
	if ex.Quality != QualityLow {
		ex.Quality, ex.LowReason = textQuality(ex.Text)
	}
	ex.Articles = Partition(ex.Text)
	return ex, nil
}

// pageList renders 1-based page numbers for the low-quality reason.
func pageList(pages []int) string {
	parts := make([]string, len(pages))
	for i, p := range pages {
		parts[i] = fmt.Sprintf("%d", p)
	}
	return strings.Join(parts, ", ")
}

// The thresholds of the line-break check (SPIKE-03 §5, point 2): the text
// comes out without line breaks when, with enough article headers, less than
// half of them start a line; or when the whole content is one line.
const (
	minHeadersForLineBreakCheck = 5
	lowHeaderLineStartRatio     = 0.5
	degenerateSingleLineMinLen  = 500
)

// textQuality applies the two low conditions of SPIKE-03 §5 that are visible
// in the text: no line breaks (measured as the proportion of article headers
// at the start of a line) and, as a degenerate case of the same, one single
// line of content. A failed page is marked low by the caller (the failed
// pages are counted, not lost).
func textQuality(text string) (Quality, string) {
	nonEmpty := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			nonEmpty++
		}
	}
	if nonEmpty <= 1 && len(text) >= degenerateSingleLineMinLen {
		return QualityLow, "el texto sale sin saltos de línea: todo el contenido va corrido en una sola línea"
	}
	total, atStart := headerLineStartStats(text)
	if total >= minHeadersForLineBreakCheck && float64(atStart)/float64(total) < lowHeaderLineStartRatio {
		return QualityLow, fmt.Sprintf(
			"el texto sale sin saltos de línea: solo %d de %d cabeceras de artículo empiezan una línea",
			atStart, total)
	}
	return QualityOK, ""
}

// headerLineStartStats counts the article headers of the text and how many
// of them start a line (only whitespace before them in their line).
func headerLineStartStats(text string) (total, atStart int) {
	// The measure runs over the articles the partition actually keeps, not
	// over every mention: a table of contents that came out run together, or
	// a cross-reference in prose, says nothing about whether the body is
	// readable, and counting them would call a clean norm low.
	chosen := chooseArticles(numberedHeaderCandidates(text), len(text))
	for _, c := range chosen {
		total++
		lineStart := 0
		if i := strings.LastIndexByte(text[:c.pos], '\n'); i >= 0 {
			lineStart = i + 1
		}
		if strings.TrimSpace(text[lineStart:c.pos]) == "" {
			atStart++
		}
	}
	if total > 0 {
		return total, atStart
	}
	// No partitionable article: count every mention, so a text with mentions
	// but no usable structure still reports low.
	for _, loc := range articleHeaderRe.FindAllStringIndex(text, -1) {
		total++
		lineStart := 0
		if i := strings.LastIndexByte(text[:loc[0]], '\n'); i >= 0 {
			lineStart = i + 1
		}
		if strings.TrimSpace(text[lineStart:loc[0]]) == "" {
			atStart++
		}
	}
	return total, atStart
}
