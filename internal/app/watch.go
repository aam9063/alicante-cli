package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/config"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/filter"
	"github.com/aam9063/alicante-cli/internal/output"
	depweb "github.com/aam9063/alicante-cli/internal/source/dep-web"
	"github.com/aam9063/alicante-cli/internal/source/eco"
	"github.com/aam9063/alicante-cli/internal/source/edictos"
	"github.com/aam9063/alicante-cli/internal/source/grua"
	"github.com/aam9063/alicante-cli/internal/source/perdidos"
	"github.com/aam9063/alicante-cli/internal/source/pmva"
	"github.com/aam9063/alicante-cli/internal/source/promociones"
	"github.com/aam9063/alicante-cli/internal/store"
	"github.com/aam9063/alicante-cli/internal/watch"
)

// This file holds the use case of the `watch` row (WATCH-01/02, alias
// `vigilar`): add, list, run and remove of the vigilances of ARRANQUE
// §5.3. The engine and the sinks live in internal/watch (the one pinned
// httpx allowance, D1); this layer composes them with the real sources'
// probes, reads the credentials of the environment into the sinks and
// persists the specs in the local config 0600 and the engine state in
// store.watch_state (D2: id + hash, nothing else).

// The `watch` row's vocabulary, re-exported so internal/cli keeps talking
// only to internal/app (AGENTS.md §5.1). The engine and the sinks own the
// definitions; the CLI parses, renders and validates them.
type (
	WatchKind        = watch.Kind
	WatchSpec        = watch.Spec
	WatchSubjectKind = watch.SubjectKind
)

// WatchSubjectNone is the subject shape of the kinds that take none (taxes).
const WatchSubjectNone = watch.SubjectNone

// WatchSubjectShape reports the subject shape a kind expects.
func WatchSubjectShape(k WatchKind) (WatchSubjectKind, bool) { return watch.SubjectShape(k) }

// WatchPendingTask reports the pending task of a kind whose source does not
// exist yet (L3), so the CLI can name it without importing internal/watch.
func WatchPendingTask(k WatchKind) (string, bool) { return watch.PendingTask(k) }

// WatchPendingNote reports the honest reason a known kind has no probe
// although no task is pending (water): the source publishes nothing to
// watch, so no probe is invented (DEUDA-01 T3).
func WatchPendingNote(k WatchKind) (string, bool) { return watch.PendingNote(k) }

// The composition fields the App carries for the watch row live on the App
// itself, so the whole watch wiring stays in one file (notices.go holds the
// struct and its doc).

// WithWatchOutput points the stdout sink at out. The CLI uses it to keep the
// §6.1 contract: with --json or --jsonl the notices of the stdout sink go to
// stderr, because stdout carries only the result (AGENTS.md §5.1).
func WithWatchOutput(out io.Writer) Option {
	return func(a *App) { a.watchStdout = out }
}

// WatchAddQuery is the query of `watch add` (§5.1).
type WatchAddQuery struct {
	// Kind is --type: one of the kinds of §5.3.
	Kind watch.Kind
	// Subject is the what the vigilance watches; its shape is per kind
	// (watch.SubjectShape).
	Subject string
	// Every is --every: the period, parsed by the CLI from "30m"/"6h"/"24h".
	Every time.Duration
	// Sinks is --sink, repeatable; at least one.
	Sinks []string
	// ID is the optional --id; the config derives one from the kind and
	// subject when empty.
	ID string
}

// WatchRunQuery is the query of `watch run [ID]`; empty ID runs every saved
// vigilance. Output, when set, replaces the writer of the stdout sink: the
// MCP server uses it to keep the protocol channel clean (io.Discard) and
// the CLI keeps installing its own writer with WithWatchOutput.
type WatchRunQuery struct {
	ID     string
	Output io.Writer
}

// watchConfigPath resolves the local config path; the tests override it
// with watchConfigPathOverride, the same hook style profilesPath uses.
func (a *App) watchConfigPath() (string, error) {
	if a.watchConfigPathOverride != nil {
		return a.watchConfigPathOverride()
	}
	paths, err := config.ResolvePaths(nil)
	if err != nil {
		return "", err
	}
	return paths.ConfigPath, nil
}

// watchErrorType maps the engine failure classes onto the §6.3 types: a
// missing credential, a pending source and a spec problem are usage (2); an
// unknown vigilance is not_found (4); a delivery failure is the closest
// upstream answer (5, source_unavailable — the sink could not be reached).
func watchErrorType(code watch.ErrorCode) errs.Type {
	switch code {
	case watch.ErrMissingCredential, watch.ErrPendingSource, watch.ErrValidation:
		return errs.TypeUsage
	case watch.ErrUnknownWatch:
		return errs.TypeNotFound
	case watch.ErrDelivery:
		return errs.TypeSourceUnavailable
	default:
		return errs.TypeInternal
	}
}

// watchErrorFrom maps a watch.Error onto a typed errs.Error; any other
// error travels untouched.
func watchErrorFrom(err error) error {
	we, ok := watchErrorAs(err)
	if !ok {
		return err
	}
	e := errs.New(watchErrorType(we.Code), we.Message)
	return e
}

// watchErrorAs unwraps a watch.Error from an error chain (the engine wraps
// its failures in fmt.Errorf paths); any other error does not match.
func watchErrorAs(err error) (*watch.Error, bool) {
	var we *watch.Error
	if errors.As(err, &we) {
		return we, true
	}
	return nil, false
}

