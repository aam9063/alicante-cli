package boe

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the source identifier of the BOE open-data API in
// docs/ARRANQUE.md §2.2.
const SourceID = "EXT-BOE"

// SumarioURL is the canonical base of the daily sumario endpoint: the
// identity the attribution and the legal row name (SPIKE-05 §2.1). Each day
// is SumarioURL + "/" + AAAAMMDD (SumarioDayURL).
const SumarioURL = "https://www.boe.es/datosabiertos/api/boe/sumario"

// DepartamentosURL is the auxiliary table the API itself serves: code →
// department name. It is the emisor's source of truth (S5).
const DepartamentosURL = "https://www.boe.es/datosabiertos/api/datos-auxiliares/departamentos"

// SumarioDayURL returns the endpoint of one day's sumario (AAAAMMDD).
func SumarioDayURL(date string) string {
	return SumarioURL + "/" + date
}

// cacheNamespace is the cache namespace of the source inside internal/httpx.
const cacheNamespace = "boe"

// jsonAccept asks the open-data API of the BOE for JSON: the API negotiates
// the representation with the request, and without the header what it answers
// is not settled by the captures of SPIKE-05.
var jsonAccept = map[string]string{"Accept": "application/json"}

// TTL is the cache freshness window of a day's sumario (docs/ARRANQUE.md
// §7.2: boletines, 6 h).
const TTL = 6 * time.Hour

// catalogTTL is the cache freshness window of the department catalogue: a
// stable auxiliary table the API serves whole, refreshed once a day at
// most.
const catalogTTL = 24 * time.Hour

// dayLayout is the AAAAMMDD form the day endpoint and metadatos use; the
// use case formats its days with DayLayout.
const dayLayout = "20060102"

// DayLayout is the AAAAMMDD form of a day's sumario, exported for the
// use-case layer that walks the days.
const DayLayout = dayLayout

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Announcement is one item of the day's sumario, normalized to what §4
// BulletinEntry needs (S6): the date, the id, the department and section it
// carries, the title and the URL of the announcement in the BOE. The text of
// the announcement is never downloaded: it is read in the BOE, not here.
type Announcement struct {
	// ID is the item's identificador (BOE-A-2026-21368).
	ID string
	// Title is item.titulo, byte for byte (P-04).
	Title string
	// Section is the section name of the sumario (seccion.nombre).
	Section string
	// Epigraph is the heading the item hangs from (epigrafe.nombre).
	Epigraph string
	// Department is the department name of the item (departamento.nombre).
	Department string
	// Issuer is the emisor the title names: the Ayuntamiento de
	// Alicante/Alacant (S5: the catalogue does not distinguish it, the title
	// does).
	Issuer string
	// URL is item.url_html, the page of the announcement in the BOE. The
	// url_xml of the item is never read: robots.txt forbids
	// /diario_boe/xml.php? (SPIKE-05 §2.4).
	URL string
	// PDFURL is item.url_pdf.texto, allowed by robots.txt, empty when the
	// item carries no PDF.
	PDFURL string
}

// Day is the parsed outcome of one day's sumario, with the freshness data
// the response envelope needs (P-08). Items holds only the Ayuntamiento's
// announcements after the emisor criterion; Total is what the day's sumario
// carried before that filter, so the meta can be honest about what was read.
type Day struct {
	// Date is the AAAAMMDD the API itself stamps (metadatos.fecha_publicacion),
	// the authoritative date of the entries it produced (P-04).
	Date string
	// Number is the diario numero of the sumario (BOE nº 255).
	Number string
	// Items are the Ayuntamiento's announcements, in the order the API
	// serves them.
	Items []Announcement
	// Total is the number of items the day's sumario carries before the
	// emisor filter.
	Total int
	// NoPublication marks a day without BOE (a Sunday, or a sumario the API
	// does not serve yet): there is no sumario to read and no items.
	NoPublication bool
	// RetrievedAt, AgeSeconds, Stale, FromCache are the freshness fields
	// internal/httpx hands back.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches and parses the BOE open-data API. It is the only place
// that knows how to reach it: every other package goes through it via
// internal/app (AGENTS.md §5.1). The department catalogue is held in the
// process only (S7): a fresh process asks for it again.
type Client struct {
	base string
	hc   *httpx.Client

	mu        sync.Mutex
	catalog   map[string]string
	catalogAt time.Time
}

// NewClient builds a client for the API at base ("" means the documented
// boe.es host) with its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = "https://www.boe.es"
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
		base = "https://www.boe.es"
	}
	return &Client{base: base, hc: hc}
}

