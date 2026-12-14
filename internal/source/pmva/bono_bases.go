package pmva

// This file parses the bases PDF of the Bono call (the captured shape of
// testdata/convocatorias/bases-bono-2026.pdf, VIV-04, 2026-12-14): a
// 9-page PDF whose body is organized in numbered points (1. OBJETO,
// 3. REQUISITOS, 7.- SOLICITUDES Y PLAZO, 8. CUANTÍA...), read through
// internal/pdftext like every PDF of this package. The extraction carries
// the PortaFirmas seal blocks of the Ayuntamiento on every page; this
// parser cleans those blocks with the exact shapes the capture documents
// and cuts the points the answer cites out of the text, verbatim.
//
// Engine tolerance (L5, S8): the pure Go engine of internal/pdftext cannot
// decode the text of this capture (it reads the seal pages only), the same
// limitation the census bases carry. On a machine without pdftotext the
// honest answer is the typed unreadable sentinel — the use-case layer
// composes the rest of the answer around it, carrying what the news piece
// publishes — never a shorter point list and never a false changed web.
// An external engine that reads the PDF but no longer finds the numbered
// points is a changed web (exit 7).

import (
	"bytes"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// BonoSection is one numbered point of the bases: its number, its heading
// and its text, verbatim. The citation of every point the answer serves is
// this heading (P-04): the bases are cited, never summarized.
type BonoSection struct {
	// Number is the point number of the heading («8» for «8. CUANTÍA…»).
	Number string
	// Heading is the heading of the point, verbatim, without the
	// «N.» or «N.-» prefix.
	Heading string
	// Lines are the published lines of the point, verbatim, without the
	// heading.
	Lines []string
}

// BonoBases is the parsed outcome of one read of the bases PDF.
type BonoBases struct {
	// Sections are the numbered points the answer cites, in document
	// order.
	Sections []BonoSection
	// Pages is the number of pages of the PDF.
	Pages int
	// Quality is the quality mark of the extraction (pdftext).
	Quality string
	// Engine is the engine identifier that produced the text (pdftext).
	Engine string
	// RetrievedAt, Stale and FromCache are the freshness stamps of
	// internal/httpx.
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// ErrBonoBasesUnreadableHere is the typed failure the reader answers when
// the available engine cannot decode the text of the Bono bases PDF on
// this machine: the pure Go engine of internal/pdftext cannot decode the
// fonts of the capture and pdftotext is not installed. It is a limitation
// of the machine, not a change of the web: the use-case layer composes the
// rest of the answer around it — the call carries what the news piece
// publishes — and meta.notice says what could not be read and why. The
// answer only stops with source_changed when an external engine read the
// PDF but the numbered points no longer come out.
var ErrBonoBasesUnreadableHere = func() *errs.Error {
	e := errs.New(errs.TypeUpstreamUnavailable,
		"Las bases del Bono no se han podido leer en esta máquina: el motor de extracción propio no puede decodificar el texto de este PDF. Enlaza el original: "+BonoBasesURL)
	e.Detail = "el motor go no leyó los puntos numerados del PDF de las bases del Bono"
	return e
}()

// The numbered points the answer cites, with the accent-tolerant anchors
// that cut them out of the extraction: pdftotext drops the accents of the
// capture's fonts, the Go engine keeps them, and the anchors never depend
// on that difference. Each section ends where the next numbered heading
// starts.
var bonoSectionAnchors = []struct {
	number string
	start  *regexp.Regexp
}{
	{"1", regexp.MustCompile(`(?m)^1[.]\s*OBJETO Y FINALIDAD`)},
	{"3", regexp.MustCompile(`(?m)^3[.]\s*REQUISITOS DE LOS SOLICITANTES`)},
	{"7", regexp.MustCompile(`(?m)^7\s*[.-]\s*-?\s*SOLICITUDES Y PLAZO`)},
	{"8", regexp.MustCompile(`(?m)^8[.]\s*CUANT[ÍI]?A`)},
}

// bonoSectionEnd is the generic numbered heading that ends a section: the
// point prose that renumbers itself mid-text («4. - Son limitaciones…»)
// matches it too, and that is its own published shape, so it cuts exactly
// where the document moves on.
var bonoSectionEnd = regexp.MustCompile(`(?m)^\d{1,2}\s*[.-]\s*(?:-\s*)?[A-ZÁÉÍÓÚÜÑ]`)

// The seal blocks the PortaFirmas pages print on every page of the capture:
// the two cover documents, the inline footer of the portal and the hash
// lines the seal engine interleaves. The cleanup removes the named blocks,
// never a word of prose.
var (
	bonoCoverAdmin = regexp.MustCompile(`(?s)DOCUMENTO[ \t]*\nDoc\. Anexado PortaFirmas.*?FIRMAS\s*\n(?:\d\.- [^\n]*\n?)+`)
	bonoCoverCiud  = regexp.MustCompile(`(?s)DOCUMENTO[ \t]*\nDOCUMENT ANEXAT.*?FIRMAS\s*\n(?:\d\.- [^\n]*\n?)+`)
	bonoInlineSeal = regexp.MustCompile(`(?s)AYTO\. ALICANTE Este documento es una copia aut[ée]ntica.*?validador\.php`)
	bonoHashLine   = regexp.MustCompile(`(?m)^[ÍÌ][^\n]*Î[ \t]*$`)
)

// cleanBonoSealNoise removes the PortaFirmas noise blocks of the capture,
// the inline seal footer and the seal hash lines, and nothing else.
func cleanBonoSealNoise(text string) string {
	text = bonoCoverAdmin.ReplaceAllString(text, "\n")
	text = bonoCoverCiud.ReplaceAllString(text, "\n")
	text = bonoInlineSeal.ReplaceAllString(text, "\n")
	return bonoHashLine.ReplaceAllString(text, "")
}

// parseBonoBases reads the Bono bases PDF through internal/pdftext and cuts
// the numbered points the answer cites out of the text. A PDF without a
// text layer, or one whose points no longer come out under an external
// engine, is a changed web (exit 7), never a shorter answer (P-04). Under
// the Go engine a PDF whose points do not come out is the typed unreadable
// sentinel: the use-case layer composes the answer around it (L5).
func parseBonoBases(data []byte) (BonoBases, error) {
	ex, err := pdftext.Extract(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		if errors.Is(err, pdftext.ErrNoTextLayer) {
			return BonoBases{}, changed("el PDF de las bases del Bono ya no tiene capa de texto")
		}
		return BonoBases{}, changed("el PDF de las bases del Bono ya no se puede leer: " + err.Error())
	}
	if ex.Quality == pdftext.QualityNone {
		return BonoBases{}, changed("el PDF de las bases del Bono ya no tiene capa de texto")
	}
	text := strings.ReplaceAll(ex.Text, "\r\n", "\n")
	sections, missing := bonoSectionsOf(text)
	if len(sections) < len(bonoSectionAnchors) {
		return BonoBases{}, bonoBasesShapeFailure(ex.Engine, missing)
	}
	return BonoBases{
		Sections: sections,
		Pages:    ex.Pages,
		Quality:  string(ex.Quality),
		Engine:   ex.Engine,
	}, nil
}

// bonoBasesShapeFailure decides what a PDF that lost its numbered points
// means: the built-in engine cannot decode the text of this PDF on this
// machine (the sentinel the use-case layer composes the answer around,
// never a shorter list and never a false changed web), while an external
// engine that read it and still does not find the points is a changed web.
func bonoBasesShapeFailure(engine, missing string) error {
	if engine == pdftext.EngineGo {
		return ErrBonoBasesUnreadableHere
	}
	return changed("el PDF de las bases del Bono ya no responde con sus puntos numerados (falta el punto " + missing + ")")
}

// bonoSectionsOf cuts the numbered points the anchors name out of one
// cleaned extraction. A point whose anchors do not match is reported by its
// number in missing; the found ones keep their document order.
func bonoSectionsOf(text string) ([]BonoSection, string) {
	cleaned := cleanBonoSealNoise(text)
	sections := make([]BonoSection, 0, len(bonoSectionAnchors))
	for _, anchor := range bonoSectionAnchors {
		start := anchor.start.FindStringIndex(cleaned)
		if start == nil {
			return nil, anchor.number
		}
		lineEnd := strings.IndexByte(cleaned[start[0]:], '\n')
		if lineEnd < 0 {
			return nil, anchor.number
		}
		lineEnd += start[0]
		headingEnd := bonoHeadingEnd(cleaned, start[0], lineEnd)
		end := len(cleaned)
		if m := bonoSectionEnd.FindStringIndex(cleaned[headingEnd:]); m != nil {
			end = headingEnd + m[0]
		}
		sections = append(sections, BonoSection{
			Number:  anchor.number,
			Heading: bonoHeading(cleaned, start[0], headingEnd),
			Lines:   linesOf(cleaned[headingEnd:end]),
		})
	}
	return sections, ""
}

// bonoHeadingEnd answers where the heading of one numbered point ends and
// its text begins. The heading is the run of all-uppercase words that
// follows the number; the text starts at the first word of the line that
// carries a lowercase letter («7.- SOLICITUDES Y PLAZO Las solicitudes, …»
// shares the line) or at the end of the line, whichever comes first.
func bonoHeadingEnd(text string, start, lineEnd int) int {
	pos := start
	for pos < lineEnd {
		// Skip the blank characters between the words of the heading.
		j := pos
		for j < lineEnd {
			r, size := utf8.DecodeRuneInString(text[j:])
			if r == ' ' {
				j += size
				continue
			}
			break
		}
		if j >= lineEnd {
			return lineEnd
		}
		// One word: it belongs to the heading when every letter it carries
		// is uppercase (digits and punctuation never decide).
		k := j
		allUpper := true
		for k < lineEnd {
			r, size := utf8.DecodeRuneInString(text[k:])
			if r == ' ' {
				break
			}
			if unicode.IsLower(r) {
				allUpper = false
			}
			k += size
		}
		if !allUpper {
			return j
		}
		pos = k
	}
	return lineEnd
}

// bonoHeading renders the heading of one numbered point: the text between
// the number and where the heading ends, without the «N.» / «N.-» prefix
// and the trailing separators.
func bonoHeading(text string, start, end int) string {
	heading := text[start:end]
	heading = strings.TrimLeft(heading, "0123456789")
	heading = strings.TrimLeft(heading, ".- ")
	return strings.TrimRight(heading, " .-")
}
