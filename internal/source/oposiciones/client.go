package oposiciones

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
)

// SourceID is the source identifier of the jobs listing in
// docs/ARRANQUE.md §2.1.
const SourceID = "SRC-OPO"

// ListURL is the canonical URL of the complete listing: the identity the
// cache, the attribution and the legal row name (SPIKE-04 §2). The page
// carries every call with no pagination.
const ListURL = "https://w3.alicante.es/rrhh/oposiciones/"

// cacheNamespace is the cache namespace of the listing inside
// internal/httpx.
const cacheNamespace = "oposiciones"

// TTL is the cache freshness window of the listing (docs/ARRANQUE.md §7.2:
// oposiciones, 1 h; docs/feature-map.md).
const TTL = time.Hour

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Listing is the parsed outcome of one fetch, with the freshness data the
// response envelope needs (P-08). The calls arrive in document order: the
// source puts the newest cards first.
type Listing struct {
	Calls       []model.JobCall
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches and parses the jobs listing. It is the only place that
// knows how to reach the list: every other package goes through it via
// internal/app (AGENTS.md §5.1). The client fetches the listing and nothing
// else: the pages of the lists of admitted and excluded candidates are
// never downloaded (legal row of SRC-OPO).
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the listing at base ("" means ListURL) with
// its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = ListURL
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
		base = ListURL
	}
	return &Client{base: base, hc: hc}
}

// SourceURL returns the canonical URL of the listing for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return ListURL }

// Fetch performs one polite fetch of the listing and parses it: one request
// per cache window at most (P-06), an honest User-Agent, and no retries on
// 403 or 429 (httpx already refuses them).
func (c *Client) Fetch(ctx context.Context, q Query) (Listing, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.base,
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return Listing{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Listing{}, changed(fmt.Sprintf("HTTP %d en %s", res.StatusCode, ListURL))
	}
	calls, err := parseListing(res.Body, res.RetrievedAt.Truncate(time.Second), ListURL)
	if err != nil {
		return Listing{}, err
	}
	return Listing{
		Calls:       calls,
		RetrievedAt: res.RetrievedAt.Truncate(time.Second),
		AgeSeconds:  res.AgeSeconds,
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only, so text mode never repeats itself and never shows English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El servidor de empleo bloqueó la consulta de las convocatorias de oposición.",
	httpx.ErrTypeRateLimited:         "El servidor de empleo pide esperar: la lista de convocatorias recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El servidor de empleo no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con la lista de convocatorias de oposición ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con la lista de convocatorias de oposición ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos de las convocatorias de oposición en caché.",
	httpx.ErrTypeCanceled:            "La consulta de las convocatorias de oposición se canceló.",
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

// changed builds the typed error of a listing that no longer answers with
// the shape the source documents: the source_changed type, exit code 7.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: la lista de convocatorias de oposición ya no responde como antes.")
	e.Detail = detail
	return e
}
