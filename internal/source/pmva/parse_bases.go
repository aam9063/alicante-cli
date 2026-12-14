package pmva

// This file parses the bases generales of the censo (the captured shape
// of testdata/vivienda/bases-censo-demandantes-vivienda.pdf): a 70-page
// PDF with a text layer that internal/pdftext extracts in pure Go — the
// Go engine must be the one that answers when pdftotext is absent, and
// this package never shells out to it. The extraction carries the
// PortaFirmas seal pages of the Ayuntamiento: this parser cleans the
// noise block the seal prints on every page and cuts the clauses of the
// body out of the text, with their number, their heading and their text
// verbatim. A document that lost its text layer or whose clauses no
// longer come out is a changed web (exit 7), never a shorter answer.

import (
	"bytes"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// Clause is one clause of the bases: its number, its heading and its
// text, verbatim. The citation of every requirement the answer serves is
// this clause number (P-04): the bases are cited, never summarized.
type Clause struct {
	// Number is the clause number of the heading, without the ordinal
	// mark («9» for «Cláusula 9ª»).
	Number string
	// Heading is the heading of the clause, verbatim, without the
	// «Cláusula Nª.» prefix.
	Heading string
	// Text is the text of the clause, verbatim, one published line per
	// line, without the heading.
	Text string
}

// Bases is the parsed outcome of one read of the bases PDF.
type Bases struct {
	// Clauses are the clauses of the body of the bases, in document
	// order.
	Clauses []Clause
	// Pages is the number of pages of the PDF.
	Pages int
	// Quality is the quality mark of the extraction (pdftext): ok, low
	// or none. A none-quality document is a changed web, never an answer.
	Quality string
	// Engine is the engine identifier that produced the text (pdftext).
	Engine string
	// RetrievedAt, Stale and FromCache are the freshness stamps of
	// internal/httpx.
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// clauseHeading matches a body heading of the bases: «Cláusula 9ª.»,
// «Cláusula 27 ª.», with the heading that follows. Case-sensitive on
// purpose: a lowercase mention in running prose is a cross-reference, not
// a heading.
var clauseHeading = regexp.MustCompile(`(?m)^Cl[áa]usula\s+(\d{1,2})\s*ª?\s*\.`)

// annexHeading is the first annex of the body: the clauses end there and
// the models of the contracts begin.
var annexHeading = regexp.MustCompile(`(?m)^ANEXO [IVX]+`)

// portafirmasNoise is the noise block the PortaFirmas seal pages print on
// every page of the capture: the footer of one page, the órgano and firmas
// cells, the seal hash and the header of the next page, up to its own
// «Bases genéricas» tail. The cleanup removes the named block, never a
// word of prose (the seal engine of internal/pdftext is conservative and
// this one is too: the block is removed only when it matches this exact
// shape).
var portafirmasNoise = regexp.MustCompile(`(?s)EXCMO\. AYUNTAMIENTO DE ALICANTE Este documento es una copia aut[ée]ntica.*?Bases gen[ée]ricas`)

// sealHashLine is the leftover hash the seal carries between its
// delimiters.
var sealHashLine = regexp.MustCompile(`(?m)^Ì[0-9a-f-]{16,}/Î$`)

// barePageNumber is a line that only carries the page number the seal
// footer printed before the noise block.
var barePageNumber = regexp.MustCompile(`(?m)^\d{1,3}[ \t]*$`)

// ErrBasesUnreadableHere is the typed failure the reader answers when the
// available engine cannot decode the text of the bases PDF on this
// machine: the pure Go engine of internal/pdftext does not read every
// embedded font of the capture and pdftotext is not installed. It is a
// limitation of the machine, not a change of the web: the use-case layer
// composes the rest of the answer around it — the requirements the
// programmes page publishes, with their citation — and meta.notice says
// what could not be read and why. The answer only stops with
// source_changed when nothing at all is readable (the page also lost),
// and when an external engine read the PDF but the clauses no longer
// come out.
var ErrBasesUnreadableHere = func() *errs.Error {
	e := errs.New(errs.TypeUpstreamUnavailable,
		"Las bases generales no se han podido leer en esta máquina: el motor de extracción propio no puede decodificar el texto de este PDF. Enlaza el original: "+BasesURL)
	e.Detail = "el motor go no leyó el texto de las cláusulas del PDF de las bases"
	return e
}()

// parseBases reads the bases PDF through internal/pdftext and cuts its
// clauses out of the text. A PDF without a text layer, or one whose
// clause headings no longer come out, is a changed web (exit 7), never a
// shorter answer (P-04).
func parseBases(data []byte) (Bases, error) {
	ex, err := pdftext.Extract(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		if errors.Is(err, pdftext.ErrNoTextLayer) {
			return Bases{}, changed("el PDF de las bases ya no tiene capa de texto")
		}
		return Bases{}, changed("el PDF de las bases ya no se puede leer: " + err.Error())
	}
	if ex.Quality == pdftext.QualityNone {
		return Bases{}, changed("el PDF de las bases ya no tiene capa de texto")
	}
	text := strings.ReplaceAll(ex.Text, "\r\n", "\n")
	clauses := clausesOf(text)
	if len(clauses) < 30 {
		// The Go engine of internal/pdftext cannot decode every embedded
		// font the capture carries: on a machine without pdftotext it reads
		// the PortaFirmas overlay only, and that is a limitation of the
		// machine, not a change of the web. The honest answer names it and
		// links the original, never a shorter answer and never a false
		// changed web.
		if ex.Engine == pdftext.EngineGo {
			// The available engine cannot decode the text of this PDF on
			// this machine: the reader answers the typed sentinel the
			// use-case layer composes the rest of the answer around, never
			// a shorter clause list and never a false changed web.
			return Bases{}, ErrBasesUnreadableHere
		}
		return Bases{}, changed("el PDF de las bases ya no responde con sus cláusulas numeradas")
	}
	out := Bases{
		Clauses: clauses,
		Pages:   ex.Pages,
		Quality: string(ex.Quality),
		Engine:  ex.Engine,
	}
	return out, nil
}

// clausesOf cuts the clauses of the body out of one cleaned extraction:
// per clause number it keeps the occurrence in the body of the document —
// the last one, because the índice lists every heading first — and takes
// the text from its heading to the next chosen heading, bounded by the
// annexes.
func clausesOf(text string) []Clause {
	cleaned := cleanSealNoise(text)
	type candidate struct {
		number     string
		pos        int
		headingEnd int
		heading    string
	}
	var candidates []candidate
	for _, loc := range clauseHeading.FindAllStringSubmatchIndex(cleaned, -1) {
		number := cleaned[loc[2]:loc[3]]
		// The heading closes at its first period, or at the end of its line:
		// some headings of the capture carry no closing period («Cláusula 27
		// ª. Sistema general de adjudicación de vivienda»), and looking for
		// the period in the whole body would swallow prose into the rubric
		// (JD-A-002).
		rest := cleaned[loc[1]:]
		headingEnd := strings.IndexByte(rest, '.')
		if nl := strings.IndexByte(rest, '\n'); nl >= 0 && (headingEnd < 0 || nl < headingEnd) {
			headingEnd = nl
		}
		if headingEnd < 0 {
			continue
		}
		end := loc[1] + headingEnd + 1
		heading := strings.TrimSpace(cleaned[loc[1]:end])
		heading = strings.TrimSuffix(heading, ".")
		candidates = append(candidates, candidate{number: number, pos: loc[0], headingEnd: end, heading: heading})
	}
	// The body occurrence is the last one per number: the índice lists the
	// same headings first, and the annex contracts do not carry the
	// «Cláusula Nª.» prefix.
	chosen := map[string]candidate{}
	for _, c := range candidates {
		chosen[c.number] = c
	}
	ordered := make([]candidate, 0, len(chosen))
	for _, c := range candidates {
		if best, ok := chosen[c.number]; ok && best.pos == c.pos {
			ordered = append(ordered, c)
		}
	}
	if len(ordered) == 0 {
		return nil
	}
	clauses := make([]Clause, 0, len(ordered))
	for i, c := range ordered {
		end := len(cleaned)
		if i+1 < len(ordered) {
			end = ordered[i+1].pos
		}
		// A clause whose heading does not close before the next one starts is
		// a shape the capture does not document: slicing backwards would
		// panic instead of answering the typed failure (JD-A-002).
		if end < c.headingEnd {
			return nil
		}
		// The last clause of the body ends where the annex models begin.
		if m := annexHeading.FindStringIndex(cleaned[c.headingEnd:end]); m != nil {
			end = c.headingEnd + m[0]
		}
		clauses = append(clauses, Clause{
			Number:  c.number,
			Heading: c.heading,
			Text:    clauseText(cleaned[c.headingEnd:end]),
		})
	}
	return clauses
}

// clauseNine splits clause 9ª into the common requirements and the three
// specific sections of the programmes, as the bases publish them. A body
// that lost the two published sentences is a changed web, never a partial
// split (P-04).
type AccessClause struct {
	// Common are the numbered common requirements of the clause.
	Common []string
	// Sections are the specific sections of the programmes, in document
	// order.
	Sections []SpecificSection
}

// SpecificSection is one specific section of clause 9ª: the letter the
// bases give it, its heading (the published programme name) and its
// lines, verbatim.
type SpecificSection struct {
	Letter  string
	Heading string
	Lines   []string
}

// sectionHeading matches the letter headings of clause 9ª: «A. Programa
// Municipal de Arrendamiento General.»
var sectionHeading = regexp.MustCompile(`(?m)^([A-C])\.\s+(.+)$`)

// commonIntro and specificIntro are the two published sentences that
// split clause 9ª.
var (
	commonIntro   = regexp.MustCompile(`(?m)^Ser[áa]n requisitos comunes para inscribirse en el censo de demandantes:\s*$`)
	specificIntro = regexp.MustCompile(`(?m)^Ser[áa]n requisitos espec[íi]ficos.*$`)
)

func ClauseNine(text string) (AccessClause, error) {
	commonStart := commonIntro.FindStringIndex(text)
	specificStart := specificIntro.FindStringIndex(text)
	if commonStart == nil || specificStart == nil || specificStart[0] < commonStart[0] {
		return AccessClause{}, changed("la cláusula 9ª ya no lleva sus dos frases de requisitos comunes y específicos")
	}
	access := AccessClause{}
	for _, line := range strings.Split(text[commonStart[1]:specificStart[0]], "\n") {
		if line = strings.TrimSpace(line); line != "" {
			access.Common = append(access.Common, line)
		}
	}
	sections := sectionHeading.FindAllStringSubmatchIndex(text[specificStart[1]:], -1)
	tail := text[specificStart[1]:]
	for i, s := range sections {
		end := len(tail)
		if i+1 < len(sections) {
			end = sections[i+1][0]
		}
		access.Sections = append(access.Sections, SpecificSection{
			Letter:  tail[s[2]:s[3]],
			Heading: strings.TrimSpace(strings.TrimSuffix(tail[s[4]:s[5]], ".")),
			Lines:   linesOf(tail[s[1]:end]),
		})
	}
	return access, nil
}

// linesOf splits one region into its published lines, without the empty
// ones.
func linesOf(region string) []string {
	lines := make([]string, 0, 8)
	for _, line := range strings.Split(region, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// cleanSealNoise removes the PortaFirmas noise blocks of the capture, the
// leftover seal hashes and the bare page numbers, and nothing else.
func cleanSealNoise(text string) string {
	text = portafirmasNoise.ReplaceAllString(text, "\n")
	text = sealHashLine.ReplaceAllString(text, "")
	return barePageNumber.ReplaceAllString(text, "")
}

// clauseText folds the clause body into its published lines, without the
// empty ones, joined with line breaks.
func clauseText(body string) string {
	return strings.Join(linesOf(body), "\n")
}
