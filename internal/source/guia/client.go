package guia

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

// SourceID is the source identifier of the page in docs/ARRANQUE.md §2.
const SourceID = "SRC-GUIA"

// BaseURL is the origin of the viewer and of its services: the bundle of the
// SPA carries the search base as a relative route, so both live on this host
// (DIA-03 L2).
const BaseURL = "https://guiaurbana.alicante.es"

// searchPath is the route of the address service the SPA's bundle names.
const searchPath = "/callejero/servicios/direccion/"

// ServiceURL is the canonical URL of the address service: the identity the
// cache, the attribution and the legal row name (docs/legal.md, row SRC-GUIA).
const ServiceURL = BaseURL + searchPath

// cacheNamespace is the cache namespace of the source inside internal/httpx.
const cacheNamespace = "guia"

// TTL is the cache freshness window of both reads. §7.2 does not name the
// callejero; the street catalogue is static municipal data, so the window
// takes the 7 days the table publishes for the other static data
// («calendario fiscal, inhábiles»). The reasoning lives in the package doc.
const TTL = 7 * 24 * time.Hour

// changedMessage is the one-sentence Spanish message of every
// source_changed failure, with the pre-filled issue link of §6.3.
const changedMessage = "La web del Ayuntamiento ha cambiado: el servicio de direcciones de la Guía Urbana ya no responde como antes. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=El+callejero+de+la+Guia+Urbana+ha+cambiado"

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Client fetches the address service. It is the only place that knows how to
// reach guiaurbana.alicante.es: every other package goes through it via
// internal/app (AGENTS.md §5.1).
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the service at base ("" means BaseURL) with
// its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	return &Client{base: trimBase(base), hc: httpx.New(httpx.Options{
		Version: version,
		Cache:   httpx.NewCache(nil),
	})}
}

// NewWithClient builds a client around an already built HTTP client
// (injection point for tests and composition roots).
func NewWithClient(base string, hc *httpx.Client) *Client {
	return &Client{base: trimBase(base), hc: hc}
}

// trimBase normalizes the origin: empty means BaseURL, and one trailing
// slash never turns into a double slash in the request paths.
func trimBase(base string) string {
	if base == "" {
		return BaseURL
	}
	return strings.TrimSuffix(base, "/")
}

// SourceURL returns the canonical URL of the service for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return ServiceURL }

// Fetch reads the suggestions of one text: one request per cache window at
// most (P-06). The echoed query of the response is the one the service
// publishes, which is the callejero's own uppercase form of the text.
func (c *Client) Fetch(ctx context.Context, text string, q Query) (Suggestions, error) {
	res, err := c.fetch(ctx, searchPath+"?query="+url.QueryEscape(text), q)
	if err != nil {
		return Suggestions{}, err
	}
	sugg, err := parseSuggestions(res.body)
	if err != nil {
		return Suggestions{}, err
	}
	sugg.RetrievedAt = res.retrievedAt
	sugg.AgeSeconds = res.ageSeconds
	sugg.Stale = res.stale
	sugg.FromCache = res.fromCache
	return sugg, nil
}

// FetchGeometry reads the published geometry of one street by its official
// code: one request per cache window at most (P-06). The coordinates come
// out exactly as the service publishes them, in EPSG:25830, never converted
// (DIA-03 L4).
func (c *Client) FetchGeometry(ctx context.Context, code string, q Query) (Geometry, error) {
	if !streetCode.MatchString(code) {
		return Geometry{}, errs.Newf(errs.TypeUsage, "El código de vía %q no tiene la forma que publica el callejero.", code)
	}
	res, err := c.fetch(ctx, searchPath+url.PathEscape(code)+"/geojson", q)
	if err != nil {
		return Geometry{}, err
	}
	geom, err := parseGeometry(res.body)
	if err != nil {
		return Geometry{}, err
	}
	geom.RetrievedAt = res.retrievedAt
	geom.AgeSeconds = res.ageSeconds
	geom.Stale = res.stale
	geom.FromCache = res.fromCache
	return geom, nil
}

// fetchResult is the raw read both fetches share, with the freshness data of
// internal/httpx already normalized.
type fetchResult struct {
	body        []byte
	retrievedAt time.Time
	ageSeconds  int
	stale       bool
	fromCache   bool
}

// fetch performs one polite read against the service: one request per cache
// window (P-06), the classified failures of §6.3 on the way out.
func (c *Client) fetch(ctx context.Context, pathAndQuery string, q Query) (fetchResult, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.base + pathAndQuery,
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return fetchResult{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fetchResult{}, changed("HTTP " + strconv.Itoa(res.StatusCode) + " en el servicio de direcciones " + ServiceURL)
	}
	return fetchResult{
		body:        res.Body,
		retrievedAt: res.RetrievedAt.Truncate(time.Second),
		ageSeconds:  res.AgeSeconds,
		stale:       res.Stale,
		fromCache:   res.FromCache,
	}, nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only, so text mode never shows English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El Ayuntamiento bloqueó la consulta del callejero.",
	httpx.ErrTypeRateLimited:         "El Ayuntamiento pide esperar: el callejero recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El Ayuntamiento no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del callejero en caché.",
	httpx.ErrTypeCanceled:            "La consulta del callejero se canceló.",
}

// mapFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish
// sentence the person reads and the Detail carries the technical cause for
// stderr.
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
	case httpx.ErrTypeBlocked:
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

// changed builds the source_changed failure of the service with the detail
// that says which part of the shape moved.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, changedMessage)
	e.Detail = detail
	return e
}