// WatchAdd saves one vigilance in the local config (0600): the spec is
// validated against the table of §5.3 (D5: the interval floor), the id is
// derived when the person gave none, and the config round-trips through the
// strict TOML of internal/config.
func (a *App) WatchAdd(_ context.Context, q WatchAddQuery) (watch.Spec, error) {
	spec := watch.Spec{
		ID:      q.ID,
		Kind:    q.Kind,
		Subject: q.Subject,
		Every:   q.Every,
		Sinks:   q.Sinks,
	}
	if spec.ID == "" {
		spec.ID = deriveWatchID(spec.Kind, spec.Subject)
	}
	if err := spec.Validate(); err != nil {
		return watch.Spec{}, watchErrorFrom(watchValidation(err))
	}
	path, err := a.watchConfigPath()
	if err != nil {
		return watch.Spec{}, watchConfigError(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		return watch.Spec{}, watchConfigError(err)
	}
	stored := configWatchOf(spec)
	replaced := false
	for i, existing := range cfg.Watches {
		if existing.ID == spec.ID {
			// Replace the vigilance of the same id: add is an upsert, the
			// same way the profiles file is.
			cfg.Watches[i] = stored
			replaced = true
			break
		}
	}
	if !replaced {
		cfg.Watches = append(cfg.Watches, stored)
	}
	if err := config.Save(path, cfg); err != nil {
		return watch.Spec{}, watchConfigError(err)
	}
	return spec, nil
}

// configWatchOf maps the engine spec onto the config row.
func configWatchOf(spec watch.Spec) config.Watch {
	return config.Watch{
		ID:      spec.ID,
		Type:    string(spec.Kind),
		Subject: spec.Subject,
		Every:   spec.Every.String(),
		Sinks:   spec.Sinks,
	}
}

// specOfConfig maps a config row back onto the engine spec, parsing the
// duration. A row with an unparsable duration is a config bug the load
// should have caught: the honest answer is an internal failure, never a
// guessed interval.
func specOfConfig(w config.Watch) (watch.Spec, error) {
	d, err := time.ParseDuration(w.Every)
	if err != nil {
		return watch.Spec{}, watchConfigError(fmt.Errorf("la vigilancia %s lleva un intervalo ilegible (%q): %w", w.ID, w.Every, err))
	}
	return watch.Spec{
		ID:      w.ID,
		Kind:    watch.Kind(w.Type),
		Subject: w.Subject,
		Every:   d,
		Sinks:   w.Sinks,
	}, nil
}

// deriveWatchID builds the id the config keys the vigilance by: the kind
// and a folded form of the subject («vigilancia-noticia-ordenanza»). The
// fold keeps letters, digits and hyphens.
func deriveWatchID(kind watch.Kind, subject string) string {
	var b strings.Builder
	b.WriteString("vigilancia-")
	b.WriteString(string(kind))
	folded := foldRunes(subject)
	if len(folded) > 0 {
		b.WriteString("-")
		b.WriteString(string(folded))
	}
	return b.String()
}

// foldRunes maps a subject onto the id alphabet: letters and digits to
// lowercase, everything else to a hyphen, runs collapsed.
func foldRunes(subject string) []rune {
	var out []rune
	lastHyphen := true
	for _, r := range strings.ToLower(subject) {
		isWord := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || (r >= 'à' && r <= 'ž' && r != '·')
		switch {
		case isWord:
			out = append(out, r)
			lastHyphen = false
		case !lastHyphen:
			out = append(out, '-')
			lastHyphen = true
		}
	}
	for len(out) > 0 && out[len(out)-1] == '-' {
		out = out[:len(out)-1]
	}
	return out
}

// watchValidation wraps a spec validation failure as the engine's usage
// error, so the mapping to §6.3 stays in one place.
func watchValidation(err error) *watch.Error {
	return &watch.Error{Code: watch.ErrValidation, Message: err.Error()}
}

// watchConfigError wraps a config failure as an internal error with the
// detail for stderr.
func watchConfigError(err error) error {
	e := errs.New(errs.TypeInternal, "No se pudo leer o escribir la configuración local de las vigilancias.")
	e.Detail = err.Error()
	return e
}

// WatchList returns the saved vigilances in config order, never touching
// the network.
func (a *App) WatchList() ([]watch.Spec, error) {
	path, err := a.watchConfigPath()
	if err != nil {
		return nil, watchConfigError(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		return nil, watchConfigError(err)
	}
	specs := make([]watch.Spec, 0, len(cfg.Watches))
	for _, w := range cfg.Watches {
		spec, err := specOfConfig(w)
		if err != nil {
			return nil, err
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

// WatchRemove deletes the vigilance with that id; an unknown id is
// not_found (§6.3), never silence.
func (a *App) WatchRemove(id string) (bool, error) {
	path, err := a.watchConfigPath()
	if err != nil {
		return false, watchConfigError(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		return false, watchConfigError(err)
	}
	kept := make([]config.Watch, 0, len(cfg.Watches))
	removed := false
	for _, s := range cfg.Watches {
		if s.ID == id {
			removed = true
			continue
		}
		kept = append(kept, s)
	}
	if !removed {
		return false, watchErrorFrom(watchUnknown(id))
	}
	cfg.Watches = kept
	if err := config.Save(path, cfg); err != nil {
		return false, watchConfigError(err)
	}
	return true, nil
}

// watchUnknown is the not_found answer for an unknown vigilance id.
func watchUnknown(id string) *watch.Error {
	return &watch.Error{
		Code: watch.ErrUnknownWatch,
		Message: fmt.Sprintf(
			"La vigilancia «%s» no existe: ejecuta `alicante watch list` para ver las guardadas.", id),
	}
}

// watchState returns the engine's state store, opening the local database
// the first time a run needs it (the same lazy rule the normativa index and
// the job history follow; the file only appears when someone runs).
func (a *App) watchState() (watch.StateStore, error) {
	if a.watchRunner != nil && a.watchStateField != nil {
		return a.watchStateField, nil
	}
	a.watchStateOnce.Do(func() {
		paths, err := config.ResolvePaths(nil)
		if err != nil {
			e := errs.New(errs.TypeInternal, "No se pudo resolver la ruta de la base local: el estado de las vigilancias no está disponible.")
			e.Detail = err.Error()
			a.watchStateErr = e
			return
		}
		// The debug log of the resolution (AGENTS.md §2, DEUDA-01 S1): the
		// file the watch_state rows live in, only the path, never the rows
		// (D2: id + hash, nothing else).
		output.Debugf("app: estado de las vigilancias en %s", paths.DataPath)
		if err := paths.EnsureDirs(); err != nil {
			e := errs.New(errs.TypeInternal, "No se pudo crear la carpeta de la base local del estado de las vigilancias.")
			e.Detail = err.Error()
			a.watchStateErr = e
			return
		}
		db, err := store.Open(paths.DataPath)
		if err != nil {
			e := errs.New(errs.TypeInternal, "No se pudo abrir la base local del estado de las vigilancias.")
			e.Detail = err.Error()
			a.watchStateErr = e
			return
		}
		a.watchStoreDB = db
		a.watchStateField = storeWatchState{db: db}
	})
	if a.watchStateErr != nil {
		return nil, a.watchStateErr
	}
	return a.watchStateField, nil
}

// storeWatchState adapts *store.DB to the engine's StateStore (D2: only the
// id and the hash travel, the store's own P-07 test pins the shape).
type storeWatchState struct {
	db *store.DB
}

func (s storeWatchState) Load(id string) (string, string, bool, error) {
	entryID, entryHash, found, err := s.db.WatchState(id)
	if err != nil {
		return "", "", false, err
	}
	return entryID, entryHash, found, nil
}

func (s storeWatchState) Save(id, entryID, hash, updatedAt string) error {
	return s.db.SetWatchState(id, entryID, hash, updatedAt)
}

// WatchRun executes one vigilance (by id) or every saved one. The specs
// come from the config, the engine state from watch_state, and the sinks
// are armed with the credentials of the environment at run time (S11: none
// is assumed; a missing one fails closed, D3).
func (a *App) WatchRun(ctx context.Context, q WatchRunQuery) ([]WatchRunResult, error) {
	specs, err := a.WatchList()
	if err != nil {
		return nil, err
	}
	if q.ID != "" {
		found := false
		for _, s := range specs {
			if s.ID == q.ID {
				specs = []watch.Spec{s}
				found = true
				break
			}
		}
		if !found {
			return nil, watchErrorFrom(watchUnknown(q.ID))
		}
	}
	return a.watchRunSpecs(ctx, specs, q.Output)
}

// WatchRunAll runs every saved vigilance (the `watch run` bare form).
func (a *App) WatchRunAll(ctx context.Context) ([]WatchRunResult, error) {
	specs, err := a.WatchList()
	if err != nil {
		return nil, err
	}
	return a.watchRunSpecs(ctx, specs, nil)
}

// watchRunSpecs is the shared run: arm the engine, run, map the errors.
func (a *App) watchRunSpecs(ctx context.Context, specs []watch.Spec, output io.Writer) ([]WatchRunResult, error) {
	if len(specs) == 0 {
		return nil, errs.New(errs.TypeUsage, "No hay vigilancias guardadas: guarda una con `alicante watch add --type TIPO --subject ASUNTO ...`.")
	}
	runner, err := a.watchRunnerFor()
	if err != nil {
		return nil, err
	}
	if output != nil {
		// The stdout sink of this run writes to the writer the caller gave,
		// not the process stdout: on the MCP stdio transport that channel is
		// the protocol.
		copyRunner := *runner
		copyRunner.Sinks = make(map[string]watch.Deliverer, len(runner.Sinks))
		for name, sink := range runner.Sinks {
			copyRunner.Sinks[name] = sink
		}
		copyRunner.Sinks["stdout"] = watch.StdoutSink{Out: output}
		runner = &copyRunner
	}
	results, runErr := runner.RunAll(ctx, specs)
	out := make([]WatchRunResult, 0, len(results))
	for _, r := range results {
		out = append(out, WatchRunResult{
			WatchID:     r.WatchID,
			Kind:        r.Kind,
			Changed:     r.Changed,
			Baseline:    r.Baseline,
			LastEntryID: r.LastEntryID,
			EntriesSeen: r.EntriesSeen,
			Delivered:   r.Delivered,
			Notice:      r.Notice,
		})
	}
	// The closed failures of the batch surface after the results: a run
	// reports what it served and fails closed for what it could not (D3:
	// never silence).
	if runErr != nil {
		return out, watchErrorFrom(runErr)
	}
	return out, nil
}

// WatchRunResult is the answer of one executed vigilance, the shape the
// renderer and the envelope carry.
type WatchRunResult struct {
	WatchID     string         `json:"watch_id"`
	Kind        watch.Kind     `json:"type"`
	Changed     bool           `json:"changed"`
	Baseline    string         `json:"baseline,omitempty"`
	LastEntryID string         `json:"last_entry_id"`
	EntriesSeen int            `json:"entries_seen"`
	Delivered   map[string]int `json:"delivered"`
	Notice      string         `json:"notice"`
}

// watchMeta is the meta of the watch answers: local state, no source, no
// network beyond the sinks the run arms.
func (a *App) watchMeta() output.Meta {
	return output.Meta{
		Source:      "watch",
		SourceURL:   "local://alicante-cli/watch",
		RetrievedAt: a.now().Format(time.RFC3339),
		Attribution: attribution,
	}.WithAge(a.now())
}

// Meta exposes the meta of the watch answers for the renderer.
func (a *App) WatchMeta() output.Meta { return a.watchMeta() }

// WatchSpecs is the JSON shape of one saved vigilance in the list answer:
// the spec plus the interval floor and the pending marker, so a person (and
// an agent) sees what the kind demands without a second call.
type WatchSpecs struct {
	Specs   []watch.Spec    `json:"specs"`
	Minimap []WatchKindInfo `json:"kinds"`
}

// WatchKindInfo documents one kind of the table for the list answer.
type WatchKindInfo struct {
	Kind    watch.Kind `json:"type"`
	Min     string     `json:"min_interval"`
	Pending string     `json:"pending_task,omitempty"`
	Subject string     `json:"subject_shape"`
}

// WatchKinds lists the kinds with their floors and pending tasks, the
// data behind `watch add` errors and the list answer.
func WatchKinds() []WatchKindInfo {
	kinds := watch.KnownKinds()
	out := make([]WatchKindInfo, 0, len(kinds))
	for _, k := range kinds {
		min, _ := watch.MinInterval(k)
		info := WatchKindInfo{
			Kind:    k,
			Min:     min.String(),
			Subject: string(watchSubjectShape(k)),
		}
		if task, ok := watch.PendingTask(k); ok {
			info.Pending = task
		}
		out = append(out, info)
	}
	return out
}

// watchSubjectShape is the string form of the subject shape of one kind.
func watchSubjectShape(k watch.Kind) watch.SubjectKind {
	shape, _ := watch.SubjectShape(k)
	return shape
}

// armEnv is the environment read the sinks get; the tests swap it.
var armEnv = os.Getenv

// citaBookingURL is the page a person opens to book: the API the CLI reads
// lives under the same site (SPIKE-01), and a notice about a free slot has to
// point at somewhere a person can use.
const citaBookingURL = "https://citaprevia.alicante.es/"

// watchProbes arms the read side of the served kinds (L3): every probe
// reads through the use case of its own source, exactly like the command
// the person would run, and reports only the minimum the engine needs per
// entry: id, state, day and the P-07 pair (title, URL). The probes never
// invent a consultation for a kind whose source does not exist: those kinds
// never get here (the runner answers the pending-source error first).
func (a *App) watchProbes() map[watch.Kind]watch.Probe {
	return map[watch.Kind]watch.Probe{
		// appointment: the first free slot of one gestión (CITA-01). The
		// subject is the SERVICIO of `cita` — the pair (área, cola) the
		// source identifies a gestión with, written R-A — and the entry is
		// that slot: an earlier slot appearing is a change, and so is one
		// that disappears.
		"appointment": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			area, queue, ok := strings.Cut(strings.TrimSpace(spec.Subject), "-")
			if !ok || area == "" || queue == "" {
				return nil, &watch.Error{
					Code:    watch.ErrValidation,
					Message: "La vigilancia appointment necesita el SERVICIO de cita como asunto: ÁREA-COLA, por ejemplo R-A.",
				}
			}
			res, err := a.AppointmentNext(ctx, NextQuery{Area: area, Queue: queue})
			if err != nil {
				return nil, err
			}
			if res.Slot == nil {
				// No free slot in the horizon the gestión publishes: zero
				// entries, which is data and never an error.
				return nil, nil
			}
			slot := res.Slot
			return []watch.Entry{{
				ID:    fmt.Sprintf("hueco-%s-%s-%s-%s", slot.AreaID, slot.QueueID, slot.Date, slot.Time),
				State: "libre",
				Day:   slot.Date.Time(),
				Title: fmt.Sprintf("Hueco libre de %s el %s a las %s", strings.ToUpper(spec.Subject), slot.Date, slot.Time),
				URL:   citaBookingURL,
			}}, nil
		},
		// ecopoint: the ecoparque page the `recycling` command serves
		// (DIA-01, activated by DEUDA-01 T3). One entry per published
		// location — the identifier the source derives from the location,
		// the schedule sentence as its state, the location name as title
		// and the page itself as URL (the P-07 pair) — narrowed over the
		// location name folded, the way the other listing kinds do (the
		// empty subject cannot reach a served kind: Spec.Validate demands
		// one for SubjectGrep, and the guard keeps the probe honest if it
		// is ever called directly). The weekly ecopoint calendar is NOT
		// watched and no day is ever invented: the concesionaria publishes
		// it as a PDF image with no text layer (S4 of DIA-01), so what this
		// vigilance sees change is what the page publishes in text — the
		// locations and their schedule; the waste lists take no part in
		// the fingerprint. The first entry is the digest of the whole
		// (filtered) set: the engine compares only the anchor (entries[0],
		// S4), so a location added or removed, or a schedule that moves,
		// delivers through the digest even when it is not the head of the
		// list. A source that fails travels as its own typed error, never
		// as silence.
		"ecopoint": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			res, err := a.Recycling(ctx, RecyclingQuery{})
			if err != nil {
				return nil, err
			}
			subject := filter.Fold(spec.Subject)
			out := make([]watch.Entry, 0, len(res.Parks))
			for _, p := range res.Parks {
				if spec.Subject != "" && !strings.Contains(filter.Fold(p.Location), subject) {
					continue
				}
				out = append(out, watch.Entry{
					ID:    p.ID,
					State: p.Hours,
					Title: p.Location,
					URL:   eco.PageURL,
				})
			}
			return sportsWithDigest("Ecoparque y ecopuntos de Alicante", eco.PageURL, out), nil
		},
		// notice: the edictos feed, one entry per edict (P-07 pair only).
		"notice": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			feed, err := a.edictos.Fetch(ctx, edictos.Query{Refresh: false, Offline: false})
			if err != nil {
				return nil, err
			}
			out := make([]watch.Entry, 0, len(feed.Notices))
			for _, n := range feed.Notices {
				if spec.Subject != "" && !strings.Contains(strings.ToLower(n.Title), strings.ToLower(spec.Subject)) {
					continue
				}
				entry := watch.Entry{ID: n.ID, Title: n.Title, URL: n.URL}
				if n.PublishedAt != nil {
					entry.Day = *n.PublishedAt
				}
				out = append(out, entry)
			}
			return out, nil
		},
		// job: the observed state of one convocatoria (the ficha's status).
		"job": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			res, err := a.Job(ctx, JobQuery{Identifier: spec.Subject})
			if err != nil {
				return nil, err
			}
			return []watch.Entry{{
				ID:    res.Job.ID,
				State: res.Job.Status,
				Title: res.Job.Title,
				URL:   res.Job.SourceURL,
			}}, nil
		},
		// jobs-new: the listing filtered by the subject text.
		"jobs-new": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			res, err := a.Jobs(ctx, JobsQuery{Grep: spec.Subject})
			if err != nil {
				return nil, err
			}
			out := make([]watch.Entry, 0, len(res.Jobs))
			for _, j := range res.Jobs {
				out = append(out, watch.Entry{
					ID:    j.ID,
					State: j.Status,
					Title: j.Title,
					URL:   j.SourceURL,
				})
			}
			return out, nil
		},
		// regs: the front listing of the portal, folded match on the subject.
		"regs": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			res, err := a.Regs(ctx, RegsQuery{Grep: spec.Subject})
			if err != nil {
				return nil, err
			}
			out := make([]watch.Entry, 0, len(res.Norms))
			for _, n := range res.Norms {
				entry := watch.Entry{ID: n.ID, Title: n.Title}
				if n.PDFURL != nil {
					entry.URL = *n.PDFURL
				}
				if n.ApprovedAt != nil {
					entry.Day = n.ApprovedAt.Time()
				}
				out = append(out, entry)
			}
			return out, nil
		},
		// bulletin: the BOE walk of today, folded match on the subject.
		"bulletin": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			res, err := a.BulletinBOE(ctx, BulletinQuery{Grep: spec.Subject})
			if err != nil {
				return nil, err
			}
			out := make([]watch.Entry, 0, len(res.Entries))
			for _, b := range res.Entries {
				out = append(out, watch.Entry{
					ID:    b.ID,
					Title: b.Title,
					URL:   b.URL,
					Day:   b.Date.Time(),
				})
			}
			return out, nil
		},
		// council: the next session's agenda (the orden del día is the state).
		"council": func(ctx context.Context, _ watch.Spec) ([]watch.Entry, error) {
			res, err := a.Council(ctx, CouncilQuery{Mode: CouncilNext})
			if err != nil {
				return nil, err
			}
			if res.Session == nil {
				return nil, nil
			}
			s := res.Session
			return []watch.Entry{{
				ID:    s.ID,
				State: fmt.Sprintf("puntos-%d", len(s.Agenda)),
				Title: fmt.Sprintf("Sesión %s", s.Date.String()),
				URL:   s.SourceURL,
				Day:   s.Date.Time(),
			}}, nil
		},
		// contracts: the PLACSP feed filtered by the subject text.
		"contracts": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			res, err := a.Contracts(ctx, ContractsQuery{Refresh: false})
			if err != nil {
				return nil, err
			}
			out := make([]watch.Entry, 0, len(res.Tenders))
			subject := strings.ToLower(spec.Subject)
			for _, tender := range res.Tenders {
				if subject != "" && !strings.Contains(strings.ToLower(tender.Title), subject) {
					continue
				}
				out = append(out, watch.Entry{
					ID:    tender.ID,
					State: tender.Status,
					Title: tender.Title,
					URL:   tender.URL,
				})
			}
			return out, nil
		},
		// taxes: the local reminder of the calendar (no network: the
		// windows of the voluntary periods are computed from the calendar
		// the `taxes` command serves, cached).
		"taxes": func(ctx context.Context, _ watch.Spec) ([]watch.Entry, error) {
			res, err := a.TaxesCalendar(ctx, TaxesQuery{})
			if err != nil {
				return nil, err
			}
			out := make([]watch.Entry, 0, len(res.Periods))
			for _, p := range res.Periods {
				entry := watch.Entry{
					ID:    p.ID,
					Title: fmt.Sprintf("Periodo voluntario de %s", p.Tax),
					URL:   p.SourceURL,
				}
				if p.To != nil {
					entry.Day = p.To.Time()
					entry.State = p.To.String()
				}
				out = append(out, entry)
			}
			return out, nil
		},
		// service-online: the two pages whose online service is announced and
		// does not exist yet (DIA-06 T8): the lookup by plate of the vehicle
		// depot (SRC-GRUA, the trámite sheet) and the online lost-property
		// query (SRC-PERDIDOS). The kind watches ONE page per vigilance
		// (JD-A-006): the subject names the consultation it watches —
		// «matrícula» selects the depot sheet, «portal» the lost-property
		// page — because the two wordings never co-occur and one subject
		// string cannot narrow both pages at once. The probe reads only the
		// selected page through its already wired source (never HTML again)
		// and answers one entry when that page publishes its query as
		// something the person can use; a page that still only promises it
		// answers zero entries, which is data and lets the engine record the
		// transition 0 → 1 when the query appears (L5, JD-A-001). The entry
		// carries the P-07 pair only: the title the page writes and the URL
		// of the page, never third-party content and never the announcement
		// as if it were a service.
		"service-online": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			target, err := serviceOnlineTargetOf(spec.Subject)
			if err != nil {
				return nil, err
			}
			if target == serviceOnlineTargetPlate {
				if a.towing == nil {
					return nil, errs.New(errs.TypeInternal, "Falta la fuente de la ficha del depósito: la vigilancia service-online no puede ejecutarse.")
				}
				sheet, err := a.towing.Fetch(ctx, grua.Query{Refresh: false, Offline: false})
				if err != nil {
					return nil, err
				}
				if !serviceOnlinePlateLookup(sheet) {
					return nil, nil
				}
				return []watch.Entry{{
					ID:    "service-online-grua",
					State: "disponible",
					Day:   changedDayOf(sheet.ChangedAt),
					Title: sheet.Title,
					URL:   grua.PageURL,
				}}, nil
			}
			if a.perdidos == nil {
				return nil, errs.New(errs.TypeInternal, "Falta la fuente de objetos perdidos: la vigilancia service-online no puede ejecutarse.")
			}
			page, err := a.perdidos.Fetch(ctx, perdidos.Query{Refresh: false, Offline: false})
			if err != nil {
				return nil, err
			}
			if !serviceOnlineLostQuery(page) {
				return nil, nil
			}
			return []watch.Entry{{
				ID:    "service-online-perdidos",
				State: "disponible",
				Day:   changedDayOf(page.ChangedAt),
				Title: page.Title,
				URL:   perdidos.PageURL,
			}}, nil
		},
		// housing-call: one entry per convocatoria de vivienda the
		// Ayuntamiento publishes (VIV-05 T1). The probe reads through the
		// HousingCalls use case, exactly the wiring the `housing calls`
		// command serves, and narrows over the published title folded, the
		// way the other listing kinds do (the empty subject cannot reach a
		// served kind: Spec.Validate demands one for SubjectGrep, and the
		// guard keeps the probe honest if it is ever called directly). The
		// state is the open/closed fact the use case computes over the
		// published dates — or the unknown word when the source publishes
		// no deadline — and never a decision about who qualifies (S4). A
		// source that publishes nothing answers zero entries, which is
		// data (the engine records the 0 → 1 reference), and a source that
		// fails travels as its own typed error, never as silence.
		"housing-call": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			res, err := a.HousingCalls(ctx, HousingCallsQuery{})
			if err != nil {
				return nil, err
			}
			subject := filter.Fold(spec.Subject)
			out := make([]watch.Entry, 0, len(res.Calls))
			for _, call := range res.Calls {
				if spec.Subject != "" && !strings.Contains(filter.Fold(call.Title), subject) {
					continue
				}
				entry := watch.Entry{
					ID:    call.ID,
					State: housingCallStateOf(call.Open),
					Title: call.Title,
					URL:   call.URL,
				}
				if day, err := time.Parse(dateDayLayout, call.StatusDate); err == nil {
					entry.Day = day
				}
				out = append(out, entry)
			}
			// The engine anchors on entries[0] and reads the list as
			// newest-first: without this order a new call in BDNS or DOGV —
			// the very event this vigilance exists for — lands after the
			// anchor and no event is delivered (JD-A-002).
			housingCallNewestFirst(out)
			return out, nil
		},
		// housing-renewal: the renewal reminder of the censo de
		// demandantes (VIV-05 T2). The subject is the enrolment date the
		// person introduced themselves (SubjectEnrolmentDate, AAAA-MM-DD);
		// it lives in the local config 0600 alone and this probe is local
		// arithmetic, without network: it reuses the real-anniversary rule
		// of VIV-02 (housingCensusValidityEnd), so an alta on 29 February
		// ends the two years on 28 February. The state is the renewal day
		// itself — the computed fact, never a decision and never a claim
		// of eligibility (S4) — and the id derives from the enrolment date
		// and the renewal day: no other field of the entry carries the
		// date of the person (P-07, the engine's SubjectEnrolmentDate
		// contract). An invalid date is the typed validation error.
		"housing-renewal": func(_ context.Context, spec watch.Spec) ([]watch.Entry, error) {
			alta, err := time.Parse(housingCensusDateLayout, strings.TrimSpace(spec.Subject))
			if err != nil {
				return nil, &watch.Error{
					Code:    watch.ErrValidation,
					Message: fmt.Sprintf("La vigilancia housing-renewal necesita una fecha de alta AAAA-MM-DD válida: %q no lo es. La fecha vive solo en la configuración local y el recordatorio es local, sin red.", spec.Subject),
				}
			}
			end, _ := housingCensusValidityEnd(alta)
			renewal := end.Format(housingCensusDateLayout)
			return []watch.Entry{{
				ID:    fmt.Sprintf("renovacion-censo-%s-%s", alta.Format(housingCensusDateLayout), renewal),
				State: renewal,
				Day:   end,
				Title: "Toca renovar la inscripción del censo de demandantes de vivienda: la vigencia dura dos años desde el alta",
				URL:   pmva.CensusProcedureURL(pmva.CensusRenovacion),
			}}, nil
		},
		// housing-promo: one entry per promotion of the curated list whose
		// state the portal still publishes through its news (VIV-05 T4). The
		// probe loops the curated list (repository data: no promotion exists
		// outside it), reads each latest evidence through the promotions
		// package's own client and parser — never HTML again, and the base
		// comes from the environment so the tests and the fetch harness point
		// it at loopback (AGENTS.md §2) — and narrows over the published
		// title and the promotion name folded, the way the other listing
		// kinds do (the empty subject cannot reach a served kind:
		// Spec.Validate demands one for SubjectGrep, and the guard keeps the
		// probe honest if it is ever called directly). The state is the one
		// the list serves — always resting on the captured evidence, never a
		// decision about who qualifies (S4) — and the day is the one the
		// evidence publishes. A piece the portal no longer serves answers no
		// entry for that promotion (data, which lets the engine record the
		// 0 → 1 transition when the piece reappears or a new state lands) and
		// a failing source travels as its own typed error, never as silence.
		"housing-promo": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			// One client per run: its cache lives in memory for this pass,
			// so each piece is requested at most once here and a new run
			// asks again (internal/httpx keeps no disk cache).
			client := promociones.NewClient(armEnv(promoNewsBaseURLEnv), a.version)
			subject := filter.Fold(spec.Subject)
			out := make([]watch.Entry, 0, len(promociones.Curated))
			for _, promotion := range promociones.Curated {
				if len(promotion.Evidence) == 0 {
					continue
				}
				evidence := promotion.Evidence[len(promotion.Evidence)-1]
				news, found, err := client.FetchNews(ctx, evidence.URL)
				if err != nil {
					return nil, err
				}
				if !found {
					continue
				}
				if spec.Subject != "" &&
					!strings.Contains(filter.Fold(news.Title), subject) &&
					!strings.Contains(filter.Fold(promotion.Name), subject) {
					continue
				}
				out = append(out, watch.Entry{
					ID:    "promocion-" + promotion.Slug,
					State: string(promotion.Status),
					Day:   promoNewsDayOf(news.PublishedAt),
					Title: news.Title,
					URL:   evidence.URL,
				})
			}
			// Newest first, like the engine's anchor contract asks: a state
			// change on a promotion that is not the first of the curated list
			// becomes the anchor and delivers its event (JD-A-001).
			housingCallNewestFirst(out)
			return out, nil
		},
		// track: the athletics track of the Estadio Joaquín Villar (DEP-09).
		// Two entries, one per page whose URL is stable: the facility sheet
		// (period, notice and published update day) and the contents page
		// (the short page that points at the sheet, the reglamento and the
		// ordenanza). The protocol PDF and the hours news live under URLs
		// that change between seasons, so the probe watches the pages that
		// link them, never a PDF URL. Newest first: the engine anchors on
		// entries[0]. Nothing here books, enrols or writes (P-11).
		// sports-window: the windows of the season the activities page
		// publishes (preinscripción, sorteo, pago, vacantes, matriculación
		// de verano), one entry each with the day it opens and the closing
		// day inside its state (the engine hashes id+state+day+title, so a
		// moved closing date changes the fingerprint). The trámite
		// deadlines of the listing are not windows: they belong to
		// sports-grant and to the calendar row. The first entry is the
		// digest of the whole (filtered) set: the engine compares only the
		// anchor (entries[0]), so a window that appears or moves in the
		// middle of the list still delivers through the digest.
		"sports-window": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			res, err := a.SportsCalendar(ctx, SportsCalendarQuery{})
			if err != nil {
				return nil, err
			}
			out := make([]watch.Entry, 0, len(res.Entries))
			for _, e := range res.Entries {
				if e.Kind == "tramite" {
					continue
				}
				out = append(out, watch.Entry{
					ID:    e.ID,
					State: sportsWindowState(e),
					Day:   sportsDayOf(e.From),
					Title: e.Title,
					URL:   e.URL,
				})
			}
			kept := sportsWatchEntries(out, spec.Subject)
			return sportsWithDigest("Ventanas de la temporada de deportes", depweb.ActivitiesURL, kept), nil
		},
		// sports-course: one entry per activity of the catalogue. The
		// source publishes no day for an activity, so the entries carry no
		// Day; the first entry is the digest of the set (count and hash of
		// the sorted id|state of the filtered activities): the engine
		// compares only the anchor, so an activity added or removed in the
		// middle of the table changes the digest and delivers.
		"sports-course": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			res, err := a.SportsCourses(ctx, SportsCoursesQuery{})
			if err != nil {
				return nil, err
			}
			if res.Incomplete {
				return nil, errs.New(errs.TypeUpstreamUnavailable, "La web municipal no sirve ahora uno de los documentos del catálogo de actividades: la vigilancia conserva lo que sabía y lo vuelve a mirar en la próxima vuelta.")
			}
			out := make([]watch.Entry, 0, len(res.Catalog.Courses))
			for _, c := range res.Catalog.Courses {
				out = append(out, watch.Entry{
					ID:    c.ID,
					State: c.Family,
					Title: c.Title,
					URL:   c.SourceURL,
				})
			}
			kept := sportsWatchEntries(out, spec.Subject)
			return sportsWithDigest("Catálogo de actividades deportivas", depweb.ActivitiesURL, kept), nil
		},
		// sports-grant: the subsidy lines of the hub and the subsidy trámite
		// rows of the listing, with the deadline day when the row publishes
		// one (the digest at the head also covers the undated hub lines, so
		// a new line delivers even when a dated row is newer).
		"sports-grant": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			res, err := a.SportsEntities(ctx, SportsEntitiesQuery{Section: "grants"})
			if err != nil {
				return nil, err
			}
			out := make([]watch.Entry, 0, len(res.Item.Entries)+9)
			for _, e := range res.Item.Entries {
				out = append(out, watch.Entry{
					ID:    e.ID,
					State: "tramite",
					Day:   sportsDayOf(e.To),
					Title: e.Title,
					URL:   e.URL,
				})
			}
			if res.Item.Hub != nil {
				for _, g := range res.Item.Hub.Grants {
					out = append(out, watch.Entry{
						ID:    "hub-" + calendarSlug(g.Label),
						State: "hub",
						Title: g.Label,
						URL:   g.URL,
					})
				}
			}
			kept := sportsWatchEntries(out, spec.Subject)
			return sportsWithDigest("Subvenciones y ayudas del deporte", depweb.SubvencionesHubURL, kept), nil
		},
		"track": func(ctx context.Context, spec watch.Spec) ([]watch.Entry, error) {
			src := a.sportsSource()
			ficha, err := src.FetchTrackFicha(ctx, depweb.Query{})
			if err != nil {
				return nil, err
			}
			contents, err := src.FetchTrackContents(ctx, depweb.Query{})
			if err != nil {
				return nil, err
			}
			subject := filter.Fold(spec.Subject)
			out := make([]watch.Entry, 0, 2)
			fichaEntry := watch.Entry{
				ID:    "track-ficha-" + depweb.TrackFichaSlug,
				State: trackFichaState(ficha),
				Title: ficha.Title,
				URL:   depweb.TrackFichaURL,
			}
			if day, derr := time.Parse(dateDayLayout, ficha.UpdatedAt); derr == nil {
				fichaEntry.Day = day
			}
			contentsEntry := watch.Entry{
				ID:    "track-contenidos",
				State: "contenidos",
				Title: contents.Title,
				URL:   depweb.TrackContentsURL,
			}
			if day, derr := time.Parse(dateDayLayout, contents.UpdatedAt); derr == nil {
				contentsEntry.Day = day
			}
			for _, entry := range []watch.Entry{fichaEntry, contentsEntry} {
				if spec.Subject != "" && !strings.Contains(filter.Fold(entry.Title), subject) {
					continue
				}
				out = append(out, entry)
			}
			housingCallNewestFirst(out)
			return out, nil
		},
	}
}

