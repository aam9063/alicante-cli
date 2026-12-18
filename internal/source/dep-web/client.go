package depweb

// This file is the client of the sports pages of the Concejalía (SRC-DEP-
// WEB): the polite fetch of the guide of facilities, its 27 fichas, the
// hours news and the sign-up trámite. It owns the fetch policy (own
// User-Agent via internal/httpx, one request at a time, the Crawl-delay: 10
// the portal's robots.txt publishes, cache per page, no retry of a block)
// and is the only place that reaches the source: every other package goes
// through it via internal/app (AGENTS.md §5.1).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the source identifier of the pages in docs/ARRANQUE.md §2
// (SRC-DEP-WEB).
const SourceID = "SRC-DEP-WEB"

// GuideURL is the canonical URL of the guide of sports facilities: the
// listing that links the 27 fichas (SPIKE-15 §3).
const GuideURL = "https://www.alicante.es/es/equipamientos/deportes"

// HoursNewsURL is the canonical URL of the news piece that carries the
// opening and closing hours of the pools. Its slug carries the suffix -4:
// the piece changes, the URL moves, and the fichas link whatever is
// current — the parser reads the link from the ficha, this constant is the
// identity of the fetched page (P-05).
const HoursNewsURL = "https://www.alicante.es/es/noticias/horario-bano-libre-piscinas-municipales-4"

// AccountURL is the canonical URL of the sign-up trámite: the facts of the
// handoff of `sports account` (SPIKE-15 §8).
const AccountURL = "https://www.alicante.es/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes"

// FichaTTL is the cache freshness window of one page: §7.2 promises 24 h
// for equipamientos and for portal content pages.
const FichaTTL = 24 * time.Hour

// CrawlDelay is the delay the portal's robots.txt publishes: the client
// honours it between two network hits (P-06).
const CrawlDelay = 10 * time.Second

// cacheNamespace is the cache namespace of the pages inside
// internal/httpx. One namespace serves the five shapes: the paths differ,
// and the freshness policy is the same for all of them.
const cacheNamespace = "dep-web"

// Query carries the fetch policy flags of §5.2 one page fetch honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// FichaQuery carries the fetch policy flags of one ficha fetch.
type FichaQuery struct {
	// Slug is the /es/equipamientos/<slug> identifier of the sheet.
	Slug string
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// Guide is the fetched listing: the 27 rows with their titles and the
// freshness data of the fetch.
type Guide struct {
	Entries     []GuideEntry
	SourceURL   string
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// Client fetches the sports pages. It is the only place that knows how to
// reach them: every other package goes through it via internal/app
// (AGENTS.md §5.1).
type Client struct {
	base    string
	allowed []string
	hc      *httpx.Client
	// pending marks that the previous fetch hit the network, so the next
	// one waits the crawl delay first (P-06). Tests replace the sleep with
	// WithSleep, which arms the wait; the production sleep is skipped under
	// `go test` so no PR test waits ten real seconds.
	pending bool
	sleep   func(time.Duration)
	armed   bool
}

// NewClient builds a client for the portal at base ("" means the canonical
// host) with its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = "https://www.alicante.es"
	}
	base = strings.TrimRight(base, "/")
	return NewWithClient(base, httpx.New(httpx.Options{
		Version: version,
		Cache:   httpx.NewCache(nil),
	}))
}

// NewWithClient builds a client around an already built HTTP client
// (injection point for tests and composition roots).
func NewWithClient(base string, hc *httpx.Client) *Client {
	if base == "" {
		base = "https://www.alicante.es"
	}
	base = strings.TrimRight(base, "/")
	c := &Client{base: base, hc: hc, sleep: time.Sleep}
	if u, err := url.Parse(base); err == nil && u.Hostname() != "" {
		c.allowed = []string{u.Hostname()}
		// The crawl delay protects the real host: a loopback base is the
		// fixture server of a test and is not crawled (P-06).
		if u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost" || u.Hostname() == "::1" {
			c.sleep = func(time.Duration) {}
		}
	}
	return c
}

// WithSleep replaces the wait between two network hits (injection point
// for tests): the caller's function is honoured as the Crawl-delay, so a
// test can count the waits instead of sleeping ten seconds.
func (c *Client) WithSleep(f func(time.Duration)) *Client {
	c.sleep = f
	c.armed = true
	return c
}

// FichaSourceURL returns the canonical URL of one facility sheet for the
// attribution (P-05), whatever base the fetch used.
func (c *Client) FichaSourceURL(slug string) string {
	return "https://www.alicante.es/es/equipamientos/" + slug
}

// wait honours the crawl delay before a fetch that may hit the network:
// only a previous network hit forces the wait (P-06). A test run never
// sleeps: its host is 127.0.0.1 and no PR test waits ten seconds, so the
// delay is production behaviour and the WithSleep hook is its test seam.
func (c *Client) wait() {
	if !c.pending {
		return
	}
	c.sleep(CrawlDelay)
	c.pending = false
}

