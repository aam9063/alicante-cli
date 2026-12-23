package depweb

// The catalogue of municipal sports activities (DEP-02): the two
// description PDFs the activities page links (aquatic and physical
// activities, each with the age range its text publishes) and the price
// calendar PDF (days, sessions and the price without bonification of the
// aquatic and the «seco» activities). Everything served here is what the
// PDFs write, verbatim (P-04); the text is collapsed before parsing so the
// two engines of internal/pdftext give the same reading (the Go reader,
// the one a machine without pdftotext has, lays one token per line).

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// The identity of the catalogue documents (P-05).
const (
	AqDescriptionURL  = "https://www.alicante.es/sites/default/files/documentos/202503/descripcion_actv._acuaticas.pdf"
	FisDescriptionURL = "https://www.alicante.es/sites/default/files/documentos/202503/descripcion_actividades_fisicas.pdf"
)

// The catalogue links of the activities page. The portal renames the folder,
// the prefix and the version suffix of its PDFs every season, and publishes
// one price calendar per cuatrimestre: the catalogue follows the page and
// never a fixed calendar URL (docs/sources.md, SRC-DEP-WEB). Only documents
// of the portal's own files folder are followed.
var (
	catalogueLink   = regexp.MustCompile(`(?is)<a\b[^>]*href="(https://www\.alicante\.es/sites/default/files/documentos/[^"?#]+\.pdf)"[^>]*>(.*?)</a>`)
	aquaticPDFName  = regexp.MustCompile(`(?i)/descripcion_act[^/]*acuatic[^/]*\.pdf$`)
	physicalPDFName = regexp.MustCompile(`(?i)/descripcion_act[^/]*fisic[^/]*\.pdf$`)
	pricesPDFName   = regexp.MustCompile(`(?i)/[^/]*calendario_precios[^/]*\.pdf$`)
	periodOfLink    = regexp.MustCompile(`(?i)(\d)\s*[ºª°o]\s*cuatrimestre`)
	htmlTag         = regexp.MustCompile(`(?s)<[^>]*>`)
)

// priceCalendarLink is one price calendar the page links: its URL and the
// period the text of the link names, empty when it names none.
type priceCalendarLink struct {
	URL    string
	Period string
}

// catalogueLinks are the documents of the catalogue as the page links them.
type catalogueLinks struct {
	Aquatic  string
	Physical string
	Prices   []priceCalendarLink
}

// parseCatalogueLinks reads the links of the catalogue documents out of the
// activities page, each URL once and in the order of the page. A description
// the page does not link keeps its last known URL.
func parseCatalogueLinks(body []byte) catalogueLinks {
	links := catalogueLinks{Aquatic: AqDescriptionURL, Physical: FisDescriptionURL}
	seenAquatic, seenPhysical := false, false
	index := map[string]int{}
	for _, m := range catalogueLink.FindAllSubmatch(body, -1) {
		url := html.UnescapeString(string(m[1]))
		switch {
		case aquaticPDFName.MatchString(url):
			if !seenAquatic {
				links.Aquatic, seenAquatic = url, true
			}
		case physicalPDFName.MatchString(url):
			if !seenPhysical {
				links.Physical, seenPhysical = url, true
			}
		case pricesPDFName.MatchString(url):
			period := ""
			text := collapsePDF(html.UnescapeString(string(htmlTag.ReplaceAll(m[2], []byte(" ")))))
			if p := periodOfLink.FindStringSubmatch(text); p != nil {
				period = p[1] + "º cuatrimestre"
			}
			if i, ok := index[url]; ok {
				if links.Prices[i].Period == "" {
					links.Prices[i].Period = period
				}
				continue
			}
			index[url] = len(links.Prices)
			links.Prices = append(links.Prices, priceCalendarLink{URL: url, Period: period})
		}
	}
	return links
}

// The two families of activities the catalogue names.
const (
	FamilyAquatic  = "acuaticas"
	FamilyPhysical = "fisicas"
)

// CourseActivity is one activity of the catalogue: its name, the family,
// the level when the source names one (PREESCOLAR, INFANTIL, CADETE), the
// age phrase verbatim and the months it means when the phrase is a range,
// and the description the PDF publishes.
type CourseActivity struct {
	ID          string
	Family      string
	Title       string
	Level       string
	AgesText    string
	MinMonths   *int
	MaxMonths   *int
	Description string
	SourceURL   string
}

