package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aam9063/alicante-cli/internal/config"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/boe"
	"github.com/aam9063/alicante-cli/internal/source/dogv"
	"github.com/aam9063/alicante-cli/internal/source/edictos"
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

// ---- cross of one call with the bulletins and the tablon (OPO-04) ----

// This section implements the cross of OPO-04 (ARRANQUE §15, Ola 4): for a
// convocatoria, the bulletins and the tablon are checked for the
// publications the ficha itself is about. Three rules govern it. The cross
// is read-only and never invents: every match is explainable, by identifier
// (AÑO/NCONV) or by normalized title, and the answer says how it matched; a
// title similarity below the rule is silence, never a maybe (S2). The BOP
// is never requested: the only BOP material is the links the ficha already
// publishes, classified with their date and reference (S3, decision of the
// owner of 2026-12-11). And a source that does not answer does not break
// the cross: the part reports it could not be checked and meta.notice says
// so; only a ficha that cannot be read fails the command (S6).

// maxJobCrossBatch bounds the batch mode of S7: a batch without an explicit
// --limit crosses at most five convocatorias, so a batch never turns into
// dozens of requests against a bulletin. The cap is said in meta.notice.
const maxJobCrossBatch = 5

// JobCrossLink is one bulletin reference the ficha of the convocatoria
// itself publishes (T1): the bulletin it belongs to, the reference the
// ficha prints, the bulletin number and the date the link itself stamps.
// The reference is never invented: it is the text of the link, or its URL
// when the ficha gave none, and nothing is requested to print it (S3).
type JobCrossLink struct {
	// Bulletin is the closed vocabulary of the references the ficha
	// publishes: "bop", "boe" or "dogv".
	Bulletin string `json:"bulletin"`
	// Reference is the text the ficha printed for the link.
	Reference string `json:"reference"`
	// Number is the bulletin number the link names (BOP nº 95, BOE nº 255,
	// DOGV nº 10466), or null when neither the link nor its text carries
	// one (P-04).
	Number *string `json:"number"`
	// Date is the day the link itself stamps, from its URL or its text.
	Date *model.Date `json:"date"`
	// URL is the link the ficha publishes, byte for byte.
	URL string `json:"url"`
}

// JobCrossMatch is one announcement that matched the call, with the how of
// S2: matched_by is "identificador" when the announcement title carries the
// AÑO/NCONV reference of the call, or "titulo" when its normalized title
// contains every significant term of the call title; detail says it in
// words.
type JobCrossMatch struct {
	// Source is the source identifier of the announcement: EXT-BOE,
	// EXT-DOGV or SRC-EDICTOS.
	Source string `json:"source"`
	// ID is the identifier of the announcement in its source.
	ID string `json:"id"`
	// Title is the title the source published.
	Title string `json:"title"`
	// URL is the link of the announcement.
	URL string `json:"url"`
	// PublishedAt is the publication day the source stamped, or null when
	// it stamped none (P-04).
	PublishedAt *string `json:"published_at,omitempty"`
	// MatchedBy is "identificador" or "titulo".
	MatchedBy string `json:"matched_by"`
	// Detail says how the match was made, in words.
	Detail string `json:"detail"`
}

// JobCrossCheck is the result of checking one source of the cross: whether
// it could be checked at all, the days that were consulted, what matched,
// and a note that says why nothing matched or why the check could not run.
type JobCrossCheck struct {
	// Source is the source identifier: EXT-BOE, EXT-DOGV or SRC-EDICTOS.
	Source string `json:"source"`
	// Checked is true when the check ran to its end: the source answered
	// and the matches were decided. False means the part of the cross
	// this check owns could not be verified (S6).
	Checked bool `json:"checked"`
	// Consulted lists the days that were asked (YYYY-MM-DD), exactly the
	// ones the ficha links; a source the ficha carries no link for is
	// consulted for nothing.
	Consulted []string `json:"consulted,omitempty"`
	// Matches are the announcements that matched, in source order.
	Matches []JobCrossMatch `json:"matches"`
	// Note explains the empty or failed result in words; nil when matches
	// exist.
	Note *string `json:"note,omitempty"`

	// failedType is the error type of a check that could not run (S6); it
	// feeds meta.notice and never leaves the use case.
	failedType string `json:"-"`
}