// trackFichaState is the state field of the track sheet entry: the period
// the schedule applies to and the day of the users notice, as the sheet
// publishes them, or the words that say the sheet publishes none.
func trackFichaState(ficha depweb.TrackFicha) string {
	state := "sin periodo publicado"
	if ficha.Period != nil {
		state = "periodo " + ficha.Period.Kind + " " + ficha.Period.From + " → " + ficha.Period.To
	}
	if ficha.AvisoDate != "" {
		state += "; aviso " + ficha.AvisoDate
	}
	return state
}

// housingCallNewestFirst sorts the entries of a listing probe newest first
// (newest Day on top, ties keeping the probe's own order): the engine anchors
// on the first entry, so an older-first list would hide every change that is
// not the first of it (VIV-05, JD-A-001 and JD-A-002).
func housingCallNewestFirst(entries []watch.Entry) {
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Day.After(entries[j].Day)
	})
}

// The wording the service-online probe watches, written pre-folded
// (filter.Fold: minúsculas, sin tildes) and documented from the captures of
// DIA-06 (S2, L5): the lost-property page names its portal with «portal on
// line» and carries it only as a promise; the plate is the key of the depot
// lookup the sheet would publish; and the promise markers are the words a
// page uses to promise («en breve», «próximamente») — a text that still
// carries one is only the announcement, on both pages (JD-A-007).
const (
	serviceOnlinePortalWord   = "portal"
	serviceOnlinePortalMarker = "portal on line"
	serviceOnlinePlateMarker  = "matricula"
	serviceOnlinePromiseBreve = "en breve"
	serviceOnlinePromiseSoon  = "proximamente"
)

