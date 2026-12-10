package edictos

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
)

// SourceID is the source identifier of the feed in docs/ARRANQUE.md §2.1.
const SourceID = "SRC-EDICTOS"

// FeedURL is the canonical URL of the tablon de anuncios feed: the identity
// the cache, the attribution and the legal row name (SPIKE-02).
const FeedURL = "https://sedeelectronica.alicante.es/rss/rss20/edictos.rss"

// cacheNamespace is the cache namespace of the feed inside internal/httpx.
const cacheNamespace = "edictos"

// TTL is the cache freshness window of the feed (docs/feature-map.md:
// caché 15 min, docs/ARRANQUE.md §7.2).
const TTL = 15 * time.Minute

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Channel is the feed header the response meta needs (P-05, P-08).
type Channel struct {
	Title   string
	PubDate *time.Time
}

// Feed is the parsed outcome of one fetch, with the freshness data the
// response envelope needs (P-08).
type Feed struct {
	Channel     Channel
	Notices     []model.Notice
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches and parses the edictos feed. It is the only place that
// knows how to reach the tablon: every other package goes through it via
// internal/app (AGENTS.md §5.1).
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the feed at base ("" means FeedURL) with its
// own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = FeedURL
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
		base = FeedURL
	}
	return &Client{base: base, hc: hc}
}

// SourceURL returns the canonical URL of the feed for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return FeedURL }

// Fetch performs one polite fetch of the feed and parses it: one request per
// cache window at most (P-06), the ISO-8859-1 declaration honoured, the
// expediente extracted from the title.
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
		return Feed{}, changed(fmt.Sprintf("HTTP %d en %s", res.StatusCode, FeedURL))
	}
	channel, notices, err := parseFeed(res.Body, res.RetrievedAt.Truncate(time.Second), FeedURL)
	if err != nil {
		return Feed{}, err
	}
	return Feed{
		Channel:     channel,
		Notices:     notices,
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
	httpx.ErrTypeBlocked:             "La Sede Electrónica bloqueó la consulta del tablón de edictos.",
	httpx.ErrTypeRateLimited:         "La Sede Electrónica pide esperar: el tablón de edictos recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "La Sede Electrónica no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con la Sede Electrónica ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con la Sede Electrónica ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del tablón de edictos en caché.",
	httpx.ErrTypeCanceled:            "La consulta del tablón de edictos se canceló.",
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