// JobCrossItem is the cross of one convocatoria: its identity, the bulletin
// references its ficha publishes, and one check per source. In batch mode a
// call whose ficha cannot be read carries the failure in Err and no checks
// (S6): the rest of the batch answers.
type JobCrossItem struct {
	Year     int             `json:"year"`
	NConv    string          `json:"nconv"`
	Title    string          `json:"title"`
	Status   string          `json:"status"`
	FichaURL string          `json:"ficha_url"`
	Links    []JobCrossLink  `json:"links"`
	Checks   []JobCrossCheck `json:"checks"`
	// Err is the error of the ficha fetch in batch mode, typed and with
	// its message (S6); nil in single mode, where a ficha failure fails
	// the command.
	Err *string `json:"error,omitempty"`
}

// JobCrossResult holds the cross of one call or of the batch, with the
// response meta (§6.1).
type JobCrossResult struct {
	Items []JobCrossItem
	Meta  output.Meta
}

// JobCrossQuery is the query of `jobs cross` (OPO-04): one convocatoria by
// AÑO/NCONV, or the bounded batch mode of S7 (--open, --year) with the same
// --limit the rest of the commands use.
type JobCrossQuery struct {
	// Identifier is the YEAR/NCONV of the convocatoria; empty in batch
	// mode.
	Identifier string
	// Open is --open: cross every call whose current state is an open
	// plazo de instancias.
	Open bool
	// Year is --year: cross the calls of that convocatoria year.
	Year int
	// Limit bounds the batch (S7); in batch mode a non-positive value is
	// replaced by maxJobCrossBatch, and meta.notice says it.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// validate rejects the query shapes that have no answer (S10).
func (q JobCrossQuery) validate() error {
	if q.Limit < 0 {
		return errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	if q.Identifier != "" && (q.Open || q.Year != 0) {
		return errs.New(errs.TypeUsage, "El cruce es de una convocatoria o de un lote, no de las dos cosas: `jobs cross AÑO/NCONV`, o `jobs cross --open --year AAAA` sin identificador.")
	}
	if q.Identifier == "" && !q.Open && q.Year == 0 {
		return errs.Newf(errs.TypeUsage, "Indica la convocatoria (`jobs cross 2025/34`) o acota el lote con --open o --year: un cruce sin alcance cruzaría el listado entero.")
	}
	return nil
}

// JobCross answers the cross of OPO-04: it resolves the call against the
// listing, reads its ficha (the only fetch that can fail the command, S6),
// classifies the bulletin references the ficha publishes (S3), and checks
// the BOE, the DOGV and the tablon for publications that match by
// identifier or by normalized title (S4, S5), saying how (S2). In batch
// mode the tablon is asked once for the whole batch, the bulletin days are
// the ones the fichas link, and the batch is bounded (S7).
func (a *App) JobCross(ctx context.Context, q JobCrossQuery) (JobCrossResult, error) {
	if err := q.validate(); err != nil {
		return JobCrossResult{}, err
	}
	if q.Identifier != "" {
		return a.jobCrossOne(ctx, q)
	}
	return a.jobCrossBatch(ctx, q)
}

// jobCrossOne crosses one convocatoria: the ficha failure fails the command
// with its typed error (S6, S10).
func (a *App) jobCrossOne(ctx context.Context, q JobCrossQuery) (JobCrossResult, error) {
	year, nconv, err := parseJobIdentifier(q.Identifier)
	if err != nil {
		return JobCrossResult{}, err
	}
	card, err := a.jobCardFor(ctx, year, nconv, q.Refresh, q.Offline)
	if err != nil {
		return JobCrossResult{}, err
	}
	ficha, err := a.jobs.FetchFicha(ctx, oposiciones.FichaQuery{
		Year: year, NConv: nconv, IDConv: *card.IDConv, Refresh: q.Refresh, Offline: q.Offline,
	})
	if err != nil {
		return JobCrossResult{}, err
	}
	item := a.jobCrossChecks(ctx, year, nconv, card, ficha, q, nil, nil)
	meta := output.Meta{
		Source:      oposiciones.SourceID,
		SourceURL:   oposiciones.FichaURL(year, nconv, *card.IDConv),
		RetrievedAt: ficha.RetrievedAt.Format(time.RFC3339),
		Stale:       ficha.Stale,
		Attribution: jobsAttribution,
		Notice:      ptrNotice(jobCrossNotice([]JobCrossItem{item}, "")),
	}
	meta = meta.WithAge(a.now())
	return JobCrossResult{Items: []JobCrossItem{item}, Meta: meta}, nil
}

// jobCrossBatch crosses the bounded batch of S7: the listing filters of
// `jobs list` select the calls, each ficha is read once, and a ficha that
// cannot be read is recorded in its item instead of breaking the batch (S6
// in batch). The tablon is asked once for the whole batch (S5). The cap of
// S7 bounds the batch and meta.notice says it.
func (a *App) jobCrossBatch(ctx context.Context, q JobCrossQuery) (JobCrossResult, error) {
	listing, err := a.jobs.Fetch(ctx, oposiciones.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return JobCrossResult{}, err
	}
	calls := filterJobs(listing.Calls, JobsQuery{Open: q.Open, Year: q.Year})
	bound := maxJobCrossBatch
	capped := false
	if q.Limit > 0 {
		bound = q.Limit
		if len(calls) > bound {
			capped = true
		}
	} else if len(calls) > maxJobCrossBatch {
		capped = true
	}
	if len(calls) > bound {
		calls = calls[:bound]
	}
	// The tablon is one polite fetch for the whole batch (S5): a feed that
	// fails degrades every call's tablon check into an honest note, never
	// a failure of the batch (S6).
	feed, feedErr := a.edictos.Fetch(ctx, edictos.Query{Refresh: q.Refresh, Offline: q.Offline})
	items := make([]JobCrossItem, 0, len(calls))
	unread := 0
	for _, card := range calls {
		ficha, err := a.jobs.FetchFicha(ctx, oposiciones.FichaQuery{
			Year: card.Year, NConv: derefStringOf(card.NConv), IDConv: derefStringOf(card.IDConv),
			Refresh: q.Refresh, Offline: q.Offline,
		})
		if err != nil {
			items = append(items, JobCrossItem{
				Year: card.Year, NConv: derefStringOf(card.NConv), Title: card.Title,
				Status: card.Status, FichaURL: oposiciones.FichaURL(card.Year, derefStringOf(card.NConv), derefStringOf(card.IDConv)),
				Links: []JobCrossLink{}, Checks: []JobCrossCheck{},
				Err: ptrNotice(errsMessage(err)),
			})
			unread++
			continue
		}
		items = append(items, a.jobCrossChecks(ctx, card.Year, derefStringOf(card.NConv), card, ficha, q, &feed, feedErr))
	}
	meta := output.Meta{
		Source:      oposiciones.SourceID,
		SourceURL:   oposiciones.ListURL,
		RetrievedAt: listing.RetrievedAt.Format(time.RFC3339),
		Stale:       listing.Stale,
		Attribution: jobsAttribution,
		Notice:      ptrNotice(jobCrossNotice(items, jobCrossBatchNotice(len(calls), capped, q.Limit, unread))),
	}
	meta = meta.WithAge(a.now())
	return JobCrossResult{Items: items, Meta: meta}, nil
}

// derefStringOf answers the string of a pointer, or "" for nil: the
// identity of a card the listing always carries.
func derefStringOf(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// errsMessage renders one typed error as the "type: message" the batch item
// carries (S6).
func errsMessage(err error) string {
	var e *errs.Error
	if errors.As(err, &e) {
		return string(e.Type) + ": " + e.Message
	}
	return err.Error()
}

// jobCrossBatchNotice says the bound of the batch and the fichas that could
// not be read (S7, S6 in batch).
func jobCrossBatchNotice(size int, capped bool, limit, unread int) string {
	var b strings.Builder
	if capped {
		fmt.Fprintf(&b, "El lote se acota a %d convocatorias. ", size)
	} else if limit > 0 {
		fmt.Fprintf(&b, "El lote se acota a %d convocatorias por --limit. ", size)
	}
	if unread > 0 {
		fmt.Fprintf(&b, "%d convocatoria%s del lote no pudieron leer su ficha. ", unread, spanishPluralSuffix(unread))
	}
	return b.String()
}

// spanishPluralSuffix is the plural suffix of «convocatoria».
func spanishPluralSuffix(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// jobCardFor resolves the listing card of one AÑO/NCONV, the same
// resolution `jobs show` does: the card carries the idconv the ficha needs,
// and an identifier the listing does not carry is not_found (S10).
func (a *App) jobCardFor(ctx context.Context, year int, nconv string, refresh, offline bool) (model.JobCall, error) {
	listing, err := a.jobs.Fetch(ctx, oposiciones.Query{Refresh: refresh, Offline: offline})
	if err != nil {
		return model.JobCall{}, err
	}
	for _, c := range listing.Calls {
		if c.Year == year && c.NConv != nil && *c.NConv == nconv && c.IDConv != nil {
			return c, nil
		}
	}
	return model.JobCall{}, errs.Newf(errs.TypeNotFound,
		"La convocatoria %d/%s no está en el listado de oposiciones de w3.alicante.es.", year, nconv)
}

// jobCrossChecks builds the cross of one ficha: the classified references
// of T1 and one check per source (S4, S5). The feed the caller passes is
// the tablon the batch already asked once, with its failure when it could
// not be read (both nil in single mode, where the check asks it itself).
func (a *App) jobCrossChecks(ctx context.Context, year int, nconv string, card model.JobCall, ficha oposiciones.Ficha, q JobCrossQuery, feed *edictos.Feed, feedErr error) JobCrossItem {
	item := JobCrossItem{
		Year:     year,
		NConv:    nconv,
		Title:    card.Title,
		Status:   ficha.Status,
		FichaURL: oposiciones.FichaURL(year, nconv, derefStringOf(card.IDConv)),
		Links:    jobCrossLinks(ficha.Documents),
	}
	ident := fmt.Sprintf("%d/%s", year, nconv)
	item.Checks = append(item.Checks,
		a.jobCrossBOE(ctx, item.Links, ident, card.Title, q),
		a.jobCrossDOGV(ctx, item.Links, ident, card.Title, q),
		a.jobCrossTablon(ctx, ident, card.Title, q, feed, feedErr),
	)
	return item
}

// jobCrossBOE checks the sumario of the day (or days) the ficha itself
// links (S4): the same per-day path `bulletin boe` runs, its emisor
// criterion and its cache included, one request per distinct day. A BOE
// that does not answer degrades into an honest note (S6).
func (a *App) jobCrossBOE(ctx context.Context, links []JobCrossLink, ident, callTitle string, q JobCrossQuery) JobCrossCheck {
	return a.jobCrossBulletin(ctx, links, ident, callTitle, q, "boe", boe.SourceID, func(day model.Date) ([]model.BulletinEntry, string, error) {
		d, err := a.boe.Announcements(ctx, day.Time().Format(boe.DayLayout), boe.Query{Refresh: q.Refresh, Offline: q.Offline})
		if err != nil {
			return nil, "", err
		}
		if d.NoPublication {
			return nil, "el BOE no tiene sumario del " + day.String() + ".", nil
		}
		entries, err := bulletinEntries(d)
		return entries, crossEmptyNote(boe.SourceID, day, len(d.Items)), err
	})
}

// jobCrossDOGV checks the number of the day (or days) the ficha itself
// links (S4): the same per-day path `bulletin dogv` runs, its emisor
// criterion and its cache included, one request per distinct day. A DOGV
// that does not answer degrades into an honest note (S6).
func (a *App) jobCrossDOGV(ctx context.Context, links []JobCrossLink, ident, callTitle string, q JobCrossQuery) JobCrossCheck {
	return a.jobCrossBulletin(ctx, links, ident, callTitle, q, "dogv", dogv.SourceID, func(day model.Date) ([]model.BulletinEntry, string, error) {
		d, err := a.dogv.Announcements(ctx, day.Time().Format(dogv.DayLayout), dogv.Query{Refresh: q.Refresh, Offline: q.Offline})
		if err != nil {
			return nil, "", err
		}
		entries, err := dogvEntries(d)
		return entries, crossEmptyNote(dogv.SourceID, day, len(d.Items)), err
	})
}

// jobCrossBulletin runs the check of one bulletin source over the days its
// links stamp: consult, match, and say what happened. The fetch closure
// answers the entries of a day and, when it has none, why; it is the only
// thing that differs between the BOE and the DOGV, and it is the use case
// each one already has (S4).
func (a *App) jobCrossBulletin(ctx context.Context, links []JobCrossLink, ident, callTitle string, q JobCrossQuery, bulletin, source string, fetch func(model.Date) ([]model.BulletinEntry, string, error)) JobCrossCheck {
	check := JobCrossCheck{Source: source, Matches: []JobCrossMatch{}}
	var dates []model.Date
	seen := map[string]bool{}
	for _, l := range links {
		if l.Bulletin != bulletin || l.Date == nil || seen[l.Date.String()] {
			continue
		}
		seen[l.Date.String()] = true
		dates = append(dates, *l.Date)
	}
	if len(dates) == 0 {
		// Nothing to consult: the ficha carries no link of this bulletin,
		// and the cross never searches a bulletin for a day nobody linked.
		check.Checked = true
		note := "La ficha no enlaza ninguna publicación en " + crossBulletinArticle(source) + ": no hay día que consultar."
		check.Note = &note
		return check
	}
	matches := make([]JobCrossMatch, 0, len(dates))
	emptyNotes := make([]string, 0, len(dates))
	allPlain := true
	for _, day := range dates {
		check.Consulted = append(check.Consulted, day.String())
		entries, empty, err := fetch(day)
		if err != nil {
			kind := errsTypeName(err)
			check.Checked = false
			check.failedType = kind
			note := "No se pudo consultar " + crossBulletinArticle(source) + " (" + kind + "): esa parte del cruce no se pudo comprobar."
			check.Note = &note
			return check
		}
		if empty != "" {
			emptyNotes = append(emptyNotes, empty)
			allPlain = allPlain && empty == crossEmptyNote(source, day, 0)
			continue
		}
		for _, e := range entries {
			m, ok := jobCrossMatchCall(e.Title, ident, callTitle, "anuncio")
			if !ok {
				continue
			}
			m.Source = source
			m.ID = e.ID
			m.URL = e.URL
			matches = append(matches, m)
		}
	}
	check.Checked = true
	if len(matches) == 0 {
		var b strings.Builder
		if len(emptyNotes) == len(dates) {
			// Every consulted day carried no Ayuntamiento announcement at
			// all: the honest note is the emptiness, not a weak match.
			b.WriteString("Se consultó " + crossBulletinArticle(source) + " del " + dates[0].String())
			if len(dates) > 1 {
				b.WriteString("s " + strings.Join(dayStrings(dates), ", "))
			}
			if allPlain {
				b.WriteString(": no trae ningún anuncio del Ayuntamiento de Alicante.")
			} else {
				b.WriteString(": " + strings.Join(emptyNotes, " "))
			}
		} else {
			b.WriteString("Se consultó " + crossBulletinArticle(source) + " del " + dates[0].String())
			if len(dates) > 1 {
				b.WriteString("s " + strings.Join(dayStrings(dates), ", "))
			}
			b.WriteString(": ningún anuncio del Ayuntamiento de Alicante casa por identificador o título con la convocatoria.")
			for _, empty := range emptyNotes {
				b.WriteString(" " + empty)
			}
		}
		note := b.String()
		check.Note = &note
	}
	check.Matches = matches
	return check
}

// crossEmptyNote is the sentence of a published day without announcements of
// the Ayuntamiento, empty when the day carries some.
func crossEmptyNote(source string, day model.Date, items int) string {
	if items > 0 {
		return ""
	}
	return crossBulletinArticle(source) + " del " + day.String() + " no trae ningún anuncio del Ayuntamiento de Alicante."
}

// dayStrings renders the consulted days as their ISO form.
func dayStrings(days []model.Date) []string {
	out := make([]string, 0, len(days))
	for _, d := range days {
		out = append(out, d.String())
	}
	return out
}

// crossBulletinArticle is the noun of each bulletin source in the
// sentences the cross says: what was consulted and what failed.
func crossBulletinArticle(source string) string {
	switch source {
	case boe.SourceID:
		return "el sumario del BOE"
	case dogv.SourceID:
		return "el número del DOGV"
	}
	return "el boletín"
}

// jobCrossTablon checks the tablon for the call by identifier and by
// normalized title (S5), over the feed the `notices` use case already
// serves: nothing is indexed and nothing is kept beyond the answer (P-07).
// The feed is nil in batch mode only when the batch could not read it, and
// the check then degrades (S6).
func (a *App) jobCrossTablon(ctx context.Context, ident, title string, q JobCrossQuery, feed *edictos.Feed, feedErr error) JobCrossCheck {
	check := JobCrossCheck{Source: edictos.SourceID, Matches: []JobCrossMatch{}}
	var (
		f    edictos.Feed
		have bool
	)
	switch {
	case feed != nil:
		// The batch already asked the tablon once (S5).
		f, have = *feed, true
	case feedErr != nil:
		check.failedType = errsTypeName(feedErr)
		note := "No se pudo consultar el tablón de anuncios (" + check.failedType + "): esa parte del cruce no se pudo comprobar."
		check.Note = &note
		return check
	default:
		var err error
		f, err = a.edictos.Fetch(ctx, edictos.Query{Refresh: q.Refresh, Offline: q.Offline})
		have = err == nil
		if !have {
			check.failedType = errsTypeName(err)
			note := "No se pudo consultar el tablón de anuncios (" + check.failedType + "): esa parte del cruce no se pudo comprobar."
			check.Note = &note
			return check
		}
	}
	check.Checked = true
	matches := make([]JobCrossMatch, 0, len(f.Notices))
	for _, n := range f.Notices {
		m, ok := jobCrossMatchCall(n.Title, ident, title, "edicto")
		if !ok {
			continue
		}
		m.Source = edictos.SourceID
		m.ID = n.ID
		m.URL = n.URL
		if n.PublishedAt != nil {
			d := model.NewDate(n.PublishedAt.Year(), n.PublishedAt.Month(), n.PublishedAt.Day())
			published := d.String()
			m.PublishedAt = &published
		}
		matches = append(matches, m)
	}
	if len(matches) == 0 {
		note := "Se leyó el tablón de anuncios: ningún edicto casa por identificador o título con la convocatoria."
		check.Note = &note
	}
	check.Matches = matches
	return check
}

// errsTypeName answers the closed error type of an error of internal/errs,
// or "internal" for anything else: the type is what the note names, never
// the diagnostic of the fetch, which could carry the URL of the loopback of
// a fixture (P-05).
func errsTypeName(err error) string {
	var e *errs.Error
	if errors.As(err, &e) {
		return string(e.Type)
	}
	return string(errs.TypeInternal)
}

// jobCrossNotice composes meta.notice from the checks (S6, S7, S3): the
// BOP rule, what was consulted, the parts that could not be verified, the
// batch bound when one applied, and the P-07 sentence.
func jobCrossNotice(items []JobCrossItem, extra string) string {
	var b strings.Builder
	b.WriteString("El BOP no se consulta: el cruce solo muestra los enlaces que la ficha de la convocatoria ya publica. ")
	var (
		consulted = map[string][]string{}
		failed    = map[string]string{}
	)
	for _, item := range items {
		if item.Err != nil {
			continue
		}
		for _, c := range item.Checks {
			switch {
			case !c.Checked:
				failed[c.Source] = c.failedType
			case c.Source == edictos.SourceID:
				// The tablon is one feed, not days: checked means it was
				// read.
				consulted[c.Source] = append(consulted[c.Source], "tablón")
			case len(c.Consulted) == 0:
				// A bulletin the ficha carries no link for: nothing was
				// consulted and the check's note says why.
			default:
				consulted[c.Source] = append(consulted[c.Source], c.Consulted...)
			}
		}
	}
	if days := consulted[boe.SourceID]; len(days) > 0 {
		b.WriteString(crossDaySentence("sumario del BOE", "Se consultó", "Se consultaron los sumarios del BOE de los días", days))
	}
	if days := consulted[dogv.SourceID]; len(days) > 0 {
		b.WriteString(crossDaySentence("número del DOGV", "Se consultó", "Se consultaron los números del DOGV de los días", days))
	}
	if len(consulted[edictos.SourceID]) > 0 {
		b.WriteString("Se leyó el tablón de anuncios. ")
	}
	for _, source := range []string{boe.SourceID, dogv.SourceID, edictos.SourceID} {
		if kind, ok := failed[source]; ok {
			b.WriteString(crossFailureSentence(source, kind))
		}
	}
	b.WriteString(extra)
	b.WriteString("Los anuncios y edictos se muestran al vuelo y no se guardan en el equipo.")
	return b.String()
}

// crossDaySentence says in words which days of a bulletin were consulted.
func crossDaySentence(noun, one, many string, days []string) string {
	if len(days) == 0 {
		return ""
	}
	if len(days) == 1 {
		return one + " el " + noun + " del " + days[0] + ". "
	}
	return many + " " + strings.Join(days, ", ") + ". "
}

// crossFailureSentence says in words which part of the cross could not be
// verified (S6).
func crossFailureSentence(source, kind string) string {
	switch source {
	case boe.SourceID:
		return "El sumario del BOE no respondió (" + kind + "): esa parte del cruce no se pudo comprobar. "
	case dogv.SourceID:
		return "El DOGV no respondió (" + kind + "): esa parte del cruce no se pudo comprobar. "
	case edictos.SourceID:
		return "El tablón de anuncios no respondió (" + kind + "): esa parte del cruce no se pudo comprobar. "
	}
	return ""
}

// ---- T1: the bulletin references the ficha itself publishes ----

// jobCrossLinks classifies the bulletin references a ficha publishes (T1):
// the links of the ficha that point at the BOP, the BOE or the DOGV, each
// with the reference the ficha prints, the bulletin number and the date the
// link itself stamps. The classification reads only what the ficha already
// publishes, in its document order, deduplicated by URL, and requests
// nothing — the BOP in particular is never asked for anything (S3).
func jobCrossLinks(docs []model.DocumentRef) []JobCrossLink {
	links := make([]JobCrossLink, 0, len(docs))
	seen := map[string]bool{}
	for _, doc := range docs {
		if doc.URL == nil || *doc.URL == "" {
			continue
		}
		url := *doc.URL
		bulletin := jobCrossBulletinOf(url, doc.Title)
		if bulletin == "" {
			continue
		}
		if seen[url] {
			continue
		}
		seen[url] = true
		link := JobCrossLink{
			Bulletin:  bulletin,
			Reference: doc.Title,
			URL:       url,
		}
		if link.Reference == "" {
			// A link without text still shows something: its own URL.
			link.Reference = url
		}
		link.Date = jobCrossLinkDate(url, doc.Title)
		number := jobCrossLinkNumber(url, doc.Title)
		if number != "" {
			link.Number = &number
		}
		links = append(links, link)
	}
	return links
}

// jobCrossBulletinOf names the bulletin a ficha link belongs to, from the
// link target first and from the text the ficha printed for it otherwise.
// Everything else — the bases pages of the ficha site itself — is not a
// bulletin reference.
func jobCrossBulletinOf(url, title string) string {
	lower := strings.ToLower(url)
	switch {
	case strings.Contains(lower, "bop2"), strings.Contains(lower, "dip-alicante.es"):
		return "bop"
	case strings.Contains(lower, "boe.es"):
		return "boe"
	case strings.Contains(lower, "dogv.gva.es"):
		return "dogv"
	}
	// The fold turns «B.O.P. nº 95» into «b o p n 95», so the prefixes of
	// the text are the folded ones.
	t := jobCrossFold(title)
	switch {
	case strings.HasPrefix(t, "b o p"), strings.HasPrefix(t, "bop"):
		return "bop"
	case strings.HasPrefix(t, "b o e"), strings.HasPrefix(t, "boe"):
		return "boe"
	case strings.HasPrefix(t, "d o g v"), strings.HasPrefix(t, "dogv"):
		return "dogv"
	}
	return ""
}

// jobCrossLinkDate extracts the date a link stamps: from the URL path first
// (the machine-readable form of the captures) and from the date in the
// text the ficha prints otherwise. An unparseable date is null, never
// guessed (P-04).
func jobCrossLinkDate(url, title string) *model.Date {
	for _, re := range []*regexp.Regexp{reBOPPath, reBOEPath, reDOGVPath} {
		if m := re.FindStringSubmatch(url); m != nil {
			if d, ok := jobCrossDate(m[1], m[2], m[3]); ok {
				return &d
			}
		}
	}
	if m := reSlashDate.FindStringSubmatch(title); m != nil {
		if d, ok := jobCrossDate(m[3], m[2], m[1]); ok {
			return &d
		}
	}
	return nil
}

// jobCrossLinkNumber extracts the bulletin number a link names: from the
// URL path first and from the reference the ficha prints otherwise. An
// unparsed number is null, never guessed (P-04).
func jobCrossLinkNumber(url, title string) string {
	for _, re := range []*regexp.Regexp{reBOPNumber, reDOGVNumber} {
		if m := re.FindStringSubmatch(url); m != nil {
			return m[1]
		}
	}
	if m := reNumberRef.FindStringSubmatch(title); m != nil {
		return m[1]
	}
	return ""
}

// jobCrossDate builds the calendar day of three parts, rejecting anything
// time.Date would silently normalize (P-04).
func jobCrossDate(year, month, day string) (model.Date, bool) {
	for _, part := range []string{year, month, day} {
		if len(part) == 0 || len(part) > 4 {
			return model.Date{}, false
		}
	}
	y, errY := strconv.Atoi(year)
	m, errM := strconv.Atoi(month)
	d, errD := strconv.Atoi(day)
	if errY != nil || errM != nil || errD != nil {
		return model.Date{}, false
	}
	parsed := model.NewDate(y, time.Month(m), d)
	if parsed.Time().Year() != y || int(parsed.Time().Month()) != m || parsed.Time().Day() != d {
		return model.Date{}, false
	}
	return parsed, true
}

// The shapes of the bulletin links the fichas publish (SPIKE-04 captures,
// docs/sources.md). Anything else is not matched: the classification
// invents nothing.
var (
	reBOPPath    = regexp.MustCompile(`/bop2/pdftotal/(\d{4})/(\d{2})/(\d{2})`)
	reBOEPath    = regexp.MustCompile(`/boe/dias/(\d{4})/(\d{2})/(\d{2})`)
	reDOGVPath   = regexp.MustCompile(`/datos/(\d{4})/(\d{2})/(\d{2})/pdf/`)
	reBOPNumber  = regexp.MustCompile(`_(\d+)/bop\.pdf`)
	reDOGVNumber = regexp.MustCompile(`docv_(\d+)\.pdf`)
	// «B.O.P. nº 95 (22/05/2026)» — the masculine ordinal of «nº», plain
	// «o» or the degree sign of a mangled capture.
	reNumberRef = regexp.MustCompile(`n[ºo°]\s*(\d+)`)
	// DD/MM/YYYY in the text the ficha prints.
	reSlashDate = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})/(\d{4})\b`)
)

// ---- the matching rule of S2 ----

// jobCrossFold folds a title to its comparable form: case and accents
// folded, everything that is not a letter or a digit collapsed to one
// space. It is a fold, never a stemmer: «bombero» does not match
// «bomberos», because a fold that stemmed would invent matches.
func jobCrossFold(s string) string {
	lower := strings.ToLower(s)
	folded := jobCrossAccentReplacer.Replace(lower)
	var b strings.Builder
	last := ' '
	for _, r := range folded {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			last = r
		default:
			if last != ' ' {
				b.WriteRune(' ')
				last = ' '
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// jobCrossAccentReplacer folds the accents and cedillas of the Spanish and
// Valencian titles the sources publish.
var jobCrossAccentReplacer = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u",
	"à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u", "ç", "c", "ñ", "n",
)

// jobCrossStopwords are the words that carry no identity of a call title.
var jobCrossStopwords = map[string]bool{
	"a": true, "al": true, "de": true, "del": true, "e": true, "el": true,
	"en": true, "la": true, "las": true, "los": true, "o": true,
	"para": true, "por": true, "un": true, "una": true, "u": true, "y": true,
}

// jobCrossTokens splits a folded title into its significant terms, unique
// and in order.
func jobCrossTokens(s string) []string {
	var tokens []string
	seen := map[string]bool{}
	for _, token := range strings.Fields(jobCrossFold(s)) {
		if jobCrossStopwords[token] || seen[token] {
			continue
		}
		seen[token] = true
		tokens = append(tokens, token)
	}
	return tokens
}

// jobCrossMatchCall decides whether one announcement matches the call
// (S2), and answers how: by identifier, when the announcement title
// carries the AÑO/NCONV reference of the call as two consecutive terms; or
// by title, when every significant term of the call title appears in the
// announcement's. Everything below that is silence: a weak similarity is
// never a match, because a wrong «this call was published in the BOE» is
// worse than no answer. noun names the kind of publication (anuncio,
// edicto) for the detail.
func jobCrossMatchCall(announcement, ident, callTitle, noun string) (JobCrossMatch, bool) {
	terms := jobCrossTokens(announcement)
	// By identifier: the reference the ficha resolves, e.g. «2025/10»,
	// folded to the two consecutive terms «2025 10». Adjacent terms are
	// demanded so a title that mentions the year and an unrelated number
	// cannot impersonate the reference.
	if idTerms := strings.Fields(jobCrossFold(ident)); len(idTerms) == 2 {
		for i := 0; i+1 < len(terms); i++ {
			if terms[i] == idTerms[0] && terms[i+1] == idTerms[1] {
				return JobCrossMatch{
					Title:     announcement,
					MatchedBy: "identificador",
					Detail:    "el título lleva la referencia " + ident + " de la convocatoria",
				}, true
			}
		}
	}
	// By title: every significant term of the call title in the
	// announcement's. A single-term call title (Bombero, Economista)
	// demands that exact term; a multi-term title demands all of them.
	callTerms := jobCrossTokens(callTitle)
	if len(callTerms) > 0 {
		have := map[string]bool{}
		for _, t := range terms {
			have[t] = true
		}
		var matchedTerms []string
		for _, t := range callTerms {
			if have[t] {
				matchedTerms = append(matchedTerms, t)
			}
		}
		if len(matchedTerms) == len(callTerms) {
			return JobCrossMatch{
				Title:     announcement,
				MatchedBy: "titulo",
				Detail:    "el título del " + noun + " contiene todos los términos del título de la convocatoria (" + strings.Join(callTerms, ", ") + ")",
			}, true
		}
	}
	return JobCrossMatch{}, false
}
