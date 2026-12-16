package depweb

// The price ordinance and the use regulation of the municipal sports
// facilities (DEP-04): `sports prices` cites the ordinance article by
// article (its bonifications and tariff blocks, verbatim) and `sports
// refund` cites the cancellation, low and refund rules of both documents,
// verbatim, with the trámite of the refund as a handoff. The text is read
// with internal/pdftext and collapsed to its flow (the Go reader of a
// machine without pdftotext lays one token per line); a document whose
// text does not carry the shape of the capture is reported as degraded
// with its link, never served half-read (P-04, SPIKE-03 §5).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// The identity of the two norms (P-05).
const (
	OrdenanzaPDFURL   = "https://www.alicante.es/sites/default/files/documentos/normativa-municipal/precio-publico-utilizacion-instalaciones-deportivas-municipales/ppinstadep.pdf"
	OrdenanzaPageURL  = "https://www.alicante.es/es/normativa/precio-publico-utilizacion-instalaciones-deportivas-municipales"
	ReglamentoPDFURL  = "https://www.alicante.es/sites/default/files/documentos/202201/reglamento-instal-deport-municip.pdf"
	ReglamentoPageURL = "https://www.alicante.es/es/normativa/reglamento-uso-instalaciones-deportivas-municipales-del-ayuntamiento-alicante"
	// RefundTramiteURL is the refund trámite the Concejalía publishes: the
	// handoff of `sports refund` (the person files it, never this program).
	RefundTramiteURL = "https://www.alicante.es/es/tramites/solicitud-devolucion-precios-publicos-baja-cursillos-o-actividades-concejalia-deportes"
)

// errNormaLayout is the sentinel of a norm whose extracted text does not
// have the shape the parser reads: the caller degrades with the link.
var errNormaLayout = errors.New("maqueta de la norma distinta de la captura")

// NormaIdentity is the identity of one norm: its title, its approval and
// publication references and the links it was read from.
type NormaIdentity struct {
	Title     string
	Approved  string
	Published string // BOP reference as the document writes it
	PageURL   string
	PDFURL    string
	UpdatedAt string
	SHA256    string
}

// NormaBonification is one bonification of the ordinance, verbatim: its
// sentence, the percentage it names (nil when the sentence names none) and
// whether it is reserved to residents (the sentence names empadronamiento).
type NormaBonification struct {
	Text         string
	Percent      *int
	RequiresTown bool
}

// NormaTariffBlock is one block of the tariff table of the ordinance: the
// heading it publishes (its roman numeral and title) and its text, verbatim.
type NormaTariffBlock struct {
	Heading string
	Text    string
}

// PricesNorm is the parsed price ordinance: the identity, the bonifications
// and the tariff blocks.
type PricesNorm struct {
	Identity      NormaIdentity
	Bonifications []NormaBonification
	Tariff        []NormaTariffBlock
	Degraded      bool
	RetrievedAt   time.Time
	Stale         bool
	FromCache     bool
}

// RefundRule is one rule of the refund / cancellation / low regime, verbatim,
// with the document and the article it comes from.
type RefundRule struct {
	Document string // ordenanza or reglamento
	Article  string
	Text     string
	URL      string
}

// RefundNorm is the parsed refund regime: the identity of both norms and
// the rules that talk about devolución, anulación or baja.
type RefundNorm struct {
	Ordenanza   NormaIdentity
	Reglamento  NormaIdentity
	Rules       []RefundRule
	Degraded    []string
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// The marks the parsers anchor on (all from the capture of 2026-12-15).
var (
	ordenanzaHead  = regexp.MustCompile(`ORDENANZA REGULADORA DEL PRECIO PÚBLICO POR UTILIZACIÓN DE INSTALACIONES DEPORTIVAS MUNICIPALES`)
	reglamentoHead = regexp.MustCompile(`REGLAMENTO DE USO DE LAS INSTALACIONES DEPORTIVAS MUNICIPALES`)
	bopRef         = regexp.MustCompile(`BOP:?\s*n[º°o]\.?\s*(\d+),?\s*de\s*(\d{1,2}\s+de\s+[a-záéíóú]+\s+de\s+\d{4})`)
	plenoDate      = regexp.MustCompile(`(?i)Pleno\s+de\s+(\d{1,2}\s+de\s+[a-záéíóú]+\s+de\s+\d{4})`)
	percentMark    = regexp.MustCompile(`(?i)(\d{1,3})\s*(?:por\s*100|%)`)
	bonifStart     = regexp.MustCompile(`A\.1\.1\.`)
	bonifEnd       = regexp.MustCompile(`A\.1\.2\.|B\)\s*Cuadro de Tarifas`)
	tariffStart    = regexp.MustCompile(`B\)\s*Cuadro de Tarifas`)
	tariffEnd      = regexp.MustCompile(`ARTÍCULO 6º`)
	romanBlock     = regexp.MustCompile(`\b([IVX]{1,4})\.-\s`)
	articleHead    = regexp.MustCompile(`(?i)(?:ARTÍCULO|Artículo)\s+(\d+)[º°.]?`)
	sentenceEnd    = regexp.MustCompile(`\.\s`)
	refundTopic    = regexp.MustCompile(`(?i)devoluci|anulaci|\bbaja\b|reintegro`)
)

// normaIdentity reads the identity of one norm out of its text flow.
func normaIdentity(flow, pageURL, pdfURL, updated string) NormaIdentity {
	id := NormaIdentity{PageURL: pageURL, PDFURL: pdfURL, UpdatedAt: updated}
	if m := ordenanzaHead.FindString(flow); m != "" {
		id.Title = m
	} else if m := reglamentoHead.FindString(flow); m != "" {
		id.Title = m
	}
	if m := bopRef.FindStringSubmatch(flow); m != nil {
		id.Published = "BOP nº " + m[1] + ", de " + strings.TrimSpace(m[2])
	}
	if m := plenoDate.FindStringSubmatch(flow); m != nil {
		id.Approved = collapse([]byte(m[1]))
	}
	return id
}

// splitSentences splits a text flow into its sentences: the period that
// closes one, trimmed, without empty pieces.
func splitSentences(flow string) []string {
	parts := sentenceEnd.Split(flow, -1)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if !strings.HasSuffix(p, ".") && !strings.HasSuffix(p, ":") {
			p += "."
		}
		out = append(out, p)
	}
	return out
}

