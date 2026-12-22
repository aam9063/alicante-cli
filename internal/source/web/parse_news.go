package web

// This file parses the news listing of the portal (SPIKE-02 §7): the Drupal
// view at /es/noticias whose rows carry a title link, an optional entradilla
// and a prose publication date. The page composes other views around it (menu
// images, «Más consultadas», «Por temas») with the same row class and a pager
// of their own, so everything is read inside the news view (SEDE-05). The capture in testdata/sede/noticias.html
// is the shape this parser answers for; a body that stops matching it is a
// page that changed shape and stops the parse instead of returning fewer
// items in silence.

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// SourceID is the source identifier of the portal pages in docs/ARRANQUE.md
// §2 and docs/legal.md (SRC-NEWS).
const SourceID = "SRC-NEWS"

// rowStart matches the start of one listing row (SPIKE-02 §7): the Drupal
// views-row div the view opens per entry.
var rowStart = regexp.MustCompile(`<div class="views-row views-row-\d+ views-row-(?:odd|even)[^"]*">`)

// newsViewStart matches the opening div of the news view, the container that
// tells its rows and its pager from the ones of the other views of the page.
var newsViewStart = regexp.MustCompile(`<div class="[^"]*\bview-id-Noticias\b[^"]*"[^>]*>`)

// divEdge matches every div boundary, opening or closing.
var divEdge = regexp.MustCompile(`<div\b|</div\s*>`)

// markupNoise matches the comments and scripts of the page, whose divs are not
// part of its structure.
var markupNoise = regexp.MustCompile(`(?s)<!--.*?-->|<script\b.*?</script>`)

// anyView matches the container of any view of the page.
var anyView = regexp.MustCompile(`\bview-id-\w+`)

// rowLast is the class Drupal gives the last row of a view.
var rowLast = regexp.MustCompile(`^<div class="[^"]*\bviews-row-last\b`)

// newsTitle matches the title link of a row (SPIKE-02 §7): the only h2 a row
// carries, with its canonical alias.
var newsTitle = regexp.MustCompile(`(?s)<h2><a href="([^"]+)"[^>]*>(.*?)</a></h2>`)

// newsSummary matches the optional entradilla of a row (SPIKE-02 §7).
var newsSummary = regexp.MustCompile(`(?s)<p class="field-content">(.*?)</p>`)

// newsPublished matches the prose publication date of a row (SPIKE-02 §7):
// «Publicada el 10 Dic 2026». The page carries no ISO date for a news entry.
var newsPublished = regexp.MustCompile(`(?is)fecha_publicacion">[^<]*Publicada el\s*([0-9]{1,2}) ([A-Za-zÁÉÍÓÚÜÑáéíóúüñ]+) ([0-9]{4})`)

// monthPrefixes map the first three letters of the Spanish month names the
// page writes («Ene», «Dic», «Sept») onto their number. Abbreviations and
// full names share their first three letters, so a prefix lookup answers for
// both.
var monthPrefixes = map[string]time.Month{
	"ene": time.January, "feb": time.February, "mar": time.March,
	"abr": time.April, "may": time.May, "jun": time.June,
	"jul": time.July, "ago": time.August, "sep": time.September,
	"oct": time.October, "nov": time.November, "dic": time.December,
}

