package bdns

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the source identifier of the BDNS API in docs/ARRANQUE.md
// §2.2 (EXT-BDNS).
const SourceID = "EXT-BDNS"

// DefaultBase is the documented host of the SNPSAP API. A fetch harness
// (AGENTS.md §2: ALICANTE_BASE_URL_BDNS) replaces it with a loopback server
// that serves the captures.
const DefaultBase = "https://www.infosubvenciones.es"

// PortalBase is the public page of the portal, the host the source's own
// routes live on. It never follows the fetch base: the URL of a
// convocatoria is the one a person opens, not the one the harness serves.
const PortalBase = "https://www.infosubvenciones.es"

// SearchPath and DetailPath are the two documented endpoints under the
// base. The search takes vpd (portal), page and pageSize; the detail takes
// numConv (the BDNS code the search row publishes as numeroConvocatoria).
const (
	SearchPath = "/bdnstrans/api/convocatorias/busqueda"
	DetailPath = "/bdnstrans/api/convocatorias"
)

// vpd is the portal identifier the documented requests carry.
const vpd = "GE"

// pageSize is the page size of the bounded read, the one the captures pin.
const pageSize = 10

// maxPages bounds the read of the search: at most the two first pages (the
// most recent ones). The API reports 67083 pages; nothing ever walks them
// (P-06: no crawling, no request loops).
const maxPages = 2

// TTL is the cache freshness window of every endpoint of the source
// (docs/ARRANQUE.md §7.2: subvenciones, 6 h).
const TTL = 6 * time.Hour

// cacheNamespace is the cache namespace of the source inside internal/httpx.
const cacheNamespace = "bdns"

// jsonAccept asks the API for JSON: the endpoint negotiates the
// representation with the request, and without the header what it answers
// is not settled by the captures.
var jsonAccept = map[string]string{"Accept": "application/json"}

// Query carries the fetch policy the client honours. Limit caps how many
// convocatorias the client reads details for (the §5.2 --limit); zero means
// no cap beyond the bounded page read itself.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
	// Limit caps the convocatorias that pass the emisor criterion and get
	// their detail fetched; zero means no cap.
	Limit int
}

// Row is one convocatoria of a search page, exactly what the thin row
// publishes (P-04). The detail adds the presupuesto, the window of
// solicitud and the beneficiarios; the row alone never carries them.
type Row struct {
	// ID is the numeric identifier the row publishes (1149835).
	ID int64
	// NumeroConvocatoria is the BDNS code of the convocatoria (948274),
	// the key the detail endpoint answers to.
	NumeroConvocatoria string
	// Descripcion is the title, with its surrounding whitespace trimmed.
	Descripcion string
	// FechaRecepcion is the day the API registered the convocatoria
	// (2026-12-12), byte for byte.
	FechaRecepcion string
	// Nivel1, Nivel2 and Nivel3 are the three fields the órgano hierarchy
	// publishes: the tier (LOCAL), the municipio and the órgano itself.
	// Nivel2 and Nivel3 are the emisor criterion (S5); Nivel1 is never
	// read by the criterion.
	Nivel1 string
	Nivel2 string
	Nivel3 string
}

// Detail is the detail the API serves for one convocatoria (the capture
// convocatoria_948274.raw.json pins the shape). A field the detail leaves
// null stays null: nothing is computed or guessed in (P-04). This
// convocatoria publishes its window only as prose (textInicio/textFin), so
// a null window is a real shape the source serves.
type Detail struct {
	// CodigoBDNS is the code the detail names; it must be the one the
	// search row asked for.
	CodigoBDNS string
	// Descripcion is the title of the detail.
	Descripcion string
	// PresupuestoTotal is the published amount, null when the convocatoria
	// publishes none.
	PresupuestoTotal *float64
	// FechaInicioSolicitud and FechaFinSolicitud are the published window
	// of solicitud, null when the convocatoria publishes none.
	FechaInicioSolicitud *string
	FechaFinSolicitud    *string
	// TiposBeneficiarios are the descriptions the convocatoria publishes.
	TiposBeneficiarios []string
}

