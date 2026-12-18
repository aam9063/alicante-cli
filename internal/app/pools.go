package app

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/bolsas"
)

// PoolsSource is the fetch interface of the bolsas source the use case
// needs; the real implementation lives in internal/source/bolsas. The
// listing answers `jobs pools` and the ficha of each bolsa carries its
// current state and its documents (OPO-03): one client, one source package,
// two pages of the same site.
type PoolsSource interface {
	Fetch(ctx context.Context, q bolsas.Query) (bolsas.Listing, error)
	FetchFicha(ctx context.Context, q bolsas.FichaQuery) (bolsas.Ficha, error)
}

// poolsBaseURLEnv is the environment variable the fetch harness uses to
// point the bolsas source at a local fixture server (AGENTS.md §2: `make
// e2e`).
const poolsBaseURLEnv = "ALICANTE_BASE_URL_BOLSAS"

// poolsAttribution is the attribution every response of the Ayuntamiento
// carries (P-05); each file keeps its own const so no use case reaches into
// another's file.
const poolsAttribution = "Ayuntamiento de Alicante"

// poolsFiltersNotice is the meta.notice of a filtered answer: the listing
// offers no filtering at the origin (SPIKE-04 §6 observes no pagination or
// selector), so --year and the text filter are applied over what was read,
// and the envelope says so (S7).
const poolsFiltersNotice = "La fuente no ofrece filtrado en el origen: los filtros --year y el texto se aplican sobre el listado leído."

// JobPoolsQuery is the query of the `jobs pools` command (§5.1). The filters
// the listing can really answer with the SPIKE-04 facts are the year and
// plain text; both apply over the read listing (S7).
type JobPoolsQuery struct {
	// Year is --year: only the bolsas of that convocatoria year (the anyo
	// of the card link).
	Year int
	// Grep is a plain-text filter over the title, never a regex (§5.2).
	Grep string
	// Limit caps the number of bolsas returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// JobPoolsResult holds the convocatorias with their response meta (§6.1).
// Every item is a convocatoria with year, title, state and documents; a
// bolsa is a list of people, and no item ever carries the people of the
// pool, their marks or their identifiers (S4).
type JobPoolsResult struct {
	Pools []model.JobCall
	Meta  output.Meta
}

// WithPoolsSource replaces the bolsas source (tests).
func WithPoolsSource(s PoolsSource) Option {
	return func(a *App) { a.pools = s }
}

// poolsClient builds the bolsas source for the composition root.
func poolsClient(version string) PoolsSource {
	return bolsas.NewClient(os.Getenv(poolsBaseURLEnv), version)
}

// JobPools answers `jobs pools` (OPO-03): one polite fetch of the listing
// (P-06), the ficha of each bolsa that survives the card filters — the
// ficha carries the state of the «Fase actual» heading and the documents
// the convocatoria publishes — and the meta block with source, freshness
// and cache state (P-05, P-08). An empty listing or an empty result after
// filtering is a success with its meta, never an error (S8).
func (a *App) JobPools(ctx context.Context, q JobPoolsQuery) (JobPoolsResult, error) {
	if q.Limit < 0 {
		return JobPoolsResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	listing, err := a.pools.Fetch(ctx, bolsas.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return JobPoolsResult{}, err
	}
	pools := make([]model.JobCall, 0, len(listing.Cards))
	for i := range listing.Cards {
		card := listing.Cards[i]
		if !poolCardMatches(card, q) {
			continue
		}
		if q.Limit > 0 && len(pools) >= q.Limit {
			break
		}
		if card.NConv == nil || card.IDConv == nil {
			return JobPoolsResult{}, errs.New(errs.TypeInternal, "La lista de bolsas trae una tarjeta sin su enlace de ficha.")
		}
		ficha, err := a.pools.FetchFicha(ctx, bolsas.FichaQuery{
			Year:    card.Year,
			NConv:   *card.NConv,
			IDConv:  *card.IDConv,
			Refresh: q.Refresh,
			Offline: q.Offline,
		})
		if err != nil {
			return JobPoolsResult{}, err
		}
		pool := card
		// The state and the documents of the answer come from the ficha,
		// the detailed page the command shows; the identity and the rest of
		// the fields come from the card, the same merge `jobs show` applies.
		pool.Status = ficha.Status
		pool.Documents = ficha.Documents
		pool.Base.SourceURL = bolsas.FichaURL(card.Year, *card.NConv, *card.IDConv)
		pool.Base.RetrievedAt = ficha.RetrievedAt
		pools = append(pools, pool)
	}
	meta := output.Meta{
		Source:      bolsas.SourceID,
		SourceURL:   bolsas.ListURL,
		RetrievedAt: listing.RetrievedAt.Format(time.RFC3339),
		Stale:       listing.Stale,
		Attribution: poolsAttribution,
	}
	if q.Year != 0 || q.Grep != "" {
		notice := poolsFiltersNotice
		meta.Notice = &notice
	}
	meta = meta.WithAge(a.now())
	return JobPoolsResult{Pools: pools, Meta: meta}, nil
}

// poolCardMatches applies the card filters of the query: the year of the
// card link and the plain-text grep over the title. Both are card fields,
// so they narrow the listing before any ficha is fetched (S7).
func poolCardMatches(card model.JobCall, q JobPoolsQuery) bool {
	if q.Year != 0 && card.Year != q.Year {
		return false
	}
	if q.Grep != "" && !strings.Contains(strings.ToLower(card.Title), strings.ToLower(q.Grep)) {
		return false
	}
	return true
}
