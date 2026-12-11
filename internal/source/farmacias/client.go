package farmacias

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

// SourceID is the source identifier of the API in docs/ARRANQUE.md §2.1
// (inventario EXT-FARMA) and docs/legal.md.
const SourceID = "EXT-FARMA"

// SourceURL is the canonical URL of the service for attribution (P-05): the
// public page a person can open to verify a duty, whatever base the fetch
// used.
const SourceURL = "https://cofalicante.com/farmacias-de-guardia/"

// locationsPath and pharmaciesPath are the two endpoints of the API
// (SPIKE-12).
const (
	locationsPath  = "/wp-json/wp-cofa/v2/locations"
	pharmaciesPath = "/wp-json/wp-cofa/v2/pharmacies"
)

// ShiftChange is the wall-clock time the duty shift starts and ends, as the
// rosters of the province publish it (09:30 in Alicante/Alacant; a few
// localities publish their own, like Torrevieja at 09:00 — the traps row of
// the feature map carries the caveat). The freshness rule of S4 is fixed on
// the Alicante change, the locality the ARRANQUE names.
const (
	ShiftChangeHour   = 9
	ShiftChangeMinute = 30
)

// LocationTTL is the cache window of the catalogue of localities: the names
// of the province do not change with the shifts.
const LocationTTL = 24 * time.Hour

// DutyMaxAge is the cap the feature map fixes on top of the shift rule: the
// roster of the running shift is never served older than 6 hours.
const DutyMaxAge = 6 * time.Hour

// cacheNamespaces of the two endpoints inside internal/httpx.
const (
	cacheLocations = "farmacias-locations"
	cacheDuties    = "farmacias-duties"
)

// COFPhone is the telephone of the Colegio Oficial de Farmacéuticos de
// Alicante the degraded answer shows (task L3): captured from the Colegio's
// own page (see the package comment), never from memory.
const COFPhone = "965 123 123"

// COFPhoneURL is the page the telephone was captured from.
const COFPhoneURL = "https://cofalicante.com/"

// cofCaptureFile is the committed, masked capture of that page.
const cofCaptureFile = "cof-inicio-2026-12-11.html"

// piiMaskToken is the scrub marker the committed capture carries in place of
// the telephone digits (scripts/scan_pii.sh: no real telephones in testdata).
const piiMaskToken = "[[TELEFONO_OCULTO]]"

// defaultZone is the locality the ARRANQUE names for the command: without
// --zone the answer is Alicante/Alacant (§5.1: "Farmacias de guardia de
// Alicante").
var defaultZone = Zone{Label: "Alicante/Alacant", Locality: strPtr("13")}

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// DutyQuery is one roster request: the day in ISO, the zone resolved to
// exactly one of locality value or postal code, and the label every duty
// carries in its zone field.
type DutyQuery struct {
	// Date is the day of the roster in ISO (S8: never anything else).
	Date model.Date
	// Zone is the label the duties carry (the locality name or the postal
	// code asked).
	Zone string
	// Locality is the value of the catalogue for l. Exactly one of Locality
	// and PostalCode must be set.
	Locality *string
	// PostalCode is the CP for pc (the pedanias of the ARRANQUE resolve this
	// way, SPIKE-12 L4; the path is unverified, no capture of it exists).
	PostalCode *string
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// Zone is the answer of ResolveZone: what the roster request needs and what
// the answer names as its zone.
type Zone struct {
	// Label is the zone the duties and the answer carry.
	Label string
	// Locality is the catalogue value for l, when the zone is a locality.
	Locality *string
	// PostalCode is the CP for pc, when the zone is a postal code.
	PostalCode *string
}

// Location is one entry of the catalogue of localities (SPIKE-12).
type Location struct {
	Name  string
	Value string
}

// Roster is the parsed outcome of one roster fetch: the query datetime the
// API echoes, the duties of the day and the freshness data the response
// envelope needs (P-08).
type Roster struct {
	QueryDatetime string
	Duties        []model.PharmacyDuty
	RetrievedAt   time.Time
	AgeSeconds    int
	Stale         bool
	FromCache     bool
}

// Client fetches and parses the API of the Colegio. It is the only place
// that knows the endpoints: every other package goes through it via
// internal/app (AGENTS.md §5.1).
type Client struct {
	base string
	// allowed lists the host this client reads: the allowlist every request
	// of this source carries.
	allowed []string
	hc      *httpx.Client
	// now is the clock the freshness window is computed from; tests wire the
	// same clock the cache uses, so the boundary moves both hands together.
	now func() time.Time
}

// NewClient builds a client for the API at base ("" means the real host)
// with its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = "https://cofalicante.com"
	}
	base = strings.TrimRight(base, "/")
	return &Client{
		base:    base,
		allowed: allowedHosts(base),
		hc: httpx.New(httpx.Options{
			Version: version,
			Cache:   httpx.NewCache(nil),
		}),
		now: time.Now,
	}
}

// NewWithClient builds a client around an already built HTTP client
// (injection point for tests and composition roots).
func NewWithClient(base string, hc *httpx.Client) *Client {
	if base == "" {
		base = "https://cofalicante.com"
	}
	base = strings.TrimRight(base, "/")
	return &Client{base: base, allowed: allowedHosts(base), hc: hc, now: time.Now}
}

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

