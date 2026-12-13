package equip

// This file is the client of the facility sheets (SRC-EQUIP): the polite
// fetch of one ficha and the `places sync` walk that follows the sibling
// links of the related-content block. It owns the fetch policy of P-06
// (own User-Agent via internal/httpx, one request at a time, the
// Crawl-delay: 10 the portal's robots.txt publishes, cache per page, no
// retry of a block) and is the only place that reaches the source: every
// other package goes through it via internal/app (AGENTS.md §5.1).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the source identifier of the sheets in docs/ARRANQUE.md §2
// (SRC-EQUIP).
const SourceID = "SRC-EQUIP"

// FichasURL is the canonical path the sheets live at: the identity the
// attribution and the legal row name (S3). The portal publishes no listing
// at this path (SPIKE-13: /es/equipamientos answers 404); only the fichas
// exist.
const FichasURL = "https://www.alicante.es/es/equipamientos"

// FichaTTL is the cache freshness window of a facility sheet: §7.2
// promises 24 h for equipamientos.
const FichaTTL = 24 * time.Hour

// CrawlDelay is the delay the portal's robots.txt publishes: the walk
// honours it literally between two requests (P-06).
const CrawlDelay = 10 * time.Second

// Seeds are the sheets the walk starts from: the facility the person
// already has (the captured sheet of testdata/equip). Every other sheet
// enters the walk through the sibling links the seed's related-content
// block carries.
var Seeds = []string{"biblioteca-central-florida-babel"}

// cacheNamespace is the cache namespace of the sheets inside
// internal/httpx.
const cacheNamespace = "equip-ficha"

// Query carries the fetch policy flags of §5.2 one ficha fetch honours.
type Query struct {
	// Slug is the /es/equipamientos/<slug> identifier of the sheet.
	Slug string
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Client fetches and walks the facility sheets. It is the only place that
// knows how to reach them: every other package goes through it via
// internal/app (AGENTS.md §5.1).
type Client struct {
	base    string
	allowed []string
	hc      *httpx.Client
	// sleep is the wait between two requests of the walk. Production uses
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

// WithSleep replaces the wait the walk sleeps between two requests
// (injection point for tests): the caller's function is honoured as the
// Crawl-delay, so a test can record it instead of waiting.
func (c *Client) WithSleep(f func(time.Duration)) *Client {
	c.sleep = f
	return c
}

// FichaSourceURL returns the canonical URL of one facility sheet for the
// attribution (P-05), whatever base the fetch used.
func (c *Client) FichaSourceURL(slug string) string {
	return FichasURL + "/" + slug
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

// FetchFicha performs one polite fetch of a facility sheet and parses it:
// one request per cache window at most (P-06). A non-2xx answer or a body
// that no longer matches the captured shape is a changed web: the fetch
// stops with source_changed, never with a shorter sheet.
func (c *Client) FetchFicha(ctx context.Context, q Query) (Ficha, error) {
	if q.Slug == "" {
		return Ficha{}, errs.New(errs.TypeUsage, "Falta el identificador de la ficha de equipamiento que se pide.")
	}
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespace,
		URL:          c.base + "/es/equipamientos/" + q.Slug,
		TTL:          FichaTTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return Ficha{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Ficha{}, changed("HTTP " + itoa(res.StatusCode) + " en la ficha de equipamiento " + c.FichaSourceURL(q.Slug))
	}
	ficha, err := parseFicha(res.Body, q.Slug)
	if err != nil {
		return Ficha{}, err
	}
	sum := sha256.Sum256(res.Body)
	ficha.SHA256 = hex.EncodeToString(sum[:])
	ficha.SourceURL = c.FichaSourceURL(q.Slug)
	ficha.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
	ficha.Stale = res.Stale
	ficha.FromCache = res.FromCache
	return ficha, nil
}

// itoa is fmt.Sprintf for one integer, kept out of the hot path.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	if neg {
		return "-" + string(digits)
	}
	return string(digits)
}

// SyncQuery carries the fetch policy flags of §5.2 the walk honours.
type SyncQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
	// Progress, when set, is told about every sheet the walk is about to
	// read; the CLI writes it to stderr, never to stdout (S9).
	Progress func(slug string)
}

// SyncSummary is what the walk reports: the sheets it saw and how many
// were stored, skipped and failed.
type SyncSummary struct {
	// Seen is the number of unique sheets the walk read.
	Seen int
	// Downloaded is how many were stored.
	Downloaded int
	// Skipped is how many the index already held with the same sha256.
	Skipped int
	// Failed is how many could not be read (fetch or shape).
	Failed int
}