// CoursePrice is one row of the price calendar: the kind of activity, the
// day block, the number of sessions and the price without bonification, as
// the PDF writes them.
type CoursePrice struct {
	Kind     string // acuatica or seco
	Days     string
	Sessions int
	PriceEur float64
	// Period is the cuatrimestre the page names for the calendar of the row,
	// empty when it names none; SourceURL is that calendar.
	Period    string
	SourceURL string
}

// CoursesCatalog is the parsed catalogue: the activities of the two
// description PDFs, the prices of every calendar the page links and the
// links of the documents.
type CoursesCatalog struct {
	Season     string
	Activities []CourseActivity
	Prices     []CoursePrice
	Sources    []string
	// Degraded lists the PDFs whose extracted text did not have the layout
	// the parser reads: the answer carries what could be read and a notice
	// with the link to the PDF (SPIKE-03 §5).
	Degraded []string
	// PricesMissing lists the calendars that could not be fetched, or the
	// activities page itself when it links none: the activities are served
	// anyway and the notice says which prices are missing.
	PricesMissing []string
	RetrievedAt   time.Time
	Stale         bool
	FromCache     bool
}

// errCourseLayout is the sentinel of a PDF whose extracted text does not
// have the layout the parser reads (the Go reader of internal/pdftext
// scrambles the order of the text boxes of this document: headings come
// after their description). The caller degrades the answer with a notice
// and the link to the PDF, never serving a description to the wrong
// activity (P-04, SPIKE-03 §5).
var errCourseLayout = errors.New("maqueta del PDF distinta de la captura")

// whitespace runs collapse to one space: the two pdftext engines differ in
// layout (the Go reader puts one token per line) and everything here is
// read from the flow of the document.
var wsRunsCourse = regexp.MustCompile(`\s+`)

// collapsePDF gives the flow of an extracted text with single spaces.
func collapsePDF(text string) string {
	return strings.TrimSpace(wsRunsCourse.ReplaceAllString(pdfNoise.Replace(text), " "))
}

// ageRangeA is «de X a Y meses» / «de X a Y años».
var ageRangeA = regexp.MustCompile(`(?i)de\s+(\d{1,2})\s*(?:y\s+los\s+|a\s+)\s*(\d{1,2})\s*(meses|años)`)
var ageRangeFrom = regexp.MustCompile(`(?i)(?:de|entre)\s+(\d{1,2})\s+a\s+(\d{1,2})\s*(meses|años)`)
var ageMinOnly = regexp.MustCompile(`(?i)(?:mayores?\s+de|a partir de)\s+(\d{1,2})\s*(meses|años)`)

// monthsOf converts a count of months or years to months.
func monthsOf(n int, unit string) int {
	if strings.HasPrefix(strings.ToLower(unit), "mes") {
		return n
	}
	return n * 12
}

// courseAges reads the first age phrase of a text: the range (min..max) or
// the minimum (min..nil) and the verbatim phrase the source wrote. A text
// with no age phrase answers empty and no bounds (P-04: no age invented).
func courseAges(text string) (string, *int, *int) {
	if m := ageRangeA.FindStringSubmatch(text); m != nil {
		lo, _ := strconv.Atoi(m[1])
		hi, _ := strconv.Atoi(m[2])
		min, max := monthsOf(lo, m[3]), monthsOf(hi, m[3])
		return collapse([]byte(m[0])), &min, &max
	}
	if m := ageRangeFrom.FindStringSubmatch(text); m != nil {
		lo, _ := strconv.Atoi(m[1])
		hi, _ := strconv.Atoi(m[2])
		min, max := monthsOf(lo, m[3]), monthsOf(hi, m[3])
		return collapse([]byte(m[0])), &min, &max
	}
	if m := ageMinOnly.FindStringSubmatch(text); m != nil {
		lo, _ := strconv.Atoi(m[1])
		min := monthsOf(lo, m[2])
		return collapse([]byte(m[0])), &min, nil
	}
	return "", nil, nil
}

