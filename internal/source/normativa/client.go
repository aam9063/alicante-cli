package normativa

// This file is the client of the normativa listing (SRC-NORMA): the front
// page, the twenty area filters and the ficha of each norma. It owns the
// polite fetch policy of P-06 (own User-Agent, one request at a time, cache
// per page, no retry of a block or a rate limit, the allowlist of
// www.alicante.es) and is the only place that reaches the source: every
// other package goes through it via internal/app (AGENTS.md §5.1).

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the source identifier of the listing in docs/ARRANQUE.md §2
// (SRC-NORMA).
const SourceID = "SRC-NORMA"

// IndexURL is the canonical URL of the front listing: the identity the
// cache, the attribution and the legal row name (S3).
const IndexURL = "https://www.alicante.es/es/normativa"

// ListTTL is the cache freshness window of the listing pages: the feature
// map promises a 24 h cache for the normativa index.
const ListTTL = 24 * time.Hour

// FichaTTL is the cache freshness window of a norma ficha: the ficha only
// changes when the area updates the norm, so the same window serves it.
const FichaTTL = 24 * time.Hour

// cacheNamespaceList is the cache namespace of the listing pages inside
// internal/httpx.
const cacheNamespaceList = "normativa-listado"

// cacheNamespaceFicha is the cache namespace of the fichas inside
// internal/httpx.
const cacheNamespaceFicha = "normativa-ficha"

// Areas are the twenty area filters of the listing (SPIKE-03 §2): the 18
// áreas temáticas of the menu plus el-ayuntamiento and la-ciudad. The union
// of their listings is the front page (154 norms); a slug outside this list
// is a query the portal does not document.
var Areas = []string{
	"asociacionismo-y-participacion",
	"comercio-consumo-sanidad",
	"cultura-y-ocio",
	"deportes",
	"educacion",
	"el-ayuntamiento",
	"empleo-y-empresa",
	"espacios-urbanos",
	"fiestas-de-la-ciudad",
	"gente-joven",
	"hacienda",
	"la-ciudad",
	"limpieza-y-gestion-de-residuos",
	"medio-ambiente",
	"nuevas-tecnologias",
	"seguridad-ciudadana",
	"servicios-sociales",
	"trafico-y-transportes",
	"turismo",
	"urbanismo-y-vivienda",
}

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Area is the slug of one area filter; the empty string asks the front
	// listing (S3).
	Area string
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Listing is the parsed outcome of one listing fetch, with the freshness
// data the response envelope needs (P-08).
type Listing struct {
	// Area is the slug of the area page the entries came from, empty for
	// the front listing.
	Area        string
	SourceURL   string
	Entries     []ListEntry
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches and parses the normativa listing. It is the only place
// that knows how to reach it: every other package goes through it via
// internal/app (AGENTS.md §5.1).
type Client struct {
	base    string
	allowed []string
	hc      *httpx.Client
	// draftsBase is the host of the iniciativas listing (SRC-PROY), the
	// second page this source serves: canonical w3.alicante.es, or the base
	// the fetch harness sets (ProjectBaseEnv).
	draftsBase string
	// sleep is the wait between two requests of the `regs sync` walk.
	// Production uses time.Sleep; the tests replace it with a recorder, so
	// the suite never waits ten real seconds.
	sleep func(time.Duration)
}

// NewClient builds a client for the portal at base ("" means the canonical
// host) with its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = "https://www.alicante.es"
	}
	base = strings.TrimRight(base, "/")
	return &Client{
		base:       base,
		allowed:    allowedHosts(base),
		draftsBase: DraftsHost,
		sleep:      time.Sleep,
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
	return &Client{base: base, allowed: allowedHosts(base), hc: hc, draftsBase: DraftsHost, sleep: time.Sleep}
}

// ListSourceURL returns the canonical URL of one listing page for the
// attribution (P-05), whatever base the fetch used.
func (c *Client) ListSourceURL(area string) string {
	if area == "" {
		return IndexURL
	}
	return IndexURL + "/" + area
}

