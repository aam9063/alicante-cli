package normativa

// This file fetches the contents page of the municipal urban planning
// regulations (SRC-URB, docs/ARRANQUE.md §2): the Drupal page of contents
// at /es/contenidos/normativa-urbanistica-municipal that links the 33 fichas
// of the section. It shares the client, the polite fetch policy of P-06 and
// the ficha parser with the listing of SRC-NORMA, because urbanismo are
// pages of the same portal in the same Drupal shape (SPIKE-URB-PROY §3); the
// signed legal row of SRC-URB names this shared package (docs/legal.md).

import (
	"context"
	"fmt"
	"time"

	"github.com/aam9063/alicante-cli/internal/httpx"
)

// UrbanSourceID is the source identifier of the section in docs/legal.md
// (SRC-URB).
const UrbanSourceID = "SRC-URB"

// UrbanListURL is the canonical URL of the contents page: the identity the
// cache, the attribution and the legal row name (S3).
const UrbanListURL = "https://www.alicante.es/es/contenidos/normativa-urbanistica-municipal"

// UrbanListPath is the path of the contents page on the portal.
const UrbanListPath = "/es/contenidos/normativa-urbanistica-municipal"

// UrbanListTTL is the cache freshness window of the contents page: the same
// 24 h window the rest of this source serves.
const UrbanListTTL = 24 * time.Hour

// cacheNamespaceUrbanList is the cache namespace of the contents page inside
// internal/httpx, its own so it never serves the regs listing.
const cacheNamespaceUrbanList = "normativa-urban-listado"

// UrbanQuery carries the fetch policy flags of §5.2 the fetch honours.
type UrbanQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// UrbanListing is the parsed outcome of one contents page fetch, with the
// freshness data the response envelope needs (P-08).
type UrbanListing struct {
	SourceURL   string
	Entries     []UrbanEntry
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// FetchUrbanList performs one polite fetch of the contents page and parses
// it: one request per cache window at most (P-06). A non-2xx answer or a
// body that no longer matches the documented shape is a changed web: the
// fetch stops with source_changed, never with a shorter list.
func (c *Client) FetchUrbanList(ctx context.Context, q UrbanQuery) (UrbanListing, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespaceUrbanList,
		URL:          c.base + UrbanListPath,
		TTL:          UrbanListTTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return UrbanListing{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return UrbanListing{}, urbanChanged(fmt.Sprintf("HTTP %d en el listado de normativa urbanística (%s)", res.StatusCode, UrbanListURL))
	}
	entries, err := parseUrbanList(res.Body)
	if err != nil {
		return UrbanListing{}, err
	}
	return UrbanListing{
		SourceURL:   UrbanListURL,
		Entries:     entries,
		RetrievedAt: res.RetrievedAt.Truncate(time.Second),
		AgeSeconds:  res.AgeSeconds,
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}
