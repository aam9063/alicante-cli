package transparencia

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/aam9063/alicante-cli/internal/model"
)

// The shapes of the portal (captures `testdata/transparencia/`, read live on
// 2026-12-12): the budget listing, the credit-modifications listing and the
// exercise documentation page all list their rows as link fields
// (`field-name-field-itemtransparencia-enlace`, one `<a>` per row). The
// exercise page adds an introduction paragraph with the approval and BOP
// dates, a «Última actualización» stamp, and a documentation block
// (`view-documentos-relacionados`) with one `<h2>` per organism and one
// views-row per document. Every regex below reads one of those published
// shapes; anything else stops with source_changed instead of being guessed
// (P-04).

// linkRe isolates one row of any listing: the link field the page
// publishes, either the expedition link (field-itemtransparencia-enlace) or
// the document file of an expediente (field-itemtransparencia-doc, the BOP
// publication a row carries).
var linkRe = regexp.MustCompile(`(?s)field-name-field-itemtransparencia-(?:enlace|doc).*?<a href="([^"]+)"[^>]*>(.*?)</a>`)

// exerciseYearRe matches the explicit exercise sentence of the prorrogated
// rows: «Decreto prórroga Presupuesto 2022 para ejercicio 2023».
var exerciseYearRe = regexp.MustCompile(`para ejercicio (\d{4})`)

// anyYearRe matches the first year of a title («Presupuesto municipal 2020
// (BOP Nº 97 de 25/05/2020)»).
var anyYearRe = regexp.MustCompile(`\b(20\d{2})\b`)

// titleDateRe matches the DD/MM/YYYY date a modification title carries
// («Publicación BOP 20/11/2025»).
var titleDateRe = regexp.MustCompile(`\b(\d{1,2})/(\d{2})/(\d{4})\b`)

// bodyParagraphRe isolates the introduction paragraph of an exercise page.
var bodyParagraphRe = regexp.MustCompile(`(?s)field-name-body.*?<p(?:\s[^>]*)?>(.*?)</p>`)

// approvedRe matches the definitive approval the introduction publishes, in
// the wordings of the exercises 2016-2025: «aprobado definitivamente en la
// Junta de Gobierno Local de fecha 8 de abril de 2025», «… en sesión plenaria
// el día 25 de marzo de 2021», «… Junta de Gobierno local el 14 de febrero de
// 2024». An initial approval is never read as the definitive one.
var approvedRe = regexp.MustCompile(`aprobado definitivamente[^.]{0,160}?\b(?:de fecha|el día|el) (\d{1,2}) de (\p{L}+) de (\d{4})`)

// bopRe matches the publication the introduction publishes: «publicado en el
// Boletín Oficial de la Provincia de Alicante el 9 de abril de 2025», «…
// Provincia, con fecha 26 de marzo de 2021».
var bopRe = regexp.MustCompile(`(?i)publicado en el Bolet[ií]n Oficial de la Provincia(?: de Alicante)?[\s,]*(?:el|con fecha) (\d{1,2}) de (\p{L}+) de (\d{4})`)

// updatedRe matches the «Última actualización» stamp the page publishes for
// itself in its classification footer; it runs on the raw HTML, before any
// tag stripping.
var updatedRe = regexp.MustCompile(`Última actualización:\s*(?:<[^>]*>|\s|&nbsp;)*?(\d{2})/(\d{2})/(\d{4})`)

// docsViewRe marks the documentation block of an exercise page; the block
// ends at the close of its fieldset.
var docsViewRe = regexp.MustCompile(`view-documentos-relacionados`)

// organismHeadingRe isolates one section heading of the documentation block.
var organismHeadingRe = regexp.MustCompile(`(?s)<h2[^>]*>(.*?)</h2>`)

// anyHeadingRe matches a heading of any level: a block that has one, but not
// where the sections go, changed shape.
var anyHeadingRe = regexp.MustCompile(`<h[1-6]\b`)

// publicationRe marks where the introduction starts to talk about the
// publication of the budget.
var publicationRe = regexp.MustCompile(`(?i)\bpublic|bolet[ií]n`)

