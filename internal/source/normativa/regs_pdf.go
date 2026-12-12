package normativa

// This file fetches one norma ficha together with its PDF and turns both
// into the full Regulation of ARRANQUE §4 (task T1), plus the walk that
// fills the local index (`regs sync`, task T3). The PDF download, its
// sha256 and the text extraction belong here: internal/pdftext (NORM-02)
// receives the bytes and answers text, articles and quality, and this
// package maps them onto the §4 vocabulary. The politeness of the walk is
// P-06: one request at a time and the portal's `Crawl-delay: 10` before a
// request that follows a network hit, never before one that follows a cache
// hit.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// PDFTTL is the cache freshness window of a norma PDF (§7.2): the same 24 h
// window the ficha serves, because the file changes only when the area
// publishes a new version.
const PDFTTL = 24 * time.Hour

// PageDelay is the wait between two requests of the walk: the portal's
// robots.txt states `Crawl-delay: 10` and the signed legal row of SRC-NORMA
// names it (P-06), so a walk of the listing waits like the site asks.
const PageDelay = 10 * time.Second

// cacheNamespacePDF is the cache namespace of the PDF downloads inside
// internal/httpx.
const cacheNamespacePDF = "normativa-pdf"

// RegulationFetch is the outcome of reading one ficha and its PDF: the
// Regulation with the PDF-only fields plus the extraction mark (T1). The
// mark travels outside the Regulation because the §4 contract does not
// carry it (S8: the schema is a contract, changes go in a PR aparte).
type RegulationFetch struct {
	// Reg is the normalized norm, with approval, bulletin, in-force day,
	// pdf_url, sha256 and the articles the text gave.
	Reg model.Regulation
	// Quality is the extraction mark of the PDF: ok, low or none
	// (pdftext.Quality as a plain string for the layers above).
	Quality string
	// Engine is the engine that produced the text.
	Engine string
	// LowReason explains a low mark, in Spanish for the person reading.
	LowReason string
	// FromCache says the PDF body came from the in-process cache.
	FromCache bool
}

// pdfFetchURL rewrites the canonical PDF URL against the base the client was
// built with, so a fetch harness (ALICANTE_BASE_URL_NORMATIVA) serves the
// PDF too. The path is the identity of the file: in production the base is
// the canonical host itself, so the URL is unchanged.
func (c *Client) pdfFetchURL(canonical string) string {
	u, err := url.Parse(canonical)
	if err != nil || u.Path == "" {
		return canonical
	}
	fetch := c.base + u.Path
	if u.RawQuery != "" {
		fetch += "?" + u.RawQuery
	}
	return fetch
}

// FetchRegulation reads one norma ficha and its PDF and answers the full
// Regulation (S3, S4): the publication block that only lives inside the PDF
// (T2), the articles of the text and the extraction mark. A PDF without a
// text layer is not a failure: the answer carries the file identity (pdf_url,
// sha256), quality none and links the original (SPIKE-03 §5).
func (c *Client) FetchRegulation(ctx context.Context, q FichaQuery) (RegulationFetch, error) {
	ficha, err := c.FetchFicha(ctx, q)
	if err != nil {
		return RegulationFetch{}, err
	}
	return c.regulationFromFicha(ctx, ficha, "", FichaQuery{Refresh: q.Refresh, Offline: q.Offline})
}

