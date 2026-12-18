package dogv

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the source identifier of the DOGV in docs/ARRANQUE.md §2.2.
const SourceID = "EXT-DOGV"

// DayURL is the canonical base of the day listing endpoint: the identity
// the attribution and the legal row name (SPIKE-05 §4.1). Each day is
// DayURL + "?date=YYYY-MM-DD&lang=es" (DayDateURL).
const DayURL = "https://dogv.gva.es/dogv-portal/dogv"

// FrontendBase is the human-facing portal the signatura pages live on
// (docs/ARRANQUE.md §2, row EXT-DOGV: the buscador por signatura).
const FrontendBase = "https://dogv.gva.es"

// lang is the edition this source serves (S6): the Spanish one. The DOGV
// publishes every announcement in valencian and in Spanish; the served
// title is the Spanish edition byte for byte and meta.notice says so.
const lang = "es"

// cacheNamespace is the cache namespace of the source inside internal/httpx.
const cacheNamespace = "dogv"

// TTL is the cache freshness window of a day's number (docs/ARRANQUE.md
// §7.2: boletines, 6 h).
const TTL = 6 * time.Hour

// dayLayout is the YYYY-MM-DD form the day endpoint takes (SPIKE-05 §4.1);
// the use-case layer formats its days with DayLayout.
const dayLayout = "2006-01-02"

// DayLayout is the YYYY-MM-DD form of a day's number, exported for the
// use-case layer that walks the days.
const DayLayout = dayLayout

// jsonAccept asks the API for JSON: it is the representation the captures
// prove (Content-Type: application/json), so the request asks for it.
var jsonAccept = map[string]string{"Accept": "application/json"}

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Announcement is one item of the day's number, normalized to what §4
// BulletinEntry needs: the date and number of the DOGV it was published in,
// the signatura, the organism the catalogue names, the title and the URL of
// the announcement. The PDF is never served: robots.txt forbids the whole
// /datos/ tree (SPIKE-05 §4.5), so there is no PDFURL at all. The text of
// the announcement is never downloaded: it is read in the DOGV, not here.
type Announcement struct {
	// ID is the signatura of the announcement (codigoInsercion, AAAA/N).
	ID string
	// Title is the served edition's title, byte for byte (S6).
	Title string
	// Section is the section the announcement hangs from (seccion.descripcion).
	Section string
	// Kind is the subsection the announcement hangs from
	// (subseccion.descripcion, SPIKE-05 §6).
	Kind string
	// Issuer is the emisor: the catalogue's «Ayuntamiento de Alicante» (S5).
	Issuer string
	// URL is the human page of the signatura in the DOGV portal.
	URL string
	// PDFURL is always empty: robots.txt forbids /datos/ (SPIKE-05 §4.5).
	PDFURL string
}

// Day is the parsed outcome of one day's number, with the freshness data
// the response envelope needs (P-08). Items holds only the Ayuntamiento's
// announcements after the emisor criterion; Total is what the day's number
// carried before that filter, so the meta can be honest about what was read.
type Day struct {
	// Date is the YYYY-MM-DD the API itself stamps (fechaSumario), the
	// authoritative date of the entries it produced (P-04).
	Date string
	// Number is the numeroDogv of the day's number (nº 10511).
	Number string
	// Items are the Ayuntamiento's announcements, in the order the API
	// serves them.
	Items []Announcement
	// Total is the number of dispositions the day's number carries before
	// the emisor filter.
	Total int
	// NoPublication marks a day the DOGV did not publish (a weekend or a
	// holiday): the API answers 200 with the whole document null. The command
	// says so instead of failing as if the source had changed (PUB-06).
	NoPublication bool
	// RetrievedAt, AgeSeconds, Stale, FromCache are the freshness fields
	// internal/httpx hands back.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches and parses the DOGV day listing. It is the only place that
// knows how to reach it: every other package goes through it via
// internal/app (AGENTS.md §5.1). Nothing here is written to disk (S7): the
// in-process cache of internal/httpx is all there is.
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the API at base ("" means the documented
// dogv.gva.es host) with its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = "https://dogv.gva.es"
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
		base = "https://dogv.gva.es"
	}
	return &Client{base: base, hc: hc}
}

// SourceURL returns the canonical URL of the API for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return DayURL }

// Announcements performs one polite fetch of the day's number and answers
// the day filtered by the emisor criterion (S5): only the announcements of
// the Ayuntamiento de Alicante enter. A day where the Ayuntamiento publishes
// nothing answers an empty list, never an error.
func (c *Client) Announcements(ctx context.Context, date string, q Query) (Day, error) {
	if !validDay(date) {
		return Day{}, errs.Newf(errs.TypeUsage, "La fecha del DOGV debe ser AAAA-MM-DD: se recibió %q.", date)
	}
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.dayDateURL(date),
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
		Headers: jsonAccept,
	})
	if err != nil {
		return Day{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Day{}, changed(fmtStatusCode(res.StatusCode, c.dayDateURL(date)))
	}
	parsed, err := parseDay(res.Body)
	if err != nil {
		return Day{}, err
	}
	return Day{
		Date:          parsed.Date,
		Number:        parsed.Number,
		NoPublication: parsed.NoPublication,
		Items:         municipal(parsed.Items),
		Total:         parsed.Total,
		RetrievedAt:   res.RetrievedAt.Truncate(time.Second),
		AgeSeconds:    res.AgeSeconds,
		Stale:         res.Stale,
		FromCache:     res.FromCache,
	}, nil
}

// dayDateURL returns the day endpoint of this client's base with the query
// SPIKE-05 confirmed (date=YYYY-MM-DD, lang=es, S6), so the fetch harness
// (AGENTS.md §2: ALICANTE_BASE_URL_DOGV) can point the source at a local
// fixture server. The date is already validated as YYYY-MM-DD digits.
func (c *Client) dayDateURL(date string) string {
	return c.base + "/dogv-portal/dogv?date=" + date + "&lang=" + lang
}

// DayDateURL returns the canonical day endpoint for attribution (P-05):
// whatever base the fetch used, the entry's provenance is the documented
// URL.
func DayDateURL(date string) string {
	return DayURL + "?date=" + date + "&lang=" + lang
}

// AnnouncementURL returns the human page of one signatura: the buscador por
// signatura the ARRANQUE §2 row documents (S3). The direct disposition
// endpoint of the API was never confirmed in vivo, so the URL is the
// documented one.
func AnnouncementURL(signatura string) string {
	return FrontendBase + "/es/resultat-dogv?signatura=" + signatura
}

// validDay reports whether date is a YYYY-MM-DD calendar day.
func validDay(date string) bool {
	if len(date) != 10 || date[4] != '-' || date[7] != '-' {
		return false
	}
	for i := 0; i < 10; i++ {
		if i == 4 || i == 7 {
			continue
		}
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
	httpx.ErrTypeBlocked:             "El DOGV bloqueó la consulta del número diario.",
	httpx.ErrTypeRateLimited:         "El DOGV pide esperar: la API recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El DOGV no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el DOGV ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el DOGV ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene el número del DOGV en caché.",
	httpx.ErrTypeCanceled:            "La consulta del DOGV se canceló.",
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
		"La API del DOGV ha cambiado de forma. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=La+API+del+DOGV+ha+cambiado")
	e.Detail = detail
	return e
}

// fmtStatusCode is the Detail of a non-2xx answer on a documented endpoint.
func fmtStatusCode(status int, url string) string {
	return fmt.Sprintf("HTTP %d en %s", status, url)
}
