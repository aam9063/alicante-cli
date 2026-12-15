package depweb

// This file parses the news piece that carries the opening and closing
// hours of the municipal pools (the captured shape of testdata/dep-web/
// horario-bano-libre.html). It is a news piece, not a field (SPIKE-15 §8):
// one facility per h2 heading, one pool or space per h3 subheading, and
// the lines under them with the days, the time ranges, the CERRADA states
// and the effective dates («a partir del …») the page writes. The year the
// page never writes for those dates is the year of the page's own stamp,
// the only year the source gives (P-04: nothing invented beyond it).

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// HoursEntry is one line of the hours news in its structured shape: the
// facility heading and the space subheading it belongs to, the days and
// the time ranges the line publishes, the state when the line closes a
// space, the raw line itself (verbatim, P-04) and the effective date the
// paragraph above the line gives.
type HoursEntry struct {
	// Facility is the h2 heading of the news, without the trailing colon.
	Facility string
	// Space is the h3 subheading («PISCINA INTERIOR») or empty when the
	// lines hang directly from the facility heading.
	Space string
	// Days is the day span the line opens with («Lunes a viernes»,
	// «Sábados y domingos») or empty when the line closes a space without
	// naming days.
	Days string
	// Ranges are the time ranges of the line, normalized as HH:MM-HH:MM.
	Ranges []string
	// State is «cerrada» when the line says CERRADA, empty otherwise.
	State string
	// Raw is the line itself, exactly as the page writes it.
	Raw string
	// EffectiveDate is the AAAA-MM-DD day the «a partir del …» paragraph
	// of this facility gives, resolved with the year of the page stamp;
	// empty when the facility gives none.
	EffectiveDate string
}

