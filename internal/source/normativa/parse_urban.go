package normativa

// This file parses the contents page of the municipal urban planning
// regulations (SRC-URB, SPIKE-URB-PROY §2-§3): a Drupal body field with
// three h2 blocks (Ordenanzas, Instrucciones, Criterios interpretativos)
// whose lists link the 33 fichas of /es/normativa/<slug>, with the official
// annotation (BOP, entry into force or the URCI expediente) written in plain
// text after each link. The capture in testdata/urbanismo/listado/ is the
// shape this parser answers for; a page that stops matching it stops the
// parse instead of returning fewer norms in silence (P-04).

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// urbanSections is the closed set of h2 blocks the capture carries
// (SPIKE-URB-PROY §2). A block outside this set is a changed page: the parse
// stops, it never guesses (P-04).
var urbanSections = map[string]bool{
	"Ordenanzas":                true,
	"Instrucciones":             true,
	"Criterios interpretativos": true,
}

// urbanBodyMarker opens the body field of the contents page; everything the
// parser reads lives between it and the service links block that follows it.
const urbanBodyMarker = "field-name-body"

// urbanBodyEnd closes the body field in the documented shape.
const urbanBodyEnd = `<div class="service-links">`

// urbanH2 matches one section header of the contents page.
var urbanH2 = regexp.MustCompile(`(?s)<h2[^>]*>(.*?)</h2>`)

// urbanUL matches one list of the contents page.
var urbanUL = regexp.MustCompile(`(?s)<ul[^>]*>(.*?)</ul>`)

// urbanAnchor matches one link of a row: the ficha link the row is about.
var urbanAnchor = regexp.MustCompile(`(?s)<a[^>]*href="([^"]+)"[^>]*>(.*?)</a>`)

// UrbanEntry is one row of the urbanismo contents page in the raw shape of
// the portal (S3): the section it sits under, the title, the slug and the
// ficha URL, and the plain-text annotation the page writes after the link
// (the BOP reference, the entry into force sentence or the URCI expediente).
// The annotation stays verbatim (P-05): the listing never publishes a
// bulletin this package would verify. The mapping onto the Regulation
// vocabulary of ARRANQUE §4 belongs to the use case (internal/app).
type UrbanEntry struct {
	Section string
	Title   string
	Slug    string
	URL     string
	Note    string
}

// parseUrbanList parses one contents page body into its entries, in page
// order. Every list row must carry one or more links that all point at the
// same ficha of /es/normativa/ (the capture carries one duplicated link
// inside one row): a row that does not stops the parse with source_changed,
// so a page that changed shape never degrades into a shorter list that
// looks like data (P-04).
func parseUrbanList(body []byte) ([]UrbanEntry, error) {
	start := bytes.Index(body, []byte(urbanBodyMarker))
	if start < 0 {
		return nil, urbanChanged("la página de contenidos no lleva el campo del cuerpo (field-name-body)")
	}
	block := body[start:]
	if end := bytes.Index(block, []byte(urbanBodyEnd)); end >= 0 {
		block = block[:end]
	}
	headers := urbanH2.FindAllSubmatchIndex(block, -1)
	if len(headers) == 0 {
		return nil, urbanChanged("la página de contenidos no lleva ninguna sección (h2)")
	}
	entries := make([]UrbanEntry, 0, len(headers))
	for i, h := range headers {
		end := len(block)
		if i+1 < len(headers) {
			end = headers[i+1][0]
		}
		section := text(block[h[2]:h[3]])
		if !urbanSections[section] {
			return nil, urbanChanged(fmt.Sprintf("la página de contenidos trae una sección que esta versión no conoce: «%s»", section))
		}
		segment := block[h[1]:end]
		for _, list := range urbanUL.FindAllSubmatch(segment, -1) {
			for _, chunk := range liOpen.Split(string(list[1]), -1)[1:] {
				entry, err := parseUrbanRow([]byte(chunk), section)
				if err != nil {
					return nil, err
				}
				entries = append(entries, entry)
			}
		}
	}
	if len(entries) == 0 {
		return nil, urbanChanged("la página de contenidos no lleva ninguna fila")
	}
	return entries, nil
}

// parseUrbanRow parses one li chunk of a section into its entry. The
// documented shape is one ficha per row (the duplicated link repeats the
// same one): a row without links, with a link outside the norma fichas or
// with two different fichas stops the parse (P-04).
func parseUrbanRow(chunk []byte, section string) (UrbanEntry, error) {
	anchors := urbanAnchor.FindAllSubmatch(chunk, -1)
	if len(anchors) == 0 {
		return UrbanEntry{}, urbanChanged("una fila del listado urbanístico no lleva ningún enlace")
	}
	slug := ""
	for _, a := range anchors {
		hrefSlug, ok := normSlug(urbanHref(string(a[1])))
		if !ok {
			return UrbanEntry{}, urbanChanged(fmt.Sprintf("una fila del listado urbanístico lleva un enlace fuera de la ficha de norma: %q", string(a[1])))
		}
		if slug == "" {
			slug = hrefSlug
		}
		if hrefSlug != slug {
			return UrbanEntry{}, urbanChanged(fmt.Sprintf("una fila del listado urbanístico enlaza dos fichas distintas: %q y %q", slug, hrefSlug))
		}
	}
	span := urbanAnchor.FindSubmatchIndex(chunk)
	return UrbanEntry{
		Section: section,
		Title:   urbanFold(text(anchors[0][2])),
		Slug:    slug,
		URL:     absolute(string(anchors[0][1])),
		Note:    urbanNote(chunk, span),
	}, nil
}

// urbanHref normalizes the links of the contents page: the page writes most
// of them relative and five of the 33 absolute to the canonical host
// (SPIKE-URB-PROY §3), so an absolute link to the portal folds to its path.
// A link to another host stays itself and normSlug rejects it (P-04).
func urbanHref(href string) string {
	const canonical = "https://www.alicante.es"
	if strings.HasPrefix(href, canonical+"/") {
		return strings.TrimPrefix(href, canonical)
	}
	return href
}

// urbanFold folds the non-breaking spaces and the whitespace runs the page
// writes to the single plain spaces the capture inventory carries.
func urbanFold(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// urbanNote extracts the plain-text annotation of a row: the text the page
// writes after the title link, verbatim (P-05). The title link goes away
// whole (its tags and its text), the tags of the rest of the row come off
// keeping their text — the duplicated link of the capture carries the stray
// point of the title — and the entities decode.
func urbanNote(chunk []byte, title []int) string {
	rest := make([]byte, 0, len(chunk))
	rest = append(rest, chunk[:title[0]]...)
	rest = append(rest, chunk[title[1]:]...)
	s := urbanAnchorTag.ReplaceAllString(string(rest), "")
	s = urbanBreakTag.ReplaceAllString(s, "")
	return urbanFold(text([]byte(s)))
}

// urbanAnchorTag removes the anchor tags of a row, keeping their text: the
// duplicated link of the capture carries the stray point of the title.
var urbanAnchorTag = regexp.MustCompile(`</?a\b[^>]*>`)

// urbanBreakTag removes the line breaks the page writes between the link and
// its annotation.
var urbanBreakTag = regexp.MustCompile(`</?br\b[^>]*>`)

// urbanChanged is the source_changed error of the urbanismo contents page
// (exit 7): a page that changed shape is a finding for a person, never a
// shorter answer.
func urbanChanged(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: el listado de normativa urbanística ya no responde como antes.")
	e.Detail = detail
	return e
}
