package grua

// This file is the client of the towing trámite sheet (SRC-GRUA): one
// polite fetch of the sheet the Ayuntamiento publishes about the
// withdrawal of an improperly parked vehicle from the municipal depot. It
// owns the fetch policy (own User-Agent via internal/httpx, one request
// per cache window, no retry of a block) and is the only place that
// reaches the source: every other package goes through it via
// internal/app (AGENTS.md §5.1).

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the source identifier of the sheet in docs/ARRANQUE.md §2
// (SRC-GRUA).
const SourceID = "SRC-GRUA"

// PageURL is the canonical URL of the trámite sheet: the identity the
// cache, the attribution and the legal row name (docs/legal.md, row
// SRC-GRUA).
const PageURL = "https://www.alicante.es/es/tramites/retirada-del-deposito-municipal-vehiculo-que-ha-sido-retirado-encontrarse-mal-estacionado"

// TTL is the cache freshness window of the sheet: §7.2 puts the trámite
// sheets at 24 h, and this sheet is static municipal content whose own
// «Última actualización» stamp changes only when the sheet is edited.
const TTL = 24 * time.Hour

// cacheNamespace is the cache namespace of the sheet inside internal/httpx.
const cacheNamespace = "grua"

// changedMessage is the one-sentence Spanish message of every
// source_changed failure, with the pre-filled issue link of §6.3.
const changedMessage = "La web del Ayuntamiento ha cambiado: la ficha de trámite de la retirada del depósito ya no responde como antes. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=La+ficha+de+tramite+de+la+grua+ha+cambiado"

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network. The
	// cache is the in-process one, so a fresh process without a first fetch
	// answers the source_unavailable envelope (exit 6).
	Offline bool
}

// Client fetches and parses the trámite sheet. It is the only place that
// knows how to reach www.alicante.es for this sheet: every other package
// goes through it via internal/app (AGENTS.md §5.1).
type Client struct {
	base    string
	allowed []string
	hc      *httpx.Client
}

// NewClient builds a client for the sheet at base ("" means PageURL) with
// its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = PageURL
	}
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
		base = PageURL
	}
	return &Client{base: base, allowed: allowedHosts(base), hc: hc}
}

// SourceURL returns the canonical URL of the sheet for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return PageURL }

// allowedHosts returns the bare hostname of the given base, the entry the
// request allowlist of this source carries: the sheet host is the only
// host this source may touch, and a redirect hop outside the list is
// refused before its socket is opened.
func allowedHosts(base string) []string {
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" {
		return nil
	}
	return []string{u.Hostname()}
}

// Fetch reads the sheet and parses it: one request per cache window at
// most (P-06). A non-2xx answer or a body that no longer matches the
// captured shape is a changed web: the fetch stops with source_changed,
// never with a partial answer.
func (c *Client) Fetch(ctx context.Context, q Query) (Sheet, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespace,
		URL:          c.base,
		TTL:          TTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return Sheet{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Sheet{}, changed("HTTP " + strconv.Itoa(res.StatusCode) + " en la ficha de trámite de la retirada " + PageURL)
	}
	retrievedAt := res.RetrievedAt.Truncate(time.Second)
	sheet, err := parseSheet(res.Body, retrievedAt)
	if err != nil {
		return Sheet{}, err
	}
	sheet.RetrievedAt = retrievedAt
	sheet.AgeSeconds = res.AgeSeconds
	sheet.Stale = res.Stale
	sheet.FromCache = res.FromCache
	return sheet, nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only, so text mode never repeats itself and never shows English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El Ayuntamiento bloqueó la consulta de la ficha de trámite de la retirada.",
	httpx.ErrTypeRateLimited:         "El Ayuntamiento pide esperar: la ficha de trámite de la retirada recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El Ayuntamiento no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos de la ficha de la retirada en caché.",
	httpx.ErrTypeCanceled:            "La consulta de la ficha de trámite de la retirada se canceló.",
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