// courseSlug folds an activity title into its identifier suffix: lower
// case, ASCII letters and digits, the rest a dash.
func courseSlug(title string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case r == 'á' || r == 'à' || r == 'ä':
			b.WriteRune('a')
			lastDash = false
		case r == 'é' || r == 'è' || r == 'ë':
			b.WriteRune('e')
			lastDash = false
		case r == 'í' || r == 'ì' || r == 'ï':
			b.WriteRune('i')
			lastDash = false
		case r == 'ó' || r == 'ò' || r == 'ö':
			b.WriteRune('o')
			lastDash = false
		case r == 'ú' || r == 'ù' || r == 'ü':
			b.WriteRune('u')
			lastDash = false
		case r == 'ñ':
			b.WriteRune('n')
			lastDash = false
		default:
			if !lastDash {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// The activities of the aquatic description the parser anchors on, in page
// order: the heading the PDF writes and the title the catalogue serves.
var aquaticHeadings = []struct {
	Needle string
	Title  string
	Level  string
}{
	{"ACTIVIDAD ACUÁTICA BEBÉS", "Actividad acuática bebés", ""},
	{"NATACIÓN JUVENIL", "Natación juvenil", ""},
	{"NATACIÓN ADULTOS INICIO Y PERFECCIONAMIENTO", "Natación adultos: inicio y perfeccionamiento", ""},
	{"AQUAGYM", "Aquagym", ""},
	{"NATACIÓN MAYORES", "Natación mayores", ""},
	{"NATACIÓN EMBARAZADAS", "Natación embarazadas", ""},
}

// The three levels the aquatic description publishes in one sentence:
// «NATACIÓN: PREESCOLAR DE 3 A 5 AÑOS, INFANTIL DE 6 A 9 AÑOS, CADETE DE
// 10 A 12 AÑOS».
var natacionLevels = regexp.MustCompile(`(?i)(PREESCOLAR|INFANTIL|CADETE)\s+DE\s+(\d{1,2})\s+A\s+(\d{1,2})\s+AÑOS`)

// parseAquaticDescription reads the aquatic description PDF into the
// activities it names, with the age phrase each one publishes.
func parseAquaticDescription(text string) ([]CourseActivity, error) {
	flow := collapsePDF(text)
	if !strings.HasPrefix(flow, "DESCRIPCIÓN ACTIVIDADES ACUÁTICAS") {
		return nil, errCourseLayout
	}
	out := make([]CourseActivity, 0, 10)
	// The levels of the natación sentence come first in the page.
	if m := natacionLevels.FindAllStringSubmatch(flow, -1); len(m) > 0 {
		for _, lv := range m {
			lo, _ := strconv.Atoi(lv[2])
			hi, _ := strconv.Atoi(lv[3])
			title := "Natación " + strings.ToLower(lv[1])
			ageText := collapse([]byte(lv[0]))
			min, max := lo*12, hi*12
			out = append(out, CourseActivity{
				ID: "acuaticas-" + courseSlug(lv[1]), Family: FamilyAquatic,
				Title: title, Level: strings.ToLower(lv[1]),
				AgesText: ageText, MinMonths: &min, MaxMonths: &max,
				Description: natacionDescription(flow),
				SourceURL:   AqDescriptionURL,
			})
		}
	}
	for i, h := range aquaticHeadings {
		idx := strings.Index(flow, h.Needle)
		if idx < 0 {
			continue
		}
		rest := flow[idx+len(h.Needle):]
		// The block runs to the next heading of the list, or to the footer.
		end := len(rest)
		for _, other := range aquaticHeadings {
			if other.Needle == h.Needle {
				continue
			}
			if j := strings.Index(rest, other.Needle); j >= 0 && j < end {
				end = j
			}
		}
		if j := strings.Index(rest, "Actividades deportivas municipales:"); j >= 0 && j < end {
			end = j
		}
		// The natación levels sentence belongs to the three natación
		// entries, never to the activity before it.
		if j := strings.Index(rest, "NATACIÓN:"); j >= 0 && j < end {
			end = j
		}
		block := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest[:end]), "."))
		agesText, min, max := courseAges(block)
		out = append(out, CourseActivity{
			ID: "acuaticas-" + courseSlug(h.Title), Family: FamilyAquatic,
			Title: h.Title, Level: h.Level,
			AgesText: agesText, MinMonths: min, MaxMonths: max,
			Description: block, SourceURL: AqDescriptionURL,
		})
		_ = i
	}
	if len(out) < 9 {
		return nil, changed("el PDF de actividades acuáticas ya no lleva las actividades que la captura guarda")
	}
	return out, nil
}

// natacionDescription is the sentence block of the natación levels: the
// text that follows the levels sentence up to the next heading.
func natacionDescription(flow string) string {
	locs := natacionLevels.FindAllStringIndex(flow, -1)
	if len(locs) == 0 {
		return ""
	}
	rest := flow[locs[len(locs)-1][1]:]
	end := len(rest)
	for _, h := range aquaticHeadings {
		if j := strings.Index(rest, h.Needle); j >= 0 && j < end {
			end = j
		}
	}
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest[:end]), "."))
}

