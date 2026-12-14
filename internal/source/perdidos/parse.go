package perdidos

// This file parses the lost-property contenidos page (the captured shape
// of testdata/perdidos/objetos-perdidos.html): a Drupal page of content
// type node-type-contenidos whose body field carries the whole answer of
// the `lost-found` row. A body that stops matching the capture stops the
// parse with the source_changed error instead of returning a half-filled
// page that looks like data (P-04); every served string keeps the page's
// own wording byte for byte (P-04).

import (
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// Page is the parsed outcome of one read of the page, with the freshness
// data the response envelope needs (P-08). The page publishes no phone of
// its own for the office and no fees: what it does not publish is never
// invented here (P-04); internal/app says it in meta.notice (L5).
type Page struct {
	// Title is the h1 of the page, verbatim.
	Title string
	// Procedure is the procedure as the page publishes it, one item per
	// published paragraph before the «Horario» heading, verbatim. The
	// announcement of the online portal is one of these paragraphs: it
	// stays verbatim in the list and its fact is OnlineQueryAnnounced.
	Procedure []string
	// Hours are the attention hours as the page publishes them, one item
	// per line of the «Horario» section except the office line, verbatim.
	Hours []string
	// Office is the office line of the «Horario» section, verbatim: the
	// address the page writes for the office.
	Office string
	// OnlineQueryAnnounced is the fact that the page announces an online
	// query portal («En breve dispondremos de un portal on line…»): a fact
	// about the page, never the availability of the query (L5). Nil means
	// the page says nothing about it at all, which is not the same as
	// saying it does not exist.
	OnlineQueryAnnounced *bool
	// PublishedAt is the og:updated_time stamp (RFC3339 with offset);
	// ChangedAt is the day the sidebar's «Última actualización» carries
	// (AAAA-MM-DD). An absent stamp stays empty (P-04).
	PublishedAt string
	ChangedAt   string
	// RetrievedAt, AgeSeconds, Stale and FromCache are the freshness stamps
	// of internal/httpx.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// nodeType is the marker of a contenidos page: a page without it is no
// longer the content type this parser answers for.
var nodeType = regexp.MustCompile(`node-type-contenidos`)

// pageTitle is the h1 of the page.
var pageTitle = regexp.MustCompile(`(?s)<h1[^>]*id="page-title"[^>]*>(.*?)</h1>`)

// publishedMeta is the og:updated_time stamp of the page.
var publishedMeta = regexp.MustCompile(`<meta property="og:updated_time" content="([^"]+)"`)

// bodyField is the body field of the contenidos page; the first field-item
// carries the whole content of the page. The value carries no nested
// `<div>`, so the non-greedy match ends at the field-item's own closing
// tag.
var bodyField = regexp.MustCompile(`(?s)<div class="field field-name-body[^"]*">.*?<div class="field-item[^"]*">(.*?)</div>`)

// The block shapes of the body, as the capture publishes them: paragraphs
// of procedure, then the «Horario» heading, then one list whose lines are
// the attention hours, the closed days and the office.
var (
	// paragraphRe reads one paragraph of the body.
	paragraphRe = regexp.MustCompile(`(?s)<p[^>]*>(.*?)</p>`)

	// horarioHeadingRe locates the «Horario» heading that ends the
	// procedure paragraphs.
	horarioHeadingRe = regexp.MustCompile(`(?s)<h2>\s*Horario\s*</h2>`)

	// scheduleListRe reads the list the «Horario» heading introduces.
	scheduleListRe = regexp.MustCompile(`(?s)<h2>\s*Horario\s*</h2>\s*<ul>(.*?)</ul>`)

	// itemRe isolates one bullet of the schedule list.
	itemRe = regexp.MustCompile(`(?s)<li[^>]*>(.*?)</li>`)

	// attentionMarker is the wording of the attention-hours line.
	attentionMarker = "Atención presencial en las oficinas"

	// officeMarker is the wording of the office line.
	officeMarker = "Oficina situada en"

	// onlineMarker is the wording of the announcement the page publishes
	// about the online query portal («en breve»).
	onlineMarker = "portal on line"
)

// parsePage parses one page into its procedure, hours, office and the
// announcement fact. retrievedAt is the fetch moment the caller stamps.
// A page without the body, the procedure, the «Horario» section, the
// office or the announcement the capture documents stops with
// source_changed instead of serving a partial answer (P-04).
func parsePage(body []byte, retrievedAt time.Time) (Page, error) {
	if !nodeType.Match(body) {
		return Page{}, changed("la página ya no es un contenido (node-type-contenidos)")
	}
	title := pageTitle.FindSubmatch(body)
	if title == nil {
		return Page{}, changed("la página ya no lleva su título (h1#page-title)")
	}
	page := Page{Title: cleanText(string(title[1])), RetrievedAt: retrievedAt}
	if page.Title == "" {
		return Page{}, changed("la página lleva el título vacío")
	}
	if stamp := publishedMeta.FindSubmatch(body); stamp != nil {
		page.PublishedAt = string(stamp[1])
	}
	if changedAt := changedReg.FindSubmatch(body); changedAt != nil {
		page.ChangedAt = changedDay(string(changedAt[1]), string(changedAt[2]), string(changedAt[3]))
	}
	bodyFieldMatch := bodyField.FindSubmatch(body)
	if bodyFieldMatch == nil {
		return Page{}, changed("la página ya no lleva su cuerpo (field-name-body)")
	}
	content := string(bodyFieldMatch[1])

	horario := horarioHeadingRe.FindStringIndex(content)
	if horario == nil {
		return Page{}, changed("la página ya no lleva su sección «Horario» con la forma capturada")
	}
	procedureHTML, scheduleHTML := content[:horario[0]], content[horario[0]:]

	for _, m := range paragraphRe.FindAllStringSubmatch(string(procedureHTML), -1) {
		text := cleanText(m[1])
		if text == "" {
			continue
		}
		page.Procedure = append(page.Procedure, text)
	}
	if len(page.Procedure) == 0 {
		return Page{}, changed("la página ya no publica ningún párrafo de procedimiento")
	}
	// The announcement of the online portal is a promise the page makes, not
	// a datum the command serves: a page that stops promising it has not
	// changed its shape, it may have delivered the service. The fact is
	// reported as it is — announced, or nothing said — and the change is the
	// one the `service-online` vigilance watches for.
	for _, p := range page.Procedure {
		if strings.Contains(p, onlineMarker) {
			announced := true
			page.OnlineQueryAnnounced = &announced
			break
		}
	}

	list := scheduleListRe.FindStringSubmatch(string(scheduleHTML))
	if list == nil {
		return Page{}, changed("la sección «Horario» ya no lleva su lista con la forma capturada")
	}
	for _, item := range itemRe.FindAllStringSubmatch(list[1], -1) {
		text := cleanText(item[1])
		switch {
		case text == "":
			continue
		case strings.Contains(text, officeMarker):
			// The office line is the sheet's own answer to «dónde»: it is
			// served as its own field, never folded into the hours.
			page.Office = text
		case strings.Contains(text, attentionMarker) || strings.Contains(strings.ToLower(text), "cerrado"):
			page.Hours = append(page.Hours, text)
		default:
			return Page{}, changed("la lista del «Horario» lleva una línea que la forma capturada no publica")
		}
	}
	if len(page.Hours) == 0 {
		return Page{}, changed("la sección «Horario» ya no lleva ninguna línea de horario legible")
	}
	if page.Office == "" {
		return Page{}, changed("la sección «Horario» ya no lleva la línea de la oficina con la forma capturada")
	}
	return page, nil
}

// changedReg is the sidebar's «Última actualización» (dd/mm/yyyy).
var changedReg = regexp.MustCompile(`(?s)views-field-changed.*?<span class="field-content">([0-9]{2})/([0-9]{2})/([0-9]{4})</span>`)

// changedDay renders dd/mm/yyyy as the day the page means, day-first and
// never reordered (P-04). A day outside the calendar keeps the field empty.
func changedDay(d, m, y string) string {
	t, err := time.Parse("02/01/2006", d+"/"+m+"/"+y)
	if err != nil {
		return ""
	}
	return t.Format("2006-01-02")
}

// cleanText strips the tags of one published fragment, unescapes its
// entities and folds the whitespace runs the HTML carries into single
// spaces, keeping the wording byte for byte otherwise (P-04).
func cleanText(s string) string {
	s = strings.ReplaceAll(s, "<br />", " ")
	s = strings.ReplaceAll(s, "<br>", " ")
	s = tagRe.ReplaceAllString(s, " ")
	s = entityRe.ReplaceAllStringFunc(s, unescapeEntity)
	return strings.Join(strings.Fields(s), " ")
}

// entityRe matches the numeric and named HTML entities the page uses.
var entityRe = regexp.MustCompile(`&(nbsp|amp|lt|gt|quot|#160|#0*39);`)

// tagRe matches one HTML tag of a published fragment.
var tagRe = regexp.MustCompile(`<[^>]*>`)

// unescapeEntity maps one entity match onto its text.
func unescapeEntity(m string) string {
	switch m {
	case "&nbsp;", "&#160;":
		return " "
	case "&amp;":
		return "&"
	case "&lt;":
		return "<"
	case "&gt;":
		return ">"
	case "&quot;":
		return `"`
	case "&#039;", "&#39;":
		return "'"
	}
	return m
}

// changed is the source_changed error of the page (exit 7): a page that
// changed shape is a finding for a person, never a shorter answer. The
// message carries the pre-filled issue link of §6.3.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, changedMessage)
	e.Detail = detail
	return e
}
