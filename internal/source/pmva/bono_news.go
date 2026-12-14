package pmva

// This file parses the news of the municipal Bono Alquiler Joven call
// (the captured shape of testdata/convocatorias/bono-noticia.html, VIV-04,
// 2026-12-14): a Drupal noticias page whose body lives in
// field-name-field-noticia-contenido (not field-name-body) and publishes
// the amount, the conditions, the deadline with its two dates and the
// submission channel, plus the bases PDF it links. Every served line is
// the news's own wording, verbatim (P-04); a news piece that lost a part
// its capture documents stops the parse with source_changed, never a
// half-filled answer that looks like data.

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/filter"
)

// BonoNewsURL is the canonical URL of the news of the call: the identity
// the attribution and the legal row name (the capture README, SPIKE-14 §4).
const BonoNewsURL = "https://www.alicante.es/es/noticias/bases-ayudas-destinadas-al-alquiler-vivienda"

// BonoBasesPath is the path of the bases PDF the news publishes, under the
// canonical host.
const BonoBasesPath = "/sites/default/files/documentos/202605/bases-aprobadas-jgl-28-04-2026.pdf"

// BonoBasesURL is the canonical URL of the bases PDF.
const BonoBasesURL = "https://www.alicante.es" + BonoBasesPath

// BonoNews is the parsed news of the call, with the freshness data the
// response envelope needs (P-08).
type BonoNews struct {
	// Title is the dc:title of the news, verbatim.
	Title string
	// Amount is the published amount line, verbatim.
	Amount string
	// Conditions are the published condition lines, verbatim: the body
	// lines that are neither the amount nor the deadline.
	Conditions []string
	// Deadline is the published deadline line, verbatim: it carries the
	// two dates and the submission channel the news publishes.
	Deadline string
	// OpenFrom and OpenTo are the two dates the deadline publishes, as
	// AAAA-MM-DD.
	OpenFrom string
	OpenTo   string
	// Links are the published related links, verbatim: the submission
	// channels the news hands to the person.
	Links []DocumentLink
	// BasesLink is the published bases PDF link.
	BasesLink DocumentLink
	// PublishedAt is the article:published_time stamp of the news
	// (RFC3339 with offset); an absent stamp stays empty (P-04).
	PublishedAt string
	// RetrievedAt, Stale and FromCache are the freshness stamps of
	// internal/httpx.
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// The shape of the captured news (testdata/convocatorias/bono-noticia.html):
// node-type-noticias, the title in dc:title, the machine dates in
// article:published_time, the body in the field-noticia-contenido item, the
// bases in the documentación complementaria and the channels in the
// field-enlace list.
var (
	nodeTypeNoticias = regexp.MustCompile(`node-type-noticias`)
	newsTitle        = regexp.MustCompile(`<span property="dc:title" content="([^"]*)"`)
	newsPublished    = regexp.MustCompile(`<meta property="article:published_time" content="([^"]+)"`)
	bonoBodyField    = regexp.MustCompile(`(?s)field-name-field-noticia-contenido.*?<div class="field-item[^"]*">(.*?)</div></div></div>`)
	basesDocField    = regexp.MustCompile(`(?s)field-name-field-vista-info-complementaria.*?<a href="([^"]+\.pdf)"[^>]*>(.*?)</a>`)
	relatedLinks     = regexp.MustCompile(`(?s)field-name-field-enlace.*?<div class="field-items">(.*?)</div></div></div>`)
	relatedLink      = regexp.MustCompile(`(?s)<a[^>]+href="([^"]+)"[^>]*>(.*?)</a>`)
)

// deadlineDates matches the two dates the published deadline line carries,
// over the folded line so an accent or a case never hides them.
var deadlineDates = regexp.MustCompile(`del\s+(\d{1,2})\s+de\s+([a-zñ]+)\s+de\s+(\d{4})\s+al\s+(\d{1,2})\s+de\s+([a-zñ]+)\s+de\s+(\d{4})`)

// bonoMonths maps the Spanish month names the deadline line publishes.
var bonoMonths = map[string]int{
	"enero": 1, "febrero": 2, "marzo": 3, "abril": 4, "mayo": 5, "junio": 6,
	"julio": 7, "agosto": 8, "septiembre": 9, "setiembre": 9, "octubre": 10,
	"noviembre": 11, "diciembre": 12,
}

// The folded stems that classify the published body lines: the amount line
// and the deadline line carry them in the capture; the rest of the body is
// the published conditions, verbatim.
var (
	amountStem   = "cuantia de las ayudas"
	deadlineStem = "plazo para presentacion de solicitudes"
)

// bonoNewsChangedMessage is the changed-web message the Bono news answers
// with, exported for the use-case layer that composes answers around the
// source (VIV-04).
const BonoNewsChangedMessage = changedMessage

// parseBonoNews parses one news page into its shape. A news without its
// body field, its amount line, its deadline line with the two dates, its
// conditions, its bases link or its publication stamp is a changed web
// (exit 7), never a shorter answer (P-04): the stamp is the status date
// the call item carries.
func parseBonoNews(body []byte) (BonoNews, error) {
	if !nodeTypeNoticias.Match(body) {
		return BonoNews{}, changed("la noticia ya no es una noticia (node-type-noticias)")
	}
	title := newsTitle.FindSubmatch(body)
	if title == nil {
		return BonoNews{}, changed("la noticia ya no lleva su título en dc:title")
	}
	bono := BonoNews{Title: collapse(string(title[1]))}
	if bono.Title == "" {
		return BonoNews{}, changed("el título de la noticia sale vacío")
	}
	field := bonoBodyField.FindSubmatch(body)
	if field == nil {
		return BonoNews{}, changed("la noticia ya no lleva su cuerpo en field-name-field-noticia-contenido")
	}
	lines := richLines(field[1])
	for _, line := range lines {
		folded := filter.Fold(line)
		switch {
		case strings.Contains(folded, amountStem):
			if bono.Amount != "" {
				return BonoNews{}, changed("la noticia lleva dos líneas de cuantía")
			}
			bono.Amount = line
		case strings.Contains(folded, deadlineStem):
			if bono.Deadline != "" {
				return BonoNews{}, changed("la noticia lleva dos líneas de plazo")
			}
			bono.Deadline = line
			from, to, err := bonoDeadlineDates(line)
			if err != nil {
				return BonoNews{}, err
			}
			bono.OpenFrom, bono.OpenTo = from, to
		default:
			bono.Conditions = append(bono.Conditions, line)
		}
	}
	if bono.Amount == "" {
		return BonoNews{}, changed("la noticia ya no publica su línea de cuantía")
	}
	if bono.Deadline == "" {
		return BonoNews{}, changed("la noticia ya no publica su línea de plazo")
	}
	if len(bono.Conditions) == 0 {
		return BonoNews{}, changed("la noticia ya no publica sus condiciones")
	}
	bases := basesDocField.FindSubmatch(body)
	if bases == nil {
		return BonoNews{}, changed("la noticia ya no enlaza las bases PDF en su documentación")
	}
	bono.BasesLink = DocumentLink{URL: collapse(string(bases[1])), Label: collapse(string(bases[2]))}
	if links := relatedLinks.FindSubmatch(body); links != nil {
		for _, match := range relatedLink.FindAllStringSubmatch(string(links[1]), -1) {
			url, label := collapse(match[1]), collapse(match[2])
			if url == "" || label == "" {
				continue
			}
			bono.Links = append(bono.Links, DocumentLink{Label: label, URL: url})
		}
	}
	if len(bono.Links) == 0 {
		return BonoNews{}, changed("la noticia ya no lleva sus enlaces de presentación")
	}
	if stamp := newsPublished.FindSubmatch(body); stamp != nil {
		bono.PublishedAt = string(stamp[1])
	}
	if bono.PublishedAt == "" {
		return BonoNews{}, changed("la noticia ya no lleva su fecha de publicación (article:published_time)")
	}
	if _, err := time.Parse(time.RFC3339, bono.PublishedAt); err != nil {
		return BonoNews{}, changed("la fecha de publicación de la noticia ya no es legible: " + bono.PublishedAt)
	}
	return bono, nil
}

// bonoDeadlineDates reads the two dates the deadline line publishes, as
// AAAA-MM-DD. A deadline without both dates in the published form is a
// changed web, never a guessed date (P-04).
func bonoDeadlineDates(line string) (string, string, error) {
	match := deadlineDates.FindStringSubmatch(filter.Fold(line))
	if match == nil {
		return "", "", changed("la línea de plazo de la noticia ya no lleva sus dos fechas («del D de MES de AAAA al D de MES de AAAA»)")
	}
	fromMonth, ok := bonoMonths[match[2]]
	if !ok {
		return "", "", changed("el mes de inicio del plazo de la noticia no se puede leer: " + match[2])
	}
	toMonth, ok := bonoMonths[match[5]]
	if !ok {
		return "", "", changed("el mes de fin del plazo de la noticia no se puede leer: " + match[5])
	}
	fromDay, err := strconv.Atoi(match[1])
	if err != nil {
		return "", "", changed("el día de inicio del plazo de la noticia no se puede leer: " + match[1])
	}
	toDay, err := strconv.Atoi(match[4])
	if err != nil {
		return "", "", changed("el día de fin del plazo de la noticia no se puede leer: " + match[4])
	}
	return fmtDay(match[3], fromMonth, fromDay), fmtDay(match[6], toMonth, toDay), nil
}

// fmtDay renders one parsed calendar day as AAAA-MM-DD, the form the
// published dates of the answer carry.
func fmtDay(year string, month, day int) string {
	return year + "-" + pad2(month) + "-" + pad2(day)
}

// pad2 renders a number with two digits.
func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
