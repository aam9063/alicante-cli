package tributos

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/aam9063/alicante-cli/internal/model"
)

// The shape of the page (capture `testdata/tributos/calendario-del-contribuyente.html`,
// read live on 2026-12-12): a body field that opens with the transfer rule
// paragraph, one `<table summary="Calendario tributario">` with two columns
// (Tributo, Fechas), one row per padrón, and an optional section
// «Sistemas especiales de pago…» whose list carries the instalment charge
// dates. The table publishes the periods as recurring sentences («Del 1 de
// marzo al 30 de abril de cada año»): day and month are read as published
// and only the year the caller asked for is stamped on them.

// tableRe isolates the calendar table by its published summary.
var tableRe = regexp.MustCompile(`(?s)<table[^>]*summary="Calendario tributario"[^>]*>(.*?)</table>`)

// tbodyRe isolates the rows of the table body.
var tbodyRe = regexp.MustCompile(`(?s)<tbody>(.*?)</tbody>`)

// rowRe isolates one row of the table body.
var rowRe = regexp.MustCompile(`(?s)<tr[^>]*>(.*?)</tr>`)

// cellRe isolates the cells of one row.
var cellRe = regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)

// ruleRe matches the transfer rule paragraph that opens the body field.
var ruleRe = regexp.MustCompile(`(?s)Cuando coincida[^<]*se trasladará al día hábil posterior\.?`)

// updatedRe matches the «Última actualización» stamp the page publishes for
// itself in its classification footer. The page wraps the label and the date
// in separate spans, so the match tolerates tags and whitespace between
// them; it runs on the raw HTML, before any tag stripping.
var updatedRe = regexp.MustCompile(`Última actualización:\s*(?:<[^>]*>|\s|&nbsp;)*?(\d{2})/(\d{2})/(\d{4})`)

// specialHeadingRe matches the heading of the special-payment section.
var specialHeadingRe = regexp.MustCompile(`(?s)<h2>Sistemas especiales de pago[^<]*</h2>`)

// listRe isolates one list of the section chunk.
var listRe = regexp.MustCompile(`(?s)<ul>(.*?)</ul>`)

// itemRe isolates one instalment item of the list.
var itemRe = regexp.MustCompile(`(?s)<li[^>]*>(.*?)</li>`)

// periodRe matches the recurring voluntary-period sentence of a row:
// «Del 15 de marzo al 30 de junio de cada año.»
var periodRe = regexp.MustCompile(`Del (\d{1,2}) de (\w+) al (\d{1,2}) de (\w+)`)

// debitRe matches the direct-debit charge sentence of a row:
// «Recibos domiciliados, la fecha de cargo será el 3 de abril de cada año.»
var debitRe = regexp.MustCompile(`fecha de cargo ser[áa] el (\d{1,2}) de (\w+)`)

// instalmentRe matches one instalment item of the special-payment section:
// «Plazo abril: el 3 de abril, o día hábil posterior.»
var instalmentRe = regexp.MustCompile(`Plazo (\w+):\s*el (\d{1,2}) de (\w+)`)

// months maps the Spanish month names the page publishes onto their number.
var months = map[string]time.Month{
	"enero": time.January, "febrero": time.February, "marzo": time.March,
	"abril": time.April, "mayo": time.May, "junio": time.June,
	"julio": time.July, "agosto": time.August, "septiembre": time.September,
	"octubre": time.October, "noviembre": time.November, "diciembre": time.December,
}

// entityRe matches the numeric and named HTML entities the page uses.
var entityRe = regexp.MustCompile(`&(nbsp|amp|quot|#160|#039);`)

// parseCalendar parses one page into its rule, its updated stamp and its
// periods, with every date carrying year. The table is the shape contract:
// a page without it, with a row whose cells the parser cannot read, or with
// a period sentence it does not publish today, stops the parse with
// source_changed instead of being guessed into the model (P-04).
func parseCalendar(body []byte, year int) (Calendar, error) {
	html := string(body)
	cal := Calendar{Year: year}
	if m := ruleRe.FindString(html); m != "" {
		cal.Rule = cleanText(m)
	}
	if m := updatedRe.FindStringSubmatch(html); m != nil {
		updated := stampDate(m[3], m[2], m[1], year)
		cal.UpdatedAt = &updated
	}
	if tableMatch := tableRe.FindStringSubmatch(html); tableMatch == nil {
		return Calendar{}, changed("la página del calendario no lleva la tabla «Calendario tributario»")
	} else if tbody := tbodyRe.FindStringSubmatch(tableMatch[1]); tbody == nil {
		return Calendar{}, changed("la tabla «Calendario tributario» no lleva cuerpo de filas")
	} else {
		rows := rowRe.FindAllStringSubmatch(tbody[1], -1)
		if len(rows) == 0 {
			return Calendar{}, changed("la tabla «Calendario tributario» no lleva ninguna fila de tributo")
		}
		for i, row := range rows {
			cells := cellRe.FindAllStringSubmatch(row[1], -1)
			if len(cells) != 2 {
				return Calendar{}, changed(fmt.Sprintf("la fila %d de la tabla del calendario no lleva las dos celdas que publica (Tributo, Fechas)", i+1))
			}
			tax := cleanText(cellText(cells[0][1]))
			if tax == "" {
				return Calendar{}, changed(fmt.Sprintf("la fila %d de la tabla del calendario no lleva el nombre del tributo", i+1))
			}
			dates := cellText(cells[1][1])
			p, err := parseRowPeriods(tax, dates, year)
			if err != nil {
				return Calendar{}, err
			}
			cal.Periods = append(cal.Periods, p)
		}
	}
	if err := parseSpecialSection(&cal, html, year); err != nil {
		return Calendar{}, err
	}
	return cal, nil
}

