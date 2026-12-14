package incidencias

// This file parses one trámite sheet (the captured shape of
// testdata/avisos/avisos-incidencias-y-solicitud-informacion.html): a
// Drupal page of content type node-type-tramites whose description prose
// carries the answer of the `report-issue` row. The channels are NOT in
// fields: they live in the list «¿Dónde pueden presentarse?» of the
// description and, in a separate paragraph, in the list of the
// concessionaries' channels, so the parser reads them from that prose and
// cites them as published (P-04). A body that stops matching the capture
// stops the parse with the source_changed error instead of returning a
// half-filled sheet that looks like data, and nothing is re-grouped by
// incident type: the sheet publishes no catalogue of incidents.

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// Link is one published anchor of a channel: its label and its target,
// exactly as the sheet writes them (P-04).
type Link struct {
	Label string
	URL   string
}

// Channel is one published way to present the notice, the text of one `<li>`
// of the sheet with what the sheet publishes for it: every anchor it
// carries and every phone piece it writes, with the dots and spaces of the
// published wording kept. The committed capture masks the digits with
// [[TELEFONO_OCULTO]], so what the tests pin is the shape, never the digits.
type Channel struct {
	Text   string
	Links  []Link
	Phones []string
}

// Page is the parsed outcome of one read of the sheet, with the freshness
// data the response envelope needs (P-08). The sheet publishes the channels
// and nothing else this row serves: there is no per-street or per-type
// catalogue here, and none is invented (P-04).
type Page struct {
	// General is the list «¿Dónde pueden presentarse?», in the page's own
	// order.
	General []Channel
	// Concessionaries is the list of the concessionaries' channels, the one
	// the paragraph after the general list introduces, in the page's own
	// order.
	Concessionaries []Channel
	// FormURL is the link the sheet publishes for the form of notices, the
	// URL the handoff names. A sheet that loses it has lost the captured
	// shape, so the parse stops instead of serving a handoff without its
	// channel (P-04).
	FormURL string
	// RetrievedAt, AgeSeconds, Stale and FromCache are the freshness stamps
	// of internal/httpx.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// nodeTypeRe is the marker of a trámite sheet: a page without it is no
// longer the content type this parser answers for.
var nodeTypeRe = regexp.MustCompile(`node-type-tramites`)

// descripcionRe locates the description field of the sheet by its class
// name; the first field-item carries the value. The value of this field
// carries no nested `<div>`, so the non-greedy match ends at the
// field-item's own closing tag.
var descripcionRe = regexp.MustCompile(`(?s)<div class="field field-name-field-tramite-descripcion[^"]*">.*?<div class="field-item[^"]*">(.*?)</div>`)

// The block shapes of the description prose, as the capture publishes them:
// the heading of the general list, the wording that introduces the
// concessionaries' list, the two lists, their items and their anchors.
var (
	// presentationMarker is the heading the sheet writes for the list of
	// channels.
	presentationMarker = "¿Dónde pueden presentarse?"

	// concessionariesMarker is the wording the sheet writes to introduce
	// the concessionaries' list in its own paragraph.
	concessionariesMarker = "<strong>Además</strong>"

	// itemRe isolates one bullet of a published list.
	itemRe = regexp.MustCompile(`(?s)<li[^>]*>(.*?)</li>`)

	// linkRe reads one published anchor of an item.
	linkRe = regexp.MustCompile(`(?s)<a[^>]+href=["']([^"']+)["'][^>]*>(.*?)</a>`)

	// formLabel is the anchor label the sheet writes for the form of
	// notices, the URL the handoff names.
	formLabel = "FORMULARIO"

	// phoneRe matches the masked token the committed capture carries or a
	// run of the characters a printed phone uses; publishedPhones decides
	// which pieces are phones.
	phoneRe = regexp.MustCompile(`\[\[TELEFONO_OCULTO\]\]|\+?[0-9][0-9 .()\-+]{5,}`)
)

// parsePage parses one sheet into the published channels. A foreign content
// type, a lost description field, a lost list or a lost form link is a
// changed web (exit 7), never a shorter sheet (P-04).
func parsePage(body []byte, retrievedAt time.Time) (Page, error) {
	page := Page{RetrievedAt: retrievedAt}
	if !nodeTypeRe.Match(body) {
		return Page{}, changed("la página ya no es una ficha de trámite (node-type-tramites)")
	}
	field := descripcionRe.FindSubmatch(body)
	if field == nil {
		return Page{}, changed("la ficha ya no lleva su campo de descripción (field-name-field-tramite-descripcion)")
	}
	desc := string(field[1])

	marker := strings.Index(desc, presentationMarker)
	if marker < 0 {
		return Page{}, changed("la descripción ya no lleva la lista «¿Dónde pueden presentarse?» con la forma capturada")
	}
	general, after, err := listAfter(desc[marker:], "de los canales de la ficha")
	if err != nil {
		return Page{}, err
	}
	page.General, err = channelsOf(general)
	if err != nil {
		return Page{}, err
	}
	intro := strings.Index(after, concessionariesMarker)
	if intro < 0 {
		return Page{}, changed("la descripción ya no lleva el párrafo de las concesionarias con la forma capturada")
	}
	concessionaries, _, err := listAfter(after[intro:], "de los canales de las concesionarias")
	if err != nil {
		return Page{}, err
	}
	page.Concessionaries, err = channelsOf(concessionaries)
	if err != nil {
		return Page{}, err
	}
	page.FormURL = formLink(page.General)
	if page.FormURL == "" {
		return Page{}, changed("la lista de la ficha ya no enlaza el FORMULARIO de avisos con la forma capturada")
	}
	return page, nil
}

// listAfter reads the first `<ul>…</ul>` of the fragment and returns the
// list with what follows it; a fragment without a closed list stops the
// parse: the lists are what the answer serves, and an absent one cannot be
// guessed (P-04).
func listAfter(fragment, label string) (list, rest string, err error) {
	start := strings.Index(fragment, "<ul>")
	if start < 0 {
		return "", "", changed(fmt.Sprintf("la descripción ya no lleva la lista %s con la forma capturada", label))
	}
	end := strings.Index(fragment[start:], "</ul>")
	if end < 0 {
		return "", "", changed(fmt.Sprintf("la lista %s ya no se cierra con la forma capturada", label))
	}
	list = fragment[start : start+end+len("</ul>")]
	return list, fragment[start+end+len("</ul>"):], nil
}

// channelsOf reads the published channels of one list, in the page's own
// order: one channel per `<li>`, with its anchors and its phone pieces as
// published. A list without readable items stops the parse (P-04).
func channelsOf(list string) ([]Channel, error) {
	var channels []Channel
	for _, item := range itemRe.FindAllStringSubmatch(list, -1) {
		text := cleanText(item[1])
		if text == "" {
			continue
		}
		channel := Channel{Text: text}
		for _, link := range linkRe.FindAllStringSubmatch(item[1], -1) {
			label, href := cleanText(link[2]), cleanText(link[1])
			if label == "" || href == "" {
				// An anchor the capture documents whose label or address
				// comes out empty is the page changing its shape: serving
				// the channel without its link would look complete and not
				// be it (JD-A-002).
				return nil, changed("la lista lleva un enlace sin etiqueta o sin dirección que la captura no documenta")
			}
			channel.Links = append(channel.Links, Link{Label: label, URL: href})
		}
		if anchors := anchorRe.FindAllString(item[1], -1); len(anchors) > len(linkRe.FindAllStringSubmatch(item[1], -1)) {
			return nil, changed("la lista lleva un enlace con una forma que la captura no documenta")
		}
		channel.Phones = publishedPhones(text)
		channels = append(channels, channel)
	}
	if len(channels) == 0 {
		return nil, changed("la lista ya no lleva ningún canal legible")
	}
	return channels, nil
}

// formLink picks the link the sheet publishes for the form of notices: the
// anchor the sheet itself labels FORMULARIO. A list without it is a changed
// sheet: the handoff would have no channel to name (P-04).
func formLink(channels []Channel) string {
	for _, channel := range channels {
		for _, link := range channel.Links {
			if link.Label == formLabel {
				return link.URL
			}
		}
	}
	return ""
}

// publishedPhones reads the phone pieces a channel publishes, exactly as
// the sheet writes them. The sheet separates its data with « / » and
// separates the service number from the phone with « - », so the scan
// splits on those two separators first and reads one phone per piece at
// most: the 010 of the service name stays in the text and never becomes a
// phone piece, and the two phones of one channel stay two (P-04). The
// committed capture masks the digits with [[TELEFONO_OCULTO]]; the shape
// check accepts the masked token and counts digits in the live wording, so
// the tests pin the form and never the digits.
func publishedPhones(text string) []string {
	var phones []string
	for _, segment := range strings.Split(strings.ReplaceAll(text, " - ", "\n"), " / ") {
		for _, piece := range phoneRe.FindAllString(segment, -1) {
			if strings.HasPrefix(piece, "[[") {
				phones = append(phones, piece)
				continue
			}
			piece = strings.Trim(piece, " .-/()")
			if phoneShaped(piece) {
				phones = append(phones, piece)
			}
		}
	}
	return phones
}

// phoneShaped reports whether the published piece has the shape of a phone:
// at least six digits and no character outside the ones a printed number
// uses. The committed capture masks the digits, so the masked form the
// fixture carries is a valid shape too: the check is about form, never
// about the digits themselves (P-04).
func phoneShaped(piece string) bool {
	if strings.HasPrefix(piece, "[[") && strings.HasSuffix(piece, "]]") {
		return true
	}
	digits := 0
	for _, r := range piece {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r == ' ' || r == '.' || r == '-' || r == '/' || r == '+' || r == '(' || r == ')':
		default:
			return false
		}
	}
	return digits >= 6
}

