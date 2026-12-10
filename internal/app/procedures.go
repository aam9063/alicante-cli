package app

import (
	"context"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/tramites"
)

// ProceduresSource is the fetch interface of the tramites the use case needs;
// the real implementation lives in internal/source/tramites.
type ProceduresSource interface {
	Catalog(ctx context.Context, q tramites.Query) (tramites.Catalog, error)
	Sheet(ctx context.Context, e tramites.Entry, q tramites.Query) (tramites.Sheet, error)
}

const (
	// catalogBaseEnv is the environment variable the fetch harness uses to
	// point the catalog source at a local fixture server (AGENTS.md §2).
	catalogBaseEnv = "ALICANTE_BASE_URL_TRAMITES"
	// portalBaseEnv points the ficha fetches at a local fixture server.
	portalBaseEnv = "ALICANTE_BASE_URL_TRAMITES_PORTAL"
)

// handoffInstructions is the instruction of §6.4, verbatim: the person opens
// the link and identifies, this program never does it (P-10).
const handoffInstructions = "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti."

// ProceduresQuery is the query of `procedures search` (§5.1, §5.2).
type ProceduresQuery struct {
	// Text is the positional TEXT of §5.1: a plain case-insensitive filter
	// over the title, never a regex.
	Text string
	// Area is --area: a plain case-insensitive filter over the epigrafe the
	// catalog groups the procedure under.
	Area string
	// Grep is the common --grep flag: the same plain-text filter as Text.
	Grep string
	// Limit caps the number of procedures returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// ProceduresResult holds the procedures with their response meta (§6.1).
type ProceduresResult struct {
	Procedures []model.Procedure
	Meta       output.Meta
}

// ProcedureQuery is the query of `procedures show ID` (§5.1).
type ProcedureQuery struct {
	// ID is the identifier `search` reports: the node number of the ficha or
	// the link of a catalog entry that points straight at a service.
	ID string
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// ProcedureResult holds the ficha with its response meta (§6.1).
type ProcedureResult struct {
	Procedure model.Procedure
	Meta      output.Meta
}

// WithProceduresSource replaces the tramites source (tests).
func WithProceduresSource(s ProceduresSource) Option {
	return func(a *App) { a.tramites = s }
}

// Procedures lists the catalog of trámites: one polite fetch of the catalog
// (P-06), the entries filtered by the query, and the meta block with source,
// freshness and cache state (P-05, P-08). The fichas are not consulted here:
// the catalog is the index, so the fields a sheet carries stay null until
// `procedures show` asks for one (P-04). An empty result after filtering is a
// success, never an error.
func (a *App) Procedures(ctx context.Context, q ProceduresQuery) (ProceduresResult, error) {
	cat, err := a.tramites.Catalog(ctx, tramites.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return ProceduresResult{}, err
	}
	procedures := make([]model.Procedure, 0, len(cat.Entries))
	for _, e := range cat.Entries {
		p := catalogProcedure(e, cat.RetrievedAt)
		if !procedureMatches(p, q) {
			continue
		}
		procedures = append(procedures, p)
		if q.Limit > 0 && len(procedures) >= q.Limit {
			break
		}
	}
	meta := output.Meta{
		Source:      tramites.SourceID,
		SourceURL:   tramites.CatalogURL,
		RetrievedAt: cat.RetrievedAt.Format(time.RFC3339),
		Stale:       cat.Stale,
		Attribution: attribution,
	}
	return ProceduresResult{Procedures: procedures, Meta: meta.WithAge(a.now())}, nil
}

// Procedure returns the ficha of one catalog entry: the catalog gives the
// area (the epigrafe the entry is grouped under), the sheet gives the rest.
// What the sheet does not give stays null (P-04); the handoff of §6.4 is
// derived from what the sheet shows, never by opening the tramitador (P-10).
func (a *App) Procedure(ctx context.Context, q ProcedureQuery) (ProcedureResult, error) {
	if q.ID == "" {
		return ProcedureResult{}, errs.New(errs.TypeUsage, "Indica el identificador del trámite: ejecuta `alicante procedures search` para verlo.")
	}
	tq := tramites.Query{Refresh: q.Refresh, Offline: q.Offline}
	cat, err := a.tramites.Catalog(ctx, tq)
	if err != nil {
		return ProcedureResult{}, err
	}
	entry := -1
	for i := range cat.Entries {
		if cat.Entries[i].ID == q.ID {
			entry = i
			break
		}
	}
	if entry < 0 {
		return ProcedureResult{}, errs.Newf(errs.TypeNotFound, "No hay ningún trámite con el identificador «%s» en el catálogo: ejecuta `alicante procedures search` para ver los que hay.", q.ID)
	}
	sheet, err := a.tramites.Sheet(ctx, cat.Entries[entry], tq)
	if err != nil {
		return ProcedureResult{}, err
	}
	if sheet.RetrievedAt.IsZero() {
		// A ficha derived from the catalog row (the direct tramitador links
		// the catalog gives, never fetched: L3) carries the data time of the
		// catalog it came from, the only fetch this row needed.
		sheet.RetrievedAt = cat.RetrievedAt
	}
	meta := output.Meta{
		Source:      tramites.SourceID,
		SourceURL:   sheet.URL,
		RetrievedAt: sheet.RetrievedAt.Format(time.RFC3339),
		Stale:       sheet.Stale,
		Attribution: attribution,
	}
	return ProcedureResult{Procedure: sheetProcedure(cat.Entries[entry], sheet), Meta: meta.WithAge(a.now())}, nil
}

// catalogProcedure normalizes one catalog row into a model.Procedure: the
// area of the epigrafe, the title of the catalog link, and the online link
// only when the catalog itself points straight at the tramitador.
func catalogProcedure(e tramites.Entry, retrievedAt time.Time) model.Procedure {
	area := e.Area
	p := model.Procedure{
		Base: model.Base{
			ID:          e.ID,
			Source:      tramites.SourceID,
			SourceURL:   e.URL,
			RetrievedAt: retrievedAt,
		},
		Title: e.Title,
		Area:  &area,
	}
	if e.Tramitador {
		online := e.URL
		p.OnlineURL = &online
		p.Auth, p.Handoff = authAndHandoff(p.OnlineURL, true, nil)
	}
	return p
}

// sheetProcedure merges one catalog entry with its sheet: the area comes from
// the catalog grouping, the title from the sheet (the ficha is the canonical
// record), and every sheet field the page gives. What neither gives stays
// null (P-04).
func sheetProcedure(e tramites.Entry, s tramites.Sheet) model.Procedure {
	area := e.Area
	p := model.Procedure{
		Base: model.Base{
			ID:          e.ID,
			Source:      tramites.SourceID,
			SourceURL:   s.URL,
			RetrievedAt: s.RetrievedAt,
		},
		Title:       s.Title,
		Area:        &area,
		Description: s.Description,
		Documents:   s.Documents,
		Places:      s.Places,
		OnlineURL:   s.OnlineURL,
	}
	p.Auth, p.Handoff = authAndHandoff(p.OnlineURL, s.Tramitador, s.CertRequired)
	return p
}

// authAndHandoff derives the identification of a procedure from what the page
// shows (T3): a tramitador link of the sede means the person identifies with
// Cl@ve or certificate, so the handoff of §6.4 carries both methods and the
// verbatim instructions; no online link means auth none and no handoff; any
// other online link earns only the certificate field of the sheet, and stays
// null when the sheet does not even give that. Nothing here opens the
// tramitador: the link travels as data for the person (P-10).
func authAndHandoff(online *string, tramitador bool, certRequired *bool) (*model.ProcedureAuth, *output.Handoff) {
	switch {
	case online == nil:
		none := model.AuthNone
		return &none, nil
	case tramitador:
		clave := model.AuthClave
		h := output.NewHandoff(*online, handoffInstructions,
			[]string{output.MethodClave, output.MethodCertificate}, output.LevelHigh, output.ClaveUnknown)
		return &clave, &h
	case certRequired != nil && *certRequired:
		certificate := model.AuthCertificate
		return &certificate, nil
	default:
		return nil, nil
	}
}

// procedureMatches applies the query to a catalog row: --area over the
// epigrafe, then the plain-text filters over the title.
func procedureMatches(p model.Procedure, q ProceduresQuery) bool {
	if q.Area != "" && !containsFold(derefString(p.Area), q.Area) {
		return false
	}
	if q.Text != "" && !containsFold(p.Title, q.Text) {
		return false
	}
	if q.Grep != "" && !containsFold(p.Title, q.Grep) {
		return false
	}
	return true
}

// containsFold is a plain-text contains, insensitive to case; it is never a
// regular expression (§5.2).
func containsFold(haystack, needle string) bool {
	return strings.Contains(strings.ToLower(haystack), strings.ToLower(needle))
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