// Grant is one convocatoria of the Ayuntamiento de Alicante and its
// organismos, normalized to what SUBV-01 S6 needs: what the source
// publishes, merged from the row that passed the emisor criterion and the
// detail of the same convocatoria. Nothing is computed: a field the source
// does not publish stays null, and the URL is the page of the convocatoria
// in the portal itself (the route the portal's own app serves:
// bdnstrans/GE/es/convocatorias/<codigoBDNS>).
type Grant struct {
	// ID is the numeric id of the search row, as the source publishes it.
	ID string
	// Source, SourceURL, RetrievedAt are the base fields every normalized
	// object carries (ARRANQUE §4).
	Source      string
	SourceURL   string
	RetrievedAt time.Time
	// BDNSCode is the BDNS code (numeroConvocatoria of the row,
	// codigoBDNS of the detail; the client checks they agree).
	BDNSCode string
	// Title is the descripcion, byte for byte what the source publishes.
	Title string
	// Organ is the órgano the row publishes (nivel3): the value the emisor
	// criterion matched (S5).
	Organ string
	// Municipality is the municipio the row publishes (nivel2): the other
	// half of the emisor criterion (S5).
	Municipality string
	// ReceivedAt is the fechaRecepcion the row publishes, byte for byte.
	ReceivedAt string
	// Budget is the presupuestoTotal the detail publishes, null when it
	// publishes none.
	Budget *float64
	// OpenFrom and OpenTo are the window of solicitud the detail
	// publishes, null when it publishes none.
	OpenFrom *string
	OpenTo   *string
	// Beneficiaries are the tipos de beneficiario the detail publishes,
	// null when it publishes none.
	Beneficiaries []string
	// URL is the page of the convocatoria in the SNPSAP portal, where the
	// anuncio and the extracto are published.
	URL string
}

// Feed is the parsed outcome of the bounded read, with the freshness data
// the response envelope needs (P-08).
type Feed struct {
	// Grants are the convocatorias of the emisor, in the order the pages
	// served them (P-04).
	Grants []Grant
	// Total is the number of rows the read pages carried before the emisor
	// criterion, so the meta can be honest about what was read.
	Total int
	// PagesRead is 1 or 2: the bounded read never goes further.
	PagesRead int
	// Last says the last page read carries no more pages after it.
	Last bool
	// RetrievedAt, AgeSeconds, Stale, FromCache are the freshness fields
	// internal/httpx hands back for the first page, the one the batch was
	// assembled from.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches and parses the BDNS API. It is the only place that knows
// how to reach it: every other package goes through it via internal/app
// (AGENTS.md §5.1).
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the API at base ("" means the documented
// infosubvenciones.es host) with its own polite HTTP client and in-memory
// cache.
func NewClient(base, version string) *Client {
	return NewWithClient(base, httpx.New(httpx.Options{
		Version: version,
		Cache:   httpx.NewCache(nil),
	}))
}

// NewWithClient builds a client around an already built HTTP client
// (injection point for tests and composition roots).
func NewWithClient(base string, hc *httpx.Client) *Client {
	if base == "" {
		base = DefaultBase
	}
	return &Client{base: base, hc: hc}
}

// SourceURL returns the canonical URL of the search endpoint for attribution
// (P-05), whatever base the fetch used.
func (c *Client) SourceURL() string { return SourceURL }

// SourceURL is the canonical URL of the search endpoint, the documented
// request the attribution names.
const SourceURL = DefaultBase + SearchPath

// searchURL builds the URL of one search page of this client's base, so the
// fetch harness (ALICANTE_BASE_URL_BDNS) can point the source at a local
// fixture server.
func (c *Client) searchURL(page int) string {
	return c.base + SearchPath + "?vpd=" + vpd + "&page=" + strconv.Itoa(page) + "&pageSize=" + strconv.Itoa(pageSize)
}

// detailURL builds the URL of one convocatoria detail of this client's base.
func (c *Client) detailURL(code string) string {
	return c.base + DetailPath + "?numConv=" + code + "&vpd=" + vpd
}

// PortalURL returns the page of one convocatoria in the SNPSAP portal: the
// route the portal's own application serves for every convocatoria
// (bdnstrans/GE/es/convocatorias/<codigoBDNS>), where the anuncio and the
// extracto are published. It is the URL of the source, built from the code
// the source itself publishes — never a fetch target of this client.
func PortalURL(code string) string {
	return PortalBase + "/bdnstrans/GE/es/convocatorias/" + code
}

// Grants performs the bounded read: the first page of the search (one
// request per cache window at most, P-06), the emisor criterion over its
// rows (S5), a second page only when the first carries more pages and the
// limit is not met yet, and one detail per convocatoria that passed (each
// once per cache window). A page where the emisor publishes nothing is an
// empty list, never an error.
func (c *Client) Grants(ctx context.Context, q Query) (Feed, error) {
	var kept []Row
	total, pagesRead := 0, 0
	last := false
	var retrievedAt time.Time
	var ageSeconds int
	var stale, fromCache bool
	for page := 0; page < maxPages; page++ {
		res, err := c.fetch(ctx, c.searchURL(page), q)
		if err != nil {
			return Feed{}, mapFetchError(err)
		}
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return Feed{}, changed(fmtStatusCode(res.StatusCode, c.searchURL(page)))
		}
		parsed, err := parseSearch(res.Body)
		if err != nil {
			return Feed{}, err
		}
		total += len(parsed.rows)
		pagesRead++
		last = parsed.last
		retrievedAt, ageSeconds, stale, fromCache = res.RetrievedAt.Truncate(time.Second), res.AgeSeconds, res.Stale, res.FromCache
		for _, row := range parsed.rows {
			if !isEmisor(row.Nivel2, row.Nivel3) {
				continue
			}
			kept = append(kept, row)
			if q.Limit > 0 && len(kept) >= q.Limit {
				break
			}
		}
		if (q.Limit > 0 && len(kept) >= q.Limit) || parsed.last {
			break
		}
	}
	feed := Feed{
		Total:       total,
		PagesRead:   pagesRead,
		Last:        last,
		RetrievedAt: retrievedAt,
		AgeSeconds:  ageSeconds,
		Stale:       stale,
		FromCache:   fromCache,
	}
	for _, row := range kept {
		g, err := c.grant(ctx, row, q, retrievedAt)
		if err != nil {
			return Feed{}, err
		}
		feed.Grants = append(feed.Grants, g)
	}
	return feed, nil
}

// grant merges one kept row with the detail of the same convocatoria: the
// row provides the identity and the órgano (the values the criterion
// matched), the detail provides the presupuesto, the window and the
// beneficiarios. The detail is one request per convocatoria per cache
// window (P-06).
func (c *Client) grant(ctx context.Context, row Row, q Query, retrievedAt time.Time) (Grant, error) {
	detail, err := c.fetchDetail(ctx, row.NumeroConvocatoria, q)
	if err != nil {
		return Grant{}, err
	}
	return Grant{
		ID:            strconv.FormatInt(row.ID, 10),
		Source:        SourceID,
		SourceURL:     SourceURL,
		RetrievedAt:   retrievedAt,
		BDNSCode:      row.NumeroConvocatoria,
		Title:         row.Descripcion,
		Organ:         row.Nivel3,
		Municipality:  row.Nivel2,
		ReceivedAt:    row.FechaRecepcion,
		Budget:        detail.PresupuestoTotal,
		OpenFrom:      detail.FechaInicioSolicitud,
		OpenTo:        detail.FechaFinSolicitud,
		Beneficiaries: detail.TiposBeneficiarios,
		URL:           PortalURL(row.NumeroConvocatoria),
	}, nil
}

// fetchDetail performs the one polite fetch of one convocatoria detail
// (one request per cache window, P-06) and parses it against the code that
// asked for it.
func (c *Client) fetchDetail(ctx context.Context, code string, q Query) (Detail, error) {
	res, err := c.fetch(ctx, c.detailURL(code), q)
	if err != nil {
		return Detail{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Detail{}, changed(fmtStatusCode(res.StatusCode, c.detailURL(code)))
	}
	return parseDetail(res.Body, code)
}

// fetch performs one polite fetch through internal/httpx (one request per
// cache window at most, P-06).
func (c *Client) fetch(ctx context.Context, url string, q Query) (httpx.Result, error) {
	return c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     url,
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
		Headers: jsonAccept,
		// The rejection page of the WAF comes with a 200: caching it would
		// keep the failure for the whole TTL.
		Cacheable: json.Valid,
	})
}

