package app

import (
	"context"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/normativa"
)

// RegsSearchQuery is the query of `regs search TEXT [--kind] [--area]`
// (NORM-04): the free text over the local article index, narrowed by the kind
// and the area of the norm.
type RegsSearchQuery struct {
	// Text is what the person types; an empty text is a usage error.
	Text string
	// Kind and Area narrow the hits by the norm they belong to.
	Kind string
	Area string
	// Limit caps the number of hits; zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags of §5.2. The search
	// reads the local index, so Offline never changes what it answers.
	Refresh bool
	Offline bool
}

// RegsHit is one article the local index matched: the norm it belongs to, the
// article and the fragment around the match.
type RegsHit struct {
	RegulationID string
	Title        string
	Kind         string
	Area         string
	Number       string
	Heading      string
	Path         string
	Fragment     string
}

// RegsSearchResult holds the hits and the meta of the answer (§6.1).
type RegsSearchResult struct {
	Hits []RegsHit
	Meta output.Meta
}

// regsSearchEmptyNotice is what an empty index says: the search reads what
// `regs sync` wrote, so an empty answer without that hint would look like
// "the ordinance does not say it".
var regsSearchEmptyNotice = "La búsqueda lee el índice local: si no hay resultados, ejecuta `alicante regs sync` para llenarlo."

// RegsSearch answers the local full-text search over the articles the sync
// indexed (NORM-04). It never touches the network: the index is the source.
func (a *App) RegsSearch(ctx context.Context, q RegsSearchQuery) (RegsSearchResult, error) {
	_ = ctx
	if q.Text == "" {
		return RegsSearchResult{}, errs.New(errs.TypeUsage, "Falta el texto a buscar: `alicante normativa search \"terrazas ruido\"`. La búsqueda va sobre el índice local, así que ejecuta antes `alicante normativa sync`.")
	}
	if q.Area != "" && !validRegsArea(q.Area) {
		return RegsSearchResult{}, errs.Newf(errs.TypeUsage, "El filtro --area %q no es una de las áreas del listado de normativa: las áreas documentadas son %s.", q.Area, strings.Join(normativa.Areas, ", "))
	}
	if q.Kind != "" && !regsKinds[model.RegulationKind(q.Kind)] {
		return RegsSearchResult{}, errs.Newf(errs.TypeUsage, "El filtro --kind %q no es un tipo de la norma: los tipos válidos son ordenanza_fiscal, ordenanza, reglamento, estatutos, instruccion, criterio_urbanistico, decreto y otra.", q.Kind)
	}
	if q.Limit < 0 {
		return RegsSearchResult{}, limitError()
	}
	index, err := a.localIndex()
	if err != nil {
		return RegsSearchResult{}, err
	}
	raw, err := index.SearchArticlesIn(q.Text, q.Kind, q.Area, q.Limit)
	if err != nil {
		return RegsSearchResult{}, err
	}
	hits := make([]RegsHit, 0, len(raw))
	for _, hit := range raw {
		title, kind, area, found, err := index.RegulationKindArea(hit.RegulationID)
		if err != nil {
			return RegsSearchResult{}, err
		}
		if !found {
			// A hit whose norm row is gone belongs to no answer: the index
			// is written in one transaction, so this cannot happen without
			// something having removed the row underneath.
			continue
		}
		hits = append(hits, RegsHit{
			RegulationID: hit.RegulationID,
			Title:        title,
			Kind:         kind,
			Area:         area,
			Number:       hit.ArticleNumber,
			Heading:      hit.Heading,
			Path:         hit.Path,
			Fragment:     hit.Fragment,
		})
	}
	meta := output.Meta{
		Source:      normativa.SourceID,
		SourceURL:   normativa.IndexURL,
		RetrievedAt: a.now().Format(time.RFC3339),
		Attribution: attribution,
	}
	if len(hits) == 0 {
		meta.Notice = &regsSearchEmptyNotice
	}
	meta = meta.WithAge(a.now())
	return RegsSearchResult{Hits: hits, Meta: meta}, nil
}