// parseRowPeriods reads the dates cell of one row: the voluntary period
// sentence and the direct-debit charge sentence, both as the page phrases
// them. A cell without the sentences the page publishes today stops the
// parse: no period is invented from prose the parser does not know.
func parseRowPeriods(tax, dates string, year int) (Period, error) {
	var p Period
	p.Tax = tax
	p.ID = periodID(tax, year)
	if m := periodRe.FindStringSubmatch(dates); m != nil {
		fromDay, fromMonth := m[1], m[2]
		toDay, toMonth := m[3], m[4]
		from, err := publishedDate(fromDay, fromMonth, year)
		if err != nil {
			return p, changed(fmt.Sprintf("la fecha del periodo de %q es ilegible: %q", tax, cleanText(m[0])))
		}
		to, err := publishedDate(toDay, toMonth, year)
		if err != nil {
			return p, changed(fmt.Sprintf("la fecha del periodo de %q es ilegible: %q", tax, cleanText(m[0])))
		}
		p.From = &from
		p.To = &to
	}
	if m := debitRe.FindStringSubmatch(dates); m != nil {
		dd, err := publishedDate(m[1], m[2], year)
		if err != nil {
			return p, changed(fmt.Sprintf("la fecha de cargo de %q es ilegible: %q", tax, cleanText(m[0])))
		}
		p.DirectDebitDate = &dd
	}
	if p.From == nil && p.DirectDebitDate == nil {
		return p, changed(fmt.Sprintf("la fila de %q ya no publica el periodo ni la fecha de cargo con la forma capturada: %q", tax, truncate(dates, 120)))
	}
	return p, nil
}

// parseSpecialSection reads the «Sistemas especiales de pago…» section: one
// item per instalment, each with its charge date. The section is part of the
// published calendar; a heading without its list, or an item without the
// shape captured, stops the parse.
func parseSpecialSection(cal *Calendar, html string, year int) error {
	loc := specialHeadingRe.FindStringIndex(html)
	if loc == nil {
		return nil
	}
	rest := html[loc[1]:]
	chunk := rest
	// The section ends where the body field ends: keep the chunk short
	// enough that the list found is the section's own list.
	if end := strings.Index(rest, "</div></div></div>"); end >= 0 {
		chunk = rest[:end]
	}
	list := listRe.FindStringSubmatch(chunk)
	if list == nil {
		return changed("la sección «Sistemas especiales de pago» ya no lleva su lista de plazos")
	}
	items := itemRe.FindAllStringSubmatch(list[1], -1)
	if len(items) == 0 {
		return changed("la sección «Sistemas especiales de pago» lleva una lista sin plazos legibles")
	}
	heading := cleanText(strings.TrimSuffix(strings.TrimPrefix(specialHeadingRe.FindString(html), "<h2>"), "</h2>"))
	for _, item := range items {
		m := instalmentRe.FindStringSubmatch(cleanText(item[1]))
		if m == nil {
			return changed(fmt.Sprintf("un plazo del fraccionamiento ya no tiene la forma capturada: %q", truncate(cleanText(item[1]), 120)))
		}
		dd, err := publishedDate(m[2], m[3], year)
		if err != nil {
			return changed(fmt.Sprintf("la fecha de cargo del plazo %q es ilegible: %q", m[1], m[0]))
		}
		tax := heading + " (fraccionamiento, " + m[1] + ")"
		cal.Periods = append(cal.Periods, Period{
			ID:              periodID(tax, year),
			Tax:             tax,
			DirectDebitDate: &dd,
		})
	}
	return nil
}

// publishedDate builds the date the page publishes for the stamped year:
// the day and the month are read, the year is never taken from the page
// (the calendar recurs «de cada año») and never computed (PLZ-01).
func publishedDate(day, month string, year int) (model.Date, error) {
	d, err := strconv.Atoi(strings.TrimSpace(day))
	if err != nil {
		return model.Date{}, fmt.Errorf("día ilegible: %q", day)
	}
	m, ok := months[strings.ToLower(strings.TrimSpace(month))]
	if !ok {
		return model.Date{}, fmt.Errorf("mes desconocido: %q", month)
	}
	return model.NewDate(year, m, d), nil
}

// stampDate builds a time from a DD/MM/YYYY triple read on the page; the
// year parameter is ignored and exists so callers keep their argument
// ordering explicit. The stamp carries midnight CET, the zone the portal
// publishes its stamps in (docs/sources.md: Madrid times).
func stampDate(y, m, d string, _ int) time.Time {
	year, _ := strconv.Atoi(y)
	month, _ := strconv.Atoi(m)
	day, _ := strconv.Atoi(d)
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.FixedZone("CET", 3600))
}

// periodID builds the stable identifier of a period from what the source
// publishes: `tributos-<slug>-<AAAA>` (derivable from the tax name and the
// year, never a row position).
func periodID(tax string, year int) string {
	return "tributos-" + slug(tax) + "-" + strconv.Itoa(year)
}

// slug folds a tax name onto a lowercase ASCII token: accents folded,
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
	s = stripTags(s)
	s = unescapeEntities(s)
	return strings.Join(strings.Fields(s), " ")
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

// unescapeEntities resolves the entities the page uses into their space or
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

// cellText joins the paragraphs of one cell into one text block the sentence
// regexes can read.
func cellText(cell string) string {
	return cleanText(cell)
}

// truncate cuts a text for a failure detail without breaking the sentence
// semantics of the message.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