// nameFromFragment takes the activity name out of the text between the
// previous separator and a colon: the name is the run of at most six words
// that starts at its first capitalised word («a lo largo del recorrido
// Yoga» → «Yoga»).
func nameFromFragment(frag string) string {
	words := strings.Fields(frag)
	if len(words) == 0 {
		return ""
	}
	start := len(words) - 6
	if start < 0 {
		start = 0
	}
	for i := start; i < len(words); i++ {
		r := []rune(words[i])
		if len(r) > 0 && r[0] >= 'A' && r[0] <= 'Z' {
			return strings.Join(words[i:], " ")
		}
	}
	return ""
}

// physicalName rejects the footer and the contact mail as activity names.
func physicalName(name string) bool {
	if name == "" || strings.Contains(name, "@") {
		return false
	}
	if strings.HasPrefix(strings.ToLower(name), "actividades deportivas municipales") {
		return false
	}
	return true
}

// parsePhysicalDescription reads the physical description PDF: the note
// that the activities are from 16, and the «Nombre: descripción» pairs the
// page publishes, with the age phrase each description carries (the
// «Mayores en activo» one is the only one that names 63). The two pdftext
// engines keep every pair together but may list them in another order, and
// the Go reader leaves a space before the colon of one name: the flow is
// normalised for that space and the pairs are read in the order they come.
func parsePhysicalDescription(text string) ([]CourseActivity, error) {
	flow := collapsePDF(text)
	if !strings.HasPrefix(flow, "DESCRIPCIÓN ACTIVIDADES FÍSICAS") {
		return nil, errCourseLayout
	}
	if !strings.Contains(flow, "ACTIVIDADES MUNICIPALES EN SALA Y AIRE LIBRE") {
		return nil, errCourseLayout
	}
	flow = strings.ReplaceAll(flow, " :", ":")
	baseAges, baseMin, baseMax := courseAges(flow)
	baseAges = strings.TrimSuffix(baseAges, ".")
	// The header line is not an activity: the scan starts after it.
	if j := strings.Index(flow, "A PARTIR DE 16 AÑOS."); j >= 0 {
		flow = flow[j+len("A PARTIR DE 16 AÑOS."):]
	}
	type mark struct {
		colon int
		name  string
	}
	var marks []mark
	cursor := 0
	for i := 0; i < len(flow); {
		j := strings.Index(flow[i:], ": ")
		if j < 0 {
			break
		}
		colon := i + j
		frag := strings.TrimSpace(flow[cursor:colon])
		name := nameFromFragment(frag)
		if physicalName(name) {
			marks = append(marks, mark{colon: colon, name: name})
		}
		cursor = colon + 2
		i = colon + 2
	}
	out := make([]CourseActivity, 0, len(marks))
	for idx, m := range marks {
		end := len(flow)
		if idx+1 < len(marks) {
			end = marks[idx+1].colon
		}
		desc := strings.TrimSpace(flow[m.colon+2 : end])
		if idx+1 < len(marks) {
			desc = strings.TrimSuffix(desc, marks[idx+1].name)
			desc = strings.TrimSpace(desc)
		}
		if j := strings.Index(desc, "Actividades deportivas municipales"); j >= 0 {
			desc = strings.TrimSpace(desc[:j])
		}
		desc = strings.TrimSuffix(desc, ".")
		agesText, min, max := courseAges(desc)
		if agesText == "" {
			agesText, min, max = baseAges, baseMin, baseMax
		}
		out = append(out, CourseActivity{
			ID: "fisicas-" + courseSlug(m.name), Family: FamilyPhysical,
			Title: m.name, AgesText: agesText, MinMonths: min, MaxMonths: max,
			Description: desc, SourceURL: FisDescriptionURL,
		})
	}
	if len(out) < 8 {
		return nil, changed("el PDF de actividades físicas ya no lleva las actividades que la captura guarda")
	}
	return out, nil
}

// The calendar marks: the season header, the date range that names the
// same years when the header is not in the extracted text (the Go reader
// does not carry it), and the price rows by day block.
var (
	seasonMark     = regexp.MustCompile(`CUATRIMESTRE\s+(\d{4}/\d{4})`)
	rangeMark      = regexp.MustCompile(`(?i)Del\s+\d{1,2}\s+de\s+[a-záéíóú]+\s+de\s+(\d{4})\s+a\s+\d{1,2}\s+de\s+[a-záéíóú]+\s+(\d{4})`)
	priceDaysRow   = regexp.MustCompile(`(LUNES Y MIÉRCOLES|MARTES Y JUEVES|VIERNES|SÁBADO)\d?\s+([0-9]+[.,][0-9]{2})`)
	sessionDaysRow = regexp.MustCompile(`(LUNES Y MIÉRCOLES|MARTES Y JUEVES|VIERNES|SÁBADO)\s+(\d{1,2})\s+sesiones`)
)

