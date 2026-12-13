package equip

// This file parses one facility sheet (the captured shape of
// testdata/equip): a Drupal page of content type node-type-equipamientos
// whose fields the §4 vocabulary needs. A body that stops matching the
// capture stops the parse with the source_changed error instead of
// returning a half-filled sheet that looks like data (P-04); what a sheet
// does not publish stays empty and the mapping decides the null (P-04).

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// Ficha is one facility sheet in the raw shape of the portal: every field
// the capture publishes, verbatim, plus the sibling links the related
// block carries. The mapping onto the stored row belongs to the use-case
// layer (internal/app), not to this package.
type Ficha struct {
	// Slug is the /es/equipamientos/<slug> identifier of the sheet.
	Slug string
	// Title is the h1 of the page.
	Title string
	// Lineage is the published taxonomy, outermost first («Equipamientos
	// culturales», «Bibliotecas»).
	Lineage []string
	// Address fields, as the page divides them.
	StreetType string
	Street     string
	Number     string
	Floor      string
	PostalCode string
	// GuideURL is the Guía Urbana link exactly as the page publishes it;
	// Latitude and Longitude are the coordinates its query string carries.
	GuideURL  string
	Latitude  *float64
	Longitude *float64
	// Phones and Email are the contact details of the sheet.
	Phones []string
	Email  string
	// Schedule is the opening hours as the page writes them: one line per
	// block element (p, li), seasons and rooms included, verbatim.
	Schedule []string
	// Description is the free text of the sheet, one paragraph per line.
	Description string
	// Barrio is the district line of the sidebar.
	Barrio string
	// PublishedAt is the og:updated_time stamp (RFC3339 with offset);
	// ChangedAt is the day the sidebar's «Última actualización» carries
	// (AAAA-MM-DD). An absent stamp stays empty (P-04).
	PublishedAt string
	ChangedAt   string
	// Siblings are the /es/equipamientos/<slug> links of the sheet, in
	// page order, the sheet itself excluded: the inventory the walk
	// follows.
	Siblings []string
	// SHA256 is the identity of the body the sheet was parsed from; the
	// sync compares it to skip what the index already holds.
	SHA256 string
	// SourceURL, RetrievedAt, Stale and FromCache are the freshness data
	// of the fetch (P-08).
	SourceURL   string
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// nodeType is the marker of a facility sheet: a page without it is no
// longer the content type this parser answers for.
var nodeType = regexp.MustCompile(`node-type-equipamientos`)

// pageTitle is the h1 of every sheet.
var pageTitle = regexp.MustCompile(`(?s)<h1[^>]*id="page-title"[^>]*>(.*?)</h1>`)

// publishedMeta is the og:updated_time stamp of the page.
var publishedMeta = regexp.MustCompile(`<meta property="og:updated_time" content="([^"]+)"`)

// lineageItem matches one level of the published taxonomy, in document
// order; the level number of the class is the order the page means.
var lineageItem = regexp.MustCompile(`<span class="lineage-item lineage-item-level-(\d+)">([^<]*)</span>`)

// fieldLocates a field of the sheet by its class name; the first
// field-item carries the value.
func fieldRegex(field string) *regexp.Regexp {
	return regexp.MustCompile(`(?s)<div class="field field-name-` + field + `[^"]*">.*?<div class="field-item[^"]*">(.*?)</div>`)
}

// equipamientoTipo, horario, descripcion and the subfields of the ubicacion
// and contacto collections.
var (
	horarioField    = fieldRegex(`field-equipamiento-horario`)
	descripcionReg  = fieldRegex(`field-equipamiento-descripcion`)
	streetTypeReg   = fieldRegex(`field-ubicacion-tipocalle`)
	streetReg       = fieldRegex(`field-ubicacion-calle`)
	numberReg       = fieldRegex(`field-ubicacion-numero`)
	floorReg        = fieldRegex(`field-ubicacion-piso`)
	postalCodeReg   = fieldRegex(`field-ubicacion-codigo-postal`)
	guideURLOverall = fieldRegex(`field-ubicacion-guia-urbana`)
	phoneReg        = fieldRegex(`field-ubicacion-telefono`)
	emailReg        = fieldRegex(`field-contacto-email`)
)

// guideLink is the anchor of the Guía Urbana field.
var guideLink = regexp.MustCompile(`<a[^>]+href="([^"]+)"`)

// barrioBlock and changedBlock are the sidebar views fields.
var (
	barrioBlock = regexp.MustCompile(`(?s)views-field-field-distrito.*?<p class="field-content">(.*?)</p>`)
	changedReg  = regexp.MustCompile(`(?s)views-field-changed.*?<span class="field-content">([0-9]{2})/([0-9]{2})/([0-9]{4})</span>`)
)

// siblingLink is one /es/equipamientos/<slug> href of the page: the
// related-content links the walk follows. Absolute URLs to the canonical
// host match the same rule.
var siblingLink = regexp.MustCompile(`href="([^"]*/es/equipamientos/[a-z0-9-]+)"`)

// slugOfPath cuts the slug out of an equipamientos path, whatever prefix
// the href carried.
func slugOfPath(href string) string {
	i := strings.LastIndex(href, "/es/equipamientos/")
	return strings.TrimPrefix(href[i+len("/es/equipamientos/"):], "")
}

// blockTag and inlineTag split the markup of a rich-text field: block
// elements open a new line of the answer, inline elements are dropped so
// their text stays joined to the sentence it belongs to.
var (
	blockTag  = regexp.MustCompile(`(?i)<(/?)(p|li|ul|ol|div|h[1-6]|br)\b[^>]*/?>`)
	inlineTag = regexp.MustCompile(`<[^>]*>`)
)

// wsRuns folds the whitespace runs the markup carries into single spaces.
var wsRuns = regexp.MustCompile(`\s+`)

// dayStamp is the dd/mm/yyyy of the sidebar's «Última actualización».
const dayStamp = "2006-01-02"

// changedDay renders dd/mm/yyyy as the day the page means, day-first and
// never reordered (P-04). A day outside the calendar is not corrected: it
// keeps the text and the field stays empty.
func changedDay(d, m, y string) string {
	t, err := time.Parse("02/01/2006", d+"/"+m+"/"+y)
	if err != nil {
		return ""
	}
	return t.Format(dayStamp)
}

// collapse decodes the entities of a captured value, drops the tags it may
// embed and folds the whitespace runs (including the &nbsp; the labels
// carry) into single spaces.
func collapse(b []byte) string {
	text := strings.ReplaceAll(html.UnescapeString(string(b)), "\u00a0", " ")
	return strings.TrimSpace(wsRuns.ReplaceAllString(inlineTag.ReplaceAllString(text, ""), " "))
}

// richLines splits the rich text of one field into its lines: block
// elements are the line boundaries, inline tags are dropped, and empty
// lines (a `<p> </p>` of layout) are dropped, because they carry no text
// the schedule or the description means.
func richLines(block []byte) []string {
	text := blockTag.ReplaceAll(block, []byte("\n"))
	text = inlineTag.ReplaceAll(text, nil)
	text = []byte(strings.ReplaceAll(html.UnescapeString(string(text)), "\u00a0", " "))
	lines := make([]string, 0, 16)
	for _, raw := range strings.Split(string(text), "\n") {
		line := strings.TrimSpace(wsRuns.ReplaceAllString(raw, " "))
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// parseFicha parses one facility sheet into its raw shape. A missing title
// or a foreign content type is a changed web (exit 7), never a shorter
// answer (P-04).
func parseFicha(body []byte, slug string) (Ficha, error) {
	if !nodeType.Match(body) {
		return Ficha{}, changed(fmt.Sprintf("la ficha %s ya no es un equipamiento (node-type-equipamientos)", slug))
	}
	title := pageTitle.FindSubmatch(body)
	if title == nil {
		return Ficha{}, changed(fmt.Sprintf("la ficha %s ya no lleva su título (h1#page-title)", slug))
	}
	ficha := Ficha{Slug: slug, Title: collapse(title[1])}
	if ficha.Title == "" {
		return Ficha{}, changed(fmt.Sprintf("la ficha %s lleva el título vacío", slug))
	}
	if stamp := publishedMeta.FindSubmatch(body); stamp != nil {
		ficha.PublishedAt = string(stamp[1])
	}
	ficha.Lineage = lineageOf(body)
	ficha.StreetType = fieldValue(body, streetTypeReg)
	ficha.Street = fieldValue(body, streetReg)
	ficha.Number = fieldValue(body, numberReg)
	ficha.Floor = fieldValue(body, floorReg)
	ficha.PostalCode = fieldValue(body, postalCodeReg)
	if guide := guideURLOverall.FindSubmatch(body); guide != nil {
		href := html.UnescapeString(string(guideLink.FindSubmatch(guide[1])[1]))
		ficha.GuideURL = href
		ficha.Latitude, ficha.Longitude = guideCoords(href)
	}
	for _, phone := range phoneReg.FindAllSubmatch(body, -1) {
		if value := collapse(phone[1]); value != "" {
			ficha.Phones = append(ficha.Phones, value)
		}
	}
	if email := emailReg.FindSubmatch(body); email != nil {
		ficha.Email = collapse(email[1])
	}
	if horario := horarioField.FindSubmatch(body); horario != nil {
		ficha.Schedule = richLines(horario[1])
	}
	if descripcion := descripcionReg.FindSubmatch(body); descripcion != nil {
		ficha.Description = strings.Join(richLines(descripcion[1]), "\n")
	}
	if barrio := barrioBlock.FindSubmatch(body); barrio != nil {
		ficha.Barrio = collapse(barrio[1])
	}
	if changed := changedReg.FindSubmatch(body); changed != nil {
		ficha.ChangedAt = changedDay(string(changed[1]), string(changed[2]), string(changed[3]))
	}
	ficha.Siblings = siblingsOf(body, slug)
	return ficha, nil
}

// lineageOf reads the taxonomy of the sheet ordered by the level number the
// page gives every span.
func lineageOf(body []byte) []string {
	type level struct {
		n    int
		text string
	}
	found := make([]level, 0, 4)
	for _, m := range lineageItem.FindAllSubmatch(body, -1) {
		n, err := strconv.Atoi(string(m[1]))
		if err != nil {
			continue
		}
		found = append(found, level{n: n, text: collapse(m[2])})
	}
	for i := 1; i < len(found); i++ {
		for j := i; j > 0 && found[j].n < found[j-1].n; j-- {
			found[j], found[j-1] = found[j-1], found[j]
		}
	}
	lineage := make([]string, 0, len(found))
	for _, l := range found {
		lineage = append(lineage, l.text)
	}
	return lineage
}

// fieldValue is the collapsed text of the first field-item of one field.
func fieldValue(body []byte, re *regexp.Regexp) string {
	if m := re.FindSubmatch(body); m != nil {
		return collapse(m[1])
	}
	return ""
}

// guideCoords reads the lat and lon the Guía Urbana link carries in its
// query string. A link without them leaves the coordinates null: the link
// itself stays in the answer (P-04).
func guideCoords(href string) (*float64, *float64) {
	_, query, ok := strings.Cut(href, "?")
	if !ok {
		return nil, nil
	}
	values, err := url.ParseQuery(query)
	if err != nil {
		return nil, nil
	}
	lat := coordOf(values.Get("lat"))
	lon := coordOf(values.Get("lon"))
	if lat == nil || lon == nil {
		return nil, nil
	}
	return lat, lon
}

func coordOf(v string) *float64 {
	if v == "" {
		return nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return nil
	}
	return &f
}

// siblingsOf collects the /es/equipamientos/<slug> links of the sheet, in
// page order, deduplicated, the sheet itself excluded. The related-content
// block is the inventory the walk follows (SPIKE-13).
func siblingsOf(body []byte, slug string) []string {
	seen := map[string]bool{slug: true}
	out := make([]string, 0, 10)
	for _, m := range siblingLink.FindAllSubmatch(body, -1) {
		sib := slugOfPath(html.UnescapeString(string(m[1])))
		if sib == "" || seen[sib] {
			continue
		}
		seen[sib] = true
		out = append(out, sib)
	}
	return out
}

// changed is the source_changed error of a sheet (exit 7): a page that
// changed shape is a finding for a person, never a shorter answer.
func changed(detail string) error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: la ficha de equipamiento ya no responde como antes.")
	e.Detail = detail
	return e
}
