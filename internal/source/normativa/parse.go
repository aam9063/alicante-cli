package normativa

// This file parses the two listing pages (SPIKE-03 §2): the front page and
// the area pages, which share the same Drupal view shape. The capture in
// testdata/normativa/listado/ is the shape this parser answers for; a body
// that stops matching it stops the parse instead of returning fewer entries
// in silence.

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// knownTypes is the closed set of level-0 Tipo groups the capture carries
// (SPIKE-03 §2). A group outside this set is a changed taxonomy: the parse
// stops, it never guesses (P-04).
var knownTypes = map[string]bool{
	"Ordenanzas fiscales":    true,
	"Ordenanzas reguladoras": true,
	"Reglamentos":            true,
	"Estatutos":              true,
	"Decretos y acuerdos":    true,
	"Instrucciones":          true,
	"Otra normativa":         true,
}

// groupHeader matches the h3 header that opens one Tipo group: the level-0
// span is required, the level-1 span (the subtype) is optional.
var groupHeader = regexp.MustCompile(`(?s)<h3><span class="lineage-item lineage-item-level-0">(.*?)</span>` +
	`(?:<span class="hierarchical-select-item-separator">.*?</span>` +
	`<span class="lineage-item lineage-item-level-1">(.*?)</span>)?</h3>`)

// rowID matches the Drupal node id of one listing row: the stable id of the
// entry (S4).
var rowID = regexp.MustCompile(`id="node-normativa-(\d+)"`)

// rowAbout matches the canonical alias the row div declares.
var rowAbout = regexp.MustCompile(`about="([^"]*)"`)

// rowTitle matches the title link of one row, the only link the row carries.
var rowTitle = regexp.MustCompile(`(?s)property="dc:title"><a href="([^"]+)">(.*?)</a>`)

// liOpen splits a group segment into its rows: the view opens one li per
// entry.
var liOpen = regexp.MustCompile(`<li[^>]*>`)

// ListEntry is one row of a listing page in the raw shape of the portal
// (S4): the stable id, the two-level Tipo, the slug and the ficha URL. The
// mapping to the Regulation vocabulary of ARRANQUE §4 belongs to the use
// case (internal/app), not to this package.
type ListEntry struct {
	ID      string
	Group   string
	Type    string
	Subtype string
	Slug    string
	Title   string
	URL     string
}

// parseList parses one listing body into its entries, in page order.
// Every row the view opens must yield a node id, an alias and a title link:
// a row that does not stops the parse with source_changed, so a page that
// changed shape never degrades into a shorter list that looks like data.
func parseList(body []byte, _ time.Time) ([]ListEntry, error) {
	headers := groupHeader.FindAllSubmatchIndex(body, -1)
	if len(headers) == 0 {
		return nil, changed("el listado de normativa no lleva ningún grupo de tipo (h3.lineage-item)")
	}
	entries := make([]ListEntry, 0, len(headers))
	rows := 0
	for i, h := range headers {
		end := len(body)
		if i+1 < len(headers) {
			end = headers[i+1][0]
		}
		kind0 := text(body[h[2]:h[3]])
		kind1 := ""
		if h[4] >= 0 {
			kind1 = text(body[h[4]:h[5]])
		}
		if !knownTypes[kind0] {
			return nil, changed(fmt.Sprintf("el listado de normativa trae un tipo de norma que esta versión no conoce: «%s»", kind0))
		}
		segment := body[h[1]:end]
		// The rows of the group live in the one ul the view opens under the
		// h3 header: the rest of the page (nav, footer) carries other li
		// elements without node ids that are not rows of the listing.
		rowsRegion := segment
		if i := bytes.Index(segment, []byte("<ul")); i >= 0 {
			rest := segment[i:]
			if j := bytes.Index(rest, []byte("</ul>")); j >= 0 {
				rowsRegion = rest[:j]
			} else {
				rowsRegion = rest
			}
		}
		for _, chunk := range liOpen.Split(string(rowsRegion), -1)[1:] {
			rows++
			entry, err := parseRow([]byte(chunk), kind0, kind1, rows)
			if err != nil {
				return nil, err
			}
			entries = append(entries, entry)
		}
	}
	if len(entries) == 0 {
		return nil, changed("el listado de normativa no lleva ninguna fila")
	}
	return entries, nil
}

// parseRow parses one li chunk of a group into its entry. A missing node id,
// a missing alias or a missing title link is a row that no longer matches
// the documented shape: the parse stops (P-04).
func parseRow(chunk []byte, kind0, kind1 string, row int) (ListEntry, error) {
	id := rowID.FindSubmatch(chunk)
	if id == nil {
		return ListEntry{}, changed(fmt.Sprintf("la fila %d del listado de normativa no lleva el id del nodo (node-normativa-<n>)", row))
	}
	about := rowAbout.FindSubmatch(chunk)
	if about == nil {
		return ListEntry{}, changed(fmt.Sprintf("la fila %d del listado de normativa no lleva su alias (about)", row))
	}
	title := rowTitle.FindSubmatch(chunk)
	if title == nil {
		return ListEntry{}, changed(fmt.Sprintf("la fila %d del listado de normativa no lleva título y enlace", row))
	}
	aboutSlug, ok := normSlug(string(about[1]))
	if !ok {
		return ListEntry{}, changed(fmt.Sprintf("la fila %d del listado de normativa lleva un alias fuera de la ficha de norma: %q", row, about[1]))
	}
	hrefSlug, ok := normSlug(string(title[1]))
	if !ok {
		return ListEntry{}, changed(fmt.Sprintf("la fila %d del listado de normativa lleva un enlace fuera de la ficha de norma: %q", row, title[1]))
	}
	if hrefSlug != aboutSlug {
		return ListEntry{}, changed(fmt.Sprintf("la fila %d del listado de normativa lleva el alias %q y el enlace %q: el alias y el enlace ya no coinciden", row, aboutSlug, hrefSlug))
	}
	group := kind0
	if kind1 != "" {
		group = kind0 + " > " + kind1
	}
	return ListEntry{
		ID:      "normativa-" + string(id[1]),
		Group:   group,
		Type:    kind0,
		Subtype: kind1,
		Slug:    hrefSlug,
		Title:   text(title[2]),
		URL:     absolute(string(title[1])),
	}, nil
}

// normSlug extracts the slug of a ficha link and reports whether the link
// really points at a norma ficha.
func normSlug(href string) (string, bool) {
	const prefix = "/es/normativa/"
	trimmed := strings.TrimSpace(href)
	if !strings.HasPrefix(trimmed, prefix) {
		return "", false
	}
	slug := strings.TrimPrefix(trimmed, prefix)
	if slug == "" || strings.Contains(slug, "/") || strings.Contains(slug, "?") {
		return "", false
	}
	return slug, true
}

// text decodes the HTML entities of a captured value and trims the outer
// whitespace, keeping the inner text untouched (P-04).
func text(b []byte) string {
	return strings.TrimSpace(html.UnescapeString(stripTags(string(b))))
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

// changed is the source_changed error of the listing (exit 7): a page that
// changed shape is a finding for a person, never a shorter answer.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: el listado de normativa ya no responde como antes.")
	e.Detail = detail
	return e
}
