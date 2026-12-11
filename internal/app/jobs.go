package app

import (
	"context"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aam9063/alicante-cli/internal/config"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/oposiciones"
	"github.com/aam9063/alicante-cli/internal/store"
)

// JobsSource is the fetch interface of the oposiciones source the use cases
// need; the real implementation lives in internal/source/oposiciones. The
// listing answers `jobs list` and the ficha of one convocatoria answers
// `jobs show` (OPO-02): one client, one source package, two pages of the
// same site.
type JobsSource interface {
	Fetch(ctx context.Context, q oposiciones.Query) (oposiciones.Listing, error)
	FetchFicha(ctx context.Context, q oposiciones.FichaQuery) (oposiciones.Ficha, error)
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

// ---- `jobs show` (OPO-02) ----

// JobQuery is the query of the `jobs show YEAR/NCONV` command (§5.1). The
// identifier is two numbers separated by a slash, the YEAR and the NCONV the
// listing cards carry; the idconv of the triple is resolved here, never
// passed by the caller (S3).
type JobQuery struct {
	// Identifier is the YEAR/NCONV of the convocatoria.
	Identifier string
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// JobObservation is one state of a convocatoria that THIS program has
// observed, with the date of the observation (S5). It is never a state
// published by the Ayuntamiento: the publication dates belong to the source,
// the observed_at belongs to our readings.
type JobObservation struct {
	Status     string    `json:"status"`
	ObservedAt time.Time `json:"observed_at"`
}

// JobResult is the answer of `jobs show`: the ficha of the convocatoria with
// its documents, the observed history and the meta block (§6.1). Observed is
// false when this program has no earlier observations in store: the history
// then carries only the state of the current reading, and the output says so.
type JobResult struct {
	Job      model.JobCall
	History  []JobObservation
	Observed bool
	Meta     output.Meta
}

// JobStatusStore is the observed-history persistence `jobs show` reads and
// appends to: the job_status_history table of the local database (ARRANQUE
// §7.3). The real implementation lives in internal/store.
type JobStatusStore interface {
	AppendJobStatus(s store.JobStatusRow) error
	JobStatusHistory(jobYear int, nconv string) ([]store.JobStatusRow, error)
}

// storeJobStatus adapts *store.DB to the JobStatusStore interface.
type storeJobStatus struct {
	db *store.DB
}

func (s storeJobStatus) AppendJobStatus(r store.JobStatusRow) error {
	return s.db.AppendJobStatus(r)
}

func (s storeJobStatus) JobStatusHistory(jobYear int, nconv string) ([]store.JobStatusRow, error) {
	return s.db.JobStatusHistory(jobYear, nconv)
}

// WithJobStore replaces the observed-history store (tests).
func WithJobStore(s JobStatusStore) Option {
	return func(a *App) { a.jobStore = s }
}

// parseJobIdentifier splits a YEAR/NCONV identifier: two non-empty numeric
// parts separated by one slash. Anything else is a usage error that shows
// the expected shape (S9).
func parseJobIdentifier(id string) (int, string, error) {
	usage := func() (int, string, error) {
		return 0, "", errs.Newf(errs.TypeUsage,
			"El identificador %q no es válido: usa el formato AÑO/NCONV, por ejemplo `alicante jobs show 2025/34`.", id)
	}
	year, nconv, ok := strings.Cut(id, "/")
	if !ok || nconv == "" || strings.Contains(nconv, "/") {
		return usage()
	}
	if len(year) != 4 || !allDigits(year) || !allDigits(nconv) {
		return usage()
	}
	y, err := strconv.Atoi(year)
	if err != nil {
		return usage()
	}
	return y, nconv, nil
}

// allDigits reports whether the string is non-empty and only digits.
func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// localJobStore returns the observed-history store, opening the local
// database at the configured data path the first time a `jobs show` needs
// it: the file only appears when someone stores an observation (ARRANQUE
// §7.3). The data directory is created 0700 on first use, the same rule
// CORE-02 applies to the config and the profiles (P-07).
func (a *App) localJobStore() (JobStatusStore, error) {
	if a.jobStore != nil {
		return a.jobStore, nil
	}
	a.jobStoreOnce.Do(func() {
		paths, err := config.ResolvePaths(nil)
		if err != nil {
			e := errs.New(errs.TypeInternal, "No se pudo resolver la ruta de la base local: el historial de estados no está disponible.")
			e.Detail = err.Error()
			a.jobStoreErr = e
			return
		}
		if err := paths.EnsureDirs(); err != nil {
			e := errs.New(errs.TypeInternal, "No se pudo crear la carpeta de la base local del historial de estados.")
			e.Detail = err.Error()
			a.jobStoreErr = e
			return
		}
		db, err := store.Open(paths.DataPath)
		if err != nil {
			e := errs.New(errs.TypeInternal, "No se pudo abrir la base local del historial de estados.")
			e.Detail = err.Error()
			a.jobStoreErr = e
			return
		}
		a.jobStoreDB = db
		a.jobStore = storeJobStatus{db: db}
	})
	if a.jobStoreErr != nil {
		return nil, a.jobStoreErr
	}
	return a.jobStore, nil
}

// Job answers `jobs show YEAR/NCONV` (OPO-02): it resolves the identifier
// against the listing, reads the ficha of the resolved triple, and arms the
// observed history of S5: the states THIS program has seen change, each
// entry carrying the date of its observation. The history is never the
// official record of the source and is never deduced from the order of the
// documents: it comes only from the job_status_history table of the local
// database, and a first reading records exactly one entry, the state it just
// saw.
func (a *App) Job(ctx context.Context, q JobQuery) (JobResult, error) {
	year, nconv, err := parseJobIdentifier(q.Identifier)
	if err != nil {
		return JobResult{}, err
	}
	listing, err := a.jobs.Fetch(ctx, oposiciones.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return JobResult{}, err
	}
	var card *model.JobCall
	for i := range listing.Calls {
		if listing.Calls[i].Year == year && listing.Calls[i].NConv != nil && *listing.Calls[i].NConv == nconv {
			card = &listing.Calls[i]
			break
		}
	}
	if card == nil || card.IDConv == nil {
		return JobResult{}, errs.Newf(errs.TypeNotFound,
			"La convocatoria %s no está en el listado de oposiciones de w3.alicante.es.", q.Identifier)
	}
	idconv := *card.IDConv
	ficha, err := a.jobs.FetchFicha(ctx, oposiciones.FichaQuery{
		Year: year, NConv: nconv, IDConv: idconv, Refresh: q.Refresh, Offline: q.Offline,
	})
	if err != nil {
		return JobResult{}, err
	}
	fichaURL := oposiciones.FichaURL(year, nconv, idconv)
	job := *card
	// The state and the documents of the answer come from the ficha, the
	// detailed page the command shows; the identity and the rest of the
	// fields come from the card. The source_url is the page this answer
	// describes, the same rule `regs show` applies.
	job.Status = ficha.Status
	job.Documents = ficha.Documents
	job.StatusHistory = nil
	job.Base.SourceURL = fichaURL
	job.Base.RetrievedAt = ficha.RetrievedAt

	history, observed, err := a.recordJobObservation(year, nconv, ficha.Status, ficha.RetrievedAt)
	if err != nil {
		return JobResult{}, err
	}
	meta := output.Meta{
		Source:      oposiciones.SourceID,
		SourceURL:   fichaURL,
		RetrievedAt: ficha.RetrievedAt.Format(time.RFC3339),
		Stale:       ficha.Stale,
		Attribution: jobsAttribution,
	}
	meta = meta.WithAge(a.now())
	return JobResult{Job: job, History: history, Observed: observed, Meta: meta}, nil
}

// CloseJobStore releases the local database `jobs show` opened for the
// observed history, so a process that only showed a ficha leaves no open
// handle on the file. A store the composition root wired stays open.
func (a *App) CloseJobStore() error {
	if a.jobStoreDB == nil {
		return nil
	}
	err := a.jobStoreDB.Close()
	a.jobStoreDB = nil
	a.jobStore = nil
	a.jobStoreOnce = sync.Once{}
	return err
}

// recordJobObservation reads the observed history of one call and records
// the reading when it saw a state this program had not seen as the last one
// (the first reading is a state change from nothing). It returns the history
// oldest first, each entry dated by its observation, and whether earlier
// observations existed before this reading (S5).
func (a *App) recordJobObservation(year int, nconv, status string, observedAt time.Time) ([]JobObservation, bool, error) {
	st, err := a.localJobStore()
	if err != nil {
		return nil, false, err
	}
	rows, err := st.JobStatusHistory(year, nconv)
	if err != nil {
		e := errs.New(errs.TypeInternal, "No se pudo leer el historial de estados observados de la base local.")
		e.Detail = err.Error()
		return nil, false, e
	}
	history := make([]JobObservation, 0, len(rows)+1)
	for _, r := range rows {
		t, err := time.Parse(time.RFC3339, r.ObservedAt)
		if err != nil {
			e := errs.New(errs.TypeInternal, "El historial de estados observados guarda una fecha ilegible.")
			e.Detail = err.Error()
			return nil, false, e
		}
		history = append(history, JobObservation{Status: r.Status, ObservedAt: t})
	}
	observed := len(rows) > 0
	if !observed || rows[len(rows)-1].Status != status {
		row := store.JobStatusRow{
			JobYear:    year,
			Nconv:      nconv,
			Status:     status,
			ObservedAt: observedAt.Format(time.RFC3339),
		}
		if err := st.AppendJobStatus(row); err != nil {
			e := errs.New(errs.TypeInternal, "No se pudo guardar la observación del estado en la base local.")
			e.Detail = err.Error()
			return nil, false, e
		}
		history = append(history, JobObservation{Status: status, ObservedAt: observedAt})
	}
	return history, observed, nil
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
