package depweb

// This file parses the pages of the athletics track Joaquín Villar
// (DEP-09, SRC-DEP-PISTA): the same facility sheet the guide already
// parses, read here for the data only the track publishes — the general
// schedule with its period, the users notice of the «Más información»
// field (the reajuste of 13-7-2026), the links to the protocol PDF, to the
// sign-up trámite and to the purchase platform — and the short
// `contenidos` page that points at the sheet, the reglamento, the
// ordenanza and the alta. It reuses the parsers of parse.go: one source,
// one package that knows its HTML (AGENTS.md §5.1). A body that stops
// matching the capture stops with the source_changed error (P-04); what a
// page does not publish stays empty and the mapping decides the null.

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// TrackPeriod is the period the schedule applies to, as the sheet writes
// it: the recurring dates carry no year in the source, so From and To are
// the ISO reduced-precision month-day form («--10-01»), never a year this
// program invented (P-04).
type TrackPeriod struct {
	// Kind is the period name the served answer gives: «general» — the
	// only period the sheet publishes today.
	Kind string
	// From and To are the boundaries of the period as month-day.
	From string
	To   string
}

// TrackFicha is the facility sheet of the track in its raw shape: the
// fields every equipamientos sheet carries (embedded Ficha) plus the data
// only this sheet publishes. Nothing here names a person; the captures
// keep the phones and e-mails scrubbed (owner's decision 2026-12-15).
type TrackFicha struct {
	Ficha
	// Period is the period the schedule text names (1-oct → 15-jun).
	Period *TrackPeriod
	// Aviso is the users notice of the «Más información» field, one line
	// per block element, verbatim.
	Aviso []string
	// AvisoDate is the AAAA-MM-DD day the notice itself writes («a partir
	// del … de 2026»); empty when the notice writes no day.
	AvisoDate string
	// ProtocolURL is the link to the protocol PDF the field gives: the
	// suffix of the file changes between seasons, so it is read from the
	// sheet, never hard-coded (L2).
	ProtocolURL string
	// SignupURL and PurchaseURL are the links to the sign-up trámite and
	// to the purchase platform the field gives.
	SignupURL   string
	PurchaseURL string
	// UpdatedAt is the AAAA-MM-DD day the og:updated_time stamp gives:
	// the day the portal last touched the page.
	UpdatedAt string
}

// TrackLink is one named link of the contents page.
type TrackLink struct {
	Label string
	URL   string
}

