package movilidad

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the inventory identifier of the mobility source in
// docs/ARRANQUE.md §2.1 (SRC-MOV), the row docs/legal.md names for the
// package.
const SourceID = "SRC-MOV"

// FeedURL is the canonical URL of the GTFS feed: the identity the cache, the
// attribution and the legal row name (MOV-02 S2).
const FeedURL = "http://www.tramalicante.es/google_transit_feed/google_transit.zip"

// cacheNamespace is the cache namespace of the feed inside internal/httpx.
const cacheNamespace = "tram"

// TTL is the cache freshness window of the feed: a timetable changes by
// season, not by minute, so one day keeps the single-download politeness
// without serving a stale schedule as if it were current.
const TTL = 24 * time.Hour

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Route is one line of the feed as routes.txt publishes it.
type Route struct {
	ID        string
	ShortName string
	LongName  string
	Color     string
	TextColor string
}

// Stop is one stop of the feed as stops.txt publishes it.
type Stop struct {
	ID   string
	Name string
	Lat  *float64
	Lon  *float64
	Zone *string
}

// Trip is one journey of the feed as trips.txt publishes it.
type Trip struct {
	ID        string
	RouteID   string
	ServiceID string
	Headsign  string
}

// StopTime is one passing of a trip by a stop, as stop_times.txt publishes
// it. The minutes count from midnight of the service day; a feed that
// schedules after midnight publishes hours of 24 or more, and the minutes
// keep them (the service day is the one the calendar names).
type StopTime struct {
	TripID           string
	ArrivalMinutes   int
	DepartureMinutes int
	StopID           string
	Sequence         int
}

// Feed is the parsed timetable of one download, with the freshness data the
// response meta needs (P-08). The ServiceDays map answers whether a
// service_id runs on a YYYYMMDD day, calendar.txt and calendar_dates.txt
// combined (S5).
type Feed struct {
	Routes      []Route
	Stops       []Stop
	Trips       map[string]Trip
	StopTimes   map[string][]StopTime
	ServiceDays map[string]map[string]bool
	// stopIndex and routeIndex are the lookup helpers the parser builds
	// (Stop and Route below read them); maps travel by reference, so the
	// value semantics of Feed keep working.
	stopIndex   map[string]Stop
	routeIndex  map[string]Route
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Stop looks a stop up by its stop_id. A feed built by hand (the tests)
// carries no index, and the lookup falls back to a scan of the slices.
func (f Feed) Stop(id string) (Stop, bool) {
	if s, ok := f.stopIndex[id]; ok {
		return s, true
	}
	if f.stopIndex == nil {
		for _, s := range f.Stops {
			if s.ID == id {
				return s, true
			}
		}
	}
	return Stop{}, false
}

// Route looks a route up by its route_id, with the same fallback as Stop.
func (f Feed) Route(id string) (Route, bool) {
	if r, ok := f.routeIndex[id]; ok {
		return r, true
	}
	if f.routeIndex == nil {
		for _, r := range f.Routes {
			if r.ID == id {
				return r, true
			}
		}
	}
	return Route{}, false
}

// Client fetches and parses the GTFS timetable. It is the only place that
// knows how to reach the feed: every other package goes through it via
// internal/app (AGENTS.md §5.1).
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the feed at base ("" means FeedURL) with its
// own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = FeedURL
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
		base = FeedURL
	}
	return &Client{base: base, hc: hc}
}

// SourceURL returns the canonical URL of the feed for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return FeedURL }

// Fetch performs one polite download of the timetable and parses it: one
// request per cache window at most (P-06), the CSV files of the ZIP read in
// memory.
func (c *Client) Fetch(ctx context.Context, q Query) (Feed, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.base,
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return Feed{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Feed{}, changed("HTTP " + strconv.Itoa(res.StatusCode) + " en " + FeedURL)
	}
	feed, err := parseGTFS(res.Body, res.RetrievedAt.Truncate(time.Second), FeedURL)
	if err != nil {
		return Feed{}, err
	}
	feed.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
	feed.AgeSeconds = res.AgeSeconds
	feed.Stale = res.Stale
	feed.FromCache = res.FromCache
	return feed, nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only, so text mode never repeats itself and never shows English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El operador del TRAM bloqueó la descarga del horario.",
	httpx.ErrTypeRateLimited:         "El operador del TRAM pide esperar: el horario recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El operador del TRAM no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el horario del TRAM ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el horario del TRAM ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del horario del TRAM en caché.",
	httpx.ErrTypeCanceled:            "La descarga del horario del TRAM se canceló.",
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