// SourceURL returns the canonical URL of the API for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return SumarioURL }

// Announcements performs one polite fetch of the day's sumario and the
// department catalogue (each one request per cache window at most, P-06) and
// answers the day filtered by the emisor criterion (S5): only the
// announcements of the Ayuntamiento de Alicante enter. A day where the
// Ayuntamiento publishes nothing answers an empty list, never an error, and a
// day without BOE answers NoPublication (PUB-07); that answer is a 404, which
// internal/httpx never caches, so each query asks a missing day again.
func (c *Client) Announcements(ctx context.Context, date string, q Query) (Day, error) {
	if !validDay(date) {
		return Day{}, errs.Newf(errs.TypeUsage, "La fecha del sumario del BOE debe ser AAAAMMDD: se recibió %q.", date)
	}
	catalog, err := c.departamentos(ctx, q)
	if err != nil {
		return Day{}, err
	}
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.sumarioDayURL(date),
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
		Headers: jsonAccept,
	})
	if err != nil {
		return Day{}, mapFetchError(err)
	}
	if res.StatusCode == 404 && isMissingSumario(res.Body) {
		return Day{
			Date:          date,
			NoPublication: true,
			RetrievedAt:   res.RetrievedAt.Truncate(time.Second),
			AgeSeconds:    res.AgeSeconds,
			Stale:         res.Stale,
			FromCache:     res.FromCache,
		}, nil
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Day{}, changed(fmtStatusCode(res.StatusCode, c.sumarioDayURL(date)))
	}
	parsed, err := parseSumario(res.Body)
	if err != nil {
		return Day{}, err
	}
	return Day{
		Date:        parsed.Date,
		Number:      parsed.Number,
		Items:       municipal(parsed.Items, catalog),
		Total:       len(parsed.Items),
		RetrievedAt: res.RetrievedAt.Truncate(time.Second),
		AgeSeconds:  res.AgeSeconds,
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}

// sumarioDayURL returns the day endpoint of this client's base, so the
// fetch harness (AGENTS.md §2: ALICANTE_BASE_URL_BOE) can point the source
// at a local fixture server.
func (c *Client) sumarioDayURL(date string) string {
	return c.base + "/datosabiertos/api/boe/sumario/" + date
}

// departamentosURL returns the catalogue endpoint of this client's base.
func (c *Client) departamentosURL() string {
	return c.base + "/datosabiertos/api/datos-auxiliares/departamentos"
}

// departamentos fetches the department catalogue, once per process per cache
// window: it is the emisor's source of truth (S5), so its failure fails the
// day.
func (c *Client) departamentos(ctx context.Context, q Query) (map[string]string, error) {
	c.mu.Lock()
	if !q.Refresh && c.catalog != nil && time.Since(c.catalogAt) < catalogTTL {
		catalog := c.catalog
		c.mu.Unlock()
		return catalog, nil
	}
	c.mu.Unlock()
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.departamentosURL(),
		TTL:     catalogTTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
		Headers: jsonAccept,
	})
	if err != nil {
		return nil, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, changed(fmtStatusCode(res.StatusCode, c.departamentosURL()))
	}
	catalog, err := parseDepartamentos(res.Body)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.catalog = catalog
	c.catalogAt = time.Now()
	c.mu.Unlock()
	return catalog, nil
}

// validDay reports whether date is an AAAAMMDD calendar day.
func validDay(date string) bool {
	if len(date) != 8 {
		return false
	}
	for i := 0; i < 8; i++ {
		if date[i] < '0' || date[i] > '9' {
			return false
		}
	}
	_, err := time.Parse(dayLayout, date)
	return err == nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El BOE bloqueó la consulta del sumario.",
	httpx.ErrTypeRateLimited:         "El BOE pide esperar: la API de datos abiertos recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El BOE no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el BOE ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el BOE ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del sumario del BOE en caché.",
	httpx.ErrTypeCanceled:            "La consulta del sumario del BOE se canceló.",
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
// shape the source documents: the source_changed type, exit code 7, with the
// pre-filled issue link in the message (§6.3, S11).
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged,
		"La API del BOE ha cambiado de forma. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=La+API+del+BOE+ha+cambiado")
	e.Detail = detail
	return e
}