// coursePriceKinds are the two price columns of the calendar, in the order
// the document publishes them.
var coursePriceKinds = []string{"acuatica", "seco"}

// priceDays are the day blocks of the calendar and how many price rows each
// one has: every block has an aquatic price, and all but Saturday a «seco»
// one (the document of the 2nd cuatrimestre calls it «sala y aire libre»).
var priceDays = []struct {
	days string
	rows int
}{
	{"LUNES Y MIÉRCOLES", 2}, {"MARTES Y JUEVES", 2}, {"VIERNES", 2}, {"SÁBADO", 1},
}

// parsePriceCalendar reads one price calendar PDF: the season, the sessions
// and the price without bonification of the aquatic and «seco» blocks, and
// the adapted aquatic activity the footer names.
//
// The engines of internal/pdftext interleave the two price columns in
// different ways, but both read the aquatic column before the «seco» one, so
// the first price of a day block is the aquatic one and the second the
// «seco» one. A document without exactly those rows is not served half-read:
// the prices come back empty and the caller degrades with the link (P-04).
func parsePriceCalendar(text, url string) (season string, prices []CoursePrice, adapted *CourseActivity) {
	flow := collapsePDF(text)
	if m := seasonMark.FindStringSubmatch(flow); m != nil {
		season = m[1]
	} else if m := rangeMark.FindStringSubmatch(flow); m != nil {
		season = m[1] + "/" + m[2]
	}
	sessions := map[string]int{}
	for _, m := range sessionDaysRow.FindAllStringSubmatch(flow, -1) {
		n, _ := strconv.Atoi(m[2])
		sessions[m[1]] = n
	}
	byDays := map[string][]float64{}
	for _, m := range priceDaysRow.FindAllStringSubmatch(flow, -1) {
		price, err := strconv.ParseFloat(strings.Replace(m[2], ",", ".", 1), 64)
		if err != nil {
			continue
		}
		byDays[m[1]] = append(byDays[m[1]], price)
	}
	complete := true
	for _, d := range priceDays {
		row := byDays[d.days]
		if len(row) != d.rows || sessions[d.days] == 0 {
			complete = false
		} else if d.rows == 2 && row[0] <= row[1] {
			// The aquatic price has always been the higher one: the opposite
			// means the columns came in another order.
			complete = false
		}
	}
	if complete {
		for i, kind := range coursePriceKinds {
			for _, d := range priceDays {
				if i < d.rows {
					prices = append(prices, CoursePrice{
						Kind: kind, Days: d.days, Sessions: sessions[d.days],
						PriceEur: byDays[d.days][i], SourceURL: url,
					})
				}
			}
		}
	}
	if idx := strings.Index(flow, "Actividad acuática adaptada"); idx >= 0 {
		rest := flow[idx:]
		end := len(rest)
		if j := strings.Index(rest, "Teléfono"); j >= 0 {
			end = j
		}
		desc := strings.TrimSpace(rest[:end])
		// The footer gives a mailbox after the colon: the answer cites the
		// activity, never the address (the capture card says so).
		if k := strings.Index(desc, ":"); k >= 0 {
			desc = strings.TrimSpace(desc[:k])
		}
		adapted = &CourseActivity{
			ID: "acuaticas-actividad-acuatica-adaptada", Family: FamilyAquatic,
			Title: "Actividad acuática adaptada", Description: desc,
			SourceURL: url,
		}
	}
	return season, prices, adapted
}

