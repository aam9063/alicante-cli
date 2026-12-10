package sede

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

// SourceID is the source identifier of the page in docs/ARRANQUE.md §2.1
// and docs/legal.md.
const SourceID = "SRC-SEDE"

// InhabilesURL is the canonical URL of the calendar of non-working days:
// the identity the cache, the attribution and the legal row name (SPIKE-02).
const InhabilesURL = "https://sedeelectronica.alicante.es/inhabiles.php"

// TTL is the cache freshness window of the page (docs/feature-map.md:
// caché de 7 días dentro del proceso, sin caché persistente).
const TTL = 7 * 24 * time.Hour

// cacheNamespace is the cache namespace of the page inside internal/httpx.
const cacheNamespace = "sede-inhabiles"

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Calendar is the parsed outcome of one fetch: the years the page publishes
// and the holidays it lists of each one, plus the freshness data the
// response envelope needs (P-08). The published years are the honest range
// of the calendar (T4): a date outside them is never a working day.
type Calendar struct {
	Years       []int
	Holidays    []model.Holiday
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches and parses the calendar of non-working days. It is the only
// place that knows how to reach the page: every other package goes through
// it via internal/app (AGENTS.md §5.1).
type Client struct {
	base string
	// allowed lists the hosts this client reads: the allowlist every request
	// of this source carries (AGENTS.md §5.1).
	allowed []string
	hc      *httpx.Client
}

// NewClient builds a client for the page at base ("" means InhabilesURL)
// with its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = InhabilesURL
	}
	base = strings.TrimRight(base, "/")
	return &Client{
		base: base,
		// The allowlist is the host of the base itself: in production
		// sedeelectronica.alicante.es, in the loopback tests the fixture
		// server. Any other host is refused before a socket is opened, test
		// mode or production alike.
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
		base = InhabilesURL
	}
	base = strings.TrimRight(base, "/")
	return &Client{base: base, allowed: allowedHosts(base), hc: hc}
}

// SourceURL returns the canonical URL of the page for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return InhabilesURL }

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

// Fetch performs one polite fetch of the page and parses it: one request per
// cache window at most (P-06), the published years read from the headers of
// the page and the entries from the prose list.
func (c *Client) Fetch(ctx context.Context, q Query) (Calendar, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespace,
		URL:          c.base,
		TTL:          TTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return Calendar{}, mapFetchError(err, fetchMessages)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Calendar{}, changed(fmt.Sprintf("HTTP %d en el calendario de días inhábiles (%s)", res.StatusCode, InhabilesURL))
	}
	years, holidays, err := parseInhabiles(res.Body, res.RetrievedAt.Truncate(time.Second), InhabilesURL)
	if err != nil {
		return Calendar{}, err
	}
	return Calendar{
		Years:       years,
		Holidays:    holidays,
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
	httpx.ErrTypeBlocked:             "La Sede Electrónica bloqueó la consulta del calendario de días inhábiles.",
	httpx.ErrTypeRateLimited:         "La Sede Electrónica pide esperar: el calendario de días inhábiles recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "La Sede Electrónica no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con la Sede Electrónica ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con la Sede Electrónica ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del calendario de días inhábiles en caché.",
	httpx.ErrTypeCanceled:            "La consulta del calendario de días inhábiles se canceló.",
	httpx.ErrTypeOutsideSede:         "La consulta se detuvo: la Sede redirigió a un host que este programa no consulta.",
}

// mapFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish sentence
// the person reads and the Detail carries the technical cause for stderr, so
// text mode never prints the same raw error twice. The messages come from the
// page asking (the calendar and the carpeta ciudadana name themselves).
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
