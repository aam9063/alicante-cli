package pmva

// This file is the client of the documents of SRC-PMVA: one polite fetch
// per document (the programmes page, the census trámite sheet, the bases
// PDF, the news of the Bono call and the bases PDF of the Bono call), each
// with its own cache namespace. It owns the fetch policy
// (own User-Agent via internal/httpx, one request per cache window, no
// retry of a block) and is the only place that reaches the source: every
// other package goes through it via internal/app (AGENTS.md §5.1).

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the source identifier of the documents in docs/ARRANQUE.md
// §2 (SRC-PMVA).
const SourceID = "SRC-PMVA"

// ProgrammesURL is the canonical URL of the page of the municipal rental
// programmes (SPIKE-14): the identity the attribution and the legal row
// name.
const ProgrammesURL = "https://www.alicante.es/es/contenidos/alquiler-viviendas-sociales"

// CensusPath is the path of the trámite sheet of the censo inscription
// (SPIKE-14), under the canonical host.
const CensusPath = "/es/tramites/inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal"

// CensusURL is the canonical URL of the census trámite sheet.
const CensusURL = "https://www.alicante.es" + CensusPath

// BasesPath is the path of the bases generales PDF (SPIKE-14), under the
// canonical host.
const BasesPath = "/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf"

// BasesURL is the canonical URL of the bases generales PDF.
const BasesURL = "https://www.alicante.es" + BasesPath

// TTL is the cache freshness window of the documents of the source: §7.2
// puts the trámite sheets, the static municipal content and the news pages
// at 24 h, and the bases are the approved PDFs the Junta approves.
const TTL = 24 * time.Hour

// Cache namespaces of the five documents inside internal/httpx.
const (
	programmesCache = "pmva-programas"
	censusCache     = "pmva-censo"
	basesCache      = "pmva-bases"
	bonoNewsCache   = "pmva-bono-noticia"
	bonoBasesCache  = "pmva-bono-bases"
)

// changedMessage is the one-sentence Spanish message of every
// source_changed failure of the source, with the pre-filled issue link of
// §6.3.
const changedMessage = "La web del Ayuntamiento ha cambiado: los documentos de vivienda del Patronato ya no responden como antes. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=Los+documentos+de+vivienda+han+cambiado"

// Query carries the fetch policy flags of §5.2 one fetch honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network. The
	// cache is the in-process one, so a fresh process without a first
	// fetch answers the source_unavailable envelope (exit 6).
	Offline bool
}

// Client fetches and parses the three documents. It is the only place
// that knows how to reach them: every other package goes through it via
// internal/app (AGENTS.md §5.1).
type Client struct {
	base    string
	allowed []string
	hc      *httpx.Client
}

// NewClient builds a client for the portal at base ("" means the
// canonical host) with its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = "https://www.alicante.es"
	}
	base = strings.TrimRight(base, "/")
	return &Client{
		base:    base,
		allowed: allowedHosts(base),
		hc: httpx.New(httpx.Options{
			Version: version,
			Cache:   httpx.NewCache(nil),
		}),
	}
}

// NewWithClient builds a client around an already built HTTP client
// (injection point for tests and composition roots).
func NewWithClient(base string, hc *httpx.Client) *Client {
	if base == "" {
		base = "https://www.alicante.es"
	}
	base = strings.TrimRight(base, "/")
	return &Client{base: base, allowed: allowedHosts(base), hc: hc}
}

// allowedHosts returns the bare hostname of the given base, the entry the
// request allowlist of this source carries: the documents host is the
// only host this source may touch.
func allowedHosts(base string) []string {
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" {
		return nil
	}
	return []string{u.Hostname()}
}

// fetch is the polite fetch of one document of the source.
func (c *Client) fetch(ctx context.Context, namespace, path string, q Query) ([]byte, time.Time, bool, bool, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       namespace,
		URL:          c.base + path,
		TTL:          TTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return nil, time.Time{}, false, false, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, time.Time{}, false, false, changed("HTTP " + strconv.Itoa(res.StatusCode) + " en " + c.base + path)
	}
	return res.Body, res.RetrievedAt.Truncate(time.Second), res.Stale, res.FromCache, nil
}

// FetchProgrammes reads the page of the municipal rental programmes and
// parses it: one request per cache window at most (P-06). A non-2xx
// answer or a body that no longer matches the captured shape is a changed
// web: the fetch stops with source_changed, never with a shorter answer.
func (c *Client) FetchProgrammes(ctx context.Context, q Query) (ProgrammesPage, error) {
	body, retrievedAt, stale, fromCache, err := c.fetch(ctx, programmesCache, "/es/contenidos/alquiler-viviendas-sociales", q)
	if err != nil {
		return ProgrammesPage{}, err
	}
	page, err := parseProgrammes(body)
	if err != nil {
		return ProgrammesPage{}, err
	}
	page.RetrievedAt = retrievedAt
	page.Stale = stale
	page.FromCache = fromCache
	return page, nil
}