// fmtStatusCode is the Detail of a non-2xx answer on a documented endpoint.
func fmtStatusCode(status int, url string) string {
	return fmt.Sprintf("HTTP %d en %s", status, url)
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "BDNS bloqueó la consulta del API.",
	httpx.ErrTypeRateLimited:         "BDNS pide esperar: el API de convocatorias recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El API de BDNS no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con BDNS ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con BDNS ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del API de BDNS en caché.",
	httpx.ErrTypeCanceled:            "La consulta del API de BDNS se canceló.",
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

// changed builds the typed error of an API that no longer answers with the
// shape the captures document: the source_changed type, exit code 7, with
// the pre-filled issue link in the message (§6.3).
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged,
		"El API de convocatorias de BDNS ha cambiado de forma. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=El+API+de+convocatorias+de+BDNS+ha+cambiado")
	e.Detail = detail
	return e
}

// notJSON builds the typed error of a 200 whose body is not JSON: the
// rejection page of the host's WAF, an empty body or a truncated answer. The
// API did not answer, which says nothing about its shape: exit code 5, not
// the source_changed of changed.
func notJSON(what string) *errs.Error {
	e := errs.New(errs.TypeUpstreamUnavailable,
		"El API de BDNS no contestó con datos ahora mismo. Suele ser pasajero: prueba más tarde.")
	e.Detail = what + " contestó 200 con un cuerpo que no es JSON"
	return e
}
