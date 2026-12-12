package oposiciones

import (
	"context"
	"fmt"
	"html"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
)

// The ficha of one convocatoria is a second page of the same site
// (ARRANQUE §2.1 SRC-OPO): `oposicion.php?anyo=YYYY&nconv=N&idconv=M`. The
// client fetches it with the same policy as the listing and the parser reads
// only two things: the «Fase actual» heading and the links the ficha
// presents as publications and bases. The section of the published process
// history («Historial del proceso selectivo») is deliberately not read into
// the model: OPO-02 serves the history this CLI observed, with the date of
// each observation, and never presents the source's own record as it (S5).

// FichaQuery identifies one ficha by the triple (anyo, nconv, idconv) the
// listing card carries (S4: idconv is reused between years, so the triple is
// the key), plus the fetch policy flags of §5.2.
type FichaQuery struct {
	// Year is the anyo of the card link.
	Year int
	// NConv and IDConv are the other two parts of the identity triple.
	NConv  string
	IDConv string
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Ficha is the parsed outcome of one ficha fetch, with the freshness data
// the response envelope needs (P-08).
type Ficha struct {
	// Status is the normalized token of the state the «Fase actual» heading
	// names, from the same closed vocabulary as the listing card (S4).
	Status string
	// Documents are the links the ficha presents as publications and bases
	// (S6): title and URL, never downloaded, never converted.
	Documents   []model.DocumentRef
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// fichaPage is the file name of the ficha inside the site directory.
const fichaPage = "oposicion.php"

// FichaURL builds the canonical URL of the ficha of one call from its
// identity triple, the same pattern the listing card links and the captures
// were taken with (S4).
func FichaURL(year int, nconv, idconv string) string {
	return fmt.Sprintf("%s%s?anyo=%d&nconv=%s&idconv=%s", ListURL, fichaPage, year, nconv, idconv)
}

// fichaFetchURL builds the URL of the ficha for the base this client was
// built with (the fetch harness may point the source at a loopback server):
// the directory of the listing plus the ficha page.
func (c *Client) fichaFetchURL(year int, nconv, idconv string) string {
	return fichaDirectory(c.base) + fichaPage + fmt.Sprintf("?anyo=%d&nconv=%s&idconv=%s", year, nconv, idconv)
}

// fichaDirectory keeps the directory part of a listing URL, whatever base
// the harness passed: a page URL keeps its directory, a bare host gets its
// root.
func fichaDirectory(base string) string {
	u, err := url.Parse(base)
	if err != nil || u.Scheme == "" || u.Host == "" {
		if i := strings.LastIndexByte(base, '/'); i >= 0 {
			return base[:i+1]
		}
		return base + "/"
	}
	dir, _ := path.Split(u.Path)
	if dir == "" {
		dir = "/"
	}
	return u.Scheme + "://" + u.Host + dir
}

// FetchFicha performs one polite fetch of a ficha and parses it: one request
// per cache window at most (P-06), an honest User-Agent, and no retries on
// 403 or 429 (httpx already refuses them). The ficha is only ever read: this
// package never requests the pages of the lists of admitted and excluded
// candidates (legal row of SRC-OPO).
func (c *Client) FetchFicha(ctx context.Context, q FichaQuery) (Ficha, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.fichaFetchURL(q.Year, q.NConv, q.IDConv),
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return Ficha{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Ficha{}, changed(fmt.Sprintf("HTTP %d en %s", res.StatusCode, FichaURL(q.Year, q.NConv, q.IDConv)))
	}
	ficha, err := parseFicha(res.Body, res.RetrievedAt.Truncate(time.Second), q.Year, q.NConv, q.IDConv)
	if err != nil {
		return Ficha{}, err
	}
	ficha.AgeSeconds = res.AgeSeconds
	ficha.Stale = res.Stale
	ficha.FromCache = res.FromCache
	return ficha, nil
}

// The shape of the ficha: one heading «Fase actual: <estado>» and the links
// of publications and bases. The page is machine-generated and stable; the
// parser matches this shape and stops with source_changed when it drifts.
var (
	faseActualRe = regexp.MustCompile(`(?s)<h2[^>]*>\s*Fase actual:\s*(.*?)</h2>`)
	fichaLinkRe  = regexp.MustCompile(`(?s)<a\s+href="([^"]*)"[^>]*>(.*?)</a>`)
)

// faseActualTokens is the closed vocabulary of the eight «Fase actual»
// labels observed in the fichas (SPIKE-04, the eight committed captures
// cover all of them), onto the same normalized tokens the listing uses.
var faseActualTokens = map[string]string{
	"Publicadas las bases de la convocatoria":           model.JobCallStatePublicacionBases,
	"Abierto el plazo de presentación de instancias":    model.JobCallStatePlazoInstancias,
	"Finalizado el plazo de presentación de instancias": model.JobCallStateFinPlazoInstancias,
	"Listas provisionales de admitidos y excluidos":     model.JobCallStateListasProvisionales,
	"Listas definitivas de admitidos y excluidos":       model.JobCallStateListasDefinitivas,
	"Lugar y fecha del primer ejercicio":                model.JobCallStateFechaPrimerExamen,
	"Lista de aprobados de la oposición":                model.JobCallStateCalificacionOposicion,
	"Calificación global de la convocatoria":            model.JobCallStateCalificacionGlobal,
}

// isDocumentLink reports whether the link target is a document of the
// convocatoria: a bases page of the ficha site itself, an official bulletin
// PDF (BOP, DOGV) or a BOE publication page. Everything else the ficha
// links — the lists of admitted and excluded candidates, the marks pages,
// the tribunal and the instance form — is not a document: those pages carry
// names and documents of people and the legal row of SRC-OPO keeps them out
// of this package (P-07), so their links are never served as documents.
func isDocumentLink(href string) bool {
	// The pages of people are excluded by name, not by shape: the lists of
	// admitted and excluded candidates are .php pages today and could be
	// PDFs tomorrow, and a bare «it ends in .pdf» would serve them.
	for _, page := range pagesOfPeople {
		if strings.Contains(href, page) {
			return false
		}
	}
	if strings.Contains(href, "bases.php") {
		return true
	}
	if strings.HasSuffix(href, ".pdf") {
		return true
	}
	return strings.Contains(href, "www.boe.es/boe/dias/")
}

// pagesOfPeople are the fragments that name a page carrying the names or the
// marks of candidates: the lists (admitted, excluded, provisional,
// definitive), the marks, the tribunal and the instance form.
var pagesOfPeople = []string{"lista_", "listado", "notas_", "tribunal", "instancia"}

// canonicalSiteDir is the directory the relative links of the ficha resolve
// against, whatever base the fetch used: the URL the JSON contract serves is
// the real one, never the loopback of a fixture (P-05).
const canonicalSiteDir = ListURL

// resolveFichaLink turns one link target of the ficha into its canonical
// URL: relative targets resolve against the canonical site directory.
func resolveFichaLink(href string) string {
	if strings.Contains(href, "://") || strings.HasPrefix(href, "/") {
		return href
	}
	return canonicalSiteDir + href
}

// parseFicha reads one ficha body: the state of its «Fase actual» heading
// and its document links, deduplicated by URL in document order. retrievedAt
// stamps the reading. A missing or unknown heading is a shape change, never
// a state invented for the model (P-04, S5).
func parseFicha(body []byte, retrievedAt time.Time, year int, nconv, idconv string) (Ficha, error) {
	if !utf8.Valid(body) {
		return Ficha{}, changed("la ficha de la convocatoria trae bytes que no son UTF-8")
	}
	m := faseActualRe.FindSubmatch(body)
	if m == nil {
		return Ficha{}, changed("la ficha de la convocatoria no lleva su cabecera «Fase actual»")
	}
	label := strings.Join(strings.Fields(stripTags(string(m[1]))), " ")
	status, ok := faseActualTokens[label]
	if !ok {
		return Ficha{}, changed(fmt.Sprintf("la ficha de la convocatoria %d/%s/%s publica una fase actual desconocida: %q", year, nconv, idconv, label))
	}
	docs, err := fichaDocuments(body)
	if err != nil {
		return Ficha{}, err
	}
	return Ficha{
		Status:      status,
		Documents:   docs,
		RetrievedAt: retrievedAt,
	}, nil
}

// fichaDocuments collects the document links of the ficha in document order,
// deduplicated by URL, with the first link text as the title.
func fichaDocuments(body []byte) ([]model.DocumentRef, error) {
	seen := map[string]bool{}
	var docs []model.DocumentRef
	for _, m := range fichaLinkRe.FindAllSubmatch(body, -1) {
		href := html.UnescapeString(strings.TrimSpace(string(m[1])))
		if href == "" || !isDocumentLink(href) {
			continue
		}
		url := resolveFichaLink(href)
		if seen[url] {
			continue
		}
		seen[url] = true
		title := strings.Join(strings.Fields(stripTags(string(m[2]))), " ")
		docs = append(docs, model.DocumentRef{Title: title, URL: &url})
	}
	return docs, nil
}

// stripTags removes the tags of a link text fragment («B.O.P.» sits inside
// an <acronym>) before the title is read.
func stripTags(s string) string {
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
	return html.UnescapeString(b.String())
}