// FetchCensus reads the trámite sheet of the censo inscription and parses
// it, with the same policy and the same changed-web guard.
func (c *Client) FetchCensus(ctx context.Context, q Query) (CensusSheet, error) {
	body, retrievedAt, stale, fromCache, err := c.fetch(ctx, censusCache, CensusPath, q)
	if err != nil {
		return CensusSheet{}, err
	}
	sheet, err := parseCensus(body)
	if err != nil {
		return CensusSheet{}, err
	}
	sheet.RetrievedAt = retrievedAt
	sheet.Stale = stale
	sheet.FromCache = fromCache
	return sheet, nil
}

// FetchBases reads the bases generales PDF and parses its clauses through
// internal/pdftext (the Go engine answers when pdftotext is absent), with
// the same policy and the same changed-web guard.
func (c *Client) FetchBases(ctx context.Context, q Query) (Bases, error) {
	body, retrievedAt, stale, fromCache, err := c.fetch(ctx, basesCache, BasesPath, q)
	if err != nil {
		return Bases{}, err
	}
	bases, err := parseBases(body)
	if err != nil {
		return Bases{}, err
	}
	bases.RetrievedAt = retrievedAt
	bases.Stale = stale
	bases.FromCache = fromCache
	return bases, nil
}

// FetchBonoNews reads the news of the municipal Bono Alquiler Joven call
// and parses it (VIV-04), with the same policy and the same changed-web
// guard: a news that lost a part its capture documents is source_changed,
// never a shorter answer.
func (c *Client) FetchBonoNews(ctx context.Context, q Query) (BonoNews, error) {
	body, retrievedAt, stale, fromCache, err := c.fetch(ctx, bonoNewsCache, "/es/noticias/bases-ayudas-destinadas-al-alquiler-vivienda", q)
	if err != nil {
		return BonoNews{}, err
	}
	news, err := parseBonoNews(body)
	if err != nil {
		return BonoNews{}, err
	}
	news.RetrievedAt = retrievedAt
	news.Stale = stale
	news.FromCache = fromCache
	return news, nil
}

// FetchBonoBases reads the bases PDF of the Bono call and parses its
// numbered points through internal/pdftext, with the same policy. When the
// available engine cannot decode its text on this machine the typed
// sentinel ErrBonoBasesUnreadableHere answers, and the use-case layer
// composes the answer around what the news publishes (L5).
func (c *Client) FetchBonoBases(ctx context.Context, q Query) (BonoBases, error) {
	body, retrievedAt, stale, fromCache, err := c.fetch(ctx, bonoBasesCache, BonoBasesPath, q)
	if err != nil {
		return BonoBases{}, err
	}
	bases, err := parseBonoBases(body)
	if err != nil {
		return BonoBases{}, err
	}
	bases.RetrievedAt = retrievedAt
	bases.Stale = stale
	bases.FromCache = fromCache
	return bases, nil
}

// fetchMessages is the one-sentence Spanish message of each classified
// fetch failure, for the person reading the terminal. The technical cause
// stays in Detail only, so text mode never repeats itself and never shows
// English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El Ayuntamiento bloqueó la consulta de los documentos de vivienda del Patronato.",
	httpx.ErrTypeOutsideSede:         "El documento de vivienda lleva a un servidor ajeno al portal: la consulta se ha detenido antes de salir.",
	httpx.ErrTypeRateLimited:         "El Ayuntamiento pide esperar: los documentos de vivienda recibieron demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El Ayuntamiento no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene documentos de vivienda en caché.",
	httpx.ErrTypeCanceled:            "La consulta de los documentos de vivienda se canceló.",
}

// mapFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish
// sentence the person reads and the Detail carries the technical cause
// for stderr, so text mode never prints the same raw error twice.
func mapFetchError(err error) error {
	var hxErr *httpx.Error
	if !errors.As(err, &hxErr) {
		var e *errs.Error
		if errors.As(err, &e) {
			return e
		}
		internal := errs.New(errs.TypeInternal, "")
		internal.Detail = err.Error()
		return internal
	}
	var t errs.Type
	switch hxErr.Type {
	case httpx.ErrTypeBlocked, httpx.ErrTypeOutsideSede:
		t = errs.TypeBlocked
	case httpx.ErrTypeRateLimited:
		t = errs.TypeRateLimited
	case httpx.ErrTypeUpstreamUnavailable:
		t = errs.TypeUpstreamUnavailable
	case httpx.ErrTypeNetwork, httpx.ErrTypeTestRefused:
		t = errs.TypeNetwork
	case httpx.ErrTypeSourceUnavailable:
		t = errs.TypeSourceUnavailable
	case httpx.ErrTypeCanceled:
		t = errs.TypeCancelled
	default:
		t = errs.TypeNetwork
	}
	message, ok := fetchMessages[hxErr.Type]
	if !ok {
		message = fetchMessages[httpx.ErrTypeNetwork]
	}
	e := errs.New(t, message)
	e.Detail = hxErr.Error()
	return e
}