// regulationFromFicha downloads the first PDF of the ficha, hashes and
// extracts it, and assembles the Regulation. The area argument is the stamp
// the listing walk carried; empty means the first Clasificación of the
// ficha answers (S7).
func (c *Client) regulationFromFicha(ctx context.Context, ficha Ficha, area string, q FichaQuery) (RegulationFetch, error) {
	pdf := ficha.PDFs[0]
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespacePDF,
		URL:          c.pdfFetchURL(pdf.URL),
		TTL:          PDFTTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return RegulationFetch{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return RegulationFetch{}, fichaChanged(fmt.Sprintf("HTTP %d en el PDF de la norma %s", res.StatusCode, pdf.URL))
	}
	sum := sha256.Sum256(res.Body)
	sha := hex.EncodeToString(sum[:])
	retrievedAt := res.RetrievedAt.Truncate(time.Second)

	kind, subkind, ok := RegulationKind(ficha.Type, ficha.Subtype)
	if !ok {
		return RegulationFetch{}, fichaChanged(fmt.Sprintf("la ficha de la norma lleva el tipo «%s > %s», fuera de la tabla de tipos de ARRANQUE §4", ficha.Type, ficha.Subtype))
	}
	reg := model.Regulation{
		Base: model.Base{
			ID:          ficha.ID,
			Source:      SourceID,
			SourceURL:   ficha.SourceURL,
			RetrievedAt: retrievedAt,
		},
		Title: ficha.Title,
		Kind:  kind,
	}
	if subkind != "" {
		reg.Subkind = &subkind
	}
	areaSlug := area
	if areaSlug == "" && len(ficha.Areas) > 0 {
		areaSlug = ficha.Areas[0].Slug
	}
	if areaSlug != "" {
		reg.Area = &areaSlug
	}
	pdfURL := pdf.URL
	reg.PDFURL = &pdfURL
	reg.SHA256 = &sha

	ex, err := pdftext.Extract(bytes.NewReader(res.Body), int64(len(res.Body)))
	if err != nil && !errors.Is(err, pdftext.ErrNoTextLayer) {
		return RegulationFetch{}, errs.Newf(errs.TypeSourceChanged, "El PDF de la norma %s ya no se puede leer como un PDF de texto: %v", ficha.Slug, err)
	}
	fetch := RegulationFetch{Reg: reg, FromCache: res.FromCache}
	if err != nil {
		// ErrNoTextLayer: a scanned PDF. The file identity above stands;
		// there is no text, no articles and no publication block to read.
		fetch.Quality = string(pdftext.QualityNone)
		return fetch, nil
	}
	fetch.Quality = string(ex.Quality)
	fetch.Engine = ex.Engine
	fetch.LowReason = ex.LowReason
	facts := parseRegulationText(ex.Text)
	fetch.Reg.ApprovedBy = facts.ApprovedBy
	fetch.Reg.ApprovedAt = facts.ApprovedAt
	fetch.Reg.Bulletin = facts.Bulletin
	fetch.Reg.InForceFrom = facts.InForceFrom
	fetch.Reg.Articles = articlesOf(reg, ex)
	return fetch, nil
}

// articlesOf maps the a posteriori partition of internal/pdftext onto the
// §4 Article: every numbered article carries its own base (id, source,
// source_url, retrieved_at) and its regulation_id. An article the partition
// cannot number stays out: the §4 contract requires the number and the
// partition never invents one (P-04).
func articlesOf(reg model.Regulation, ex *pdftext.Extraction) []model.Article {
	articles := make([]model.Article, 0, len(ex.Articles))
	for _, a := range ex.Articles {
		if a.Number == nil {
			continue
		}
		number := strings.TrimSpace(*a.Number)
		if number == "" {
			continue
		}
		articles = append(articles, model.Article{
			Base: model.Base{
				ID:          reg.ID + "#" + number,
				Source:      reg.Source,
				SourceURL:   reg.SourceURL,
				RetrievedAt: reg.RetrievedAt,
			},
			RegulationID: reg.ID,
			Number:       number,
			Heading:      a.Heading,
			Text:         a.Text,
			Path:         a.Path,
		})
	}
	return articles
}

// SyncQuery carries the fetch policy flags of §5.2 the walk honours.
type SyncQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// SyncSummary is what the walk reports (T3): the unique norms it saw and how
// many were downloaded, skipped and failed.
type SyncSummary struct {
	// Pages is how many listing pages the walk read (front page + areas).
	Pages int
	// Total is the number of unique norms the walk saw.
	Total int
	// Downloaded is how many were fetched and indexed.
	Downloaded int
	// Skipped is how many were already indexed with the same content.
	Skipped int
	// Failed is how many could not be read (ficha, PDF or extraction).
	Failed int
}