func strPtr(s string) *string { return &s }

// dutyTTLFor computes the cache window of a roster read at now: the entry is
// acceptable only while the shift it belongs to is still running and while
// it is at most DutyMaxAge old (S4, feature map). internal/httpx evaluates
// the TTL against the retrieved_at of the entry at every read, so the window
// is min(DutyMaxAge, elapsed since the shift began): an entry fetched before
// the change of turn is always past this window, whatever its age.
func dutyTTLFor(now time.Time) time.Duration {
	madrid := now.In(model.Madrid())
	start := time.Date(madrid.Year(), madrid.Month(), madrid.Day(),
		ShiftChangeHour, ShiftChangeMinute, 0, 0, model.Madrid())
	if madrid.Before(start) {
		start = start.AddDate(0, 0, -1)
	}
	elapsed := madrid.Sub(start)
	ttl := DutyMaxAge
	if elapsed < ttl {
		ttl = elapsed
	}
	// At the exact change of turn the window collapses to zero; one second
	// keeps the semantics (an entry older than the shift never passes)
	// without a zero TTL, which internal/httpx reads as "no cache window".
	if ttl < time.Second {
		ttl = time.Second
	}
	return ttl
}

// Locations fetches (or serves from the cache) the catalogue of localities.
func (c *Client) Locations(ctx context.Context, q Query) ([]Location, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheLocations,
		URL:          c.base + locationsPath,
		TTL:          LocationTTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return nil, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, changed(fmt.Sprintf("HTTP %d en el catálogo de localidades (%s)", res.StatusCode, locationsPath))
	}
	return parseLocations(res.Body)
}

// ResolveZone maps the zone a person types onto the vocabulary of the API:
// a locality of the catalogue (case-insensitive, or its value) resolves to
// its l value, a five-digit postal code goes to pc, the empty zone is the
// default of the ARRANQUE (Alicante/Alacant), and anything else is a usage
// error that names the two accepted vocabularies.
func (c *Client) ResolveZone(ctx context.Context, zone string, q Query) (Zone, error) {
	trimmed := strings.TrimSpace(zone)
	if trimmed == "" {
		return defaultZone, nil
	}
	if postalCode.MatchString(trimmed) {
		return Zone{Label: trimmed, PostalCode: &trimmed}, nil
	}
	locations, err := c.Locations(ctx, q)
	if err != nil {
		return Zone{}, err
	}
	for _, loc := range locations {
		if strings.EqualFold(loc.Name, trimmed) || loc.Value == trimmed {
			value := loc.Value
			return Zone{Label: loc.Name, Locality: &value}, nil
		}
	}
	return Zone{}, errs.Newf(errs.TypeUsage,
		"La zona «%s» no es una localidad del catálogo del COF ni un código postal de cinco dígitos.", trimmed)
}

// Duties fetches (or serves from the cache) the roster of one day and one
// place and parses it strictly: a missing or reshaped data.pharmacies
// envelope is source_changed, never an empty roster (T1, S8).
func (c *Client) Duties(ctx context.Context, q DutyQuery) (Roster, error) {
	if (q.Locality == nil) == (q.PostalCode == nil) {
		return Roster{}, errs.New(errs.TypeUsage,
			"La consulta de farmacias de guardia necesita exactamente una localidad o un código postal.")
	}
	values := url.Values{}
	values.Set("d", q.Date.String()) // model.Date formats ISO; the trap of S8 never leaves this call
	if q.Locality != nil {
		values.Set("l", *q.Locality)
	} else {
		values.Set("pc", *q.PostalCode)
	}
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheDuties,
		URL:          c.base + pharmaciesPath + "?" + values.Encode(),
		TTL:          dutyTTLFor(c.now()),
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return Roster{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Roster{}, changed(fmt.Sprintf("HTTP %d en el turno de guardia (%s)", res.StatusCode, pharmaciesPath))
	}
	roster, err := parseDuties(res.Body, q.Date, q.Zone, res.RetrievedAt.Truncate(time.Second), SourceURL)
	if err != nil {
		return Roster{}, err
	}
	roster.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
	roster.AgeSeconds = res.AgeSeconds
	roster.Stale = res.Stale
	roster.FromCache = res.FromCache
	return roster, nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El Colegio bloqueó la consulta de las farmacias de guardia.",
	httpx.ErrTypeRateLimited:         "El Colegio pide esperar: recibió demasiadas peticiones de farmacias de guardia.",
	httpx.ErrTypeUpstreamUnavailable: "El servidor del Colegio no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el Colegio ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el Colegio ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos de farmacias de guardia en caché.",
	httpx.ErrTypeCanceled:            "La consulta de las farmacias de guardia se canceló.",
	httpx.ErrTypeOutsideSede:         "La consulta se detuvo: el Colegio redirigió a un host que este programa no consulta.",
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

// changed builds the typed error of a source that no longer answers with the
// shape the spike documents: the source_changed type, exit code 7.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Colegio ha cambiado: las farmacias de guardia ya no responde como antes.")
	e.Detail = detail
	return e
}
