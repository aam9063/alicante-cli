package grua

// This file parses one trámite sheet (the captured shape of
// testdata/grua/retirada-deposito-mal-estacionado.html): a Drupal page of
// content type node-type-tramites whose fields carry the answer of the
// `towing` row. A body that stops matching the capture stops the parse
// with the source_changed error instead of returning a half-filled sheet
// that looks like data (P-04); every served string keeps the sheet's own
// wording byte for byte (P-04), and the fees are cited, never computed
// (L3 of DIA-06).

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// FeeGroup is one group of published fees with the heading the sheet
// itself writes for it («Retiradas de vehículos de la vía pública.»,
// «Cuotas por almacenaje de vehículos.»). The lines are the sheet's own
// `<li>` texts, verbatim: nothing is summed, rounded or selected by case
// (L3); the case is the person's to choose.
type FeeGroup struct {
	// Heading is the group's own heading, verbatim.
	Heading string
	// Lines are the published fee lines of the group, one per `<li>`,
	// verbatim.
	Lines []string
}

// Annex is one published annex link of the sheet (the PDF of the
// withdrawal authorisation), as the sheet writes it.
type Annex struct {
	// Label is the anchor text of the link, verbatim.
	Label string
	// URL is the link target exactly as the sheet publishes it.
	URL string
}