// serviceOnlineTarget is the page one service-online vigilance watches
// (JD-A-006): the kind watches one page per vigilance and the subject
// selects it, because the wording of the portal never co-occurs with the
// wording of the plate lookup and one subject string cannot narrow both
// pages at once.
type serviceOnlineTarget int

const (
	// serviceOnlineTargetPlate watches the depot sheet (SRC-GRUA): the
	// subject names the plate («matrícula»). The signal is an annex link
	// whose label names the plate.
	serviceOnlineTargetPlate serviceOnlineTarget = iota
	// serviceOnlineTargetPortal watches the lost-property page
	// (SRC-PERDIDOS): the subject names the portal («portal»). The signal
	// is a paragraph that names «portal on line» without a promise.
	serviceOnlineTargetPortal
)

// serviceOnlineTargetOf maps the folded subject onto the page the
// vigilance watches. A subject that names neither consultation, or both,
// is a validation error that names the two wordings: there is no empty
// default that watches both pages (JD-A-006), and the subject is required
// by the kind's own shape (SubjectGrep).
func serviceOnlineTargetOf(subject string) (serviceOnlineTarget, error) {
	folded := filter.Fold(subject)
	hasPlate := strings.Contains(folded, serviceOnlinePlateMarker)
	hasPortal := strings.Contains(folded, serviceOnlinePortalWord)
	switch {
	case hasPlate && !hasPortal:
		return serviceOnlineTargetPlate, nil
	case hasPortal && !hasPlate:
		return serviceOnlineTargetPortal, nil
	default:
		return serviceOnlineTargetPlate, &watch.Error{
			Code:    watch.ErrValidation,
			Message: "La vigilancia service-online vigila una sola página: el asunto debe nombrar la consulta que vigila — «matrícula» para la consulta por matrícula del depósito (la ficha de trámite) o «portal» para el portal en línea de objetos perdidos.",
		}
	}
}

