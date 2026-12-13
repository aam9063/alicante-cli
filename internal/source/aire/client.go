package aire

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the source identifier of the readings in docs/ARRANQUE.md
// §2.1 (ENV-01): the municipal row SRC-AIRE-M only describes the service,
// the readings live in the network the GVA publishes (EXT-AIRE).
const SourceID = "EXT-AIRE"

// DataURL is the one request the readings need (ENV-01 S3,
// docs/legal.md EXT-AIRE): the CSV download of the last 2000 hourly rows of
// the RVVCCA network on the open data portal of the Generalitat, one
// anonymous GET, no authentication, licence CC-BY as the portal itself
// declares.
const DataURL = "https://dadesobertes.gva.es/dataset/a6cb2dcf-7c08-42b1-957f-0ec7cdd16ab4/resource/20e3d8ff-ee72-47fe-95c6-c36a134648a5/download/medidas-de-contaminacion-por-horas-ultimos-2000-registros.csv"

// cacheNamespace is the cache namespace of the dataset inside internal/httpx.
const cacheNamespace = "aire"

// TTL is the cache freshness window (ENV-01 T1): the portal updates the
// dataset once a day («actualización diaria» is in the title of the
// dataset), so one request per day keeps the single-request politeness
// (P-06) without serving yesterday's file as fresh.
const TTL = 24 * time.Hour

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Feed is the parsed outcome of one fetch, with the freshness data the
// response meta needs (P-08): the readings of the Alicante stations, the
// station list the file mentions and the fetch moment with its cache state.
type Feed struct {
	Readings    []Reading
	Stations    []Station
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches and parses the air quality CSV. It is the only place that
// knows how to reach the portal: every other package goes through it via
// internal/app (AGENTS.md §5.1).
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the dataset at base ("" means DataURL) with
// its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = DataURL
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
		base = DataURL
	}
	return &Client{base: base, hc: hc}
}

// SourceURL returns the canonical URL of the dataset for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return DataURL }

// Fetch performs one polite fetch of the dataset and parses it: one request
// per cache window at most (P-06), the «;» shape of the capture honoured,
// the rows without value dropped (S5).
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
		return Feed{}, changed(fmt.Sprintf("HTTP %d en %s", res.StatusCode, DataURL))
	}
	retrieved := res.RetrievedAt.Truncate(time.Second)
	readings, stations, err := parseCSV(res.Body, retrieved)
	if err != nil {
		return Feed{}, err
	}
	return Feed{
		Readings:    readings,
		Stations:    stations,
		RetrievedAt: retrieved,
		AgeSeconds:  res.AgeSeconds,
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only, so text mode never repeats itself and never shows English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El portal de datos abiertos de la Generalitat bloqueó la consulta de la calidad del aire.",
	httpx.ErrTypeRateLimited:         "El portal de datos abiertos de la Generalitat pide esperar: la calidad del aire recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El portal de datos abiertos de la Generalitat no responde bien para la calidad del aire ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión para consultar la calidad del aire ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión para consultar la calidad del aire ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos de la calidad del aire en caché.",
	httpx.ErrTypeCanceled:            "La consulta de la calidad del aire se canceló.",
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