// PlaceIndexSink is what the walk needs from the index layer: the store
// belongs to the use-case layer (internal/app), so the walk asks instead
// of writing (the shape of the normativa sink).
type PlaceIndexSink interface {
	// Put stores one parsed sheet and reports whether the index already
	// held the same sha256 (the incremental answer of S9).
	Put(ficha Ficha) (already bool, err error)
}

// Sync walks the inventory (S9, L3): it starts at the seed sheets, follows
// the sibling links each related-content block carries and stores one
// sheet at a time, skipping what the index already holds with the same
// sha256. Before a request that follows a network hit it waits the
// portal's crawl delay (P-06); one that follows a cache hit waits nothing.
// A blocked or rate-limited fetch aborts the walk: P-06 forbids hammering
// a portal that answers 403 or 429.
func (c *Client) Sync(ctx context.Context, q SyncQuery, sink PlaceIndexSink) (SyncSummary, error) {
	summary := SyncSummary{}
	pending := false // the previous request hit the network: the next waits
	wait := func() {
		if pending {
			c.sleep(CrawlDelay)
			pending = false
		}
	}

	seen := map[string]bool{}
	queue := append([]string{}, Seeds...)
	for len(queue) > 0 {
		slug := queue[0]
		queue = queue[1:]
		if seen[slug] {
			continue
		}
		seed := len(seen) == 0
		seen[slug] = true
		if q.Progress != nil {
			q.Progress(slug)
		}
		wait()
		ficha, err := c.FetchFicha(ctx, Query{Slug: slug, Refresh: q.Refresh, Offline: q.Offline})
		if err != nil {
			pending = true // the failed attempt may have reached the portal
			// The first sheet failing is the answer itself failing: an
			// offline run must answer source_unavailable (exit 6), never a
			// silent empty walk (S9). A block or a rate limit is the portal
			// asking to stop (P-06): the walk stops too.
			if seed || abortsWalk(err) {
				return SyncSummary{}, err
			}
			summary.Failed++
			continue
		}
		pending = !ficha.FromCache
		already, err := sink.Put(ficha)
		if err != nil {
			// A failing store is not a failing sheet: counting it as one
			// would report a broken local index as a portal problem and end
			// with exit 0 (JD-A-005). The walk stops with the typed internal
			// failure that says which row could not be saved.
			internal := errs.New(errs.TypeInternal, "No se pudo guardar en el índice local la ficha de equipamiento «"+ficha.Slug+"»: revisa el espacio en disco y la base local, y vuelve a ejecutar `places sync`.")
			internal.Detail = err.Error()
			return SyncSummary{}, internal
		}
		summary.Seen++
		// The sibling links are collected even when the index already holds
		// the sheet: a second pass must still walk the whole inventory, so
		// sheets that changed shape or are new keep being discovered.
		for _, sib := range ficha.Siblings {
			if !seen[sib] {
				queue = append(queue, sib)
			}
		}
		if already {
			summary.Skipped++
			continue
		}
		summary.Downloaded++
	}
	return summary, nil
}

// abortsWalk reports whether one fetch failure must stop the whole walk: a
// block or a rate limit means the portal asked us to stop (P-06), never to
// walk faster. A source that is simply unavailable (offline) is returned
// to the caller, so `places sync` answers the source_unavailable envelope.
func abortsWalk(err error) bool {
	var e *errs.Error
	if !errors.As(err, &e) {
		return false
	}
	return e.Type == errs.TypeBlocked || e.Type == errs.TypeRateLimited
}

// fetchMessages is the one-sentence Spanish message of each classified
// fetch failure, for the person reading the terminal. The technical cause
// stays in Detail only, so text mode never repeats itself and never shows
// English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El portal bloqueó la consulta de las fichas de equipamiento.",
	httpx.ErrTypeOutsideSede:         "La ficha de equipamiento lleva a un servidor ajeno al portal: la consulta se ha detenido antes de salir.",
	httpx.ErrTypeRateLimited:         "El portal pide esperar: las fichas de equipamiento recibieron demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El portal no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene fichas de equipamiento en caché: ejecuta `places sync` con conexión para llenar el índice.",
	httpx.ErrTypeCanceled:            "La consulta de las fichas de equipamiento se canceló.",
}

// mapFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish
// sentence the person reads and the Detail carries the technical cause for
// stderr, so text mode never prints the same raw error twice.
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
	e.Detail = hxErr.Error()
	return e
}