// parsePricesNorm reads the price ordinance: the identity, the A.1
// bonifications (each sentence with the percentage it names and whether it
// requires empadronamiento in Alicante) and the tariff blocks of the B
// table, verbatim.
func parsePricesNorm(text, updated string) (PricesNorm, error) {
	flow := collapsePDF(text)
	if !ordenanzaHead.MatchString(flow) {
		return PricesNorm{}, errNormaLayout
	}
	norm := PricesNorm{}
	norm.Identity = normaIdentity(flow, OrdenanzaPageURL, OrdenanzaPDFURL, updated)
	// Bonifications: the A.1.1 block, sentence by sentence.
	if loc := bonifStart.FindStringIndex(flow); loc != nil {
		rest := flow[loc[1]:]
		if end := bonifEnd.FindStringIndex(rest); end != nil {
			rest = rest[:end[0]]
		}
		for _, s := range splitSentences(rest) {
			// The tail pieces of the block (the "a)" and "b)" of the illness
			// case, or the reminders) only come when they name a percentage
			// or empadronamiento.
			pct := percentMark.FindStringSubmatch(s)
			town := strings.Contains(strings.ToLower(s), "empadronad")
			if pct == nil && !town {
				continue
			}
			b := NormaBonification{Text: s, RequiresTown: town}
			if pct != nil {
				if n, err := strconv.Atoi(pct[1]); err == nil {
					b.Percent = &n
				}
			}
			norm.Bonifications = append(norm.Bonifications, b)
		}
	}
	if len(norm.Bonifications) == 0 {
		return PricesNorm{}, errNormaLayout
	}
	// Tariff: the B) table, one block per roman numeral heading.
	if loc := tariffStart.FindStringIndex(flow); loc != nil {
		rest := flow[loc[1]:]
		if end := tariffEnd.FindStringIndex(rest); end != nil {
			rest = rest[:end[0]]
		}
		locs := romanBlock.FindAllStringSubmatchIndex(rest, -1)
		for i, l := range locs {
			heading := strings.TrimSpace(rest[l[0]:l[1]]) + " "
			next := len(rest)
			if i+1 < len(locs) {
				next = locs[i+1][0]
			}
			body := strings.TrimSpace(rest[l[1]:next])
			norm.Tariff = append(norm.Tariff, NormaTariffBlock{
				Heading: strings.TrimSpace(heading),
				Text:    body,
			})
		}
	}
	if len(norm.Tariff) == 0 {
		return PricesNorm{}, errNormaLayout
	}
	return norm, nil
}

// parseRefundNorm reads the refund regime: the rules of the two norms that
// talk about devolución, anulación or baja, each with the article it sits
// in, verbatim.
func parseRefundNorm(ordenanzaText, reglamentoText, ordenanzaUpdated, reglamentoUpdated string) (RefundNorm, error) {
	out := RefundNorm{}
	collect := func(document, text, pageURL, pdfURL, updated string) (NormaIdentity, []RefundRule, bool) {
		flow := collapsePDF(text)
		ok := ordenanzaHead.MatchString(flow) || reglamentoHead.MatchString(flow)
		if !ok {
			return NormaIdentity{}, nil, false
		}
		id := normaIdentity(flow, pageURL, pdfURL, updated)
		var rules []RefundRule
		// Split the flow at the article headings and keep the sentences of
		// each article that name a refund, a cancellation or a low.
		locs := articleHead.FindAllStringSubmatchIndex(flow, -1)
		for i, l := range locs {
			article := flow[l[2]:l[3]]
			next := len(flow)
			if i+1 < len(locs) {
				next = locs[i+1][0]
			}
			body := flow[l[1]:next]
			for _, s := range splitSentences(body) {
				if !refundTopic.MatchString(s) {
					continue
				}
				rules = append(rules, RefundRule{
					Document: document, Article: article, Text: s, URL: pdfURL,
				})
			}
		}
		return id, rules, true
	}
	oID, oRules, oOK := collect("ordenanza", ordenanzaText, OrdenanzaPageURL, OrdenanzaPDFURL, ordenanzaUpdated)
	rID, rRules, rOK := collect("reglamento", reglamentoText, ReglamentoPageURL, ReglamentoPDFURL, reglamentoUpdated)
	out.Ordenanza, out.Reglamento = oID, rID
	if !oOK && !rOK {
		return RefundNorm{}, errNormaLayout
	}
	if !oOK {
		out.Degraded = append(out.Degraded, OrdenanzaPDFURL)
	}
	if !rOK {
		out.Degraded = append(out.Degraded, ReglamentoPDFURL)
	}
	// The regulation first: the reservation and low regime lives there.
	out.Rules = append(out.Rules, rRules...)
	out.Rules = append(out.Rules, oRules...)
	if len(out.Rules) == 0 {
		return RefundNorm{}, errNormaLayout
	}
	return out, nil
}