// isServiceOnlinePromise reports whether the folded text still only
// promises the service: the promise markers are the words the pages use to
// announce («en breve», «próximamente») and an announcement is never the
// service (L5). The same check guards both branches (JD-A-007).
func isServiceOnlinePromise(folded string) bool {
	return strings.Contains(folded, serviceOnlinePromiseBreve) ||
		strings.Contains(folded, serviceOnlinePromiseSoon)
}

// serviceOnlinePlateLookup reports whether the sheet publishes the online
// lookup by plate: a link of its anexos field (the only links the sheet
// publishes) whose folded label names the plate and does not still carry
// a promise marker (JD-A-007). The check sees only that field: a query
// published anywhere else — a new paragraph, another field of the sheet —
// is not seen by this probe and keeps answering zero entries, silently;
// it is not a changed web either, because the parser keeps matching the
// captured shape and serves its data, never the code 7.
func serviceOnlinePlateLookup(sheet grua.Sheet) bool {
	for _, annex := range sheet.Annexes {
		label := filter.Fold(annex.Label)
		if !strings.Contains(label, serviceOnlinePlateMarker) {
			continue
		}
		if isServiceOnlinePromise(label) {
			continue
		}
		return true
	}
	return false
}

// serviceOnlineLostQuery reports whether the lost-property page publishes
// its online query and not only the promise of it: one of the paragraphs
// that name the portal (the page's own wording) must stop carrying a
// promise marker (L5: the announcement is a fact about the page, never
// the availability of the query).
func serviceOnlineLostQuery(page perdidos.Page) bool {
	for _, paragraph := range page.Procedure {
		text := filter.Fold(paragraph)
		if !strings.Contains(text, serviceOnlinePortalMarker) {
			continue
		}
		if isServiceOnlinePromise(text) {
			continue
		}
		return true
	}
	return false
}

