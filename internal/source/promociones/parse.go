package promociones

// This file parses ONE news piece of the portal (VIV-03): the captured
// shape of testdata/promociones/ (SPIKE-14) — a Drupal noticias page,
// node-type-noticias, whose body lives in field-name-field-noticia-
// contenido (not field-name-body), whose dateline is written inside the
// first paragraph of the body («Alicante, 31 de marzo de 2026.») and
// whose machine date is the article:published_time meta of the head.
// The two dates are served as they are published, never one corrected
// by the other (L5). A news piece that loses a part its capture
// documents is a source_changed failure, never a shorter answer
// (source_changed).

import (
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/filter"
)

// blockTagNews and inlineTagNews split the markup of the body field:
// block elements open a new line of the answer, inline elements are
// dropped so their text stays joined to the sentence it belongs to.
var (
	blockTagNews  = regexp.MustCompile(`(?i)<(/?)(p|li|ul|ol|div|h[1-6]|br|tr|table)\b[^>]*/?>`)
	inlineTagNews = regexp.MustCompile(`<[^>]*>`)
)

// wsRunsNews folds the whitespace runs the markup carries into single
// spaces.
var wsRunsNews = regexp.MustCompile(`\s+`)

// trimRunsNews folds the whitespace runs of one line into single spaces
// and trims its ends.
func trimRunsNews(line string) string {
	return strings.TrimSpace(wsRunsNews.ReplaceAllString(line, " "))
}

// unescapeNews decodes the HTML entities of a captured value.
func unescapeNews(s string) string { return html.UnescapeString(s) }

// News is one parsed news piece: what the page publishes, with its two
// dates as they are published.
type News struct {
	// Title is the dc:title of the news, verbatim.
	Title string
	// BodyLines are the published lines of the body field, in page
	// order, verbatim: the dateline paragraph first.
	BodyLines []string
	// Dateline is the date the news writes inside the text (its first
	// paragraph), as AAAA-MM-DD; empty when the text carries none.
	Dateline string
	// PublishedAt is the article:published_time stamp of the head
	// (RFC3339 with offset); empty when the head carries none (P-04).
	PublishedAt string
}

// The shape of the captured news (testdata/promociones/, SPIKE-14):
// node-type-noticias, the title in dc:title, the machine date in
// article:published_time, the body in the field-noticia-contenido item
// and the dateline inside the text.
var (
	newsNodeType  = regexp.MustCompile(`node-type-noticias`)
	newsDCTitle   = regexp.MustCompile(`<span property="dc:title" content="([^"]*)"`)
	newsPublished = regexp.MustCompile(`<meta property="article:published_time" content="([^"]+)"`)
	newsBodyField = regexp.MustCompile(`(?s)field-name-field-noticia-contenido.*?<div class="field-item[^"]*">(.*?)</div></div></div>`)
)

// newsDateline matches the date the news writes inside the text, over
// the folded line so the exact spacing never hides it: «Alicante, 13 de
// marzo de 2025.» y «Alicante, 12 de enero de 2026 .» both fold onto
// the same shape.
var newsDateline = regexp.MustCompile(`alicante,\s*(\d{1,2})\s+de\s+([a-zñ]+)\s+de\s+(\d{4})`)

// newsMonths maps the Spanish month names the dateline publishes.
var newsMonths = map[string]int{
	"enero": 1, "febrero": 2, "marzo": 3, "abril": 4, "mayo": 5, "junio": 6,
	"julio": 7, "agosto": 8, "septiembre": 9, "setiembre": 9, "octubre": 10,
	"noviembre": 11, "diciembre": 12,
}

