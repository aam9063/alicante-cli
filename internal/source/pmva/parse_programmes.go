package pmva

// This file parses the page of the municipal rental programmes (the
// captured shape of testdata/vivienda/alquiler-viviendas-sociales.html):
// a Drupal contenidos page whose body carries one h3 with the
// requirements header and one h4 per programme, with the published
// requirements verbatim, plus the presentation channels of the page. A
// body that stops matching the capture stops the parse with the
// source_changed error instead of returning a half-filled answer that
// looks like data (P-04).

import (
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/filter"
)

// DocumentLink is one published link of a document, verbatim.
type DocumentLink struct {
	// Label is the anchor text, verbatim.
	Label string
	// URL is the link target exactly as the page publishes it.
	URL string
}

// Programme is one published programme of the page: its h4 heading
// verbatim and every published line of its section (prose, group headers
// and list items), verbatim. The requirements are these lines, never a
// summary (P-04), and eligibility is never decided here.
type Programme struct {
	// ID is the stable identifier of the programme: the folded name as a
	// slug, so `housing requirements` can take the published name or the
	// identifier.
	ID string
	// Name is the h4 heading of the programme, verbatim.
	Name string
	// Lines are the published lines of the programme's section, verbatim,
	// in page order.
	Lines []string
}

// Presentation is the published presentation block of the page
// («Forma de presentación»): the electronic channels with their links and
// the in-person lines. They are the published channels of a handoff: this
// program never presents anything.
type Presentation struct {
	// Electronic are the published electronic links, verbatim.
	Electronic []DocumentLink
	// InPerson are the published in-person lines, verbatim.
	InPerson []string
}

// ProgrammesPage is the parsed outcome of one read of the programmes
// page, with the freshness data the response envelope needs (P-08).
type ProgrammesPage struct {
	// Programmes are the published programmes, in page order.
	Programmes []Programme
	// Presentation is the published presentation block.
	Presentation Presentation
	// PublishedAt is the og:updated_time stamp of the page
	// (RFC3339 with offset); an absent stamp stays empty (P-04).
	PublishedAt string
	// RetrievedAt, Stale and FromCache are the freshness stamps of
	// internal/httpx.
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// nodeType is the marker of a contenidos page: a page without it is no
// longer the content type this parser answers for.
var nodeTypeContenidos = regexp.MustCompile(`node-type-contenidos`)

// programmesAnchor is the h3 that opens the requirements block of the
// programmes.
var programmesAnchor = regexp.MustCompile(`(?is)<h3[^>]*>[^<]*REQUISITOS[^<]*PROGRAMAS MUNICIPALES DE ARRENDAMIENTO[^<]*</h3>`)

// programmeHeading is one h4 heading of the requirements block.
var programmeHeading = regexp.MustCompile(`(?s)<h4[^>]*>(.*?)</h4>`)

// presentationBlock is the h2 that opens the presentation block.
var presentationBlock = regexp.MustCompile(`(?s)<h2[^>]*>\s*Forma de presentaci[^<]*</h2>(.*?)(<h2|$)`)

// electronicLink is one published electronic channel: the anchor the page
// styles as a button.
var electronicLink = regexp.MustCompile(`(?s)<a[^>]+class="boton"[^>]*href="([^"]+)"[^>]*>(.*?)</a>`)

// inPersonList is the ordered list of the in-person block.
var inPersonList = regexp.MustCompile(`(?s)<ol>(.*?)</ol>`)

// itemRe isolates one bullet of a list.
var itemRe = regexp.MustCompile(`(?s)<li[^>]*>(.*?)</li>`)

// parseProgrammes parses one programmes page into its raw shape. A page
// without the anchor of the programmes block, without programme headings
// or without the presentation block is a changed web (exit 7), never a
// shorter answer (P-04).
func parseProgrammes(body []byte) (ProgrammesPage, error) {
	if !nodeTypeContenidos.Match(body) {
		return ProgrammesPage{}, changed("la página ya no es un contenido (node-type-contenidos)")
	}
	anchor := programmesAnchor.FindIndex(body)
	if anchor == nil {
		return ProgrammesPage{}, changed("la página ya no lleva el encabezado de requisitos de los programas municipales de arrendamiento")
	}
	window := body[anchor[1]:]
	if end := regexp.MustCompile(`(?s)<h2`).FindIndex(window); end != nil {
		window = window[:end[0]]
	}
	page := ProgrammesPage{}
	heads := programmeHeading.FindAllSubmatchIndex(window, -1)
	for i, h := range heads {
		name := collapse(string(window[h[2]:h[3]]))
		if name == "" {
			return ProgrammesPage{}, changed("un encabezado de programa sale vacío")
		}
		end := len(window)
		if i+1 < len(heads) {
			end = heads[i+1][0]
		}
		page.Programmes = append(page.Programmes, Programme{
			ID:    programmeID(name),
			Name:  name,
			Lines: richLines(window[h[1]:end]),
		})
	}
	if len(page.Programmes) == 0 {
		return ProgrammesPage{}, changed("el bloque de requisitos ya no lleva ningún programa")
	}
	presentation := presentationBlock.FindSubmatch(body)
	if presentation == nil {
		return ProgrammesPage{}, changed("la página ya no lleva su bloque de forma de presentación")
	}
	for _, link := range electronicLink.FindAllStringSubmatch(string(presentation[1]), -1) {
		url := collapse(link[1])
		label := collapse(link[2])
		if url == "" || label == "" {
			continue
		}
		page.Presentation.Electronic = append(page.Presentation.Electronic, DocumentLink{Label: label, URL: url})
	}
	if list := inPersonList.FindSubmatch(presentation[1]); list != nil {
		for _, item := range itemRe.FindAllStringSubmatch(string(list[1]), -1) {
			if line := collapse(item[1]); line != "" {
				page.Presentation.InPerson = append(page.Presentation.InPerson, line)
			}
		}
	}
	if len(page.Presentation.Electronic) == 0 && len(page.Presentation.InPerson) == 0 {
		return ProgrammesPage{}, changed("el bloque de presentación ya no lleva ningún canal legible")
	}
	if stamp := publishedMeta.FindSubmatch(body); stamp != nil {
		page.PublishedAt = string(stamp[1])
	}
	return page, nil
}

// programmeID turns a published programme name into its stable identifier:
// the folded name as a slug, so the identifier matches the published name
// case- and accent-insensitively.
func programmeID(name string) string {
	folded := filter.Fold(name)
	words := strings.Fields(folded)
	for i, w := range words {
		words[i] = keepSlug(w)
	}
	return strings.Join(words, "-")
}

// SlugID answers the stable identifier of a published name: the folded
// name as a slug, the same one the programmes carry. The callers outside
// the package (the use-case layer of VIV-04) use it for the published
// title of the Bono news, whose identifier is the title itself.
func SlugID(name string) string {
	return programmeID(name)
}

// keepSlug keeps the letters and digits of one word of the identifier.
func keepSlug(w string) string {
	var b strings.Builder
	for _, r := range w {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// changed is the source_changed error of a document (exit 7): a document
// that changed shape is a finding for a person, never a shorter answer.
func changed(detail string) error {
	e := errs.New(errs.TypeSourceChanged, changedMessage)
	e.Detail = detail
	return e
}
