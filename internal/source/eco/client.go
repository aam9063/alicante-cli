package eco

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the source identifier of the page in docs/ARRANQUE.md §2.1.
const SourceID = "SRC-ECO"

// PageURL is the canonical URL of the page: the identity the cache, the
// attribution and the legal row name (docs/legal.md, row SRC-ECO).
const PageURL = "https://www.alicante.es/es/contenidos/ecoparque-y-ecopuntos"

// cacheNamespace is the cache namespace of the source inside internal/httpx.
const cacheNamespace = "eco"

// TTL is the cache freshness window of the page (docs/feature-map.md: caché
// 24 h; the page is static municipal content whose own «Última
// actualización» stamp changes only when the page is edited).
const TTL = 24 * time.Hour

// changedMessage is the one-sentence Spanish message of every
// source_changed failure, with the pre-filled issue link of §6.3.
const changedMessage = "La web del Ayuntamiento ha cambiado: la página «Ecoparque y ecopuntos» ya no responde como antes. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=La+web+de+ecoparque+y+ecopuntos+ha+cambiado"

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network. The
	// cache is the in-process one, so a fresh process without a first fetch
	// answers the source_unavailable envelope (exit 6).
	Offline bool
}

// Client fetches and parses the ecoparque page. It is the only place that
// knows how to reach www.alicante.es: every other package goes through it
// via internal/app (AGENTS.md §5.1).
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the page at base ("" means PageURL) with
// its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = PageURL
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
		base = PageURL
	}
	return &Client{base: base, hc: hc}
}

// SourceURL returns the canonical URL of the page for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return PageURL }

// Fetch reads the page and parses it: one request per cache window at most
// (P-06).
func (c *Client) Fetch(ctx context.Context, q Query) (Page, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.base,
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return Page{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Page{}, changed("HTTP " + strconv.Itoa(res.StatusCode) + " en la página del ecoparque " + PageURL)
	}
	retrievedAt := res.RetrievedAt.Truncate(time.Second)
	page, err := parsePage(res.Body, retrievedAt)
	if err != nil {
		return Page{}, err
	}
	page.RetrievedAt = retrievedAt
	page.AgeSeconds = res.AgeSeconds
	page.Stale = res.Stale
	page.FromCache = res.FromCache
	return page, nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only, so text mode never repeats itself and never shows English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El Ayuntamiento bloqueó la consulta de la página del ecoparque.",
	httpx.ErrTypeRateLimited:         "El Ayuntamiento pide esperar: la página del ecoparque recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El Ayuntamiento no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del ecoparque en caché.",
	httpx.ErrTypeCanceled:            "La consulta de la página del ecoparque se canceló.",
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
