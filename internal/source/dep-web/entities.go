package depweb

// The bureaucracy of the clubs, centres and associations (DEP-06): the
// listing of trámites of the Concejalía (already parsed for the calendar),
// the hub of sport subsidies with its nine lines, and the bases of the
// season reservations 2026/2027 (its cover index of twelve sections and the
// link to the PDF). Everything served is what the pages and the basis PDF
// publish; the status of an application, the adjudications and the
// resolutions are not published and the answer says so (P-04).

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// The identity of the two pages of the entities hub (P-05).
const (
	BasesReservasURL   = "https://www.alicante.es/sites/default/files/documentos/202603/bases-reservas-instalaciones-deportivas-municipales-temporada-2026-2027.pdf"
	SubvencionesHubURL = "https://www.alicante.es/es/contenidos/subvenciones-ambito-del-deporte"
	ReservasFichaURL   = "https://www.alicante.es/es/tramites/solicitud-reservas-temporada-2026-2027-instalaciones-deportivas-municipales-pabellones"
)

// errEntitiesLayout is the sentinel of a document whose text does not have
// the shape of the capture: the caller degrades with the link.
var errEntitiesLayout = errors.New("maqueta del documento de entidades distinta de la captura")

// BasesReservas is the parsed bases of the season reservations: the title
// the cover prints, the season and the index of sections, verbatim.
type BasesReservas struct {
	Title    string
	Season   string
	Sections []string
	PDFURL   string
	SHA256   string
	// Degraded is true when the reading engine could not give the layout of
	// the capture: the answer then carries the link and nothing else.
	Degraded    bool
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// HubGrant is one subsidy line of the hub: its label and its trámite link.
type HubGrant struct {
	Label string
	URL   string
}

// SubvencionesHub is the parsed hub of subsidies: its heading and the nine
// lines it links.
type SubvencionesHub struct {
	Title       string
	Grants      []HubGrant
	PageURL     string
	Degraded    bool
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// The marks of the two documents, from the capture of 2026-12-16.
var (
	basesHead      = regexp.MustCompile(`PARA EL REGISTRO DEL TRÁMITE DE SOLICITUD DE RESERVAS DE TEMPORADA`)
	basesSeason    = regexp.MustCompile(`TEMPORADA\s+(\d{4}/\d{4})`)
	grantAnchor    = regexp.MustCompile(`(?s)<a[^>]+href="([^"]+)"[^>]*>([^<]{4,90})</a>`)
	grantLabel     = regexp.MustCompile(`(?i)^(subvenciones|ayudas)\b`)
	hubHeading     = regexp.MustCompile(`<h2[^>]*>([^<]+)</h2>`)
	coverNumbers   = regexp.MustCompile(`\b(\d) (\d)\b`)
	coverSpacedDot = regexp.MustCompile(`\s+\.\s*`)
	coverSection   = regexp.MustCompile(`(\d{1,2}(?:\.\d)?)\.\s*([A-ZÁÉÍÓÚ][A-ZÁÉÍÓÚ0-9 /-]{4,45})`)
)

// parseBasesReservas reads the cover of the bases PDF: the title it prints,
// the season and the index of sections. The body sentences of the PDF come
// with the letters broken by the layout (the two engines disagree on where
// the spaces fall inside the words), so the body is not quoted here: the
// index and the deadlines of the trámite row are what the answer cites.
func parseBasesReservas(text, sha string) (BasesReservas, error) {
	flow := collapsePDF(text)
	if !basesHead.MatchString(flow) {
		return BasesReservas{}, errEntitiesLayout
	}
	bases := BasesReservas{PDFURL: BasesReservasURL, SHA256: sha}
	if m := basesSeason.FindStringSubmatch(flow); m != nil {
		bases.Season = m[1]
	}
	if idx := strings.Index(flow, "TEMPORADA"); idx > 0 {
		bases.Title = strings.TrimSpace(flow[:idx+len("TEMPORADA")+len(" 2026/2027")])
		if bases.Season != "" {
			bases.Title = strings.TrimSpace(flow[:idx] + "TEMPORADA " + bases.Season)
		}
	}
	// The index lives in the cover: from the title to the last section
	// (GUÍA RÁPIDA).
	cover := flow
	if end := strings.Index(flow, "GUÍA RÁPIDA"); end > 0 {
		cover = flow[:end+len("GUÍA RÁPIDA")]
	}
	cover = coverNumbers.ReplaceAllString(cover, "$1$2")
	cover = coverSpacedDot.ReplaceAllString(cover, ". ")
	for _, m := range coverSection.FindAllStringSubmatch(cover, -1) {
		line := m[1] + ". " + strings.TrimSpace(m[2])
		bases.Sections = append(bases.Sections, line)
	}
	if len(bases.Sections) < 8 {
		return BasesReservas{}, errEntitiesLayout
	}
	return bases, nil
}

// parseSubvencionesHub reads the hub: its heading and the subsidy lines it
// links (each with its trámite URL, as the page publishes it).
func parseSubvencionesHub(body []byte) (SubvencionesHub, error) {
	if !nodeTypeContenidos.Match(body) {
		return SubvencionesHub{}, errEntitiesLayout
	}
	content := contentsBody.FindSubmatch(body)
	if content == nil {
		return SubvencionesHub{}, errEntitiesLayout
	}
	hub := SubvencionesHub{PageURL: SubvencionesHubURL}
	if m := hubHeading.FindSubmatch(content[1]); m != nil {
		hub.Title = collapse(m[1])
	}
	for _, m := range grantAnchor.FindAllSubmatch(content[1], -1) {
		label := collapse(m[2])
		if !grantLabel.MatchString(label) {
			continue
		}
		hub.Grants = append(hub.Grants, HubGrant{Label: label, URL: absoluteURL(string(m[1]))})
	}
	if len(hub.Grants) == 0 {
		return SubvencionesHub{}, errEntitiesLayout
	}
	return hub, nil
}

// FetchBasesReservas performs the polite fetch of the bases PDF and parses
// its cover; a text the parser cannot read degrades to the link.
func (c *Client) FetchBasesReservas(ctx context.Context, q Query) (BasesReservas, error) {
	c.wait()
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespace,
		URL:          c.fileURL(BasesReservasURL),
		TTL:          FichaTTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return BasesReservas{}, mapFetchError(err, "el PDF de las bases de reservas de temporada")
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return BasesReservas{}, changed(fmt.Sprintf("HTTP %d en el PDF de las bases de reservas de temporada", res.StatusCode))
	}
	ex, eerr := pdftext.Extract(bytes.NewReader(res.Body), int64(len(res.Body)))
	if eerr != nil {
		return BasesReservas{}, changed(fmt.Sprintf("las bases de reservas ya no se pueden leer como PDF de texto: %v", eerr))
	}
	if ex.Quality == pdftext.QualityNone {
		return BasesReservas{}, changed("las bases de reservas no llevan capa de texto: el PDF ya no se puede leer")
	}
	sum := sha256Hex(res.Body)
	bases, perr := parseBasesReservas(ex.Text, sum)
	if errors.Is(perr, errEntitiesLayout) {
		bases = BasesReservas{PDFURL: BasesReservasURL, SHA256: sum, Degraded: true}
	} else if perr != nil {
		return BasesReservas{}, perr
	}
	bases.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
	bases.Stale = res.Stale
	bases.FromCache = res.FromCache
	return bases, nil
}

// FetchSubvencionesHub performs the polite fetch of the hub of subsidies; a
// page whose text does not carry the links of the capture degrades to the
// link with no line served.
func (c *Client) FetchSubvencionesHub(ctx context.Context, q Query) (SubvencionesHub, error) {
	var parsed SubvencionesHub
	degraded := false
	f, err := c.fetch(ctx, "/es/contenidos/subvenciones-ambito-del-deporte", q, "el hub de subvenciones del deporte", func(body []byte) error {
		p, perr := parseSubvencionesHub(body)
		if errors.Is(perr, errEntitiesLayout) {
			degraded = true
			return nil
		}
		if perr != nil {
			return perr
		}
		parsed = p
		return nil
	})
	if err != nil {
		return SubvencionesHub{}, err
	}
	if degraded {
		parsed = SubvencionesHub{PageURL: SubvencionesHubURL, Degraded: true}
	}
	parsed.RetrievedAt = f.RetrievedAt.Truncate(time.Second)
	parsed.Stale = f.Stale
	parsed.FromCache = f.FromCache
	return parsed, nil
}
