package tramites

import (
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// tramitadorHost is the host of the online tramitador (SRC-BPM). It is only
// compared, never dialed: the classificiation decides whether a parsed link
// earns the handoff of §6.4, and opening the tramitador is the person's own
// action (P-10, task log L3).
const tramitadorHost = "bpm.alicante.es"

// The structural markers of the two documents (SPIKE-02). The catalog groups
// its entries under an h3 whose anchor carries data-epigrafe; each entry is
// an li.tramite anchor. The sheets are Drupal nodes: the class names of the
// field-tramite-* fields are the contract the parser reads.
var (
	epigrafeRe = regexp.MustCompile(`(?s)<h3><a\s+href="[^"]*"[^>]*data-epigrafe="([^"]*)"[^>]*>(.*?)</a></h3>`)
	tramiteRe  = regexp.MustCompile(`(?s)<li class="tramite">\s*<a\s+href="([^"]+)"[^>]*>(.*?)</a>`)
	nodePathRe = regexp.MustCompile(`/node/([0-9]+)$`)
	// blockTagRe matches the block-level tags that separate sentences and
	// lists; they become one space. Every other tag is inline markup that
	// joins words, so it is removed without leaving a space behind.
	blockTagRe  = regexp.MustCompile(`(?i)</?(?:h[1-6]|p|ul|ol|li|div|table|tr|td|th|blockquote|fieldset|legend|nav|article|section|aside|form|header|footer|main|figure)[^>]*>`)
	inlineTagRe = regexp.MustCompile(`<[^>]*>`)
	liRe        = regexp.MustCompile(`(?s)<li[^>]*>(.*?)</li>`)
	anchorRe    = regexp.MustCompile(`(?s)<a[^>]*?href="([^"]*)"[^>]*>(.*?)</a>`)
	dcTitleRe   = regexp.MustCompile(`property="dc:title" content="([^"]*)"`)
	canonicalRe = regexp.MustCompile(`<link rel="canonical" href="([^"]+)"`)
)

// sheetFieldMarkers are the boundaries of one field-tramite-* field: a field
// runs from its own marker to the next marker of the sheet, so the prose of
// one field never bleeds into another (the service links at the bottom of a
// sheet carry their own lists, which must never look like documentation).
var sheetFieldMarkers = []string{
	"field-name-field-tramite-descripcion",
	"field-name-field-tramite-documentacion",
	"field-group-htabs-wrapper",
	"field-name-field-tramite-con-certificado",
	"field-name-field-tramite-enlace",
	"field-name-field-tramite-lugarpresentacion",
	"field-group-tramite-infocomp",
	"field-name-field-vista-info-complementaria",
	"field-name-field-enlace",
	"service-links",
}

// parseCatalog reads the catalog of services into its entries: one per
// li.tramite, with the area of its epigrafe. A capture without epigrafes is a
// shape change (§6.3, code 7), never an empty catalog.
func parseCatalog(body []byte) ([]Entry, error) {
	text := string(body)
	locs := epigrafeRe.FindAllStringSubmatchIndex(text, -1)
	if len(locs) == 0 {
		return nil, changed("el catálogo de servicios ya no trae ningún epígrafe (div.epigrafe).")
	}
	entries := make([]Entry, 0, len(locs))
	for i, loc := range locs {
		area := collapse(stripTags(text[loc[4]:loc[5]]))
		if area == "" {
			return nil, changed("un epígrafe del catálogo ya no lleva nombre.")
		}
		// One epigrafe runs until the next one starts; the elided captures
		// keep the h3 of every group even where the div opener is gone.
		end := len(text)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		for _, m := range tramiteRe.FindAllStringSubmatch(text[loc[1]:end], -1) {
			href := html.UnescapeString(strings.TrimSpace(m[1]))
			title := collapse(stripTags(m[2]))
			if href == "" || title == "" {
				return nil, changed("una entrada del catálogo ya no lleva enlace o título.")
			}
			entries = append(entries, Entry{
				ID:         entryID(href),
				Title:      title,
				Area:       area,
				URL:        href,
				Tramitador: isTramitador(href),
			})
		}
	}
	return entries, nil
}

// entryID names a catalog entry the way a person can type it back: the node
// number of a Drupal ficha link, or the whole link when the catalog points
// straight at a service (P-04: nothing is invented).
func entryID(href string) string {
	u, err := url.Parse(href)
	if err == nil {
		if m := nodePathRe.FindStringSubmatch(u.Path); m != nil {
			return m[1]
		}
	}
	return href
}

// isTramitador reports whether a link is the online tramitador of the sede.
// It compares the host of a parsed link; it never builds or opens one.
func isTramitador(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	return u.Hostname() == tramitadorHost
}

// parseSheet reads one Drupal sheet of trámite into the normalized shape:
// title, description, documents, places and the online link. What the sheet
// does not give stays null (P-04). fetchedURL is the address the sheet came
// from; the canonical link of the page wins when it carries one.
func parseSheet(body []byte, fetchedURL string) (Sheet, error) {
	text := string(body)
	title := ""
	if m := dcTitleRe.FindStringSubmatch(text); m != nil {
		title = collapse(stripTags(m[1]))
	}
	if title == "" {
		return Sheet{}, changed("la ficha de trámite ya no lleva título (property=\"dc:title\").")
	}
	sheet := Sheet{Title: title, URL: fetchedURL}
	if m := canonicalRe.FindStringSubmatch(text); m != nil {
		if u := html.UnescapeString(strings.TrimSpace(m[1])); u != "" {
			sheet.URL = u
		}
	}
	if desc := fieldSlice(text, "field-name-field-tramite-descripcion"); desc != "" {
		if s := collapse(stripTags(desc)); s != "" {
			sheet.Description = &s
		}
	}
	// The documentacion field is prose with list items: every li is one
	// document to present, with its link when the item carries one.
	if doc := fieldSlice(text, "field-name-field-tramite-documentacion"); doc != "" {
		for _, li := range liRe.FindAllStringSubmatch(doc, -1) {
			t := collapse(stripTags(li[1]))
			if t == "" {
				continue
			}
			ref := model.DocumentRef{Title: t}
			if m := anchorRe.FindStringSubmatch(li[1]); m != nil {
				if u := html.UnescapeString(strings.TrimSpace(m[1])); u != "" {
					ref.URL = &u
				}
			}
			sheet.Documents = append(sheet.Documents, ref)
		}
	}
	if lug := fieldSlice(text, "field-name-field-tramite-lugarpresentacion"); lug != "" {
		for _, m := range anchorRe.FindAllStringSubmatch(lug, -1) {
			if name := collapse(stripTags(m[2])); name != "" {
				sheet.Places = append(sheet.Places, name)
			}
		}
	}
	if enl := fieldSlice(text, "field-name-field-tramite-enlace"); enl != "" {
		if m := anchorRe.FindStringSubmatch(enl); m != nil {
			if u := html.UnescapeString(strings.TrimSpace(m[1])); u != "" {
				sheet.OnlineURL = &u
				sheet.Tramitador = isTramitador(u)
			}
		}
	}
	if cert := fieldSlice(text, "field-name-field-tramite-con-certificado"); cert != "" {
		yes := strings.Contains(collapse(stripTags(cert)), "Sí")
		sheet.CertRequired = &yes
	}
	return sheet, nil
}

// fieldSlice returns the HTML of one field-tramite-* field: from its marker
// to the next known marker of the sheet, or to the end.
func fieldSlice(text, marker string) string {
	start := strings.Index(text, marker)
	if start < 0 {
		return ""
	}
	// The marker sits inside a class attribute, so the attribute text after
	// it is not content: the field starts at its first tag.
	if i := strings.Index(text[start:], "<"); i >= 0 {
		start += i
	}
	from := start
	end := len(text)
	for _, m := range sheetFieldMarkers {
		if i := strings.Index(text[from:], m); i >= 0 && from+i < end {
			end = from + i
			// The next marker sits inside its own class attribute: cut
			// before the tag that opens it, never inside the tag.
			if j := strings.LastIndex(text[start:end], "<"); j >= 0 {
				end = start + j
			}
		}
	}
	return text[start:end]
}

// stripTags removes the markup of a field and decodes its entities: block
// tags become one space, inline tags disappear; collapse then reduces the
// whitespace the tags leave behind to single spaces.
func stripTags(s string) string {
	s = blockTagRe.ReplaceAllString(s, " ")
	s = inlineTagRe.ReplaceAllString(s, "")
	return html.UnescapeString(s)
}

// collapse trims and reduces every run of whitespace to one space, the way
// the feed of the tablon is read too.
func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// changed builds the typed error of a source that no longer answers with the
// shape this package documents: the source_changed type, exit code 7.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: el catálogo y las fichas de trámites ya no responden como antes.")
	e.Detail = detail
	return e
}
