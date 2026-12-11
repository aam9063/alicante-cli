package normativa

// This file is the client of the iniciativas listing (SRC-PROY, task
// NORM-05): the single w3.alicante.es page that carries the projects of
// regulations from the current ROP. It shares the polite fetch policy of the
// source (P-06: one request per cache window, no retry of a block, the
// honest User-Agent) and is the only place that reaches this page: every
// other package goes through it via internal/app (AGENTS.md §5.1).

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/httpx"
)

// DraftsSourceID is the source identifier of the iniciativas listing in
// docs/ARRANQUE.md §2 (SRC-PROY).
const DraftsSourceID = "SRC-PROY"

// DraftsHost is the host of the iniciativas listing (SPIKE-URB-PROY §2.2).
const DraftsHost = "https://w3.alicante.es"

// draftsPath is the path of the listing: one single page with the 65
// initiatives of the current ROP, without pagination.
const draftsPath = "/ayuntamiento/iniciativas-normativas/"

// DraftsURL is the canonical URL of the listing: the identity the cache,
// the attribution and the legal row name (S4).
const DraftsURL = DraftsHost + draftsPath

// ProjectBaseEnv is the environment variable the fetch harness sets to point
// the iniciativas listing at a local fixture server (AGENTS.md §2: `make
// e2e`). The client reads it here because the composition root builds one
// client for the two hosts of this source together.
const ProjectBaseEnv = "ALICANTE_BASE_URL_PROYECTOS"

// DraftsTTL is the cache freshness window of the listing: the same hour the
// other w3 listing (oposiciones) keeps, so a person checking a deadline of
// exposición pública does not read an old page.
const DraftsTTL = time.Hour

// cacheNamespaceDrafts is the cache namespace of the listing inside
// internal/httpx.
const cacheNamespaceDrafts = "normativa-proyectos"

// WithDraftsBase points the iniciativas listing at another host. The
// composition root reads the environment (the fetch harness sets it) and
// passes it here, so this package never looks at the environment itself.
func (c *Client) WithDraftsBase(base string) *Client {
	if base = strings.TrimRight(base, "/"); base != "" {
		c.draftsBase = base
	}
	return c
}

// DraftsQuery carries the fetch policy flags of §5.2 the client honours.
type DraftsQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// DraftsListing is the parsed outcome of one fetch, with the freshness data
// the response envelope needs (P-08). The initiatives arrive in page order.
type DraftsListing struct {
	SourceURL   string
	Entries     []DraftEntry
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// FetchDrafts performs one polite fetch of the iniciativas listing and
// parses it: one request per cache window at most (P-06, S7 — the w3 host
// publishes no robots.txt, so the courtesy stays in the code). A non-2xx
// answer or a body that no longer matches the documented shape is a changed
// web: the fetch stops with source_changed, never with a shorter list.
func (c *Client) FetchDrafts(ctx context.Context, q DraftsQuery) (DraftsListing, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespaceDrafts,
		URL:          c.draftsBase + draftsPath,
		TTL:          DraftsTTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: allowedHosts(c.draftsBase),
	})
	if err != nil {
		return DraftsListing{}, mapDraftsFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return DraftsListing{}, draftsChanged(fmt.Sprintf("HTTP %d en el listado de iniciativas (%s)", res.StatusCode, DraftsURL))
	}
	entries, err := parseDrafts(res.Body)
	if err != nil {
		return DraftsListing{}, err
	}
	return DraftsListing{
		SourceURL:   DraftsURL,
		Entries:     entries,
		RetrievedAt: res.RetrievedAt.Truncate(time.Second),
		AgeSeconds:  res.AgeSeconds,
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}

// draftsFetchMessages is the one-sentence Spanish message of each classified
// fetch failure of the iniciativas listing, for the person reading the
// terminal. The technical cause stays in Detail only.
var draftsFetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El portal bloqueó la consulta de los proyectos de reglamentos.",
	httpx.ErrTypeOutsideSede:         "El listado de iniciativas lleva a un servidor ajeno al portal: la consulta se ha detenido antes de salir.",
	httpx.ErrTypeRateLimited:         "El portal pide esperar: el listado de iniciativas recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El portal no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el portal del Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del listado de iniciativas en caché.",
	httpx.ErrTypeCanceled:            "La consulta del listado de iniciativas se canceló.",
}

// mapDraftsFetchError translates the classified HTTP failures of
// internal/httpx into the typed errors of internal/errs for this surface.
func mapDraftsFetchError(err error) error {
	return mapFetchErr(draftsFetchMessages, err)
}