// Sheet is the parsed outcome of one read of the trámite sheet, with the
// freshness data the response envelope needs (P-08). The depot's opening
// hours are NOT here: the sheet publishes none, and the schedule lives in
// the depot's own facility sheet (testdata/grua/deposito-municipal-vehiculos-babel.html),
// which internal/app reads through the `places` index path (DIA-06 L4).
type Sheet struct {
	// Title is the h1 of the page, verbatim.
	Title string
	// Where is the published sentence that names the depot and its
	// address, verbatim: the sheet's own answer to «dónde».
	Where string
	// FeesIntro is the sentence the sheet writes before its tariffs,
	// verbatim.
	FeesIntro string
	// Fees are the published tariffs, grouped by the sheet's own headings,
	// every line verbatim (L3).
	Fees []FeeGroup
	// Ordinance is the sheet's own remission to the fiscal ordinance, the
	// text where the tariffs govern, verbatim.
	Ordinance string
	// Documentation is the list the sheet publishes in its
	// «Documentación a presentar» field, one item per `<li>`, verbatim.
	Documentation []string
	// Annexes are the published annex links of the sheet (the PDF).
	Annexes []Annex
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

// nodeType is the marker of a trámite sheet: a page without it is no
// longer the content type this parser answers for.
var nodeType = regexp.MustCompile(`node-type-tramites`)

// pageTitle is the h1 of the sheet.
var pageTitle = regexp.MustCompile(`(?s)<h1[^>]*id="page-title"[^>]*>(.*?)</h1>`)

// publishedMeta is the og:updated_time stamp of the page.
var publishedMeta = regexp.MustCompile(`<meta property="og:updated_time" content="([^"]+)"`)

// fieldLocates a field of the sheet by its class name; the first
// field-item carries the value. The value of these fields carries no
// nested `<div>`, so the non-greedy match ends at the field-item's own
// closing tag.
func fieldRegex(field string) *regexp.Regexp {
	return regexp.MustCompile(`(?s)<div class="field field-name-` + field + `[^"]*">.*?<div class="field-item[^"]*">(.*?)</div>`)
}

var (
	descripcionField = fieldRegex(`field-tramite-descripcion`)
	documentacionReg = fieldRegex(`field-tramite-documentacion`)
	anexosReg        = fieldRegex(`field-tramite-anexos`)
)

// The block shapes of the description field, as the capture publishes
// them: one paragraph naming the depot, the tariffs sentence, the first
// fee group introduced by its own `<li>` heading, the second group under
// its `<h2>`, and the remission to the fiscal ordinance.
var (
	// depotParagraphRe reads the paragraph that names the depot and its
	// address («Depósito Municipal de Vehículos de la calle Metalurgias
	// s/n»): the sheet's own answer to «dónde».
	depotParagraphRe = regexp.MustCompile(`(?s)<p>\s*Diríjase al Depósito Municipal de Vehículos (.*?)</p>`)

	// feesIntroRe reads the sentence the sheet writes before its tariffs.
	feesIntroRe = regexp.MustCompile(`(?s)<p><strong>\s*La cuota tributaria exigida (.*?)</strong></p>`)

	// removalGroupRe reads the first fee group: the `<ul>` whose first
	// `<li>` is the group's own heading, followed by the group's lines.
	removalGroupRe = regexp.MustCompile(`(?s)<ul>\s*<li>\s*Retiradas de vehículos de la vía pública\.(.*?)</li>(.*?)</ul>`)

	// storageGroupRe reads the second fee group: its `<h2>` heading and
	// the `<ul>` that follows it.
	storageGroupRe = regexp.MustCompile(`(?s)<h2>\s*Cuotas por almacenaje de vehículos\.(.*?)</h2>\s*<ul>(.*?)</ul>`)

	// ordinanceRe reads the sheet's own remission to the fiscal ordinance.
	ordinanceRe = regexp.MustCompile(`(?s)<p>\s*(Para más información, consulte la ordenanza fiscal.*?)</p>`)

	// itemRe isolates one bullet of a list.
	itemRe = regexp.MustCompile(`(?s)<li[^>]*>(.*?)</li>`)

	// annexLinkRe reads one published annex link of the anexos field.
	annexLinkRe = regexp.MustCompile(`<a[^>]+href="([^"]+)"[^>]*>(.*?)</a>`)

	// changedReg is the sidebar's «Última actualización» (dd/mm/yyyy).
	changedReg = regexp.MustCompile(`(?s)views-field-changed.*?<span class="field-content">([0-9]{2})/([0-9]{2})/([0-9]{4})</span>`)
)

// parseSheet parses one trámite sheet into its raw shape. A missing title,
// a foreign content type, or a body that lost any of the parts the answer
// serves (where, fees, remission, documentation, annexes) is a changed web
// (exit 7), never a shorter sheet (P-04).
func parseSheet(body []byte, retrievedAt time.Time) (Sheet, error) {
	if !nodeType.Match(body) {
		return Sheet{}, changed("la página ya no es una ficha de trámite (node-type-tramites)")
	}
	title := pageTitle.FindSubmatch(body)
	if title == nil {
		return Sheet{}, changed("la ficha ya no lleva su título (h1#page-title)")
	}
	sheet := Sheet{Title: cleanText(string(title[1])), RetrievedAt: retrievedAt}
	if sheet.Title == "" {
		return Sheet{}, changed("la ficha lleva el título vacío")
	}
	if stamp := publishedMeta.FindSubmatch(body); stamp != nil {
		sheet.PublishedAt = string(stamp[1])
	}
	if changed := changedReg.FindSubmatch(body); changed != nil {
		sheet.ChangedAt = changedDay(string(changed[1]), string(changed[2]), string(changed[3]))
	}
	description := descripcionField.FindSubmatch(body)
	if description == nil {
		return Sheet{}, changed("la ficha ya no lleva su campo de descripción (field-tramite-descripcion)")
	}
	desc := string(description[1])

	where := depotParagraphRe.FindStringSubmatch(desc)
	if where == nil {
		return Sheet{}, changed("la descripción ya no lleva la frase con la dirección del depósito con la forma capturada")
	}
	sheet.Where = cleanText("<p>Diríjase al Depósito Municipal de Vehículos " + where[1] + "</p>")
	if sheet.Where == "" {
		return Sheet{}, changed("la frase de la dirección del depósito sale vacía")
	}

	intro := feesIntroRe.FindStringSubmatch(desc)
	if intro == nil {
		return Sheet{}, changed("la descripción ya no lleva la frase de las tarifas con la forma capturada")
	}
	sheet.FeesIntro = cleanText("<p><strong>La cuota tributaria exigida " + intro[1] + "</strong></p>")

	removal := removalGroupRe.FindStringSubmatch(desc)
	if removal == nil {
		return Sheet{}, changed("la descripción ya no lleva el grupo de tarifas de retirada con la forma capturada")
	}
	removalLines, err := linesOf(removal[2], "de retirada")
	if err != nil {
		return Sheet{}, err
	}
	sheet.Fees = append(sheet.Fees, FeeGroup{
		Heading: cleanText("Retiradas de vehículos de la vía pública."),
		Lines:   removalLines,
	})

	storage := storageGroupRe.FindStringSubmatch(desc)
	if storage == nil {
		return Sheet{}, changed("la descripción ya no lleva el grupo de cuotas de almacenaje con la forma capturada")
	}
	storageLines, err := linesOf(storage[2], "de almacenaje")
	if err != nil {
		return Sheet{}, err
	}
	sheet.Fees = append(sheet.Fees, FeeGroup{
		Heading: cleanText("Cuotas por almacenaje de vehículos."),
		Lines:   storageLines,
	})

	ordinance := ordinanceRe.FindStringSubmatch(desc)
	if ordinance == nil {
		return Sheet{}, changed("la descripción ya no lleva su remisión a la ordenanza fiscal con la forma capturada")
	}
	sheet.Ordinance = cleanText(ordinance[1])

	docField := documentacionReg.FindSubmatch(body)
	if docField == nil {
		return Sheet{}, changed("la ficha ya no lleva su campo de documentación (field-tramite-documentacion)")
	}
	documentation, err := linesOf(string(docField[1]), "de la documentación")
	if err != nil {
		return Sheet{}, err
	}
	sheet.Documentation = documentation

	annexField := anexosReg.FindSubmatch(body)
	if annexField == nil {
		return Sheet{}, changed("la ficha ya no lleva su campo de anexos (field-tramite-anexos)")
	}
	for _, link := range annexLinkRe.FindAllStringSubmatch(string(annexField[1]), -1) {
		label := cleanText(link[2])
		href := cleanText(link[1])
		if label == "" || href == "" {
			continue
		}
		sheet.Annexes = append(sheet.Annexes, Annex{Label: label, URL: href})
	}
	if len(sheet.Annexes) == 0 {
		return Sheet{}, changed("el campo de anexos ya no lleva ningún enlace legible")
	}
	return sheet, nil
}

// linesOf reads the `<li>` items of one published list; a list without
// readable items stops the parse: the lines are what the answer serves,
// and an empty one cannot be guessed (P-04).
func linesOf(list, label string) ([]string, error) {
	var lines []string
	for _, item := range itemRe.FindAllStringSubmatch(list, -1) {
		text := cleanText(item[1])
		if text == "" {
			continue
		}
		lines = append(lines, text)
	}
	if len(lines) == 0 {
		return nil, changed(fmt.Sprintf("la lista %s ya no lleva ningún ítem legible", label))
	}
	return lines, nil
}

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

// changed is the source_changed error of the sheet (exit 7): a page that
// changed shape is a finding for a person, never a shorter answer. The
// message carries the pre-filled issue link of §6.3.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, changedMessage)
	e.Detail = detail
	return e
}
