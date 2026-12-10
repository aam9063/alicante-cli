package app

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/oposiciones"
)

// JobsSource is the fetch interface of the oposiciones listing the use case
// needs; the real implementation lives in internal/source/oposiciones.
type JobsSource interface {
	Fetch(ctx context.Context, q oposiciones.Query) (oposiciones.Listing, error)
}

// jobsBaseURLEnv is the environment variable the fetch harness uses to point
// the oposiciones source at a local fixture server (AGENTS.md §2: `make
// e2e`).
const jobsBaseURLEnv = "ALICANTE_BASE_URL_OPOSICIONES"

// jobsAttribution is the attribution every response of the Ayuntamiento
// carries (P-05); it is the same const the edictos use case holds, but each
// file keeps its own so no use case reaches into another's file.
const jobsAttribution = "Ayuntamiento de Alicante"

// JobsQuery is the query of the `jobs list` command (§5.1). The filters
// apply together; an empty value means no filter.
type JobsQuery struct {
	// Year is --year: only the calls of that convocatoria year (the anyo of
	// the card link, never the OEP year of the ficha).
	Year int
	// Status is --status: a normalized token of model.JobCallStates.
	Status string
	// Group is --group: the group of the card, A1...OAP.
	Group string
	// Shift is --shift: a normalized token of the shift vocabulary.
	Shift string
	// Open is --open: only the calls whose current state is an open plazo de
	// instancias, the only state in which a person can still apply.
	Open bool
	// Grep is a plain-text filter over the title, never a regex (§5.2).
	Grep string
	// Limit caps the number of calls returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// JobsResult holds the calls with their response meta (§6.1).
type JobsResult struct {
	Jobs []model.JobCall
	Meta output.Meta
}

// WithJobsSource replaces the oposiciones source (tests).
func WithJobsSource(s JobsSource) Option {
	return func(a *App) { a.jobs = s }
}

// New needs the oposiciones client too: this builder mirrors the one of
// notices.go, so both sources answer through the same App.
func jobsClient(version string) JobsSource {
	return oposiciones.NewClient(os.Getenv(jobsBaseURLEnv), version)
}

// Jobs lists the convocatorias of the listing: one polite fetch (P-06), the
// calls filtered by the query, and the meta block with source, freshness
// and cache state (P-05, P-08). An empty result after filtering is a
// success, never an error.
func (a *App) Jobs(ctx context.Context, q JobsQuery) (JobsResult, error) {
	if err := q.validate(); err != nil {
		return JobsResult{}, err
	}
	listing, err := a.jobs.Fetch(ctx, oposiciones.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return JobsResult{}, err
	}
	meta := output.Meta{
		Source:      oposiciones.SourceID,
		SourceURL:   oposiciones.ListURL,
		RetrievedAt: listing.RetrievedAt.Format(time.RFC3339),
		Stale:       listing.Stale,
		Attribution: jobsAttribution,
	}
	meta = meta.WithAge(a.now())
	return JobsResult{Jobs: filterJobs(listing.Calls, q), Meta: meta}, nil
}

// validate rejects the query values the closed vocabularies do not know:
// an unknown --status or --shift is a usage error that names the valid
// values, never a silently empty answer.
func (q JobsQuery) validate() error {
	if q.Limit < 0 {
		return errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	if q.Status != "" && !jobCallStateKnown(q.Status) {
		return errs.Newf(errs.TypeUsage, "El estado --status %q no es válido: usa uno de: %s.", q.Status, strings.Join(model.JobCallStates(), ", "))
	}
	if q.Group != "" && !jobCallGroupKnown(q.Group) {
		return errs.Newf(errs.TypeUsage, "El grupo --group %q no es válido: usa uno de: %s.", q.Group, strings.Join(jobCallGroups(), ", "))
	}
	if q.Shift != "" && !jobCallShiftKnown(q.Shift) {
		return errs.Newf(errs.TypeUsage, "El turno --shift %q no es válido: usa uno de: %s.", q.Shift, strings.Join(jobCallShifts(), ", "))
	}
	return nil
}

// jobCallGroups lists the groups the convocatorias listing publishes
// (SPIKE-04 §7), for the filter messages that name the valid values. The
// source publishes no other group, so nothing else filters here.
func jobCallGroups() []string {
	return []string{"A1", "A2", "B", "C1", "C2", "OAP"}
}

// jobCallGroupKnown reports whether the value is one of the groups above.
func jobCallGroupKnown(group string) bool {
	for _, g := range jobCallGroups() {
		if g == group {
			return true
		}
	}
	return false
}

// jobCallStateKnown reports whether the token is one of the publication
// states of the model.
func jobCallStateKnown(token string) bool {
	for _, s := range model.JobCallStates() {
		if s == token {
			return true
		}
	}
	return false
}

// jobCallShifts lists every shift token the convocatorias listing can
// carry (SPIKE-04 §7), for the filter messages that name the valid values.
// The model keeps the token diversidad_funcional for the future pools
// source (bolsas, OPO-03), but no card of this listing can ever produce it,
// so accepting it here could only return zero: it is not valid for this
// filter (review round of OPO-01).
func jobCallShifts() []string {
	return []string{
		string(model.ShiftLibre),
		string(model.ShiftPromocionInterna),
		string(model.ShiftPromocionInteradministrativa),
		string(model.ShiftMovilidad),
		string(model.ShiftEstabilizacion),
		string(model.ShiftLibreDiversidadFuncional),
		string(model.ShiftEstabilizacionDiversidadFuncional),
	}
}

// jobCallShiftKnown reports whether the token is one of the shifts above.
func jobCallShiftKnown(token string) bool {
	for _, s := range jobCallShifts() {
		if s == token {
			return true
		}
	}
	return false
}

// filterJobs applies the query to the listing order: year, state, group,
// shift, the open window, the plain-text grep and then the limit.
func filterJobs(calls []model.JobCall, q JobsQuery) []model.JobCall {
	out := make([]model.JobCall, 0, len(calls))
	for _, j := range calls {
		if q.Year != 0 && j.Year != q.Year {
			continue
		}
		if q.Status != "" && j.Status != q.Status {
			continue
		}
		if q.Group != "" && (j.Group == nil || *j.Group != q.Group) {
			continue
		}
		if q.Shift != "" && (j.Shift == nil || string(*j.Shift) != q.Shift) {
			continue
		}
		if q.Open && j.Status != model.JobCallStatePlazoInstancias {
			continue
		}
		if q.Grep != "" && !strings.Contains(strings.ToLower(j.Title), strings.ToLower(q.Grep)) {
			continue
		}
		out = append(out, j)
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
	}
	return out
}