// NewsPage is the parsed outcome of one listing page: the items in the
// order the page lists them, plus the freshness data the response envelope
// needs (P-08).
type NewsPage struct {
	Items       []model.NewsItem
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// pagerLast matches the last-page link of a view's pager (SPIKE-02 §7): the
// only place the page states how many pages the view announces.
var pagerLast = regexp.MustCompile(`class="pager-last[^"]*"><a[^>]*href="[^"]*page=([0-9]+)"`)

// parseNews parses one listing body into its news items. retrievedAt stamps
// every item and sourceURL is the canonical URL for the attribution (P-05).
// It keeps the answer of a single page; the depth of the walk belongs to the
// client (T5).
func parseNews(body []byte, retrievedAt time.Time, sourceURL string) ([]model.NewsItem, error) {
	items, _, err := parseNewsPage(body, retrievedAt, sourceURL)
	return items, err
}

// parseNewsPage parses one listing body into its news items and the number
// of pages the pager of the news view announces, 1 when the view carries no
// pager (a single page listing answers one page). Every row the view opens must yield a
// title and a link: a row that does not stops the parse with source_changed,
// so a page that changed shape never degrades into a shorter list that looks
// like data.
func parseNewsPage(body []byte, retrievedAt time.Time, sourceURL string) ([]model.NewsItem, int, error) {
	view, err := newsView(body)
	if err != nil {
		return nil, 0, err
	}
	rows := splitRows(view, rowStart)
	total := 1
	if m := pagerLast.FindSubmatch(view); m != nil {
		last, err := strconv.Atoi(string(m[1]))
		if err != nil {
			return nil, 0, changed(fmt.Sprintf("el paginador de noticias no se pudo leer: %v", err))
		}
		total = last + 1
	}
	if len(rows) == 0 {
		return nil, 0, changed("la lista de noticias no lleva ninguna fila")
	}
	if !rowLast.Match(rows[len(rows)-1]) {
		return nil, 0, changed("la vista de noticias se corta antes de su última fila")
	}
	items := make([]model.NewsItem, 0, len(rows))
	for i, row := range rows {
		m := newsTitle.FindSubmatch(row)
		if m == nil {
			return nil, 0, changed(fmt.Sprintf("la fila %d de la lista de noticias no lleva título y enlace", i+1))
		}
		href := html.UnescapeString(string(m[1]))
		item := model.NewsItem{
			Base: model.Base{
				ID:          newsID(href),
				Source:      SourceID,
				SourceURL:   sourceURL,
				RetrievedAt: retrievedAt,
			},
			Title: strings.TrimSpace(html.UnescapeString(stripTags(string(m[2])))),
			URL:   absolute(href),
		}
		if s := newsSummary.FindSubmatch(row); s != nil {
			summary := strings.TrimSpace(html.UnescapeString(stripTags(string(s[1]))))
			if summary != "" {
				item.Summary = &summary
			}
		}
		if p := newsPublished.FindSubmatch(row); p != nil {
			published, err := proseDate(p)
			if err != nil {
				return nil, 0, changed(fmt.Sprintf("la fila %d lleva una fecha que la fuente no documenta: %v", i+1, err))
			}
			item.PublishedAt = &published
		}
		items = append(items, item)
	}
	return items, total, nil
}

// newsView returns the contents of the news view, from its opening div to the
// div that closes it. A page without the view, with a view that never closes
// or with another view nested inside, is a page that changed shape.
func newsView(body []byte) ([]byte, error) {
	body = markupNoise.ReplaceAll(body, nil)
	start := newsViewStart.FindIndex(body)
	if start == nil {
		return nil, changed("la página de noticias ya no lleva la vista view-id-Noticias")
	}
	rest := body[start[1]:]
	depth := 1
	for _, edge := range divEdge.FindAllIndex(rest, -1) {
		if rest[edge[0]+1] != '/' {
			depth++
			continue
		}
		depth--
		if depth > 0 {
			continue
		}
		view := rest[:edge[0]]
		if other := anyView.Find(view); other != nil {
			return nil, changed(fmt.Sprintf("la vista view-id-Noticias lleva dentro otra vista (%s)", other))
		}
		return view, nil
	}
	return nil, changed("la vista view-id-Noticias de la página de noticias no se cierra")
}

// splitRows slices the news view into the contents of one views-row each. The
// row divs nest no further row divs inside, so the starts of the row regex
// are safe boundaries.
func splitRows(view []byte, start *regexp.Regexp) [][]byte {
	locs := start.FindAllIndex(view, -1)
	rows := make([][]byte, 0, len(locs))
	for i, loc := range locs {
		end := len(view)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		rows = append(rows, view[loc[0]:end])
	}
	return rows
}

// proseDate reads the Spanish prose date the page writes («10 Dic 2026») in
// the zone the site serves, Madrid (ARRANQUE §4). Midnight is what the page
// says: a publication day, not an instant it documents.
func proseDate(p [][]byte) (time.Time, error) {
	day, err := strconv.Atoi(string(p[1]))
	if err != nil {
		return time.Time{}, err
	}
	month, ok := monthPrefixes[strings.ToLower(string(p[2]))[:3]]
	if !ok {
		return time.Time{}, fmt.Errorf("mes no reconocido: %q", string(p[2]))
	}
	year, err := strconv.Atoi(string(p[3]))
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(year, month, day, 0, 0, 0, 0, model.Madrid()), nil
}

// newsID keeps the stable part of a portal URL: the alias slug. The same
// news answers with the same id whatever feed or page carried it.
func newsID(href string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(href), "/")
	if i := strings.LastIndex(trimmed, "/"); i >= 0 {
		trimmed = trimmed[i+1:]
	}
	return trimmed
}

// absolute resolves a portal-relative link against the canonical host, so
// the output carries a URL a person or an agent can open (P-05).
func absolute(href string) string {
	if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
		return href
	}
	return "https://www.alicante.es" + href
}

// stripTags drops the tags a captured value may embed, keeping its text.
func stripTags(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch {
		case r == '<':
			depth++
		case r == '>':
			if depth > 0 {
				depth--
			}
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// changed builds the typed error of a page that no longer answers with the
// shape the source documents: the source_changed type, exit code 7.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: las noticias y la agenda del portal ya no responden como antes.")
	e.Detail = detail
	return e
}