// docLinkRe isolates one document link of a views-row.
var docLinkRe = regexp.MustCompile(`(?s)<a href="([^"]+)"[^>]*>(.*?)</a>`)

// months maps the Spanish month names the pages publish onto their number.
var months = map[string]time.Month{
	"enero": time.January, "febrero": time.February, "marzo": time.March,
	"abril": time.April, "mayo": time.May, "junio": time.June,
	"julio": time.July, "agosto": time.August, "septiembre": time.September,
	"octubre": time.October, "noviembre": time.November, "diciembre": time.December,
}

// entityRe matches the numeric and named HTML entities the pages use.
var entityRe = regexp.MustCompile(`&(nbsp|amp|quot|#160|#039);`)

// parseBudgetListing parses one budget listing into its rows, in page order.
// A row the parser cannot place in an exercise stops the parse: the listing
// publishes a year on every row today, and serving less than it lists is
// never an option (P-04).
func parseBudgetListing(body []byte) ([]listingEntry, error) {
	return parseLinkListing(body, "")
}

// parseModifications parses one credit-modifications listing into the
// expedientes of the requested year, in page order. A listing without rows
// at all, or a row whose title names no exercise, stops the parse.
func parseModifications(body []byte, year int) (Budget, error) {
	entries, err := parseLinkListing(body, "la página de modificaciones")
	if err != nil {
		return Budget{}, err
	}
	var b Budget
	b.Year = year
	for _, e := range entries {
		if e.ExerciseYear != year {
			continue
		}
		d := Document{
			ID:       documentID(KindModificacion, year, "", e.Title),
			Kind:     KindModificacion,
			Year:     year,
			Title:    e.Title,
			URL:      e.URL,
			Currency: "",
		}
		if m := titleDateRe.FindStringSubmatch(e.Title); m != nil {
			d.PublishedOn = slashDate(m[3], m[2], m[1])
		}
		b.Items = append(b.Items, d)
	}
	return b, nil
}

// parseLinkListing reads every link field of a listing page. kindContext
// names the page in the failure details, so the message of a changed shape
// says which page broke. Every row must name its exercise year.
func parseLinkListing(body []byte, kindContext string) ([]listingEntry, error) {
	where := "de la página de presupuestos"
	if kindContext != "" {
		where = kindContext
	}
	matches := linkRe.FindAllStringSubmatch(string(body), -1)
	if len(matches) == 0 {
		return nil, changed(where + " ya no lleva ninguna fila de enlace")
	}
	entries := make([]listingEntry, 0, len(matches))
	for i, m := range matches {
		title := cleanText(m[2])
		if title == "" || m[1] == "" {
			return nil, changed(fmt.Sprintf("%s: la fila %d ya no publica título y enlace con la forma capturada", where, i+1))
		}
		y, err := rowYear(title)
		if err != nil {
			return nil, changed(fmt.Sprintf("%s: la fila %q ya no publica el ejercicio con la forma capturada", where, truncate(title, 120)))
		}
		entries = append(entries, listingEntry{Title: title, URL: m[1], ExerciseYear: y})
	}
	return entries, nil
}

// rowYear reads the exercise year a row title names: the explicit «para
// ejercicio AAAA» when the row carries it, otherwise the first year of the
// title.
func rowYear(title string) (int, error) {
	if m := exerciseYearRe.FindStringSubmatch(title); m != nil {
		return strconv.Atoi(m[1])
	}
	if m := anyYearRe.FindStringSubmatch(title); m != nil {
		return strconv.Atoi(m[1])
	}
	return 0, fmt.Errorf("sin ejercicio legible")
}