// normaDocFetch fetches one norm PDF and returns its extracted text and
// the page's updated day (read from the HTML page when given).
func (c *Client) normaFetchPDF(ctx context.Context, q Query, url, what string) (text string, sha string, retrieved time.Time, stale, fromCache bool, err error) {
	c.wait()
	res, ferr := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespace,
		URL:          c.fileURL(url),
		TTL:          FichaTTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if ferr != nil {
		return "", "", time.Time{}, false, false, mapFetchError(ferr, what)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", "", time.Time{}, false, false, changed(fmt.Sprintf("HTTP %d en %s", res.StatusCode, what))
	}
	ex, eerr := pdftext.Extract(bytes.NewReader(res.Body), int64(len(res.Body)))
	if eerr != nil {
		return "", "", time.Time{}, false, false, changed(fmt.Sprintf("%s ya no se puede leer como un PDF de texto: %v", what, eerr))
	}
	if ex.Quality == pdftext.QualityNone {
		return "", "", time.Time{}, false, false, changed("la norma no lleva capa de texto: el PDF ya no se puede leer")
	}
	sum := sha256Hex(res.Body)
	return ex.Text, sum, res.RetrievedAt.Truncate(time.Second), res.Stale, res.FromCache, nil
}

// FetchPricesNorm performs the polite fetch of the ordinance PDF and parses
// it.
func (c *Client) FetchPricesNorm(ctx context.Context, q Query) (PricesNorm, error) {
	text, sum, retrieved, stale, fromCache, err := c.normaFetchPDF(ctx, q, OrdenanzaPDFURL, "el PDF de la ordenanza del precio público de instalaciones deportivas")
	if err != nil {
		return PricesNorm{}, err
	}
	norm, perr := parsePricesNorm(text, "")
	if errors.Is(perr, errNormaLayout) {
		// The engine cannot read the layout: the answer degrades with the
		// link, and the identity still comes from what the text gave.
		norm = PricesNorm{Degraded: true}
		norm.Identity = NormaIdentity{PageURL: OrdenanzaPageURL, PDFURL: OrdenanzaPDFURL, SHA256: sum}
		flow := collapsePDF(text)
		norm.Identity = normaIdentity(flow, OrdenanzaPageURL, OrdenanzaPDFURL, "")
		norm.Identity.SHA256 = sum
	} else if perr != nil {
		return PricesNorm{}, perr
	}
	norm.Identity.SHA256 = sum
	norm.RetrievedAt, norm.Stale, norm.FromCache = retrieved, stale, fromCache
	return norm, nil
}

// FetchRefundNorm performs the polite fetch of both norms and parses the
// refund rules.
func (c *Client) FetchRefundNorm(ctx context.Context, q Query) (RefundNorm, error) {
	oText, oSum, oRetrieved, oStale, oCache, err := c.normaFetchPDF(ctx, q, OrdenanzaPDFURL, "el PDF de la ordenanza del precio público de instalaciones deportivas")
	if err != nil {
		return RefundNorm{}, err
	}
	rText, rSum, rRetrieved, rStale, rCache, err := c.normaFetchPDF(ctx, q, ReglamentoPDFURL, "el PDF del reglamento de uso de las instalaciones deportivas municipales")
	if err != nil {
		return RefundNorm{}, err
	}
	norm, perr := parseRefundNorm(oText, rText, "", "")
	if errors.Is(perr, errNormaLayout) {
		return RefundNorm{Degraded: []string{OrdenanzaPDFURL, ReglamentoPDFURL}, RetrievedAt: oRetrieved, Stale: oStale || rStale, FromCache: oCache && rCache}, nil
	} else if perr != nil {
		return RefundNorm{}, perr
	}
	norm.Ordenanza.SHA256 = oSum
	norm.Reglamento.SHA256 = rSum
	norm.RetrievedAt = oRetrieved
	if rRetrieved.Before(oRetrieved) {
		norm.RetrievedAt = rRetrieved
	}
	norm.Stale = oStale || rStale
	norm.FromCache = oCache && rCache
	return norm, nil
}

// sha256Hex is the identity of the file the answer cites (P-05).
func sha256Hex(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}
