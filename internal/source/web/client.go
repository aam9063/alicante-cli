package web

// This file is the client of the two portal pages (SRC-NEWS, SPIKE-02 §7):
// the news listing and the agenda. It owns the polite fetch policy of P-06
// (own User-Agent, one request at a time, cache per page, no retry of a
// block or a rate limit) and the only traversal the listing allows: the feed
// carries the featured news alone, so a longer reading is a bounded walk of
// the paginated view, one page per request.

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
)

// The canonical URLs of the two pages (SPIKE-02 §7): the identity the cache,
// the attribution and the legal row name.
const (
	NewsURL   = "https://www.alicante.es/es/noticias"
	AgendaURL = "https://www.alicante.es/es/agenda"
)

// The cache freshness windows: the portal publishes news through the day and
// keeps the agenda stable for weeks, so each page carries the window its own
// rhythm asks for (P-06, P-08).
const (
	NewsTTL   = 15 * time.Minute
	AgendaTTL = 6 * time.Hour
)

// PageDelay is the wait between two pages of the news walk: the portal's
// robots.txt states `Crawl-delay: 10` and the signed legal row of SRC-NEWS
// names it, so a paginated reading waits like the site asks (P-06).
const PageDelay = 10 * time.Second

// MaxPages is the documented top of the news walk (T5): the listing
// announces 118 pages and the feed carries only the featured news, so
// «todas las noticias» is a bounded traversal. Ten pages is 300+ rows in the
// order the portal publishes them, enough for every reading of the command,
// and the meta says how many pages were read and where the rest is (P-06:
// one page per request, never a crawl).
const MaxPages = 10

// The cache namespaces of the two pages inside internal/httpx.
const (
	newsCacheNamespace   = "web-noticias"
	agendaCacheNamespace = "web-agenda"
)

// Query carries the fetch policy flags of §5.2 the client honours plus the
// bounded depth of the news walk.
type Query struct {
	// Pages is how many listing pages the news walk reads, 1 by default and
	// never more than MaxPages.
	Pages int
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// NewsFeed is the parsed outcome of one news reading: the items of the pages
// walked, how many pages were read, how many the pager announces, and the
// freshness data the response envelope needs (P-08).
type NewsFeed struct {
	Items       []model.NewsItem
	PagesRead   int
	PagesTotal  int
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
	// Truncated says the walk stopped before the depth it asked for because
	// a page could not be read: what came before is kept and the meta says
	// so instead of pretending the listing ended there.
	Truncated bool
}

// AgendaFeed is the parsed outcome of one agenda reading: the events of the
// page, which blocks it carried, and the freshness data (P-08).
type AgendaFeed struct {
	Events      []model.Event
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches and parses the two pages. It is the only place that knows
// how to reach them: every other package goes through it via internal/app
// (AGENTS.md §5.1).
type Client struct {
	base    string
	allowed []string
	hc      *httpx.Client
	// sleep is the wait between two pages of the news walk. Production uses
	// time.Sleep; the tests replace it with a recorder, so the suite never
	// waits ten real seconds.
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
		base:    base,
		allowed: allowedHosts(base),
		sleep:   time.Sleep,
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
	return &Client{base: base, allowed: allowedHosts(base), hc: hc, sleep: time.Sleep}
}

// NewsSourceURL returns the canonical URL of the news listing for the
// attribution (P-05), whatever base the fetch used.
func (c *Client) NewsSourceURL() string { return NewsURL }

// AgendaSourceURL returns the canonical URL of the agenda for the
// attribution (P-05).
func (c *Client) AgendaSourceURL() string { return AgendaURL }

// allowedHosts returns the bare hostname of the given base, the entry the
// request allowlist of this source carries.
func allowedHosts(bases ...string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(bases))
	for _, base := range bases {
		u, err := url.Parse(base)
		if err != nil || u.Hostname() == "" {
			continue
		}
		host := u.Hostname()
		if !seen[host] {
			seen[host] = true
			out = append(out, host)
		}
	}
	return out
}

// FetchNews reads the news listing: one page at a time (P-06), up to the
// requested depth, never past MaxPages. The freshness data is the one of the
// first page, which is where the walk starts and what the cache stamps.
func (c *Client) FetchNews(ctx context.Context, q Query) (NewsFeed, error) {
	pages := q.Pages
	if pages <= 0 {
		pages = 1
	}
	if pages > MaxPages {
		pages = MaxPages
	}
	feed := NewsFeed{}
	for page := 0; page < pages; page++ {
		res, err := c.hc.Fetch(ctx, httpx.Request{
			Source:       newsCacheNamespace,
			URL:          c.newsPageURL(page),
			TTL:          NewsTTL,
			Refresh:      q.Refresh,
			Offline:      q.Offline,
			AllowedHosts: c.allowed,
		})
		if err != nil {
			if page == 0 {
				return NewsFeed{}, mapFetchError(err, newsFetchMessages)
			}
			// A page after the first that cannot be read ends the walk with
			// what is already in hand instead of discarding it, and marks
			// the feed so the meta tells the truth about the depth.
			feed.Truncated = true
			break
		}
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			if page == 0 {
				return NewsFeed{}, changed(fmt.Sprintf("HTTP %d en la lista de noticias (%s)", res.StatusCode, NewsURL))
			}
			feed.Truncated = true
			break
		}
		items, total, err := parseNewsPage(res.Body, res.RetrievedAt.Truncate(time.Second), NewsURL)
		if err != nil {
			if page == 0 {
				return NewsFeed{}, err
			}
			feed.Truncated = true
			break
		}
		feed.Items = append(feed.Items, items...)
		feed.PagesRead = page + 1
		if total > feed.PagesTotal {
			feed.PagesTotal = total
		}
		if page == 0 {
			feed.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
			feed.AgeSeconds = res.AgeSeconds
			feed.Stale = res.Stale
			feed.FromCache = res.FromCache
		}
		if total > 0 && page+1 >= total {
			break
		}
		// The next page waits the crawl delay the site asks for, so the walk
		// never becomes a burst of requests.
		if page+1 < pages {
			c.sleep(PageDelay)
		}
	}
	return feed, nil
}

