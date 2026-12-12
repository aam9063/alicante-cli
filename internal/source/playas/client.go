package playas

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the source identifier of the platform in docs/ARRANQUE.md §2.1.
const SourceID = "SRC-PLAYAS"

// ServiceURL is the one request the daily state needs (SPIKE-07,
// docs/legal.md SRC-PLAYAS): an anonymous read of the GeoJSON of the coasts
// and beaches the concession holder publishes, in Spanish.
const ServiceURL = "https://idrometeo.es/services/swMapa.svc/ObtenerCostasYPlayasGeoJSon?pLoginID=18&pIdioma=es-ES"

// cacheNamespace is the cache namespace of the platform inside internal/httpx.
const cacheNamespace = "playas"

// TTL is the cache freshness window of the state (docs/feature-map.md: the
// platform republishes the state several times a day, and §7.2 leaves the
// value to the spike; one hour keeps the single-request politeness without
// serving the previous read as current).
const TTL = time.Hour

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Feed is the parsed outcome of one fetch, with the freshness data the
// response meta needs (P-08): the publication instant the source itself
// stamps in FechaRegistro, and the fetch moment with its cache state.
type Feed struct {
	Beaches     []Beach
	Publication *time.Time
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches and parses the beach state. It is the only place that knows
// how to reach the platform: every other package goes through it via
// internal/app (AGENTS.md §5.1).
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the service at base ("" means ServiceURL)
// with its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = ServiceURL
	}
	return &Client{
		base: base,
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
		base = ServiceURL
	}
	return &Client{base: base, hc: hc}
}

// SourceURL returns the canonical URL of the service for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return ServiceURL }

// Fetch performs one polite fetch of the state and parses it: one request
// per cache window at most (P-06), the double-encoded envelope unquoted, the
// coastline polygon discarded and the operator block never read (P-07).
func (c *Client) Fetch(ctx context.Context, q Query) (Feed, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.base,
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return Feed{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Feed{}, changed(fmt.Sprintf("HTTP %d en %s", res.StatusCode, ServiceURL))
	}
	retrieved := res.RetrievedAt.Truncate(time.Second)
	inner, err := decodeEnvelope(res.Body)
	if err != nil {
		return Feed{}, err
	}
	beaches, publication, err := parseFeed(inner, retrieved)
	if err != nil {
		return Feed{}, err
	}
	for i := range beaches {
		beaches[i].Source = SourceID
		beaches[i].SourceURL = ServiceURL
		beaches[i].RetrievedAt = retrieved
	}
	return Feed{
		Beaches:     beaches,
		Publication: publication,
		RetrievedAt: retrieved,
		AgeSeconds:  res.AgeSeconds,
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only, so text mode never repeats itself and never shows English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "La plataforma de playas bloqueó la consulta del estado.",
	httpx.ErrTypeRateLimited:         "La plataforma de playas pide esperar: recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "La plataforma de playas no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con la plataforma de playas ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con la plataforma de playas ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del estado de las playas en caché.",
	httpx.ErrTypeCanceled:            "La consulta del estado de las playas se canceló.",
}

// mapFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish sentence
// the person reads and the Detail carries the technical cause for stderr, so
// text mode never prints the same raw error twice.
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

// decodeEnvelope unquotes the double-encoded answer. Anything that is not a
// JSON string — a plain FeatureCollection, an HTML page of the edge, an
// error object — means the service changed shape and stops with
// source_changed instead of being guessed (P-04).
func decodeEnvelope(body []byte) ([]byte, error) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return nil, changed("la respuesta de la plataforma está vacía")
	}
	if trimmed[0] == '{' || trimmed[0] == '[' {
		return nil, changed("la respuesta ya no es el string JSON doblemente codificado que la captura documenta: llegó un objeto sin la envoltura")
	}
	var inner string
	if err := json.Unmarshal(trimmed, &inner); err != nil {
		return nil, changed("la respuesta no es el string JSON doblemente codificado que la captura documenta")
	}
	return []byte(inner), nil
}