// parseExercisePage parses one exercise documentation page into its
// documents, in page order, with the dates its introduction and stamp
// publish. A page without its documentation block stops the parse.
func parseExercisePage(body []byte, pageURL string, year int) ([]Document, *time.Time, error) {
	html := string(body)
	loc := docsViewRe.FindStringIndex(html)
	if loc == nil {
		return nil, nil, changed("la página del ejercicio ya no lleva su bloque de documentación («Documentación:»)")
	}
	block := html[loc[1]:]
	if end := strings.Index(block, "</fieldset>"); end >= 0 {
		block = block[:end]
	}
	approved, bop, err := parseIntro(html)
	if err != nil {
		return nil, nil, err
	}
	organisms := organismHeadingRe.FindAllStringIndex(block, -1)
	if len(organisms) == 0 {
		if approved != nil || anyHeadingRe.MatchString(block) {
			return nil, nil, changed("el bloque de documentación del ejercicio ya no lleva secciones con organismo")
		}
		// The prórroga of 2023 and the 2018 page publish their documents
		// without sections: they carry no organism, never an invented one.
		organisms = [][]int{{0, 0}}
	}
	docs := make([]Document, 0, 8)
	for i, org := range organisms {
		organism := cleanText(block[org[0]:org[1]])
		chunkEnd := len(block)
		if i+1 < len(organisms) {
			chunkEnd = organisms[i+1][0]
		}
		chunk := block[org[1]:chunkEnd]
		rows := docLinkRe.FindAllStringSubmatch(chunk, -1)
		if len(rows) == 0 {
			return nil, nil, changed(fmt.Sprintf("la sección %q del ejercicio ya no lleva documentos", truncate(organism, 120)))
		}
		for _, r := range rows {
			title := cleanText(r[2])
			if title == "" || r[1] == "" {
				return nil, nil, changed(fmt.Sprintf("la sección %q lleva un documento sin título o sin enlace", truncate(organism, 120)))
			}
			d := Document{
				ID:       documentID(kindOf(title), year, organism, title),
				Kind:     kindOf(title),
				Year:     year,
				Organism: organism,
				Title:    title,
				URL:      resolveURL(r[1], pageURL),
			}
			docs = append(docs, d)
		}
	}
	separateIDs(docs)
	// The municipal dates the introduction publishes travel on the documents
	// of the section whose heading names the Ayuntamiento: the organism
	// budgets are approved apart, and this page publishes no date for them.
	for i := range docs {
		if strings.Contains(strings.ToLower(docs[i].Organism), "ayuntamiento") {
			docs[i].ApprovedOn = approved
			docs[i].PublishedOn = bop
		}
	}
	var updated *time.Time
	if m := updatedRe.FindStringSubmatch(html); m != nil {
		stamp := stampDate(m[3], m[2], m[1])
		updated = &stamp
	}
	return docs, updated, nil
}

// separateIDs tells apart the documents a page publishes with the same
// section and title (2022 links two «Ingresos resumen por capítulos» of the
// same organism): each one adds the name of its own file, never its position.
func separateIDs(docs []Document) {
	count := make(map[string]int, len(docs))
	for _, d := range docs {
		count[d.ID]++
	}
	for i := range docs {
		if count[docs[i].ID] > 1 {
			docs[i].ID += "-" + slug(path.Base(docs[i].URL))
		}
	}
}

// parseIntro reads the two dates the introduction paragraph of an exercise
// page publishes: the definitive approval and the BOP publication. Each one
// is nil when the paragraph does not give it in a wording the parser reads
// (P-04: nothing is guessed in); the answer says so in its notice. A page
// without the paragraph changed shape.
func parseIntro(html string) (*model.Date, *model.Date, error) {
	m := bodyParagraphRe.FindStringSubmatch(html)
	if m == nil {
		return nil, nil, changed("la página del ejercicio ya no lleva su párrafo de introducción")
	}
	intro := cleanText(m[1])
	// The approval comes before the publication in every wording: cutting
	// there keeps a sentence without approval date from lending the BOP one.
	approval := intro
	if loc := publicationRe.FindStringIndex(intro); loc != nil {
		approval = intro[:loc[0]]
	}
	return dateIn(approvedRe, approval), dateIn(bopRe, intro), nil
}

