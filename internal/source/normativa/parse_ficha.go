package normativa

// This file parses the ficha of one norma (SPIKE-03 §3): the full Tipo, the
// «Clasificación» areas, the responsible service(s), the last-update day and
// the PDF document(s), with the second PDF when the ficha carries it. The
// captures in testdata/normativa/ficha.*.html are the shape this parser
// answers for.

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// fichaNode matches the node div of the ficha itself: the alias, the node
// class and the Drupal node id in one tag. The related-norms rows of the
// page carry a view-mode class and never match.
var fichaNode = regexp.MustCompile(`<(?:div|article)[^>]*about="([^"]+)"[^>]*class="node node-normativa[^"]*"[^>]*id="node-normativa-(\d+)"`)

// fichaTitle matches the dc:title metadata of the ficha (the only one the
// page carries).
var fichaTitle = regexp.MustCompile(`property="dc:title" content="([^"]*)"`)

// lineageSpan matches the two-level Tipo taxonomy spans of a field block.
var lineageSpan = regexp.MustCompile(`(?s)<span class="lineage-item lineage-item-level-0">(.*?)</span>` +
	`(?:<span class="hierarchical-select-item-separator">.*?</span>` +
	`<span class="lineage-item lineage-item-level-1">(.*?)</span>)?`)

// areaLink matches one Clasificación link of the categorización block.
var areaLink = regexp.MustCompile(`(?s)<a href="([^"]*area-tematica/([^"?]+))"[^>]*>(.*?)</a>`)

// pdfLink matches one document link of the ficha, with the declared size the
// markup carries in the type attribute (S4).
var pdfLink = regexp.MustCompile(`(?s)<a href="([^"]+)" type="application/pdf; length=([0-9]+)"[^>]*>(.*?)</a>`)

// serviceContent matches the field content of the Servicio row.
var serviceContent = regexp.MustCompile(`(?s)Servicio:\s*</span>\s*<span class="field-content">(.*?)</span>`)

// serviceLink matches one service link inside the Servicio row.
var serviceLink = regexp.MustCompile(`(?s)<a href="([^"]+)"[^>]*>(.*?)</a>`)

// updateDate matches the last-update day of the categorización block, which
// the page writes as dd/mm/yyyy.
var updateDate = regexp.MustCompile(`ltima actualizaci.n:\s*</span>\s*<span class="field-content">\s*(\d{1,2})/(\d{1,2})/(\d{4})\s*</span>`)

// FichaArea is one «Clasificación» area of the ficha.
type FichaArea struct {
	Slug string
	Name string
}

// FichaService is one responsible service of the ficha.
type FichaService struct {
	URL  string
	Name string
}

// FichaPDF is one document of the ficha, with the size the markup declares.
type FichaPDF struct {
	URL    string
	Label  string
	Length int64
}

// Ficha is the parsed outcome of one norma ficha (S4).
type Ficha struct {
	ID         string
	Slug       string
	Title      string
	Type       string
	Subtype    string
	Areas      []FichaArea
	Services   []FichaService
	LastUpdate model.Date
	PDFs       []FichaPDF
	// Description is the field-normativa-descripcion of the ficha: the
	// datum some fichas write over the document (the URCI expediente of the
	// interpretación criterios, SPIKE-URB-PROY §3). Optional: empty when the
	// ficha carries none (P-04).
	Description string
	SourceURL   string
	// RetrievedAt is the moment the ficha body was fetched, for the Base of
	// the answers the use case builds over it (P-08).
	RetrievedAt time.Time
	// Stale is the freshness verdict of internal/httpx for the fetch, so the
	// meta of the answers the use case builds cannot lie (P-08).
	Stale bool
	// FromCache says the ficha body came from the in-process cache, not the
	// network: the walk of `regs sync` waits the crawl delay only after a
	// request that really hit the portal (P-06).
	FromCache bool
}

// parseFicha parses one ficha body into its fields. Every field the spike
// documents (S4) must be there: a ficha that lost the taxonomy, the
// Clasificación, the update day or the document stops the parse with
// source_changed instead of answering a half ficha (P-04). The Servicio row
// is the one optional field: not every ficha carries one.
func parseFicha(body []byte, slug string) (Ficha, error) {
	node := fichaNode.FindSubmatch(body)
	if node == nil {
		return Ficha{}, fichaChanged("la ficha de la norma no lleva el nodo de la norma (node-normativa-<n>)")
	}
	fichaSlug, ok := normSlug(string(node[1]))
	if !ok {
		return Ficha{}, fichaChanged(fmt.Sprintf("la ficha de la norma lleva un alias fuera de la ficha de norma: %q", node[1]))
	}
	if fichaSlug != slug {
		return Ficha{}, fichaChanged(fmt.Sprintf("la ficha pedida es %q pero la página trae la norma %q", slug, fichaSlug))
	}
	title := fichaTitle.FindSubmatch(body)
	if title == nil {
		return Ficha{}, fichaChanged("la ficha de la norma no lleva su título")
	}
	f := Ficha{
		ID:    "normativa-" + string(node[2]),
		Slug:  fichaSlug,
		Title: text(title[1]),
	}
	kind0, kind1, err := parseTipo(body)
	if err != nil {
		return Ficha{}, err
	}
	f.Type, f.Subtype = kind0, kind1

	f.Areas, err = parseAreas(body)
	if err != nil {
		return Ficha{}, err
	}
	f.Services = parseServices(body)
	if f.LastUpdate, err = parseLastUpdate(body); err != nil {
		return Ficha{}, err
	}
	f.Description = parseDescription(body)
	if f.PDFs, err = parsePDFs(body); err != nil {
		return Ficha{}, err
	}
	return f, nil
}

