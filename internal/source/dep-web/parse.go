package depweb

// This file parses the Guide of Sports Facilities and one facility sheet
// (the captured shape of testdata/dep-web, capture of 2026-12-15): Drupal
// pages whose fields the §3 of SPIKE-15 measures. A body that stops
// matching the capture stops the parse with the source_changed error
// instead of returning a half-filled page that looks like data (P-04);
// what a page does not publish stays empty and the mapping decides the
// null (P-04). The package never emits a contact field: the captures keep
// the phones and e-mails scrubbed and no struct here carries one (owner's
// decision 2026-12-15).

import (
	"bytes"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// GuideEntry is one row of the guide listing: the slug of the facility
// sheet and the title the row publishes.
type GuideEntry struct {
	Slug  string
	Title string
}

// Ficha is one facility sheet in the raw shape of the portal: every field
// this source needs, verbatim. The mapping onto the served item belongs to
// the use-case layer (internal/app), not to this package.
type Ficha struct {
	// Slug is the /es/equipamientos/<slug> identifier of the sheet.
	Slug string
	// Title is the h1 of the page.
	Title string
	// Kind is the most specific leaf of the published type («Piscinas»,
	// «Polideportivos», «Oficinas tramitadoras»); KindPath is the full
	// lineage of that leaf, joined with « › » as the page writes it.
	Kind     string
	KindPath string
	// Address fields, as the page divides them; Address is the composed
	// line «<street type> <street> <number>, <postal code>» with the parts
	// the page publishes, and nothing else.
	StreetType string
	Street     string
	Number     string
	PostalCode string
	Address    string
	// GuideURL is the Guía Urbana link exactly as the page publishes it;
	// Latitude and Longitude are the coordinates its query string carries.
	GuideURL  string
	Latitude  *float64
	Longitude *float64
	// Schedule is the published horario text, one line per block element,
	// verbatim; ScheduleURL is the link the field gives when the schedule
	// lives elsewhere (the pools link the hours news).
	Schedule    []string
	ScheduleURL string
	// ReservationText is the «Lugar y forma de reserva: …» sentence the
	// sheet publishes, verbatim; ReservableOnline answers what the sheet
	// says: false when it sends the reservation to the offices, true when
	// it speaks of online reservation, nil when it says nothing.
	ReservationText  string
	ReservableOnline *bool
	// SHA256 is the identity of the body the sheet was parsed from.
	SHA256 string
	// SourceURL, RetrievedAt, Stale and FromCache are the freshness data
	// of the fetch (P-08).
	SourceURL   string
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// nodeTypeFicha is the marker of a facility sheet.
var nodeTypeFicha = regexp.MustCompile(`node-type-equipamientos`)

// pageTitle is the h1 of every page.
var pageTitle = regexp.MustCompile(`(?s)<h1[^>]*id="page-title"[^>]*>(.*?)</h1>`)

// lineageItem matches one level of the published taxonomy.
var lineageItem = regexp.MustCompile(`<span class="lineage-item lineage-item-level-(\d+)">([^<]*)</span>`)

// fieldLocates a field of the page by its class name; the first field-item
// carries the value.
func fieldRegex(field string) *regexp.Regexp {
	return regexp.MustCompile(`(?s)<div class="field field-name-` + field + `[^"]*">.*?<div class="field-item[^"]*">(.*?)</div>`)
}

// equipamientoTipo, horario, descripcion and the subfields of the ubicacion
// collection.
var (
	// tipoReg captures the whole «Tipo de equipamiento» field, whose body
	// carries one field-item per published path; the capture keeps the
	// closing div of the last field-item and the field ends with the two
	// closing divs of field-items and field.
	tipoReg         = regexp.MustCompile(`(?s)field-name-field-equipamiento-tipo[^"]*"[^>]*>(.*?</div>)</div></div>`)
	horarioField    = regexp.MustCompile(`(?s)<div class="field field-name-field-equipamiento-horario[^"]*"[^>]*>(.*?)(<div class="field-collection-container|<div class="service-links|</article>)`)
	descripcionReg  = regexp.MustCompile(`(?s)<div class="field field-name-field-equipamiento-descripcion[^"]*"[^>]*>(.*?)(<div class="field-collection-container|<div class="field field-name-|<div class="service-links|</article>)`)
	streetTypeReg   = fieldRegex(`field-ubicacion-tipocalle`)
	streetReg       = fieldRegex(`field-ubicacion-calle`)
	numberReg       = fieldRegex(`field-ubicacion-numero`)
	postalCodeReg   = fieldRegex(`field-ubicacion-codigo-postal`)
	guideURLOverall = regexp.MustCompile(`(?s)field-name-field-ubicacion-guia-urbana[^"]*"[^>]*>(.*?)(</div></div></div>|<div class="group-right)`)
)

// guideLink is the anchor of the Guía Urbana field.
var guideLink = regexp.MustCompile(`<a[^>]+href="([^"]+)"`)

// horarioLink is the first anchor inside the horario field: the pools send
// their schedule to the hours news piece.
var horarioLink = regexp.MustCompile(`<a[^>]+href="([^"]+)"`)

// guideRow is one listing row of the guide: the title field carries the
// anchor to the sheet.
var guideRow = regexp.MustCompile(`(?s)<div class="field field-name-title field-type-ds[^"]*"[^>]*>.*?<a href="([^"]*/es/equipamientos/[a-z0-9-]+)">\s*(.*?)\s*</a>`)

// reservationSentence captures the «Lugar y forma de reserva: …» sentence
// of the description (the only place the captures publish it).
var reservationSentence = regexp.MustCompile(`Lugar y forma de reserva:[^.]*\.`)

// reservationAtOffices and reservationOnline are the two answers the page
// gives about how to reserve.
var (
	reservationAtOffices = regexp.MustCompile(`(?i)en las oficinas`)
	reservationOnline    = regexp.MustCompile(`(?i)en l[íi]nea|online`)
)

// blockTag and inlineTag split the markup of a rich-text field: block
// elements open a new line of the answer, inline elements are dropped so
// their text stays joined to the sentence it belongs to.
var (
	blockTag  = regexp.MustCompile(`(?i)<(/?)(p|li|ul|ol|div|h[1-6]|br)\b[^>]*/?>`)
	inlineTag = regexp.MustCompile(`<[^>]*>`)
)

// wsRuns folds the whitespace runs the markup carries into single spaces.
var wsRuns = regexp.MustCompile(`\s+`)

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
// the schedule means.
func richLines(block []byte) []string {
	text := blockTag.ReplaceAll(block, []byte("\n"))
	text = inlineTag.ReplaceAll(text, nil)
	text = []byte(strings.ReplaceAll(html.UnescapeString(string(text)), "\u00a0", " "))
	lines := make([]string, 0, 8)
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
	if !nodeTypeFicha.Match(body) {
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
	ficha.Kind, ficha.KindPath = kindOf(body)
	ficha.StreetType = fieldValue(body, streetTypeReg)
	ficha.Street = fieldValue(body, streetReg)
	ficha.Number = fieldValue(body, numberReg)
	ficha.PostalCode = fieldValue(body, postalCodeReg)
	ficha.Address = composeAddress(ficha)
	if guide := guideURLOverall.FindSubmatch(body); guide != nil {
		if m := guideLink.FindSubmatch(guide[1]); m != nil {
			href := html.UnescapeString(string(m[1]))
			ficha.GuideURL = href
			ficha.Latitude, ficha.Longitude = guideCoords(href)
		}
	}
	if horario := horarioField.FindSubmatch(body); horario != nil {
		// The field opens with its label («Horario:&nbsp;»): the schedule
		// is what the field-items carry, not the label.
		content := horario[1]
		if i := bytes.Index(content, []byte(`<div class="field-items"`)); i >= 0 {
			content = content[i:]
		}
		ficha.Schedule = richLines(content)
		for _, m := range horarioLink.FindAllSubmatch(content, -1) {
			href := html.UnescapeString(string(m[1]))
			if !strings.HasPrefix(href, "http") && !strings.HasPrefix(href, "/") {
				continue // a mailto or a fragment is not a schedule page
			}
			ficha.ScheduleURL = absoluteURL(href)
			break
		}
	}
	if desc := descripcionReg.FindSubmatch(body); desc != nil {
		text := collapse(desc[1])
		if m := reservationSentence.FindString(text); m != "" {
			ficha.ReservationText = m
			switch {
			case reservationAtOffices.MatchString(m):
				no := false
				ficha.ReservableOnline = &no
			case reservationOnline.MatchString(m):
				yes := true
				ficha.ReservableOnline = &yes
			}
		}
	}
	return ficha, nil
}

// kindOf reads the published type: the taxonomy the «Tipo de
// equipamiento» field carries, one path per field-item. The kind is the
// leaf of the last path (the most specific the page publishes) and the
// path is that full lineage joined the way the page orders it.
// fieldItemSplit splits the body of one field into its field-item chunks.
var fieldItemSplit = regexp.MustCompile(`(?s)<div class="field-item[^"]*">(.*?)</div>`)

func kindOf(body []byte) (kind, kindPath string) {
	seg := tipoReg.FindSubmatch(body)
	if seg == nil {
		return "", ""
	}
	type level struct {
		n    int
		text string
	}
	// The last field-item of the field carries the most specific path:
	// split the segment on the field-item boundaries and keep the last one.
	items := fieldItemSplit.FindAllSubmatch(seg[1], -1)
	if len(items) == 0 {
		return "", ""
	}
	last := items[len(items)-1][1]
	found := make([]level, 0, 4)
	for _, m := range lineageItem.FindAllSubmatch(last, -1) {
		n, err := strconv.Atoi(string(m[1]))
		if err != nil {
			continue
		}
		found = append(found, level{n: n, text: collapse(m[2])})
	}
	// The page writes the levels in document order: the leaf is the last
	// one, the most specific the page publishes.
	path := make([]string, 0, len(found))
	for _, l := range found {
		path = append(path, l.text)
	}
	if len(path) == 0 {
		return "", ""
	}
	return path[len(path)-1], strings.Join(path, " › ")
}

// composeAddress joins the address parts the page publishes: street type,
// street and number separated with a space, the postal code appended with
// «, ». Nothing is reordered or cleaned: the parts are the page's (P-04).
func composeAddress(f Ficha) string {
	parts := make([]string, 0, 3)
	for _, p := range []string{f.StreetType, f.Street, f.Number} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	address := strings.Join(parts, " ")
	if address == "" {
		return ""
	}
	if f.PostalCode != "" {
		address += ", " + f.PostalCode
	}
	return address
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

// parseGuide parses the guide listing into its rows: the 27 facility
// sheets the page links from its listing rows, with the titles the rows
// publish. The guide never lists itself: its own link sits in the
// navigation, not in a title row.
func parseGuide(body []byte) ([]GuideEntry, error) {
	seen := map[string]bool{}
	out := make([]GuideEntry, 0, 32)
	for _, m := range guideRow.FindAllSubmatch(body, -1) {
		href := html.UnescapeString(string(m[1]))
		i := strings.LastIndex(href, "/es/equipamientos/")
		slug := strings.TrimPrefix(href[i+len("/es/equipamientos/"):], "")
		if slug == "" || slug == "deportes" || seen[slug] {
			continue
		}
		seen[slug] = true
		out = append(out, GuideEntry{Slug: slug, Title: collapse(m[2])})
	}
	if len(out) == 0 {
		return nil, changed("la guía de equipamientos ya no lista ninguna ficha")
	}
	return out, nil
}

// absoluteURL resolves a relative href of the portal against its canonical
// host: the schedule link must stay usable wherever the fetch ran.
func absoluteURL(href string) string {
	if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
		return href
	}
	if strings.HasPrefix(href, "/") {
		return "https://www.alicante.es" + href
	}
	return href
}

// changed is the source_changed error of a page (exit 7): a page that
// changed shape is a finding for a person, never a shorter answer.
func changed(detail string) error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: las páginas de deportes ya no responden como antes.")
	e.Detail = detail
	return e
}
