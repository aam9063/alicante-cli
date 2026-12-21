package pmva

// This file parses the trámite sheet of the censo inscription (the
// captured shape of testdata/censo/inscripcion.html, the capture VIV-02
// unified with the copy VIV-01 used to keep in
// testdata/vivienda/censo-solicitud-inscripcion.html): a Drupal trámite
// page whose fields carry the object, the models, the bases, the documentation and the presentation block. The presentation
// block links an identification tramitador (Cl@ve) on another site: the
// sheet reports that identification is required and keeps the published
// href of that link as data for the person to identify with certificate
// or Cl@ve and continue on their own. The program never calls it: the
// submission is a handoff the person makes.

import (
	"regexp"
	"strings"
	"time"
)

// CensusSheet is the parsed outcome of one read of the census trámite
// sheet, with the freshness data the response envelope needs (P-08).
type CensusSheet struct {
	// Title is the h1 of the sheet, verbatim.
	Title string
	// Object is the published object of the trámite
	// (field-tramite-descripcion), one line per block element, verbatim.
	Object []string
	// ValidityYears reports the published two-year validity of the
	// inscription: it is a published sentence of the sheet, never invented.
	ValidityYears bool
	// ResponsibleDeclaration reports that the inscription is filed as a
	// declaración responsable, another published sentence of the sheet.
	ResponsibleDeclaration bool
	// Models are the published models of the sheet (field-tramite-modelo),
	// verbatim.
	Models []DocumentLink
	// Bases is the published bases link (field-tramite-bases), verbatim.
	Bases DocumentLink
	// Documentation is the published documentation of the sheet
	// (field-tramite-documentacion), one line per list item, verbatim.
	Documentation []string
	// IdentificationRequired reports that the presentation block links an
	// identification tramitador (Cl@ve) on another site.
	IdentificationRequired bool
	// TramitadorURL is the exact href of the identification tramitador
	// link the presentation block publishes (field-tramite-enlace), the
	// direct URL for the person to identify with certificate or Cl@ve and
	// continue on their own; empty when the field links none. The program
	// never calls it.
	TramitadorURL string
	// PublishedAt is the og:updated_time stamp of the sheet (RFC3339 with
	// offset); an absent stamp stays empty (P-04).
	PublishedAt string
	// RetrievedAt, Stale and FromCache are the freshness stamps of
	// internal/httpx.
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// nodeType is the marker of a trámite sheet: a page without it is no
// longer the content type this parser answers for.
var nodeTypeTramites = regexp.MustCompile(`node-type-tramites`)

// pageTitle is the h1 of the sheet.
var pageTitle = regexp.MustCompile(`(?s)<h1[^>]*id="page-title"[^>]*>(.*?)</h1>`)

// fieldLocates a field of the sheet by its class name; the field carries
// one field-item per value, and a multi-item field (the models) carries
// several.
func fieldRegex(field string) *regexp.Regexp {
	return regexp.MustCompile(`<div class="field field-name-` + field + `[^"]*">`)
}

// fieldOpen matches any field div of the sheet: the boundary that ends one
// field's region.
var fieldOpen = regexp.MustCompile(`<div class="field field-name-`)

// fieldItem isolates one field-item value of a field.
var fieldItem = regexp.MustCompile(`(?s)<div class="field-item[^"]*">(.*?)</div>`)

// fieldItems returns the field-item values of one field, in page order:
// from the field's opening div to the opening div of the next field. A
// single non-greedy match would keep only the first item, and the models
// field carries several.
func fieldItems(body []byte, field string) ([][]byte, bool) {
	open := fieldRegex(field)
	loc := open.FindIndex(body)
	if loc == nil {
		return nil, false
	}
	region := body[loc[1]:]
	if next := fieldOpen.FindIndex(region); next != nil {
		region = region[:next[0]]
	}
	items := fieldItem.FindAllSubmatchIndex(region, -1)
	if items == nil {
		return nil, true
	}
	out := make([][]byte, 0, len(items))
	for _, m := range items {
		out = append(out, region[m[2]:m[3]])
	}
	return out, true
}

// fieldRegion returns the raw markup of one field, the same region
// fieldItems reads.
func fieldRegion(body []byte, field string) ([]byte, bool) {
	open := fieldRegex(field)
	loc := open.FindIndex(body)
	if loc == nil {
		return nil, false
	}
	region := body[loc[0]:]
	if next := fieldOpen.FindIndex(region[1:]); next != nil {
		region = region[:next[0]+1]
	}
	return region, true
}

// anchorLink reads one published anchor of a field.
var anchorLink = regexp.MustCompile(`(?s)<a[^>]+href="([^"]+)"[^>]*>(.*?)</a>`)

// identificationTramitador marks the tramitador link that requires
// identification (Cl@ve) on the Patronato's own site.
var identificationTramitador = regexp.MustCompile(`TramitadorExt|useClave`)

// validitySentence and responsibleSentence are the published sentences the
// sheet carries about the two-year validity and the declaración
// responsable.
var (
	validitySentence    = regexp.MustCompile(`(?i)vigencia de dos a[ñn]os`)
	responsibleSentence = regexp.MustCompile(`(?i)declaraci[óo]n responsable`)
)

// parseCensus parses one census trámite sheet into its raw shape. A
// missing title, a foreign content type, or a body that lost any of the
// fields the answer serves is a changed web (exit 7), never a shorter
// sheet (P-04).
func parseCensus(body []byte) (CensusSheet, error) {
	if !nodeTypeTramites.Match(body) {
		return CensusSheet{}, changed("la página ya no es una ficha de trámite (node-type-tramites)")
	}
	title := pageTitle.FindSubmatch(body)
	if title == nil {
		return CensusSheet{}, changed("la ficha ya no lleva su título (h1#page-title)")
	}
	sheet := CensusSheet{Title: collapse(string(title[1]))}
	if sheet.Title == "" {
		return CensusSheet{}, changed("la ficha lleva el título vacío")
	}
	if stamp := publishedMeta.FindSubmatch(body); stamp != nil {
		sheet.PublishedAt = string(stamp[1])
	}
	description, ok := fieldItems(body, "field-tramite-descripcion")
	if !ok {
		return CensusSheet{}, changed("la ficha ya no lleva su campo de descripción (field-tramite-descripcion)")
	}
	for _, item := range description {
		sheet.Object = append(sheet.Object, richLines(item)...)
	}
	if len(sheet.Object) == 0 {
		return CensusSheet{}, changed("la descripción de la ficha sale vacía")
	}
	plain := strings.Join(sheet.Object, "\n")
	sheet.ValidityYears = validitySentence.MatchString(plain)
	sheet.ResponsibleDeclaration = responsibleSentence.MatchString(plain)

	models, ok := fieldItems(body, "field-tramite-modelo")
	if !ok {
		return CensusSheet{}, changed("la ficha ya no lleva su campo de modelos (field-tramite-modelo)")
	}
	for _, item := range models {
		sheet.Models = append(sheet.Models, linksOf(item)...)
	}
	if len(sheet.Models) == 0 {
		return CensusSheet{}, changed("el campo de modelos ya no lleva ningún enlace legible")
	}
	basesLinks := make([]DocumentLink, 0, 1)
	bases, ok := fieldItems(body, "field-tramite-bases")
	if !ok {
		return CensusSheet{}, changed("la ficha ya no lleva su campo de bases (field-tramite-bases)")
	}
	for _, item := range bases {
		basesLinks = append(basesLinks, linksOf(item)...)
	}
	if len(basesLinks) == 0 {
		return CensusSheet{}, changed("el campo de bases ya no lleva ningún enlace legible")
	}
	sheet.Bases = basesLinks[0]

	documentation, ok := fieldItems(body, "field-tramite-documentacion")
	if !ok {
		return CensusSheet{}, changed("la ficha ya no lleva su campo de documentación (field-tramite-documentacion)")
	}
	for _, item := range documentation {
		for _, li := range itemRe.FindAllStringSubmatch(string(item), -1) {
			if line := collapse(li[1]); line != "" {
				sheet.Documentation = append(sheet.Documentation, line)
			}
		}
	}

	enlace, ok := fieldRegion(body, "field-tramite-enlace")
	if !ok {
		return CensusSheet{}, changed("la ficha ya no lleva su campo de acceso al trámite (field-tramite-enlace)")
	}
	sheet.IdentificationRequired = identificationTramitador.Match(enlace)
	sheet.TramitadorURL = tramitadorLinkOf(enlace)
	return sheet, nil
}

// tramitadorLinkOf reads the published anchor of the identification
// tramitador of one presentation block (field-tramite-enlace), the exact
// href the sheet publishes; empty when the block links none.
func tramitadorLinkOf(field []byte) string {
	for _, link := range linksOf(field) {
		if identificationTramitador.MatchString(link.URL) {
			return link.URL
		}
	}
	return ""
}

// linksOf reads the published anchors of one field, verbatim; a link
// without label or without URL is dropped, and a field whose anchors all
// drop leaves the caller its own empty guard.
func linksOf(field []byte) []DocumentLink {
	links := make([]DocumentLink, 0, 4)
	for _, m := range anchorLink.FindAllStringSubmatch(string(field), -1) {
		url := collapse(m[1])
		label := collapse(m[2])
		if url == "" || label == "" {
			continue
		}
		links = append(links, DocumentLink{Label: label, URL: url})
	}
	return links
}
