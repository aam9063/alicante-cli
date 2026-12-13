package zbe

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// FAQ is one numbered question of the page with the answer the page gives
// it, verbatim (P-04). The answer keeps the page's own paragraphs, one per
// line, and the links it publishes.
type FAQ struct {
	// Number is the number the page writes before the question.
	Number int
	// Question is the question, verbatim, without its number.
	Question string
	// Answer is the answer, verbatim, one page paragraph per line.
	Answer string
	// Links are the http(s) links the answer publishes, in page order and
	// without repeats.
	Links []string
}

// Page is the parsed outcome of one read of the page, with the freshness
// data the response envelope needs (P-08).
type Page struct {
	// Title is the title the page publishes for itself.
	Title string
	// FAQs are the numbered questions, in the order the page publishes them.
	FAQs []FAQ
	// UpdatedAt is the `og:updated_time` stamp the page publishes for
	// itself; nil when the page carries none (P-04).
	UpdatedAt *time.Time
	// RetrievedAt, AgeSeconds, Stale and FromCache are the freshness stamps
	// of internal/httpx.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// The shape of the page (capture
// testdata/zbe/preguntas-frecuentes-zbe-alicante.html, read in origin the
// 2026-12-13): Drupal 10, the title in the page header and one body field
// with a `<p>` per paragraph. The question is the paragraph whose content is
// only a `<strong>` starting with the number and a full stop; every
// following paragraph is its answer. A page that stops matching this shape
// stops the parse instead of being guessed into the model (P-04).
var (
	// pageTitleRe matches the title of the page in its header.
	pageTitleRe = regexp.MustCompile(`(?s)<h1[^>]*id="page-title"[^>]*>(.*?)</h1>`)

	// bodyStart marks the field that carries the published body; the body
	// runs to the closing of its three wrapper divs.
	bodyStart = `property="content:encoded">`

	// bodyEnd closes the wrapper divs of the field.
	bodyEnd = "</div></div></div>"

	// paragraphRe isolates one published paragraph.
	paragraphRe = regexp.MustCompile(`(?s)<p[^>]*>(.*?)</p>`)

	// strongSpanRe matches the bold run of a question header.
	strongSpanRe = regexp.MustCompile(`(?s)<strong>\s*(.+?)\s*</strong>`)

	// headerOutsideRe matches what may sit outside the bold run of a
	// question header: nothing, or the stray digits of the number the page
	// left out of the <strong>. The portal does exactly that in question 10
	// of the 2026-12-13 capture (`<p>1<strong>0. ¿Qué pasa si mi vehículo
	// es necesario…`), so a header is recognised by the bare number it
	// leaves outside and not by the bold run covering the whole paragraph.
	headerOutsideRe = regexp.MustCompile(`^\s*\d{0,3}\s*[.)]?\s*$`)

	// numberedRe matches the number and the question text of a header. The
	// separator after the number is mandatory: the page numbers its questions
	// «1. ¿…?», and without it a bare year inside a <strong> would be read as
	// a question number (JD-A-004).
	numberedRe = regexp.MustCompile(`^(\d{1,3})\s*[.)]\s*(.+)$`)

	// linkRe matches one href of the published answer.
	linkRe = regexp.MustCompile(`<a[^>]*href="(https?://[^"]+)"`)

	// updatedRe matches the self-published update stamp of the page.
	updatedRe = regexp.MustCompile(`<meta\s+property="og:updated_time"\s+content="([^"]+)"`)

	// tagRe matches one HTML tag of a published fragment.
	tagRe = regexp.MustCompile(`<[^>]*>`)

	// entityRe matches the numeric and named HTML entities the page uses.
	entityRe = regexp.MustCompile(`&(nbsp|amp|lt|gt|quot|#160|#0*39);`)
)

// parsePage parses one page into its title, its numbered questions and the
// update stamp. retrievedAt is the fetch moment the caller stamps. A page
// without the body field, without its title or whose questions are not
// strictly increasing stops with source_changed instead of serving a partial
// answer (P-04).
func parsePage(body []byte, retrievedAt time.Time) (Page, error) {
	html := string(body)
	page := Page{RetrievedAt: retrievedAt}

	if m := pageTitleRe.FindStringSubmatch(html); m != nil {
		page.Title = cleanText(m[1])
	}
	if page.Title == "" {
		return Page{}, changed("la página no lleva el título de la cabecera")
	}

	start := strings.Index(html, bodyStart)
	if start < 0 {
		return Page{}, changed("la página no lleva el cuerpo de contenido (" + bodyStart + ")")
	}
	rest := html[start+len(bodyStart):]
	end := strings.Index(rest, bodyEnd)
	if end < 0 {
		return Page{}, changed("el cuerpo de contenido no cierra donde publica la captura")
	}
	field := rest[:end]

	paragraphs := paragraphRe.FindAllStringSubmatch(field, -1)
	if len(paragraphs) == 0 {
		return Page{}, changed("el cuerpo de la página no lleva párrafos")
	}

	page.FAQs = parseFAQs(paragraphs)
	if len(page.FAQs) == 0 {
		return Page{}, changed("el cuerpo de la página no lleva ninguna pregunta numerada")
	}
	if err := checkNumbering(page.FAQs); err != nil {
		return Page{}, err
	}
	for i, faq := range page.FAQs {
		if faq.Answer == "" {
			return Page{}, changed(fmt.Sprintf("la pregunta %d no lleva respuesta", faq.Number))
		}
		if i == 0 && faq.Number == 0 {
			return Page{}, changed("la primera pregunta no lleva número")
		}
	}

	if m := updatedRe.FindStringSubmatch(html); m != nil {
		if stamp, err := time.Parse(time.RFC3339, m[1]); err == nil {
			page.UpdatedAt = &stamp
		}
	}
	return page, nil
}

// parseFAQs walks the paragraphs of the body: a paragraph that is only a
// <strong> with a number opens a question, and every other paragraph is one
// more paragraph of the answer in force. A paragraph before the first
// question is the deck of the page and is not part of any answer.
func parseFAQs(paragraphs [][]string) []FAQ {
	var faqs []FAQ
	for _, p := range paragraphs {
		raw := p[1]
		if number, question, ok := questionHeader(raw); ok {
			faqs = append(faqs, FAQ{Number: number, Question: question})
			continue
		}
		if len(faqs) == 0 {
			continue
		}
		text := cleanText(raw)
		if text == "" {
			continue
		}
		last := &faqs[len(faqs)-1]
		if last.Answer != "" {
			last.Answer += "\n"
		}
		last.Answer += text
		for _, m := range linkRe.FindAllStringSubmatch(raw, -1) {
			last.Links = appendLink(last.Links, m[1])
		}
	}
	return faqs
}

// questionHeader reads one paragraph as a question header: the number the
// page writes and the question itself. A header is a paragraph whose bold
// run carries the question and whose text outside the bold run is nothing or
// the bare digits of the number (the page leaves a «1» outside the <strong>
// of question 10 in the 2026-12-13 capture). Any other paragraph is prose
// and therefore part of the answer in force.
func questionHeader(raw string) (int, string, bool) {
	span := strongSpanRe.FindStringSubmatchIndex(raw)
	if span == nil {
		return 0, "", false
	}
	inner := cleanText(raw[span[2]:span[3]])
	outside := cleanText(raw[:span[0]] + raw[span[1]:])
	if !headerOutsideRe.MatchString(outside) {
		return 0, "", false
	}
	m := numberedRe.FindStringSubmatch(outside + inner)
	if m == nil {
		return 0, "", false
	}
	number, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, "", false
	}
	return number, strings.TrimSpace(m[2]), true
}