// FichaSourceURL returns the canonical URL of one norma ficha for the
// attribution (P-05).
func (c *Client) FichaSourceURL(slug string) string {
	return IndexURL + "/" + slug
}

// FetchList performs one polite fetch of a listing page and parses it: one
// request per cache window at most (P-06). A non-2xx answer or a body that
// no longer matches the documented shape is a changed web: the fetch stops
// with source_changed, never with a shorter list.
func (c *Client) FetchList(ctx context.Context, q Query) (Listing, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespaceList,
		URL:          c.base + listPath(q.Area),
		TTL:          ListTTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return Listing{}, mapFetchError(err)
	}
	pageURL := c.ListSourceURL(q.Area)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Listing{}, changed(fmt.Sprintf("HTTP %d en el listado de normativa (%s)", res.StatusCode, pageURL))
	}
	entries, err := parseList(res.Body, res.RetrievedAt.Truncate(time.Second))
	if err != nil {
		return Listing{}, err
	}
	return Listing{
		Area:        q.Area,
		SourceURL:   pageURL,
		Entries:     entries,
		RetrievedAt: res.RetrievedAt.Truncate(time.Second),
		AgeSeconds:  res.AgeSeconds,
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}

// listPath is the path of one listing page on the portal.
func listPath(area string) string {
	if area == "" {
		return "/es/normativa"
	}
	return "/es/normativa/" + area
}

// FichaQuery carries the fetch policy flags of §5.2 for one ficha fetch.
type FichaQuery struct {
	// Slug is the slug of the norma ficha (/es/normativa/<slug>).
	Slug string
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// FetchFicha performs one polite fetch of a norma ficha and parses it (S4).
func (c *Client) FetchFicha(ctx context.Context, q FichaQuery) (Ficha, error) {
	if q.Slug == "" {
		return Ficha{}, errs.New(errs.TypeUsage, "Falta el slug de la norma cuya ficha se pide.")
	}
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespaceFicha,
		URL:          c.base + "/es/normativa/" + q.Slug,
		TTL:          FichaTTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return Ficha{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Ficha{}, fichaChanged(fmt.Sprintf("HTTP %d en la ficha de la norma %s", res.StatusCode, c.FichaSourceURL(q.Slug)))
	}
	ficha, err := parseFicha(res.Body, q.Slug)
	if err != nil {
		return Ficha{}, err
	}
	ficha.SourceURL = c.FichaSourceURL(q.Slug)
	ficha.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
	ficha.Stale = res.Stale
	ficha.FromCache = res.FromCache
	return ficha, nil
}

// allowedHosts returns the bare hostname of the given base, the entry the
// request allowlist of this source carries.
func allowedHosts(base string) []string {
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" {
		return nil
	}
	return []string{u.Hostname()}
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only, so text mode never repeats itself and never shows English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El portal bloqueó la consulta del listado de normativa.",
	httpx.ErrTypeOutsideSede:         "El listado de normativa lleva a un servidor ajeno al portal: la consulta se ha detenido antes de salir.",
	httpx.ErrTypeRateLimited:         "El portal pide esperar: el listado de normativa recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El portal no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del listado de normativa en caché.",
	httpx.ErrTypeCanceled:            "La consulta del listado de normativa se canceló.",
}

// mapFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish sentence
// the person reads and the Detail carries the technical cause for stderr, so
// text mode never prints the same raw error twice.
func mapFetchError(err error) error {
	return mapFetchErr(fetchMessages, err)
}

// mapFetchErr translates one classified HTTP failure of internal/httpx into
// the typed errors of internal/errs: the Message is the Spanish sentence the
// person reads for this surface and the Detail carries the technical cause
// for stderr, so text mode never prints the same raw error twice.
func mapFetchErr(msgs map[string]string, err error) error {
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
	message, ok := msgs[hxErr.Type]
	if !ok {
		message = msgs[httpx.ErrTypeNetwork]
	}
	e := errs.New(t, message)
	e.Detail = hxErr.Error()
	return e
}