// housingCallStateOf names the state of one convocatoria for the probe:
// the open/closed fact the use case computed over the published dates, or
// the unknown word when the source publishes no deadline (P-04: nothing
// is guessed in, and nothing here is a decision about who qualifies).
func housingCallStateOf(open *bool) string {
	switch {
	case open == nil:
		return "desconocido"
	case *open:
		return "abierta"
	default:
		return "cerrada"
	}
}

// promoNewsBaseURLEnv is the environment variable the fetch harness uses
// to point the promotions news client at a local fixture server
// (AGENTS.md §2: make e2e; VIV-05 pass two).
const promoNewsBaseURLEnv = "ALICANTE_BASE_URL_SRC_PROMO"

// promoNewsDayOf reads the day a news piece publishes (its
// article:published_time stamp, RFC3339, already validated by the parser)
// as the calendar day of the stamp's own offset: the day the evidence
// publishes, truncated to midnight so the fingerprint never shifts the
// date across a time-zone conversion. A stamp that cannot be read leaves
// the entry dayless (P-04: nothing is guessed).
func promoNewsDayOf(stamp string) time.Time {
	parsed, err := time.Parse(time.RFC3339, stamp)
	if err != nil {
		return time.Time{}
	}
	day, err := time.Parse(dateDayLayout, parsed.Format(dateDayLayout))
	if err != nil {
		return time.Time{}
	}
	return day
}