// RegsIndexSink is what the walk needs from the index layer: the store
// belongs to the use-case layer (internal/app), so the walk asks instead of
// writing.
type RegsIndexSink interface {
	// Indexed reports whether the norm is already indexed with the same PDF
	// file (the same identity, hence the same sha256).
	Indexed(id, pdfURL string) (bool, error)
	// Put indexes one norm with its articles and reports whether the store
	// already held the same sha256 (T3: incremental por sha256).
	Put(norm model.Regulation) (already bool, err error)
}

// entryArea pairs one listing row with the area page it came from.
type entryArea struct {
	entry ListEntry
	area  string
}

// SyncList walks the listing (the front page and every area filter, S7),
// downloads and indexes one norm at a time and reports the counts (T3).
// Before each download it asks the sink whether the norm is already indexed,
// so a second pass downloads nothing. Before a request that follows a
// network hit it waits the portal's crawl delay (P-06); one that follows a
// cache hit waits nothing. A blocked or rate-limited ficha aborts the walk:
// P-06 forbids hammering a portal that answers 403 or 429.
func (c *Client) SyncList(ctx context.Context, q SyncQuery, sink RegsIndexSink) (SyncSummary, error) {
	summary := SyncSummary{}
	pending := false // the previous request hit the network: the next waits

	wait := func() {
		if pending {
			c.sleep(PageDelay)
			pending = false
		}
	}

	seen := map[string]int{} // id → index into order, dedup of the walk
	order := make([]entryArea, 0, 154)
	for _, area := range append([]string{""}, Areas...) {
		wait()
		listing, err := c.FetchList(ctx, Query{Area: area, Refresh: q.Refresh, Offline: q.Offline})
		pending = !listing.FromCache
		if err != nil {
			return SyncSummary{}, err
		}
		summary.Pages++
		for _, entry := range listing.Entries {
			at, ok := seen[entry.ID]
			if ok {
				// The front listing and the area pages overlap: keep the
				// area-stamped version of the same norm (S7).
				if listing.Area != "" && order[at].area == "" {
					order[at].entry = entry
					order[at].area = listing.Area
				}
				continue
			}
			seen[entry.ID] = len(order)
			order = append(order, entryArea{entry: entry, area: listing.Area})
		}
	}
	summary.Total = len(order)

	for _, ea := range order {
		wait()
		ficha, err := c.FetchFicha(ctx, FichaQuery{Slug: ea.entry.Slug, Refresh: q.Refresh, Offline: q.Offline})
		pending = !ficha.FromCache
		if err != nil {
			if abortsWalk(err) {
				return SyncSummary{}, err
			}
			summary.Failed++
			continue
		}
		pdfURL := ""
		if len(ficha.PDFs) > 0 {
			pdfURL = ficha.PDFs[0].URL
		}
		indexed, err := sink.Indexed(ficha.ID, pdfURL)
		if err == nil && indexed {
			summary.Skipped++
			continue
		}
		wait()
		fetch, err := c.regulationFromFicha(ctx, ficha, ea.area, FichaQuery{Refresh: q.Refresh, Offline: q.Offline})
		pending = !fetch.FromCache
		if err != nil {
			summary.Failed++
			continue
		}
		already, err := sink.Put(fetch.Reg)
		if err != nil {
			summary.Failed++
			continue
		}
		if already {
			summary.Skipped++
			continue
		}
		summary.Downloaded++
	}
	return summary, nil
}

// abortsWalk reports whether one ficha failure must stop the whole walk: a
// block or a rate limit means the portal asked us to stop (P-06), never to
// walk faster.
func abortsWalk(err error) bool {
	var e *errs.Error
	if !errors.As(err, &e) {
		return false
	}
	return e.Type == errs.TypeBlocked || e.Type == errs.TypeRateLimited
}