// FetchAgenda reads the agenda page: one request, the three blocks it
// carries.
func (c *Client) FetchAgenda(ctx context.Context, q Query) (AgendaFeed, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       agendaCacheNamespace,
		URL:          c.base + "/es/agenda",
		TTL:          AgendaTTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return AgendaFeed{}, mapFetchError(err, agendaFetchMessages)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return AgendaFeed{}, changed(fmt.Sprintf("HTTP %d en la agenda (%s)", res.StatusCode, AgendaURL))
	}
	events, err := parseAgenda(res.Body, res.RetrievedAt.Truncate(time.Second), AgendaURL)
	if err != nil {
		return AgendaFeed{}, err
	}
	return AgendaFeed{
		Events:      events,
		RetrievedAt: res.RetrievedAt.Truncate(time.Second),
		AgeSeconds:  res.AgeSeconds,
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}

// newsPageURL builds the URL of one listing page: page 0 is the canonical
// listing itself, the rest carry the pager parameter (SPIKE-02 §7).
func (c *Client) newsPageURL(page int) string {
	if page <= 0 {
		return c.base + "/es/noticias"
	}
	return fmt.Sprintf("%s/es/noticias?page=%d", c.base, page)
}

// The one-sentence Spanish message of each classified fetch failure, for the
// person reading the terminal. The technical cause stays in Detail only, so
// text mode never repeats itself and never shows English.
var newsFetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El portal del Ayuntamiento bloqueó la consulta de noticias.",
	httpx.ErrTypeRateLimited:         "El portal del Ayuntamiento pide esperar: las noticias recibieron demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El portal del Ayuntamiento no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene noticias en caché.",
	httpx.ErrTypeCanceled:            "La consulta de noticias se canceló.",
	httpx.ErrTypeOutsideSede:         "La consulta se detuvo: el portal redirigió a un host que este programa no consulta.",
}

var agendaFetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El portal del Ayuntamiento bloqueó la consulta de la agenda.",
	httpx.ErrTypeRateLimited:         "El portal del Ayuntamiento pide esperar: la agenda recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El portal del Ayuntamiento no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos de la agenda en caché.",
	httpx.ErrTypeCanceled:            "La consulta de la agenda se canceló.",
	httpx.ErrTypeOutsideSede:         "La consulta se detuvo: el portal redirigió a un host que este programa no consulta.",
}

// mapFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish
// sentence the person reads and the Detail carries the technical cause for
// stderr.
func mapFetchError(err error, messages map[string]string) error {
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
	case httpx.ErrTypeOutsideSede:
		t = errs.TypeOutsideSede
	case httpx.ErrTypeCanceled:
		t = errs.TypeCancelled
	default:
		t = errs.TypeNetwork
	}
	message, ok := messages[hxErr.Type]
	if !ok {
		message = messages[httpx.ErrTypeNetwork]
	}
	e := errs.New(t, message)
	e.Detail = hxErr.Error()
	return e
}