// fetched is the freshness data one page fetch reports (P-08).
type fetched struct {
	SHA256      string
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// fetch performs one polite fetch of one page and hands the body to the
// shape fn: a body that stops matching the capture stops with the typed
// source_changed error of the parser (P-04).
func (c *Client) fetch(ctx context.Context, path string, q Query, what string, shape func(body []byte) error) (fetched, error) {
	c.wait()
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespace,
		URL:          c.base + path,
		TTL:          FichaTTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return fetched{}, mapFetchError(err, what)
	}
	c.pending = !res.FromCache
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fetched{}, changed("HTTP " + strconv.Itoa(res.StatusCode) + " en " + what)
	}
	if err := shape(res.Body); err != nil {
		return fetched{}, err
	}
	sum := sha256.Sum256(res.Body)
	return fetched{
		SHA256:      hex.EncodeToString(sum[:]),
		RetrievedAt: res.RetrievedAt.Truncate(time.Second),
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}

// FetchGuide performs one polite fetch of the guide listing and parses it.
func (c *Client) FetchGuide(ctx context.Context, q Query) (Guide, error) {
	guide := Guide{}
	f, err := c.fetch(ctx, guidePath(), q, "la guía de equipamientos deportivos", func(body []byte) error {
		entries, err := parseGuide(body)
		if err != nil {
			return err
		}
		guide.Entries = entries
		return nil
	})
	if err != nil {
		return Guide{}, err
	}
	guide.SourceURL = GuideURL
	guide.RetrievedAt = f.RetrievedAt
	guide.Stale = f.Stale
	guide.FromCache = f.FromCache
	return guide, nil
}

// FetchFicha performs one polite fetch of a facility sheet and parses it.
func (c *Client) FetchFicha(ctx context.Context, q FichaQuery) (Ficha, error) {
	if q.Slug == "" {
		return Ficha{}, errs.New(errs.TypeUsage, "Falta el identificador de la ficha de instalación deportiva que se pide.")
	}
	ficha := Ficha{}
	f, err := c.fetch(ctx, "/es/equipamientos/"+q.Slug, Query{Refresh: q.Refresh, Offline: q.Offline},
		"la ficha de instalación "+c.FichaSourceURL(q.Slug), func(body []byte) error {
			parsed, err := parseFicha(body, q.Slug)
			if err != nil {
				return err
			}
			ficha = parsed
			return nil
		})
	if err != nil {
		return Ficha{}, err
	}
	ficha.SHA256 = f.SHA256
	ficha.SourceURL = c.FichaSourceURL(q.Slug)
	ficha.RetrievedAt = f.RetrievedAt
	ficha.Stale = f.Stale
	ficha.FromCache = f.FromCache
	return ficha, nil
}

// FetchHoursNews performs one polite fetch of the hours news and parses it.
func (c *Client) FetchHoursNews(ctx context.Context, q Query) (HoursNews, error) {
	news := HoursNews{}
	f, err := c.fetch(ctx, hoursNewsPath(), q, "la noticia de horarios de baño libre", func(body []byte) error {
		parsed, err := parseHoursNews(body)
		if err != nil {
			return err
		}
		news = parsed
		return nil
	})
	if err != nil {
		return HoursNews{}, err
	}
	news.SourceURL = HoursNewsURL
	news.RetrievedAt = f.RetrievedAt
	news.Stale = f.Stale
	news.FromCache = f.FromCache
	return news, nil
}

// FetchAccount performs one polite fetch of the sign-up trámite and parses it.
func (c *Client) FetchAccount(ctx context.Context, q Query) (Account, error) {
	acc := Account{}
	f, err := c.fetch(ctx, accountPath(), q, "la ficha de alta como usuario registrado", func(body []byte) error {
		parsed, err := parseAccount(body)
		if err != nil {
			return err
		}
		acc = parsed
		return nil
	})
	if err != nil {
		return Account{}, err
	}
	acc.SHA256 = f.SHA256
	acc.SourceURL = AccountURL
	acc.RetrievedAt = f.RetrievedAt
	acc.Stale = f.Stale
	acc.FromCache = f.FromCache
	return acc, nil
}

// The paths of the pages, shared by the fetches and the fixture servers of
// the tests.
func guidePath() string     { return "/es/equipamientos/deportes" }
func hoursNewsPath() string { return "/es/noticias/horario-bano-libre-piscinas-municipales-4" }
func accountPath() string {
	return "/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes"
}

// fetchMessages is the one-sentence Spanish message of each classified
// fetch failure, for the person reading the terminal. The technical cause
// stays in Detail only, so text mode never repeats itself and never shows
// English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El portal bloqueó la consulta de las páginas de deportes.",
	httpx.ErrTypeOutsideSede:         "La página de deportes lleva a un servidor ajeno al portal: la consulta se ha detenido antes de salir.",
	httpx.ErrTypeRateLimited:         "El portal pide esperar: las páginas de deportes recibieron demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El portal no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene páginas de deportes en caché: ejecuta el comando con conexión para leerlas.",
	httpx.ErrTypeCanceled:            "La consulta de las páginas de deportes se canceló.",
}

// mapFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish
// sentence the person reads and the Detail carries the technical cause for
// stderr, so text mode never prints the same raw error twice.
func mapFetchError(err error, what string) error {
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
	e.Detail = what + ": " + hxErr.Error()
	return e
}