// dateIn reads the date a sentence names, nil when the sentence is not there
// or its date is not legible.
func dateIn(re *regexp.Regexp, text string) *model.Date {
	m := re.FindStringSubmatch(text)
	if m == nil {
		return nil
	}
	d, err := spanishDate(m[3], m[2], m[1])
	if err != nil {
		return nil
	}
	return &d
}

// kindOf names what the documentation page publishes a document as: the
// documents whose title names a liquidation are the liquidation of the
// exercise, every other document is budget documentation.
func kindOf(title string) string {
	lower := strings.ToLower(title)
	lower = strings.ReplaceAll(lower, "ó", "o")
	if strings.Contains(lower, "liquidacion") {
		return KindLiquidacion
	}
	return KindPresupuesto
}

// resolveURL makes a link of the page canonical: the portal publishes
// absolute URLs; a relative one resolves against the page that publishes it.
func resolveURL(href, baseURL string) string {
	if strings.Contains(href, "://") {
		return href
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return href
	}
	ref, err := url.Parse(href)
	if err != nil {
		return href
	}
	return base.ResolveReference(ref).String()
}

// slashDate builds the date a DD/MM/YYYY stamp names, midnight CET, the zone
// the portal publishes its stamps in (docs/sources.md: Madrid times).
func slashDate(y, m, d string) *model.Date {
	year, _ := strconv.Atoi(y)
	month, _ := strconv.Atoi(m)
	day, _ := strconv.Atoi(d)
	date := model.NewDate(year, time.Month(month), day)
	return &date
}

// stampDate builds the page stamp of a DD/MM/YYYY triple, midnight CET.
func stampDate(y, m, d string) time.Time {
	year, _ := strconv.Atoi(y)
	month, _ := strconv.Atoi(m)
	day, _ := strconv.Atoi(d)
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.FixedZone("CET", 3600))
}

// spanishDate builds the date a Spanish sentence names: the day, the month
// word and the year are read as published, nothing is inferred.
func spanishDate(year, month, day string) (model.Date, error) {
	y, err := strconv.Atoi(strings.TrimSpace(year))
	if err != nil {
		return model.Date{}, fmt.Errorf("año ilegible: %q", year)
	}
	d, err := strconv.Atoi(strings.TrimSpace(day))
	if err != nil {
		return model.Date{}, fmt.Errorf("día ilegible: %q", day)
	}
	m, ok := months[strings.ToLower(strings.TrimSpace(month))]
	if !ok {
		return model.Date{}, fmt.Errorf("mes desconocido: %q", month)
	}
	return model.NewDate(y, m, d), nil
}

// slug folds a name onto a lowercase ASCII token: accents folded,
// non-letter-and-digit runs collapsed to one dash.
func slug(s string) string {
	var b strings.Builder
	prevDash := true
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(foldRune(r))
			prevDash = false
		case !prevDash:
			b.WriteRune('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// foldRune reduces one rune to its ASCII base letter when it has one.
func foldRune(r rune) rune {
	switch r {
	case 'á':
		return 'a'
	case 'é':
		return 'e'
	case 'í':
		return 'i'
	case 'ó':
		return 'o'
	case 'ú':
		return 'u'
	case 'ñ':
		return 'n'
	case 'ü':
		return 'u'
	case 'ç':
		return 'c'
	default:
		return r
	}
}

// cleanText strips the markup and the entity noise of one HTML fragment and
// collapses its whitespace, so the words the page publishes stay and the
// layout noise goes.
func cleanText(s string) string {
	return strings.Join(strings.Fields(unescapeEntities(stripTags(s))), " ")
}

// stripTags removes the HTML tags of a fragment.
func stripTags(s string) string {
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch r {
		case '<':
			depth++
		case '>':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

// unescapeEntities resolves the entities the pages use into their space or
// symbol.
func unescapeEntities(s string) string {
	return entityRe.ReplaceAllStringFunc(s, func(m string) string {
		switch m {
		case "&nbsp;", "&#160;":
			return " "
		case "&amp;":
			return "&"
		case "&quot;":
			return "\""
		case "&#039;":
			return "'"
		}
		return m
	})
}

// truncate cuts a text for a failure message, so a long row never floods the
// detail.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