// ParseNews parses one news page into its shape. A page that lost a part
// its capture documents — the content type, the title, the body field or
// the machine date — is a source_changed failure (exit 7), never a
// half-filled answer that looks like data (P-04). An absent dateline
// inside the text does not stop the parse: the meta date is served and
// the text date stays empty, as the capture documents.
func ParseNews(body []byte) (News, error) {
	if !newsNodeType.Match(body) {
		return News{}, changedNews("la noticia ya no es una noticia (node-type-noticias)")
	}
	title := newsDCTitle.FindSubmatch(body)
	if title == nil {
		return News{}, changedNews("la noticia ya no lleva su título en dc:title")
	}
	n := News{Title: collapseNews(string(title[1]))}
	if n.Title == "" {
		return News{}, changedNews("el título de la noticia sale vacío")
	}
	field := newsBodyField.FindSubmatch(body)
	if field == nil {
		return News{}, changedNews("la noticia ya no lleva su cuerpo en field-name-field-noticia-contenido")
	}
	n.BodyLines = richLinesNews(field[1])
	if len(n.BodyLines) == 0 {
		return News{}, changedNews("el cuerpo de la noticia sale vacío")
	}
	n.Dateline = newsDatelineOf(n.BodyLines)
	if stamp := newsPublished.FindSubmatch(body); stamp != nil {
		n.PublishedAt = string(stamp[1])
	}
	if n.PublishedAt == "" {
		return News{}, changedNews("la noticia ya no lleva su fecha de publicación (article:published_time)")
	}
	if _, err := time.Parse(time.RFC3339, n.PublishedAt); err != nil {
		return News{}, changedNews("la fecha de publicación de la noticia ya no es legible: " + n.PublishedAt)
	}
	return n, nil
}

// ParseNewsDateline answers the date the news writes inside the text,
// as AAAA-MM-DD; empty when the text carries none. Exported for the
// vigilance of VIV-05, which compares the dateline the text publishes
// with the machine stamp without correcting one with the other (L5).
func ParseNewsDateline(lines []string) string { return newsDatelineOf(lines) }

// newsDatelineOf reads the dateline of the published lines: the first
// one that carries the published form.
func newsDatelineOf(lines []string) string {
	for _, line := range lines {
		match := newsDateline.FindStringSubmatch(filter.Fold(line))
		if match == nil {
			continue
		}
		month, ok := newsMonths[match[2]]
		if !ok {
			continue
		}
		day, err := strconv.Atoi(match[1])
		if err != nil {
			continue
		}
		return match[3] + "-" + pad2News(month) + "-" + pad2News(day)
	}
	return ""
}

// richLinesNews splits the markup of the body field into its published
// lines: block elements are the line boundaries, inline tags are
// dropped, empty lines carry no text and are dropped, and every served
// string keeps the source's own wording byte for byte (P-04).
func richLinesNews(block []byte) []string {
	text := blockTagNews.ReplaceAll(block, []byte("\n"))
	text = inlineTagNews.ReplaceAll(text, nil)
	lines := make([]string, 0, 16)
	for _, raw := range splitLinesNews(string(text)) {
		line := trimRunsNews(collapseNews(raw))
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// collapseNews decodes the entities of a captured value, drops the tags
// it may embed and folds the whitespace runs (including the &nbsp; the
// dateline may carry) into single spaces.
func collapseNews(s string) string {
	var b strings.Builder
	text := strings.ReplaceAll(unescapeNews(s), "\u00a0", " ")
	text = inlineTagNews.ReplaceAllString(text, "")
	for _, r := range text {
		switch r {
		case '\n', '\r', '\t':
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	return trimRunsNews(b.String())
}

// splitLinesNews splits the markup into its lines.
func splitLinesNews(text string) []string { return strings.Split(text, "\n") }

// pad2News renders a number with two digits.
func pad2News(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// changedNews is the source_changed failure of a captured news piece
// (exit 7): a news that lost its documented shape is a finding for a
// person, never a shorter answer.
func changedNews(detail string) error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: la noticia de las promociones de vivienda ya no responde como antes. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=La+noticia+de+las+promociones+ha+cambiado")
	e.Detail = detail
	return e
}