// checkNumbering fails when the questions do not come in strictly
// increasing order: the page numbers them, so a repeated or out-of-order
// number is a shape change and not something to serve as it came (P-04).
func checkNumbering(faqs []FAQ) error {
	last := 0
	for _, faq := range faqs {
		if faq.Number <= last {
			return changed(fmt.Sprintf("las preguntas de la página no van en orden creciente: %d después de %d", faq.Number, last))
		}
		last = faq.Number
	}
	return nil
}

// appendLink adds one published link unless the answer already carries it.
func appendLink(links []string, link string) []string {
	for _, have := range links {
		if have == link {
			return links
		}
	}
	return append(links, link)
}

// cleanText turns one published fragment into the text the page reads as:
// tags out, entities decoded and whitespace collapsed. The wording is never
// corrected (P-04).
func cleanText(s string) string {
	s = strings.ReplaceAll(s, "<br />", " ")
	s = strings.ReplaceAll(s, "<br>", " ")
	s = tagRe.ReplaceAllString(s, " ")
	s = entityRe.ReplaceAllStringFunc(s, unescapeEntity)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return strings.Join(strings.Fields(s), " ")
}

// unescapeEntity decodes the entities entityRe matches.
func unescapeEntity(entity string) string {
	switch entity {
	case "&nbsp;", "&#160;":
		return " "
	case "&amp;":
		return "&"
	case "&lt;":
		return "<"
	case "&gt;":
		return ">"
	case "&quot;":
		return "\""
	case "&#39;":
		return "'"
	}
	return entity
}

// changed builds the source_changed failure of the page with the detail that
// says which part of the shape moved.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, changedMessage)
	e.Detail = detail
	return e
}