// parseDescription extracts the field-normativa-descripcion of the ficha.
// The field is optional: a ficha without it answers an empty description,
// never an invented one (P-04).
func parseDescription(body []byte) string {
	block := fieldBlock(body, "field-name-field-normativa-descripcion", "</div></div>")
	if block == nil {
		return ""
	}
	// The block starts inside the class attribute of the field div: past the
	// end of the opening tag is where the content begins.
	if gt := bytes.IndexByte(block, '>'); gt >= 0 {
		block = block[gt+1:]
	}
	return text(block)
}

// parseTipo extracts the full taxonomy of the field-normativa-tipo block.
func parseTipo(body []byte) (string, string, error) {
	block := fieldBlock(body, "field-name-field-normativa-tipo", "</div></div>")
	if block == nil {
		return "", "", fichaChanged("la ficha de la norma no lleva su campo de tipo (field-normativa-tipo)")
	}
	span := lineageSpan.FindSubmatch(block)
	if span == nil {
		return "", "", fichaChanged("la ficha de la norma no lleva el tipo de dos niveles de la taxonomía")
	}
	return text(span[1]), text(span[2]), nil
}

// parseAreas extracts the «Clasificación» links of the categorización block.
func parseAreas(body []byte) ([]FichaArea, error) {
	block := viewsFieldBlock(body, "views-field views-field-field-area-tematica")
	if block == nil {
		return nil, fichaChanged("la ficha de la norma no lleva su bloque de clasificación (áreas temáticas)")
	}
	links := areaLink.FindAllSubmatch(block, -1)
	if len(links) == 0 {
		return nil, fichaChanged("la ficha de la norma no lleva ninguna área temática")
	}
	areas := make([]FichaArea, 0, len(links))
	for _, l := range links {
		areas = append(areas, FichaArea{
			Slug: string(l[2]),
			Name: text(l[3]),
		})
	}
	return areas, nil
}

// parseServices extracts the responsible services of the Servicio row. The
// row is optional; when it is there, the documented shape carries service
// links, so a row without any stops the parse.
func parseServices(body []byte) []FichaService {
	block := viewsFieldBlock(body, "views-field views-field-php")
	if block == nil {
		return nil
	}
	content := serviceContent.FindSubmatch(block)
	if content == nil {
		return nil
	}
	links := serviceLink.FindAllSubmatch(content[1], -1)
	if len(links) == 0 {
		return nil
	}
	services := make([]FichaService, 0, len(links))
	for _, l := range links {
		services = append(services, FichaService{
			URL:  string(l[1]),
			Name: text(l[2]),
		})
	}
	return services
}

// parseLastUpdate extracts the last-update day and parses the dd/mm/yyyy the
// page writes into a calendar day. A day or month outside the calendar is a
// changed page, never a clamped date (P-04).
func parseLastUpdate(body []byte) (model.Date, error) {
	m := updateDate.FindSubmatch(body)
	if m == nil {
		return model.Date{}, fichaChanged("la ficha de la norma no lleva su última actualización")
	}
	day, _ := strconv.Atoi(string(m[1]))
	month, _ := strconv.Atoi(string(m[2]))
	year, _ := strconv.Atoi(string(m[3]))
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return model.Date{}, fichaChanged(fmt.Sprintf("la ficha de la norma lleva una fecha de actualización imposible: %02d/%02d/%04d", day, month, year))
	}
	return model.NewDate(year, time.Month(month), day), nil
}

// parsePDFs extracts the document links of the ficha in page order, with the
// second PDF when the ficha carries it (S4).
func parsePDFs(body []byte) ([]FichaPDF, error) {
	links := pdfLink.FindAllSubmatch(body, -1)
	if len(links) == 0 {
		return nil, fichaChanged("la ficha de la norma no lleva ningún documento PDF")
	}
	pdfs := make([]FichaPDF, 0, len(links))
	for _, l := range links {
		length, _ := strconv.ParseInt(string(l[2]), 10, 64)
		pdfs = append(pdfs, FichaPDF{
			URL:    absolute(string(l[1])),
			Label:  text(l[3]),
			Length: length,
		})
	}
	return pdfs, nil
}

// fieldBlock returns the slice from the named field marker up to the given
// end marker, or nil when the field is not in the body.
func fieldBlock(body []byte, marker, end string) []byte {
	i := bytes.Index(body, []byte(marker))
	if i < 0 {
		return nil
	}
	rest := body[i:]
	j := bytes.Index(rest, []byte(end))
	if j < 0 {
		return rest
	}
	return rest[:j]
}

// viewsFieldBlock returns the slice of one views-field block of the
// categorización view, up to the next views-field block or the end marker of
// the view, or nil when the block is not in the body. The search for the
// next block starts after the marker itself, which carries the same prefix.
func viewsFieldBlock(body []byte, field string) []byte {
	i := bytes.Index(body, []byte(field))
	if i < 0 {
		return nil
	}
	rest := body[i+len(field):]
	j := bytes.Index(rest, []byte("views-field views-field-"))
	if j < 0 {
		return rest
	}
	return rest[:j]
}

// fichaChanged is the source_changed error of the ficha (exit 7): a ficha
// that lost a documented field is a finding for a person, never a half
// answer.
func fichaChanged(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: la ficha de la norma ya no responde como antes.")
	e.Detail = detail
	return e
}
