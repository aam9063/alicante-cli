package eco

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// Park is one ecoparque location the page publishes, with the schedule and
// the waste lists the page writes in text. Every string keeps the page's own
// wording (P-04): the page writes «Barítono Paco Latorre» where the street's
// proper name is «Barón Paco Latorre», and the parser serves the page's
// bytes instead of correcting the source; the note lives in the row SRC-ECO
// of docs/legal.md, the document that records what the source publishes.
type Park struct {
	// Location is the place the schedule sentence names, verbatim.
	Location string
	// Hours is the published schedule fragment of the sentence, verbatim.
	Hours string
	// NonHazardous is the list the page publishes under «Residuos no
	// peligrosos:», one item per bullet, verbatim.
	NonHazardous []string
	// Hazardous is the list the page publishes under «Residuos
	// peligrosos:», one item per bullet, verbatim.
	Hazardous []string
}

// Page is the parsed outcome of one read of the page, with the freshness
// data the response envelope needs (P-08).
type Page struct {
	// Parks are the ecoparque locations the schedule sentence names, in the
	// order the sentence publishes them.
	Parks []Park
	// EcopointURL is the link the page itself publishes for the ecopuntos:
	// the concession holder's page, where the weekly calendar lives as a PDF
	// image (DIA-01 S3). The notice repeats it; the calendar is never
	// parsed, because there is no text layer to parse.
	EcopointURL string
	// UpdatedAt is the «Última actualización» stamp the page publishes for
	// itself in its classification footer; nil when the page carries none
	// (P-04).
	UpdatedAt *time.Time
	// RetrievedAt, AgeSeconds, Stale and FromCache are the freshness stamps
	// of internal/httpx.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// The shape of the page (capture testdata/eco/ecoparque-y-ecopuntos.html,
// read in origin the 2026-12-13): one body field with two sections. The
// Ecoparque section publishes the two waste lists and one sentence with the
// schedule and the two locations; the Ecopuntos section publishes the link
// to the concession holder's page. A page that stops matching this shape
// stops the parse instead of being guessed into the model (P-04).
var (
	// parkSectionRe isolates the Ecoparque section: from its heading to the
	// Ecopuntos heading (or the end of the field).
	parkSectionRe = regexp.MustCompile(`(?s)<h3>\s*<strong>\s*Ecoparque\s*</strong>\s*</h3>(.*?)(?:<h3>\s*<strong>\s*Ecopuntos\s*</strong>\s*</h3>|\z)`)

	// pointsSectionRe isolates the Ecopuntos section, where the published
	// link lives.
	pointsSectionRe = regexp.MustCompile(`(?s)<h3>\s*<strong>\s*Ecopuntos\s*</strong>\s*</h3>(.*)`)

	// serviceRe matches the schedule sentence: one schedule fragment and
	// the two locations joined by « y en », closed by a full stop. The
	// schedule fragment ends at the first «horas» that is followed by «, en
	// la», and the second location carries a comma of its own, so both
	// groups are read non-greedy against the sentence's own period.
	serviceRe = regexp.MustCompile(`(?s)El servicio de ecoparque está disponible\s+(de lunes.*?horas),\s*en la (.+?) y en (.+?)\.`)

	// nonHazardousListRe and hazardousListRe isolate each waste list after
	// the label the page publishes.
	nonHazardousListRe = regexp.MustCompile(`(?s)<p>\s*Residuos no peligrosos:\s*</p>\s*<ul>(.*?)</ul>`)
	hazardousListRe    = regexp.MustCompile(`(?s)<p>\s*Residuos peligrosos:\s*</p>\s*<ul>(.*?)</ul>`)

	// itemRe isolates one bullet of a list.
	itemRe = regexp.MustCompile(`(?s)<li[^>]*>(.*?)</li>`)

	// ecopointLinkRe matches the published link of the ecopuntos section.
	ecopointLinkRe = regexp.MustCompile(`<a[^>]*href="(https://tuhacesalicante\.com/quienes-somos/ecopunto/?)"[^>]*>`)

	// updatedRe matches the «Última actualización» stamp of the
	// classification footer; the page wraps the label and the date in
	// separate spans, so the match tolerates tags and whitespace between
	// them.
	updatedRe = regexp.MustCompile(`Última actualización:\s*(?:<[^>]*>|\s|&nbsp;)*?(\d{2})/(\d{2})/(\d{4})`)
)

// parsePage parses one page into its ecoparque locations, the ecopunto link
// and the updated stamp. retrievedAt is the fetch moment the caller stamps.
// A page without the sections, the sentence or the lists the capture
// documents stops with source_changed instead of serving a partial answer
// (P-04).
func parsePage(body []byte, retrievedAt time.Time) (Page, error) {
	html := string(body)
	page := Page{RetrievedAt: retrievedAt}

	park := parkSectionRe.FindStringSubmatch(html)
	if park == nil {
		return Page{}, changed("la página no lleva la sección «Ecoparque»")
	}
	section := park[1]

	if m := serviceRe.FindStringSubmatch(section); m != nil {
		hours := cleanText(m[1])
		first, second := cleanText(m[2]), cleanText(m[3])
		if hours == "" || first == "" || second == "" {
			return Page{}, changed("la frase de horario y localización ya no trae las tres partes que publica")
		}
		lists, err := parseWasteLists(section)
		if err != nil {
			return Page{}, err
		}
		page.Parks = []Park{
			{Location: first, Hours: hours, NonHazardous: lists.nonHazardous, Hazardous: lists.hazardous},
			{Location: second, Hours: hours, NonHazardous: lists.nonHazardous, Hazardous: lists.hazardous},
		}
	} else {
		return Page{}, changed("la página ya no publica la frase de horario y localización del ecoparque con la forma capturada")
	}

	points := pointsSectionRe.FindStringSubmatch(html)
	if points == nil {
		return Page{}, changed("la página no lleva la sección «Ecopuntos»")
	}
	link := ecopointLinkRe.FindStringSubmatch(points[1])
	if link == nil {
		return Page{}, changed("la sección «Ecopuntos» ya no enlaza la página de la concesionaria con la forma capturada")
	}
	page.EcopointURL = link[1]

	if m := updatedRe.FindStringSubmatch(html); m != nil {
		// The regex groups read DD/MM/YYYY: year, month, day in that order.
		page.UpdatedAt = stampDate(m[3], m[2], m[1])
	}
	return page, nil
}

// wasteLists carries the two lists of the ecoparque section.
type wasteLists struct {
	nonHazardous []string
	hazardous    []string
}

// parseWasteLists reads the two published lists of the ecoparque section.
// A missing list or a list without bullets stops the parse: the lists are
// what the answer serves, and an empty one cannot be guessed.
func parseWasteLists(section string) (wasteLists, error) {
	var out wasteLists
	for _, l := range []struct {
		label string
		re    *regexp.Regexp
	}{
		{"no peligrosos", nonHazardousListRe},
		{"peligrosos", hazardousListRe},
	} {
		m := l.re.FindStringSubmatch(section)
		if m == nil {
			return wasteLists{}, changed(fmt.Sprintf("el ecoparque ya no publica su lista de residuos %s con la forma capturada", l.label))
		}
		var items []string
		for _, item := range itemRe.FindAllStringSubmatch(m[1], -1) {
			text := cleanText(item[1])
			if text == "" {
				continue
			}
			items = append(items, text)
		}
		if len(items) == 0 {
			return wasteLists{}, changed(fmt.Sprintf("la lista de residuos %s ya no lleva ningún ítem legible", l.label))
		}
		if l.label == "no peligrosos" {
			out.nonHazardous = items
		} else {
			out.hazardous = items
		}
	}
	return out, nil
}

// stampDate builds a time from a DD/MM/YYYY triple read on the page. The
// stamp carries midnight CET, the zone the portal publishes its stamps in.
func stampDate(y, m, d string) *time.Time {
	year, _ := strconv.Atoi(y)
	month, _ := strconv.Atoi(m)
	day, _ := strconv.Atoi(d)
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.FixedZone("CET", 3600))
	return &t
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

// ParkID builds the stable identifier of an ecoparque location from what
// the page publishes: `ecoparque-<slug de la localización>` (derivable from
// the content, never from a position).
func ParkID(location string) string {
	return "ecoparque-" + slug(location)
}

// slug folds a location onto a lowercase ASCII token: accents folded,
// non-letter-and-digit runs collapsed to one dash.
func slug(s string) string {
	var b strings.Builder
	prevDash := true
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			prevDash = false
		case r == 'á':
			b.WriteRune('a')
			prevDash = false
		case r == 'é':
			b.WriteRune('e')
			prevDash = false
		case r == 'í':
			b.WriteRune('i')
			prevDash = false
		case r == 'ó':
			b.WriteRune('o')
			prevDash = false
		case r == 'ú', r == 'ü':
			b.WriteRune('u')
			prevDash = false
		case r == 'ñ':
			b.WriteRune('n')
			prevDash = false
		default:
			if !prevDash {
				b.WriteRune('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// changed builds the typed error of a source that no longer answers with
// the shape the capture documents: the source_changed type, exit code 7,
// with the pre-filled issue link in the message (§6.3).
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, changedMessage)
	e.Detail = detail
	return e
}
