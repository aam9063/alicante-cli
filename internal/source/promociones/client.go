package promociones

// This file is the client of the news pieces of the portal (VIV-05): the
// vigilancia `housing-promo` of internal/app reads through it the captured
// news that states the current state of each promotion of the curated list
// (list.go). It owns the fetch policy — own User-Agent via internal/httpx,
// one request per piece per cache window, no retry of a block — and it is
// the only place that parses the HTML of a piece: every other package goes
// through it via internal/app (AGENTS.md §5.1).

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

// NewsTTL is the cache window of a news piece: a published piece is stable
// content whose machine date changes only on edit, the window the static
// pages of the portal use (24 h) and the cadence the `housing-promo`
// vigilance asks for (its interval floor is one day).
const NewsTTL = 24 * time.Hour

// newsCacheNamespace is the cache namespace of the pieces inside
// internal/httpx.
const newsCacheNamespace = "promociones-noticia"

// Client fetches the news pieces of the portal. It is the only place that
// reaches www.alicante.es for them: every other package goes through it
// via internal/app (AGENTS.md §5.1).
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the portal at base ("" means BaseURL) with
// its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = BaseURL
	}
	return &Client{
		base: strings.TrimRight(base, "/"),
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
		base = BaseURL
	}
	return &Client{base: strings.TrimRight(base, "/"), hc: hc}
}

// newsURLOf maps the canonical URL of one evidence onto the URL this
// client fetches: the base of the client replaces the canonical origin,
// so the fetch harness (AGENTS.md §2, ALICANTE_BASE_URL_SRC_PROMO) points
// the source at a local fixture server without touching the curated list.
// A URL outside the canonical origin travels unchanged (the allowlist
// decides whether it may be fetched at all).
func (c *Client) newsURLOf(evidenceURL string) string {
	if c.base == BaseURL || !strings.HasPrefix(evidenceURL, BaseURL+"/") {
		return evidenceURL
	}
	return c.base + strings.TrimPrefix(evidenceURL, BaseURL)
}

// FetchNews fetches and parses one news piece by the URL of its evidence.
// A piece the portal no longer serves (HTTP 404) answers found=false: the
// source publishes nothing there, which is data and never an error. Any
// other non-2xx answer, a fetch the portal refuses and a body that lost a
// part its capture documents travel as the typed failure of the source
// (source_changed, source_unavailable...), never as a partial answer.
func (c *Client) FetchNews(ctx context.Context, evidenceURL string) (News, bool, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       newsCacheNamespace,
		URL:          c.newsURLOf(evidenceURL),
		TTL:          NewsTTL,
		AllowedHosts: c.allowedHosts(),
	})
	if err != nil {
		return News{}, false, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		if res.StatusCode == 404 {
			return News{}, false, nil
		}
		return News{}, false, changedNews("HTTP " + strconv.Itoa(res.StatusCode) + " en la noticia de las promociones " + evidenceURL)
	}
	news, err := ParseNews(res.Body)
	if err != nil {
		return News{}, false, err
	}
	return news, true, nil
}

// allowedHosts returns the bare hostname of the client's base, the entry
// the request allowlist carries: the portal host is the only host this
// source may touch, and a redirect hop outside the list is refused before
// its socket is opened.
func (c *Client) allowedHosts() []string {
	u, err := url.Parse(c.base)
	if err != nil || u.Hostname() == "" {
		return nil
	}
	return []string{u.Hostname()}
}

// fetchMessages is the one-sentence Spanish message of each classified
// fetch failure, for the person reading the terminal. The technical cause
// stays in Detail only, so text mode never repeats itself and never shows
// English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El Ayuntamiento bloqueó la consulta de una noticia de las promociones de vivienda.",
	httpx.ErrTypeRateLimited:         "El Ayuntamiento pide esperar: la web de las promociones de vivienda recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El Ayuntamiento no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene la noticia de las promociones de vivienda en caché.",
	httpx.ErrTypeCanceled:            "La consulta de la noticia de las promociones de vivienda se canceló.",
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