// FetchCoursesCatalog reads the activities page, follows its links to the
// description PDFs and to every price calendar, and parses them: one polite
// fetch per document, with the crawl delay between them (P-06). Without the
// page or a description there is no catalogue; without a calendar the
// activities are served and the missing prices are reported.
func (c *Client) FetchCoursesCatalog(ctx context.Context, q Query) (CoursesCatalog, error) {
	cat := CoursesCatalog{}
	fetched := 0
	stamp := func(at time.Time, fromCache, stale bool) {
		if fetched == 0 || at.Before(cat.RetrievedAt) {
			cat.RetrievedAt = at
		}
		cat.FromCache = fromCache && (fetched == 0 || cat.FromCache)
		cat.Stale = cat.Stale || stale
		fetched++
	}
	fetchPDF := func(url, what string) (string, error) {
		c.wait()
		res, err := c.hc.Fetch(ctx, httpx.Request{
			Source:       cacheNamespace,
			URL:          c.fileURL(url),
			TTL:          FichaTTL,
			Refresh:      q.Refresh,
			Offline:      q.Offline,
			AllowedHosts: c.allowed,
		})
		if err != nil {
			c.pending = true
			return "", mapFetchError(err, what)
		}
		c.pending = !res.FromCache
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return "", changed(fmt.Sprintf("HTTP %d en %s", res.StatusCode, what))
		}
		ex, eerr := pdftext.Extract(bytes.NewReader(res.Body), int64(len(res.Body)))
		if eerr != nil {
			return "", changed(fmt.Sprintf("%s ya no se puede leer como un PDF de texto: %v", what, eerr))
		}
		if ex.Quality == pdftext.QualityNone {
			return "", changed("el PDF del catálogo de actividades no lleva capa de texto: el documento ya no se puede leer")
		}
		stamp(res.RetrievedAt.Truncate(time.Second), res.FromCache, res.Stale)
		return ex.Text, nil
	}
	var links catalogueLinks
	page, err := c.fetch(ctx, ActivitiesPath, q, "la página de actividades deportivas", func(body []byte) error {
		links = parseCatalogueLinks(body)
		return nil
	})
	if err != nil {
		return CoursesCatalog{}, err
	}
	stamp(page.RetrievedAt, page.FromCache, page.Stale)
	aqText, err := fetchPDF(links.Aquatic, "el PDF de descripción de actividades acuáticas")
	if err != nil {
		return CoursesCatalog{}, err
	}
	aquatic, err := parseAquaticDescription(aqText)
	if errors.Is(err, errCourseLayout) {
		cat.Degraded = append(cat.Degraded, links.Aquatic)
		aquatic = nil
	} else if err != nil {
		return CoursesCatalog{}, err
	}
	fisText, err := fetchPDF(links.Physical, "el PDF de descripción de actividades físicas")
	if err != nil {
		return CoursesCatalog{}, err
	}
	physical, err := parsePhysicalDescription(fisText)
	if errors.Is(err, errCourseLayout) {
		cat.Degraded = append(cat.Degraded, links.Physical)
		physical = nil
	} else if err != nil {
		return CoursesCatalog{}, err
	}
	cat.Activities = append(cat.Activities, sourcedFrom(aquatic, links.Aquatic)...)
	cat.Activities = append(cat.Activities, sourcedFrom(physical, links.Physical)...)
	cat.Sources = []string{links.Aquatic, links.Physical}
	if len(links.Prices) == 0 {
		cat.PricesMissing = []string{ActivitiesURL}
	}
	var adapted *CourseActivity
	for _, link := range links.Prices {
		text, err := fetchPDF(link.URL, "el PDF del calendario de precios de gradas")
		if err != nil {
			// Only a document that is gone or unreadable (or, under
			// --offline, not cached) is served around. A block, a throttle
			// or a dropped connection is the answer of the portal and keeps
			// its own exit code; no further document is requested (P-06).
			var e *errs.Error
			if !errors.As(err, &e) || (e.Type != errs.TypeSourceChanged && e.Type != errs.TypeSourceUnavailable) {
				return CoursesCatalog{}, err
			}
			cat.PricesMissing = append(cat.PricesMissing, link.URL)
			continue
		}
		cat.Sources = append(cat.Sources, link.URL)
		season, prices, named := parsePriceCalendar(text, link.URL)
		if cat.Season == "" {
			cat.Season = season
		}
		if adapted == nil {
			adapted = named
		}
		if len(prices) == 0 {
			cat.Degraded = append(cat.Degraded, link.URL)
		}
		for _, p := range prices {
			p.Period = link.Period
			cat.Prices = append(cat.Prices, p)
		}
	}
	if adapted != nil {
		cat.Activities = append(cat.Activities, *adapted)
	}
	if len(cat.Activities) == 0 && len(cat.Degraded) == 0 {
		return CoursesCatalog{}, changed("el catálogo de actividades ya no publica ninguna actividad")
	}
	return cat, nil
}

// sourcedFrom stamps the URL the page links today on the activities of one
// description PDF.
func sourcedFrom(list []CourseActivity, url string) []CourseActivity {
	for i := range list {
		list[i].SourceURL = url
	}
	return list
}
