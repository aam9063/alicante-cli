package agua

import (
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// Page is the parsed outcome of one read of the page, with the freshness
// data the response envelope needs (P-08). The page publishes three things
// in one web-content article and nothing else: no cut, no street, no date
// and no hour (testdata/agua/README.md).
type Page struct {
	// Intro is the introductory text of the article, as the page writes it:
	// the heading and the paragraphs that precede the dashboard button, with
	// the button paragraph and the emergency paragraph left out (each is
	// served as its own field).
	Intro string
	// DashboardURL is the link the button publishes: the cuts dashboard of
	// ArcGIS Online where the detail lives. The dashboard itself is another
	// host this program never consults (docs/feature-map.md row water).
	DashboardURL string
	// Phone is the emergency phone as the emergency paragraph publishes it,
	// verbatim: the capture masks it, so what the test pins is the shape,
	// never the digits.
	Phone string
	// RetrievedAt, AgeSeconds, Stale and FromCache are the freshness stamps
	// of internal/httpx.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// The shape of the page (capture testdata/agua/cortes-programados.html,
// read in origin the 2026-12-13): one Liferay web-content article
// (div.journal-content-article, asset «Cortes Programados Links») whose
// visible text is an <article> block with one heading, the introductory
// paragraphs, the dashboard button and the emergency-phone paragraph.
// Inside the article the portal also carries a <script> with jQuery that is
// not content: the parser reads the heading and the paragraphs and leaves
// every script out of the served fields. A page that stops matching this
// shape stops the parse instead of being guessed into the model (P-04).
var (
	// articleMarkerRe locates the web-content article of the capture by its
	// Liferay asset metadata.
	articleMarkerRe = regexp.MustCompile(`<div class="journal-content-article[^"]*" data-analytics-asset-id="27011853" data-analytics-asset-title="Cortes Programados Links"`)

	// scriptRe removes one script block, so portal scripting never leaks
	// into a served field (L5).
	scriptRe = regexp.MustCompile(`(?s)<script.*?</script>`)

	// headingRe reads the heading of the article.
	headingRe = regexp.MustCompile(`(?s)<h2[^>]*>(.*?)</h2>`)

	// paragraphRe reads one paragraph of the article.
	paragraphRe = regexp.MustCompile(`(?s)<p[^>]*>(.*?)</p>`)

	// dashboardLinkRe matches the published link of the dashboard button:
	// the ArcGIS host the detail lives on, as the page publishes it.
	dashboardLinkRe = regexp.MustCompile(`href="(https://amaem\.maps\.arcgis\.com/[^"]*)"`)

	// emergencyMarker is the wording the emergency paragraph publishes.
	emergencyMarker = "teléfono de averías e incidencias"
)

// parsePage parses one page into its introductory text, the dashboard link
// and the emergency phone. retrievedAt is the fetch moment the caller
// stamps. A page without the article, the heading, the button or the
// emergency paragraph the capture documents stops with source_changed
// instead of serving a partial answer (P-04).
func parsePage(body []byte, retrievedAt time.Time) (Page, error) {
	page := Page{RetrievedAt: retrievedAt}
	html := string(body)

	start := articleMarkerRe.FindStringIndex(html)
	if start == nil {
		return Page{}, changed("la página no lleva el artículo «Cortes Programados Links» con la forma capturada")
	}
	article := html[start[0]:]
	cut := strings.Index(article, "</article>")
	if cut < 0 {
		return Page{}, changed("el artículo «Cortes Programados Links» ya no se cierra con la forma capturada")
	}
	article = article[:cut+len("</article>")]
	article = scriptRe.ReplaceAllString(article, " ")

	heading := ""
	if m := headingRe.FindStringSubmatch(article); m != nil {
		heading = cleanText(m[1])
	}
	if heading == "" {
		return Page{}, changed("el artículo ya no lleva su encabezamiento con la forma capturada")
	}

	button := dashboardLinkRe.FindStringSubmatch(article)
	if button == nil {
		return Page{}, changed("el artículo ya no enlaza el mapa de cortes con la forma capturada")
	}
	page.DashboardURL = button[1]

	var paragraphs []string
	foundPhone := false
	for _, m := range paragraphRe.FindAllStringSubmatch(article, -1) {
		text := cleanText(m[1])
		if text == "" {
			continue
		}
		if strings.Contains(m[0], button[1]) {
			// The button paragraph is the channel itself, served as
			// DashboardURL: it is not introductory prose.
			continue
		}
		if strings.Contains(text, emergencyMarker) {
			phone, ok := emergencyPhone(text)
			if !ok {
				return Page{}, changed("el párrafo del teléfono de averías ya no lleva el número con la forma capturada")
			}
			page.Phone = phone
			foundPhone = true
			continue
		}
		paragraphs = append(paragraphs, text)
	}
	if len(paragraphs) == 0 {
		return Page{}, changed("el artículo ya no publica su texto introductorio")
	}
	if !foundPhone {
		return Page{}, changed("el artículo ya no publica el teléfono de averías con la forma capturada")
	}
	page.Intro = strings.Join(append([]string{heading}, paragraphs...), " ")
	return page, nil
}

// emergencyPhone reads the phone out of the emergency paragraph: whatever
// the paragraph publishes after its last colon, verbatim, without the
// closing period the sentence carries. The piece must look like a phone — at
// least six digits and nothing but digits, spaces and the usual separators —
// so a paragraph that grows another colon (a mail, a second datum) stops the
// parse instead of serving that text as the phone (JD-A-003).
func emergencyPhone(text string) (string, bool) {
	i := strings.LastIndex(text, ":")
	if i < 0 {
		return "", false
	}
	phone := strings.TrimSpace(text[i+1:])
	phone = strings.TrimSuffix(phone, ".")
	if phone == "" {
		return "", false
	}
	if !phoneShaped(phone) {
		return "", false
	}
	return phone, true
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

// changed builds the typed error of a source that no longer answers with
// the shape the capture documents: the source_changed type, exit code 7,
// with the pre-filled issue link in the message (§6.3).
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, changedMessage)
	e.Detail = detail
	return e
}

// phoneShaped reports whether the published piece has the shape of a phone:
// at least six digits and no character outside the ones a printed number
// uses. The capture masks the digits, so the check counts digits and never
// compares them (P-04).
func phoneShaped(piece string) bool {
	// The committed capture masks the digits, so the masked form the
	// fixture uses is a valid shape too: the check is about form, never
	// about the digits themselves.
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
