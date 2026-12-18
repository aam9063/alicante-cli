package tramites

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

// SourceID is the source identifier of the tramites in docs/ARRANQUE.md §2.1
// and docs/legal.md.
const SourceID = "SRC-TRAMITES"

// CatalogURL is the canonical URL of the catalog of services: the identity
// the cache, the attribution and the legal row name (SPIKE-02).
const CatalogURL = "https://sedeelectronica.alicante.es/servicios.php"

// PortalURL is the base of the Drupal sheets: the catalog is the index, the
// ficha of every procedure lives in the portal (SPIKE-02).
const PortalURL = "https://www.alicante.es"

// TTL is the cache freshness window of this source (docs/feature-map.md:
// caché 24 h del catálogo, ARRANQUE §7.2).
const TTL = 24 * time.Hour

const (
	// cacheNamespace is the cache namespace of the catalog inside
	// internal/httpx.
	cacheNamespace = "tramites"
	// sheetNamespace is the cache namespace of the fichas.
	sheetNamespace = "tramites-ficha"
)

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Entry is one row of the catalog: its id (the node number of a Drupal ficha,
// or the whole link when the catalog points straight at a service), the
// epigrafe it is grouped under and the link the catalog gives. Tramitador
// marks the links that go straight to the online tramitador; the class is
// derived from the host of the link and never leads to a request to it.
type Entry struct {
	ID         string
	Title      string
	Area       string
	URL        string
	Tramitador bool
}

// Catalog is the parsed outcome of one catalog fetch, with the freshness data
// the response envelope needs (P-08).
type Catalog struct {
	Entries     []Entry
	URL         string
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Sheet is the parsed outcome of one ficha fetch (SPIKE-02): the Drupal
// field-tramite-* fields. What the sheet does not give stays null (P-04).
type Sheet struct {
	Title string
	// URL is the canonical address of the ficha, or the fetched address when
	// the page carries no canonical link.
	URL          string
	Description  *string
	Documents    []model.DocumentRef
	Places       []string
	OnlineURL    *string
	CertRequired *bool
	Tramitador   bool
	RetrievedAt  time.Time
	AgeSeconds   int
	Stale        bool
	FromCache    bool
}

// Client fetches and parses the tramites: the catalog of the sede and the
// fichas of the portal. It is the only place that knows how to reach them:
// every other package goes through it via internal/app (AGENTS.md §5.1).
type Client struct {
	catalogBase string
	portalBase  string
	// allowed lists the hosts this client reads: the allowlist every request
	// of this source carries (L3: the tramitador is never touched).
	allowed []string
	hc      *httpx.Client
}

// NewClient builds a client for the catalog and the portal at the given
// bases ("" means the canonical URLs) with its own polite HTTP client and
// in-memory cache.
func NewClient(catalogBase, portalBase, version string) *Client {
	if catalogBase == "" {
		catalogBase = CatalogURL
	}
	if portalBase == "" {
		portalBase = PortalURL
	}
	catalogBase = strings.TrimRight(catalogBase, "/")
	portalBase = strings.TrimRight(portalBase, "/")
	return &Client{
		catalogBase: catalogBase,
		portalBase:  portalBase,
		// The allowlist is the hosts of the two bases themselves: in
		// production sedeelectronica.alicante.es and www.alicante.es, in the
		// loopback tests the two fixture servers. Any other host — the
		// tramitador above all (L3) — is refused before a socket is opened,
		// test mode or production alike.
		allowed: allowedHosts(catalogBase, portalBase),
		hc: httpx.New(httpx.Options{
			Version: version,
			Cache:   httpx.NewCache(nil),
		}),
	}
}

// allowedHosts returns the bare hostnames of the given bases, deduplicated,
// the entries the request allowlist of this source carries.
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

// Catalog performs one polite fetch of the catalog and parses it: one request
// per cache window at most (P-06), the entries grouped by epigrafe.
func (c *Client) Catalog(ctx context.Context, q Query) (Catalog, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespace,
		URL:          c.catalogBase,
		TTL:          TTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return Catalog{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Catalog{}, changed(fmt.Sprintf("HTTP %d en el catálogo de servicios (%s)", res.StatusCode, CatalogURL))
	}
	entries, err := parseCatalog(res.Body)
	if err != nil {
		return Catalog{}, err
	}
	return Catalog{
		Entries:     entries,
		URL:         CatalogURL,
		RetrievedAt: res.RetrievedAt.Truncate(time.Second),
		AgeSeconds:  res.AgeSeconds,
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}

// Sheet fetches and parses the ficha of one catalog entry: the node of the
// entry in the portal, or the link the entry carries when it is not a node.
// An entry that does not live inside the hosts this client reads is never
// fetched: the direct service links of the catalog — the tramitador of
// Urbanismo above all (L3) — belong to the person, so Sheet returns what the
// catalog already gives (its title, its link and its tramitador class) with
// a zero RetrievedAt, and the caller dates it with the catalog fetch. The
// allowlist of every request keeps a redirect hop from leaving those hosts
// too.
func (c *Client) Sheet(ctx context.Context, e Entry, q Query) (Sheet, error) {
	if isNodeID(e.ID) {
		return c.fetchSheet(ctx, e, c.portalBase+"/es/node/"+e.ID, q)
	}
	if !c.hostReadable(e.URL) {
		online := e.URL
		return Sheet{
			Title:      e.Title,
			URL:        e.URL,
			OnlineURL:  &online,
			Tramitador: isTramitador(e.URL),
		}, nil
	}
	return c.fetchSheet(ctx, e, e.URL, q)
}

// fetchSheet performs the polite fetch of one ficha address and parses it.
func (c *Client) fetchSheet(ctx context.Context, e Entry, target string, q Query) (Sheet, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       sheetNamespace,
		URL:          target,
		TTL:          TTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return Sheet{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Sheet{}, changed(fmt.Sprintf("HTTP %d en la ficha del trámite %s (%s)", res.StatusCode, e.ID, target))
	}
	sheet, err := parseSheet(res.Body, res.URL)
	if err != nil {
		return Sheet{}, err
	}
	sheet.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
	sheet.AgeSeconds = res.AgeSeconds
	sheet.Stale = res.Stale
	sheet.FromCache = res.FromCache
	return sheet, nil
}

// hostReadable reports whether a link stays inside the hosts this client
// reads: the host of the catalog and the host of the portal. The direct
// service links of the catalog — the tramitador above all (L3) — do not.
func (c *Client) hostReadable(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" {
		return false
	}
	host := u.Hostname()
	for _, a := range c.allowed {
		if strings.EqualFold(host, a) {
			return true
		}
	}
	return false
}

// isNodeID reports whether an entry id is a bare Drupal node number, the
// only form the portal can serve directly.
func isNodeID(id string) bool {
	if id == "" {
		return false
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "La Sede Electrónica bloqueó la consulta de los trámites.",
	httpx.ErrTypeRateLimited:         "La Sede Electrónica pide esperar: el catálogo de trámites recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "La Sede Electrónica no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con la Sede Electrónica ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con la Sede Electrónica ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del catálogo de trámites en caché.",
	httpx.ErrTypeCanceled:            "La consulta de los trámites se canceló.",
	httpx.ErrTypeOutsideSede:         "La consulta se detuvo: la Sede redirigió a un destino que este programa no lee, porque identificar y firmar lo haces tú.",
}

// mapFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish sentence
// the person reads and the Detail carries the technical cause for stderr.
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
	case httpx.ErrTypeOutsideSede:
		t = errs.TypeOutsideSede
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