// TrackContents is the `contenidos` page of the track in its raw shape:
// the short text that points at the sheet, the reglamento, the ordenanza
// and the alta, plus the day the page publishes as its last update.
type TrackContents struct {
	Title   string
	Summary []string
	Links   []TrackLink
	// UpdatedAt is the AAAA-MM-DD day the og:updated_time stamp gives.
	UpdatedAt string
	// SHA256 is the identity of the body the page was parsed from;
	// SourceURL, RetrievedAt, Stale and FromCache are the freshness data
	// of the fetch (P-08).
	SHA256      string
	SourceURL   string
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// nodeTypeContenidos is the marker of a `contenidos` page.
var nodeTypeContenidos = regexp.MustCompile(`node-type-contenidos`)

// masinfoField captures the whole «Más información» field of the sheet,
// whose body carries the users notice and its links; the field ends where
// the complementary-information field opens (or at the sharing block).
var masinfoField = regexp.MustCompile(`(?s)field-name-field-equipamiento-masinfo[^"]*"[^>]*>(.*?)(<div class="field field-name-field-vista|<div class="service-links|</article>)`)

// anchorHref matches one anchor of a field body.
var anchorHref = regexp.MustCompile(`<a[^>]+href="([^"]+)"[^>]*>`)

// contentsBody captures the rich text of the contents page body field,
// up to the closing run of divs the field ends with.
var contentsBody = regexp.MustCompile(`(?s)field-name-body[^"]*">(.*?)</div></div></div>`)

// enlaceField captures the «Enlaces relacionados» link field of the
// contents page, up to the end of the fieldset it sits in; the anchors
// inside carry the links, the label text never matches one.
var enlaceField = regexp.MustCompile(`(?s)field-name-field-enlace(.*?)(</fieldset>|<div class="service-links)`)

// enlaceLink matches one anchor of that field with its label.
var enlaceLink = regexp.MustCompile(`<a[^>]+href="([^"]+)"[^>]*>(.*?)</a>`)

// avisoDay is the day the notice writes: «a partir del próximo 13 de julio
// de 2026» (the year explicit in the capture; when a future notice omits
// it, the year of the page's own stamp resolves it, P-04).
var avisoDay = regexp.MustCompile(`a partir del (?:próximo )?(\d{1,2}) de ([a-záéíóú]+)(?: de (\d{4}))?`)

// schedulePeriod is the period sentence of the schedule text: «entre el 1
// de octubre y el 15 de junio».
var schedulePeriod = regexp.MustCompile(`entre el (\d{1,2}) de ([a-záéíóú]+) y el (\d{1,2}) de ([a-záéíóú]+)`)

// protocolLink, signupLink and purchaseLink select the three links of the
// «Más información» field by what they point at, not by their labels: the
// wording may change, the destination is the identity (P-04).
var (
	protocolLink = regexp.MustCompile(`\.pdf(?:[?#].*)?$`)
	signupLink   = regexp.MustCompile(`/es/tramites/tramite-alta-como-usuario-registrado`)
	purchaseLink = regexp.MustCompile(`^https://w2\.alicante\.es/ciudadano`)
)

// parseTrackFicha parses the track sheet into its raw shape. The checks of
// parseFicha stand (title, node type); this parser adds the data the track
// publishes: a body without the schedule, the period, the notice or the
// protocol link stops with the source_changed error, because the served
// answer would look like data while missing what the capture publishes
// (P-04).
func parseTrackFicha(body []byte, slug string) (TrackFicha, error) {
	ficha, err := parseFicha(body, slug)
	if err != nil {
		return TrackFicha{}, err
	}
	track := TrackFicha{Ficha: ficha}
	track.Period = periodOf(ficha.Schedule)
	if len(ficha.Schedule) == 0 {
		return TrackFicha{}, changed("la ficha de la pista ya no lleva su horario (field-equipamiento-horario)")
	}
	if track.Period == nil {
		return TrackFicha{}, changed("la ficha de la pista ya no nombra el periodo de su horario («entre el … y el …»)")
	}
	if stamp := newsPublished.FindSubmatch(body); stamp != nil {
		track.UpdatedAt = stampDay(string(stamp[1]))
	}
	if m := masinfoField.FindSubmatch(body); m != nil {
		content := m[1]
		if i := bytes.Index(content, []byte(`<div class="field-items"`)); i >= 0 {
			content = content[i:]
		}
		track.Aviso = richLines(content)
		track.AvisoDate = avisoDateOf(string(collapse(content)), track.UpdatedAt)
		for _, a := range anchorHref.FindAllSubmatch(content, -1) {
			href := absoluteURL(html.UnescapeString(string(a[1])))
			switch {
			case track.ProtocolURL == "" && protocolLink.MatchString(href):
				track.ProtocolURL = href
			case track.SignupURL == "" && signupLink.MatchString(href):
				track.SignupURL = href
			case track.PurchaseURL == "" && purchaseLink.MatchString(href):
				track.PurchaseURL = href
			}
		}
	}
	if len(track.Aviso) == 0 {
		return TrackFicha{}, changed("la ficha de la pista ya no lleva su aviso para los usuarios (masinfo)")
	}
	if track.AvisoDate == "" {
		return TrackFicha{}, changed("la ficha de la pista ya no nombra el día de su aviso («a partir del …»)")
	}
	if track.ProtocolURL == "" {
		return TrackFicha{}, changed("la ficha de la pista ya no enlaza el protocolo de uso (PDF)")
	}
	return track, nil
}

// periodOf reads the period the schedule text names. The recurring dates
// carry no year in the source: From and To are the month-day form
// («--10-01»), never a year this program invented (P-04).
func periodOf(schedule []string) *TrackPeriod {
	if m := schedulePeriod.FindStringSubmatch(strings.Join(schedule, " ")); m != nil {
		from, ok := monthDay(m[1], m[2])
		if !ok {
			return nil
		}
		to, ok := monthDay(m[3], m[4])
		if !ok {
			return nil
		}
		return &TrackPeriod{Kind: "general", From: from, To: to}
	}
	return nil
}

// monthDay renders «1 de octubre» as the ISO month-day «--10-01».
func monthDay(day, month string) (string, bool) {
	n, err := strconv.Atoi(day)
	if err != nil || n < 1 || n > 31 {
		return "", false
	}
	m, ok := months[strings.ToLower(month)]
	if !ok {
		return "", false
	}
	return fmt.Sprintf("--%02d-%02d", m, n), true
}

// avisoDateOf reads the day the notice writes: the explicit year the
// notice carries, or the year of the page's own stamp when it omits one
// (P-04: the only year the source gives). A date whose day or month
// cannot be read stays empty.
func avisoDateOf(text, stamp string) string {
	m := avisoDay.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n < 1 || n > 31 {
		return ""
	}
	month, ok := months[strings.ToLower(m[2])]
	if !ok {
		return ""
	}
	year := m[3]
	if len(year) != 4 {
		// A notice that names no year gets no date: the day the portal last
		// touched the page is not the day the notice was written (P-04).
		return ""
	}
	return fmt.Sprintf("%s-%02d-%02d", year, month, n)
}

// stampDay is the AAAA-MM-DD day of an RFC3339 stamp.
func stampDay(stamp string) string {
	day, _, ok := strings.Cut(stamp, "T")
	if !ok || len(day) != 10 {
		return ""
	}
	return day
}

// parseTrackContents parses the `contenidos` page of the track into its
// raw shape. A body that stops being a contenidos page, or that loses its
// body text or its related links, stops with the source_changed error
// (P-04).
func parseTrackContents(body []byte) (TrackContents, error) {
	if !nodeTypeContenidos.Match(body) {
		return TrackContents{}, changed("la página contenidos de la pista ya no es una página de contenidos (node-type-contenidos)")
	}
	contents := TrackContents{}
	if m := pageTitle.FindSubmatch(body); m != nil {
		contents.Title = collapse(m[1])
	}
	if contents.Title == "" {
		return TrackContents{}, changed("la página contenidos de la pista ya no lleva su título (h1#page-title)")
	}
	if m := newsPublished.FindSubmatch(body); m != nil {
		contents.UpdatedAt = stampDay(string(m[1]))
	}
	if seg := contentsBody.FindSubmatch(body); seg != nil {
		contents.Summary = richLines(seg[1])
		// The body text carries its own anchor when it points at the
		// facility sheet: it is a named link of the page too.
		for _, a := range enlaceLink.FindAllSubmatch(seg[1], -1) {
			label := collapse(a[2])
			if label == "" {
				continue
			}
			contents.Links = append(contents.Links, TrackLink{
				Label: label,
				URL:   absoluteURL(html.UnescapeString(string(a[1]))),
			})
		}
	}
	if len(contents.Summary) == 0 {
		return TrackContents{}, changed("la página contenidos de la pista ya no lleva su texto (field-name-body)")
	}
	if seg := enlaceField.FindSubmatch(body); seg != nil {
		for _, a := range enlaceLink.FindAllSubmatch(seg[1], -1) {
			label := collapse(a[2])
			if label == "" {
				continue
			}
			contents.Links = append(contents.Links, TrackLink{
				Label: label,
				URL:   absoluteURL(html.UnescapeString(string(a[1]))),
			})
		}
	}
	if len(contents.Links) == 0 {
		return TrackContents{}, changed("la página contenidos de la pista ya no lleva sus enlaces relacionados (field-enlace)")
	}
	return contents, nil
}
