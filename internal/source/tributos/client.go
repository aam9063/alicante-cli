package tributos

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
)

// SourceID is the source identifier of the page in docs/ARRANQUE.md §2.1.
const SourceID = "SRC-TRIB"

// CalendarURL is the canonical URL of the page: the identity the cache, the
// attribution and the legal row name (docs/legal.md, row SRC-TRIB).
const CalendarURL = "https://www.alicante.es/es/contenidos/calendario-del-contribuyente"

// cacheNamespace is the cache namespace of the source inside internal/httpx.
const cacheNamespace = "tributos"

// TTL is the cache freshness window of the source (docs/feature-map.md:
// caché 7 días, docs/ARRANQUE.md §7.2: «calendario fiscal, inhábiles»).
const TTL = 7 * 24 * time.Hour

// changedMessage is the one-sentence Spanish message of every
// source_changed failure, with the pre-filled issue link of §6.3.
const changedMessage = "La web del Ayuntamiento ha cambiado: la página «Calendario del contribuyente» ya no responde como antes. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=La+web+del+calendario+del+contribuyente+ha+cambiado"

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Year is --year: the year the published day/month periods carry. Zero
	// means the year of the consultation. The page publishes no year label:
	// its periods recur «de cada año», so any year of this millennium is a
	// year the calendar covers.
	Year int
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Period is one voluntary collection period of the calendar, with its dates
// built from what the page publishes: the day and month as published, and
// the year of the query (or of the consultation). The tax name is the row
// title the page publishes, verbatim.
type Period struct {
	// ID is the stable identifier of the period: `tributos-<slug>-<AAAA>`,
	// the slug of the tax name plus the year the dates carry. Derived from
	// the content, never from a row position.
	ID string
	// Tax is the tributo name the page publishes.
	Tax string
	// From and To bound the voluntary period; nil when the row does not
	// publish one (the instalment rows carry only a charge date).
	From *model.Date
	// To is the last day of the voluntary period.
	To *model.Date
	// DirectDebitDate is the charge date of the domiciled receipt the row
	// publishes; nil when the row publishes none.
	DirectDebitDate *model.Date
}

// Calendar is the parsed outcome of one page read, with the freshness data
// the response envelope needs (P-08).
type Calendar struct {
	// Year is the year the served dates carry: the query year, or the year
	// of the consultation when no year was asked.
	Year int
	// Periods are the rows of the table plus the instalment rows of the
	// special-payment section, in the order the page publishes them.
	Periods []Period
	// Rule is the transfer rule the page publishes over the whole calendar
	// («…se trasladará al día hábil posterior»), verbatim. It travels as a
	// note: this source never computes a deadline and never shifts a date
	// for a holiday; PLZ-01 owns every computation.
	Rule string
	// UpdatedAt is the «Última actualización» stamp the page publishes for
	// itself; nil when the page carries none (P-04).
	UpdatedAt *time.Time
	// RetrievedAt, AgeSeconds, Stale and FromCache are the freshness stamps
	// of internal/httpx.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches and parses the calendar page. It is the only place that
// knows how to reach www.alicante.es: every other package goes through it
// via internal/app (AGENTS.md §5.1).
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the page at base ("" means CalendarURL)
// with its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = CalendarURL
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
		base = CalendarURL
	}
	return &Client{base: base, hc: hc}
}

// SourceURL returns the canonical URL of the page for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return CalendarURL }

// Fetch reads the calendar page and parses it: one request per cache window
// at most (P-06).
func (c *Client) Fetch(ctx context.Context, q Query) (Calendar, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.base,
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return Calendar{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Calendar{}, changed("HTTP " + strconv.Itoa(res.StatusCode) + " en la página del calendario " + CalendarURL)
	}
	year := q.Year
	if year <= 0 {
		year = res.RetrievedAt.Year()
	}
	retrievedAt := res.RetrievedAt.Truncate(time.Second)
	cal, err := parseCalendar(res.Body, year)
	if err != nil {
		return Calendar{}, err
	}
	cal.RetrievedAt = retrievedAt
	cal.AgeSeconds = res.AgeSeconds
	cal.Stale = res.Stale
	cal.FromCache = res.FromCache
	return cal, nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only, so text mode never repeats itself and never shows English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El Ayuntamiento bloqueó la consulta del calendario del contribuyente.",
	httpx.ErrTypeRateLimited:         "El Ayuntamiento pide esperar: la página del calendario recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El Ayuntamiento no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del calendario del contribuyente en caché.",
	httpx.ErrTypeCanceled:            "La consulta del calendario del contribuyente se canceló.",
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

// changed builds the typed error of a source that no longer answers with the
// shape the captures document: the source_changed type, exit code 7, with
// the pre-filled issue link in the message (§6.3).
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, changedMessage)
	e.Detail = detail
	return e
}
