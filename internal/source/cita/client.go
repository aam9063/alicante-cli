package cita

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

// SourceID is the source identifier of the citaprevia in docs/ARRANQUE.md
// §2.1 and docs/legal.md (row signed on 2026-12-11, SPIKE-01).
const SourceID = "SRC-CITA"

// apiURL is the canonical base of the anonymous JSON API: the identity the
// attribution names (P-05), whatever base the fetch used.
const apiURL = "https://citaprevia.alicante.es/citaprevia/api"

// APIURL is exported for the attribution of the meta block and the tests.
const APIURL = apiURL

// Cache windows of the source (docs/feature-map.md): the listing of áreas
// and gestiones is almost static (24 h), the availability of a day goes
// stale in two minutes — the same window the courtesy of the app layer
// enforces on top (T5).
const (
	servicesTTL = 24 * time.Hour
	slotsTTL    = 2 * time.Minute
)

// cacheNamespace is the cache namespace of every document of this source
// inside internal/httpx; the cache is keyed by URL, so the three endpoints
// never collide.
const cacheNamespace = "cita"

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// AreaList is the parsed outcome of one /servicio fetch, with the freshness
// data the response meta needs (P-08).
type AreaList struct {
	Areas       []Area
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// GestionList is the parsed outcome of one /cola fetch, with the freshness
// data the response meta needs (P-08).
type GestionList struct {
	Gestiones   []Gestion
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// SlotList is the parsed outcome of one /citas-disponibles fetch. An empty
// day is zero slots and no error (T5, SPIKE-01 §3.4).
type SlotList struct {
	Slots       []model.AppointmentSlot
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client reads the citaprevia API. It is the only place that knows how to
// reach it: every other package goes through it via internal/app (AGENTS.md
// §5.1). It only reads: the writing endpoints the API has
// (crear-cita-previa, cancelar-cita-previa) are not implemented here and
// never will be without the person's yes and --confirm (CITA-03, L3).
type Client struct {
	base string
	// allowed lists the host this client reads: the allowlist every request
	// of this source carries (L3). In production it is
	// citaprevia.alicante.es; in the loopback tests the fixture server.
	allowed []string
	hc      *httpx.Client
}

// NewClient builds a client for the API at base ("" means apiURL) with its
// own polite HTTP client and in-memory cache. The base is the environment
// variable ALICANTE_BASE_URL_CITA the fetch harness sets.
func NewClient(base, version string) *Client {
	if base == "" {
		base = apiURL
	}
	base = strings.TrimRight(base, "/")
	return &Client{
		base:    base,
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
		base = apiURL
	}
	base = strings.TrimRight(base, "/")
	return &Client{base: base, allowed: allowedHosts(base), hc: hc}
}

// allowedHosts returns the bare hostname of the base, the one entry the
// request allowlist of this source carries.
func allowedHosts(base string) []string {
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" {
		return nil
	}
	return []string{u.Hostname()}
}

// SourceURL returns the canonical URL of the API for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return apiURL }

// Areas fetches and parses /servicio: the áreas with citas.
func (c *Client) Areas(ctx context.Context, q Query) (AreaList, error) {
	res, err := c.fetch(ctx, c.base+"/servicio", servicesTTL, q)
	if err != nil {
		return AreaList{}, err
	}
	areas, err := parseAreas(res.Body)
	if err != nil {
		return AreaList{}, err
	}
	out := AreaList{Areas: areas}
	out.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
	out.AgeSeconds = res.AgeSeconds
	out.Stale = res.Stale
	out.FromCache = res.FromCache
	return out, nil
}

// Gestiones fetches and parses /cola?idServicio=: the gestiones of one área.
// An área without gestiones (Deportes and Sanidad today, SPIKE-01 §3.2) is
// an empty list, never an error.
func (c *Client) Gestiones(ctx context.Context, areaID string, q Query) (GestionList, error) {
	res, err := c.fetch(ctx, c.base+"/cola?idServicio="+url.QueryEscape(areaID), servicesTTL, q)
	if err != nil {
		return GestionList{}, err
	}
	gestiones, err := parseGestiones(res.Body, areaID)
	if err != nil {
		return GestionList{}, err
	}
	out := GestionList{Gestiones: gestiones}
	out.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
	out.AgeSeconds = res.AgeSeconds
	out.Stale = res.Stale
	out.FromCache = res.FromCache
	return out, nil
}

// Slots fetches and parses /citas-disponibles: the free times of one day of
// one gestión. The day is asked in yyyy-mm-dd, the form the API documents
// (SPIKE-01 §3.4); an empty day is zero slots and no error (T5).
func (c *Client) Slots(ctx context.Context, areaID, queueID string, date model.Date, q Query) (SlotList, error) {
	endpoint := fmt.Sprintf("%s/citas-disponibles?idServicio=%s&idCola=%s&fecha=%s",
		c.base, url.QueryEscape(areaID), url.QueryEscape(queueID), url.QueryEscape(date.String()))
	res, err := c.fetch(ctx, endpoint, slotsTTL, q)
	if err != nil {
		return SlotList{}, err
	}
	slots, err := parseSlots(res.Body, areaID, queueID, date, res.RetrievedAt, apiURL)
	if err != nil {
		return SlotList{}, err
	}
	out := SlotList{Slots: slots}
	out.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
	out.AgeSeconds = res.AgeSeconds
	out.Stale = res.Stale
	out.FromCache = res.FromCache
	return out, nil
}

// fetch performs one polite fetch through internal/httpx: the per-host slot
// of httpx keeps one request at a time (P-06), the allowlist of the base
// refuses any other host before a socket is opened (L3), and the source
// cache honours the window of the document.
func (c *Client) fetch(ctx context.Context, endpoint string, ttl time.Duration, q Query) (httpx.Result, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespace,
		URL:          endpoint,
		TTL:          ttl,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return httpx.Result{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		// A read endpoint that answered something else is a changed source:
		// /servicio and /cola do not refuse data, they only exist or not.
		return httpx.Result{}, changed(fmt.Sprintf("HTTP %d en %s (cuerpo: %s)", res.StatusCode, endpoint, compact(res.Body)))
	}
	return res, nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only, so text mode never repeats itself and never shows English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El servicio de cita previa bloqueó la consulta.",
	httpx.ErrTypeRateLimited:         "El servicio de cita previa pide esperar: recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El servicio de cita previa no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el servicio de cita previa ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el servicio de cita previa ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos de cita previa en caché.",
	httpx.ErrTypeCanceled:            "La consulta de cita previa se canceló.",
	httpx.ErrTypeOutsideSede:         "La consulta se detuvo: la API de cita previa redirigió a un destino que este programa no lee.",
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
	case httpx.ErrTypeOutsideSede:
		t = errs.TypeOutsideSede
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