// changedDayOf reads the day the page's «Última actualización» publishes
// (AAAA-MM-DD); a page without one leaves the entry dayless (P-04).
func changedDayOf(day string) time.Time {
	if day == "" {
		return time.Time{}
	}
	parsed, err := time.Parse("2006-01-02", day)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

// watchStdoutOrStdout returns the writer of the stdout sink: the one the CLI
// installed, or the process stdout for a caller that did not (a bare app in a
// test or the MCP server).
func (a *App) watchStdoutOrStdout() io.Writer {
	if a.watchStdout != nil {
		return a.watchStdout
	}
	return os.Stdout
}

// watchRunnerFor arms the engine: probes for the served kinds, sinks with
// the credentials of the environment, and the state store. The composition
// is rebuilt per run so the credentials are read at run time (S11: the
// environment may change between runs).
func (a *App) watchRunnerFor() (*watch.Runner, error) {
	if a.watchRunner != nil {
		return a.watchRunner, nil
	}
	state, err := a.watchState()
	if err != nil {
		return nil, err
	}
	// The HTTP sinks build their own httpx client inside internal/watch (the
	// one pinned allowance of D1): this layer composes and reads credentials,
	// it does not do HTTP.
	runner := &watch.Runner{
		Probes: a.watchProbes(),
		Sinks: map[string]watch.Deliverer{
			"stdout":   watch.StdoutSink{Out: a.watchStdoutOrStdout()},
			"file":     watch.FileSink{Path: armEnv(watch.FileEnv)},
			"desktop":  watch.NewDesktopSink(),
			"smtp":     watch.NewSMTPSink(),
			"telegram": watch.NewTelegramSink(nil),
			"ntfy":     watch.NewNtfySink(nil),
			"webhook":  watch.NewWebhookSink(nil),
		},
		State: state,
		Now:   a.now,
	}
	return runner, nil
}

// sportsWatchEntries keeps the entries whose title carries the subject (a
// plain text of the vigilancia, never a regex) and answers them newest
// first: the engine anchors on entries[0].
func sportsWatchEntries(all []watch.Entry, subject string) []watch.Entry {
	wanted := filter.Fold(subject)
	out := make([]watch.Entry, 0, len(all))
	for _, e := range all {
		if subject != "" && !strings.Contains(filter.Fold(e.Title), wanted) {
			continue
		}
		out = append(out, e)
	}
	housingCallNewestFirst(out)
	return out
}

// sportsDayOf parses a published day (AAAA-MM-DD) of a window or of a
// deadline; an absent or malformed day is the zero day.
func sportsDayOf(day *string) time.Time {
	if day == nil {
		return time.Time{}
	}
	parsed, err := time.Parse(dateDayLayout, *day)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

// sportsWindowState is the state field of a window entry: the kind of the
// window and its span (from → to) so a moved closing date changes the
// fingerprint the engine hashes.
func sportsWindowState(e SportsCalendarEntry) string {
	span := "sin fechas"
	if e.From != nil && e.To != nil {
		span = *e.From + " → " + *e.To
	} else if e.From != nil {
		span = "desde " + *e.From
	} else if e.To != nil {
		span = "hasta " + *e.To
	}
	return e.Kind + " " + span
}

// sportsWithDigest prepends the digest entry of a filtered set: the engine
// compares only the anchor (entries[0]), so the head entry carries the size
// and a hash of the sorted id|state pairs of the rest — any activity, window
// or subsidy that appears, goes or changes delivers through the digest.
func sportsWithDigest(label, url string, entries []watch.Entry) []watch.Entry {
	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		ids = append(ids, e.ID+"|"+e.State)
	}
	sort.Strings(ids)
	sum := sha256.Sum256([]byte(strings.Join(ids, "\n")))
	// The digest title counts the set in Spanish (JD-A-003): one entry is
	// «1 entrada», the plural stays «N entradas».
	count := fmt.Sprintf("%d entradas", len(entries))
	if len(entries) == 1 {
		count = "1 entrada"
	}
	digest := watch.Entry{
		ID:    "resumen",
		State: fmt.Sprintf("%d|%x", len(entries), sum[:8]),
		Title: label + " · " + count,
		URL:   url,
	}
	out := make([]watch.Entry, 0, len(entries)+1)
	out = append(out, digest)
	out = append(out, entries...)
	return out
}