// cleanText strips the tags of one published fragment, unescapes its
// entities and folds the whitespace runs the HTML carries into single
// spaces, keeping the wording byte for byte otherwise (P-04).
func cleanText(s string) string {
	s = strings.ReplaceAll(s, "<br />", " ")
	s = strings.ReplaceAll(s, "<br>", " ")
	s = tagRe.ReplaceAllString(s, " ")
	s = entityRe.ReplaceAllStringFunc(s, unescapeEntity)
	text := strings.Join(strings.Fields(s), " ")
	// A tag boundary is not a word boundary: the page renders «FORMULARIO.»
	// and «(OAC), con modelo», so the space the strip leaves before a
	// closing punctuation mark is not part of the published sentence
	// (JD-A-001).
	return punctuationSpace.ReplaceAllString(text, "$1")
}

// punctuationSpace matches a space left before a closing mark, with the
// opening pair kept together («¿Qué ?» and «(OAC) ,» never happen).
var punctuationSpace = regexp.MustCompile(`\s+([.,;:!?])`)

// entityRe matches the numeric and named HTML entities the page uses.
var entityRe = regexp.MustCompile(`&(nbsp|amp|lt|gt|quot|#160|#0*39);`)

// tagRe matches one HTML tag of a published fragment.
var tagRe = regexp.MustCompile(`<[^>]*>`)

// anchorRe counts the anchors of a published item, whatever their shape: a
// count larger than the links the parser could read means an anchor it does
// not understand, and that is a shape change (JD-A-002).
var anchorRe = regexp.MustCompile(`<a\b`)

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