// HoursNews is the parsed news piece: the identity the attribution needs
// and the entries in page order.
type HoursNews struct {
	// Title is the h1 of the news.
	Title string
	// PublishedAt is the og:updated_time stamp (RFC3339 with offset);
	// UpdatedAt is the day the sidebar's «Última actualización» carries
	// (AAAA-MM-DD). The effective dates resolve their year with this one.
	PublishedAt string
	UpdatedAt   string
	// Entries are the structured lines in page order.
	Entries []HoursEntry
	// SourceURL, RetrievedAt, Stale and FromCache are the freshness data
	// of the fetch (P-08).
	SourceURL   string
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// nodeTypeNews is the marker of a news piece.
var nodeTypeNews = regexp.MustCompile(`node-type-noticias`)

// newsPublished is the og:updated_time stamp of the page.
var newsPublished = regexp.MustCompile(`<meta property="og:updated_time" content="([^"]+)"`)

// newsChanged is the sidebar's «Última actualización» day (dd/mm/yyyy).
var newsChanged = regexp.MustCompile(`(?s)views-field-changed.*?<span class="field-content">([0-9]{2})/([0-9]{2})/([0-9]{4})</span>`)

// newsBody captures the body of the news piece: the rich text of the
// noticia-contenido field, up to the sharing block the page appends.
var newsBody = regexp.MustCompile(`(?s)field-name-field-noticia-contenido[^"]*"[^>]*>(.*?)<div class="service-links`)

// blockSplit breaks the body into the ordered blocks the page means: h2
// opens a facility, h3 opens a space, li and p carry one line each.
var blockSplit = regexp.MustCompile(`(?i)<(h2|h3|li|p)\b[^>]*>|</(h2|h3|li|p)>`)

// daysSpan matches the leading day span of a line: «Lunes a viernes»,
// «Sábados y domingos», «Todos los días».
var daysSpan = regexp.MustCompile(`(?i)^((?:lunes|martes|mi[eé]rcoles|jueves|viernes|s[aá]bado|domingo)s?(?:\s+(?:y|a)\s+(?:lunes|martes|mi[eé]rcoles|jueves|viernes|s[aá]bado|domingo)s?)*)\b`)

// timeRange matches every «de 8:00h a 21:30h» pair a line carries.
var timeRange = regexp.MustCompile(`(\d{1,2}):(\d{2})\s*h?\s*a\s*(\d{1,2}):(\d{2})`)

// closedState is the word the page uses to close a space.
var closedState = regexp.MustCompile(`(?i)cerrad[oa]`)

// effectiveDate matches the «a partir del 7 de septiembre» paragraph.
var effectiveDate = regexp.MustCompile(`(?i)a partir del (\d{1,2}) de ([a-záéíóú]+)`)

// months maps the Spanish month names the page writes to their numbers.
var months = map[string]int{
	"enero": 1, "febrero": 2, "marzo": 3, "abril": 4, "mayo": 5, "junio": 6,
	"julio": 7, "agosto": 8, "septiembre": 9, "setiembre": 9, "octubre": 10,
	"noviembre": 11, "diciembre": 12,
}

// parseHoursNews parses the news body into its structured entries. A body
// without the news shape stops with source_changed (P-04).
func parseHoursNews(body []byte) (HoursNews, error) {
	if !nodeTypeNews.Match(body) {
		return HoursNews{}, changed("la noticia de horarios ya no es una noticia (node-type-noticias)")
	}
	news := HoursNews{}
	if m := pageTitle.FindSubmatch(body); m != nil {
		news.Title = collapse(m[1])
	}
	if news.Title == "" {
		return HoursNews{}, changed("la noticia de horarios ya no lleva su título (h1#page-title)")
	}
	if m := newsPublished.FindSubmatch(body); m != nil {
		news.PublishedAt = string(m[1])
	}
	if m := newsChanged.FindSubmatch(body); m != nil {
		news.UpdatedAt = changedDay(string(m[3]), string(m[2]), string(m[1]))
	}
	content := newsBody.FindSubmatch(body)
	if content == nil {
		return HoursNews{}, changed("la noticia de horarios ya no lleva su cuerpo (field-noticia-contenido)")
	}
	entries, ambiguous := entriesOf(newsBlocks(content[1]), news.PublishedAt)
	if len(ambiguous) > 0 {
		return HoursNews{}, changed("la fecha de entrada en vigor de «" + ambiguous[0] + "» aparece después de sus líneas de horario: no se puede saber a qué líneas aplica")
	}
	news.Entries = entries
	if len(news.Entries) == 0 {
		return HoursNews{}, changed("la noticia de horarios ya no lleva ningún horario por instalación")
	}
	return news, nil
}

// changedDay renders dd/mm/yyyy as the day the page means, day-first and
// never reordered (P-04).
func changedDay(y, m, d string) string {
	t, err := parseDay(d + "/" + m + "/" + y)
	if err != nil {
		return ""
	}
	return t
}

// parseDay renders dd/mm/yyyy as AAAA-MM-DD or fails.
func parseDay(ddmmyyyy string) (string, error) {
	parts := strings.Split(ddmmyyyy, "/")
	if len(parts) != 3 {
		return "", fmt.Errorf("no es una fecha dd/mm/yyyy: %q", ddmmyyyy)
	}
	return parts[2] + "-" + parts[1] + "-" + parts[0], nil
}

// newsBlocks is the block walker of the news body: it yields (tag, text)
// in document order for the h2, h3, li and p elements the body carries.
func newsBlocks(block []byte) [][2]string {
	var out [][2]string
	matches := blockSplit.FindAllSubmatchIndex(block, -1)
	type open struct {
		tag   string
		start int
	}
	var stack []open
	for i := 0; i < len(matches); i++ {
		m := matches[i]
		whole := string(block[m[0]:m[1]])
		closing := strings.HasPrefix(whole, "</")
		var tag string
		if m[2] >= 0 {
			tag = strings.ToLower(string(block[m[2]:m[3]]))
		} else {
			tag = strings.ToLower(string(block[m[4]:m[5]]))
		}
		if !closing {
			stack = append(stack, open{tag: tag, start: m[1]})
			continue
		}
		for j := len(stack) - 1; j >= 0; j-- {
			if stack[j].tag == tag {
				inner := block[stack[j].start:m[0]]
				// An h2 or h3 carries its heading inline; li and p carry
				// one line each.
				text := collapse(inner)
				if text != "" {
					out = append(out, [2]string{tag, text})
				}
				stack = stack[:j]
				break
			}
		}
	}
	return out
}

// entriesOf walks the blocks in page order and builds the entries: an h2
// opens a facility, an h3 opens a space, li and p close one entry each
// with the days, ranges, state and raw line; a p that carries an effective
// date updates the current facility's date.
func entriesOf(blocks [][2]string, yearStamp string) ([]HoursEntry, []string) {
	entries := make([]HoursEntry, 0, 8)
	ambiguous := make([]string, 0, 0)
	flagged := map[string]bool{}
	linesWithoutDate := map[string]bool{}
	facility, space := "", ""
	effective := ""
	for _, b := range blocks {
		tag, text := b[0], b[1]
		switch tag {
		case "h2":
			facility = strings.TrimSuffix(strings.TrimSpace(text), ":")
			space = ""
			effective = ""
		case "h3":
			space = strings.TrimSuffix(strings.TrimSpace(text), ":")
		case "p":
			if m := effectiveDate.FindStringSubmatch(text); m != nil {
				effective = resolveEffective(m[1], m[2], yearStamp)
				// A date paragraph that comes after the lines of its facility
				// leaves those lines without a date: the reader cannot tell
				// which lines it applies to, so it is reported, not guessed.
				if linesWithoutDate[facility] && !flagged[facility] {
					flagged[facility] = true
					ambiguous = append(ambiguous, facility)
				}
			}
		case "li":
			line := text
			entry := HoursEntry{
				Facility:      facility,
				Space:         space,
				Raw:           line,
				EffectiveDate: effective,
			}
			if m := daysSpan.FindString(line); m != "" {
				entry.Days = m
			}
			for _, r := range timeRange.FindAllStringSubmatch(line, -1) {
				entry.Ranges = append(entry.Ranges, r[1]+":"+r[2]+"-"+r[3]+":"+r[4])
			}
			if closedState.MatchString(line) {
				entry.State = "cerrada"
			}
			if entry.Days != "" || len(entry.Ranges) > 0 || entry.State != "" {
				if effective == "" {
					linesWithoutDate[facility] = true
				}
				entries = append(entries, entry)
			}
		}
	}
	return entries, ambiguous
}

// resolveEffective builds the AAAA-MM-DD of «a partir del <d> de <mes>»:
// the day and month the page writes and the year of the page's own stamp,
// the only year the source gives (P-04).
func resolveEffective(day, month, stamp string) string {
	n, err := strconv.Atoi(day)
	if err != nil {
		return ""
	}
	m, ok := months[strings.ToLower(month)]
	if !ok {
		return ""
	}
	year := yearOf(stamp)
	if year == "" {
		return ""
	}
	return fmt.Sprintf("%s-%02d-%02d", year, m, n)
}

// yearOf reads the year of an RFC3339 stamp.
func yearOf(stamp string) string {
	if len(stamp) < 4 {
		return ""
	}
	return stamp[:4]
}
