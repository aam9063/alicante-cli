package watch

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// This file is the engine (WATCH-01): run one saved vigilance or every one,
// compare the fingerprint of what the probe saw against the stored state,
// and hand the changed entries to the sinks. The engine never schedules
// itself: `watch run` is an on-demand execution and the state it leaves is
// the id + hash of the last entry seen (D2, store.watch_state).

// StateStore is the persistence the engine needs (D2): the id and hash of
// the last entry seen per watch. internal/store implements it through
// SetWatchState/WatchState; the app layer adapts it.
type StateStore interface {
	// Load returns the stored fingerprint of one watch; found is false when
	// the watch has never run.
	Load(watchID string) (entryID, entryHash string, found bool, err error)
	// Save records the new last-entry-seen. It replaces any previous state.
	Save(watchID, entryID, entryHash, updatedAt string) error
}

// Probe is the read one kind runs against its source (WATCH-02): it returns
// the entries the source serves today for the subject, in any order. A
// probe never writes, never loops and never invents: it reads through the
// use-case layer, exactly like the command of its source.
type Probe func(ctx context.Context, spec Spec) ([]Entry, error)

// Deliverer is the write side of one sink: it receives one event and
// delivers it, or fails. The HTTP sinks are delivered with the pure loads
// this package builds and internal/httpx sends (D1); file, stdout, desktop
// and smtp are delivered here directly.
type Deliverer interface {
	Deliver(ctx context.Context, e Event) error
}

// DelivererFunc adapts a function to Deliverer.
type DelivererFunc func(ctx context.Context, e Event) error

// Deliver implements Deliverer.
func (f DelivererFunc) Deliver(ctx context.Context, e Event) error { return f(ctx, e) }

// Runner is the engine: one runner per process, with its probes, its
// deliverers per sink and its state store.
type Runner struct {
	// Probes map every served kind to its read. A kind missing here is a
	// pending source (L3): the run answers with the task name.
	Probes map[Kind]Probe
	// Sinks map every sink name to its deliverer.
	Sinks map[string]Deliverer
	// State is the watch_state store.
	State StateStore
	// Now is the clock (injected; the app wires the app clock).
	Now func() time.Time
}

// Run executes one vigilance: probe, fingerprint, deliver the changes, save
// the state. The first run that sees entries delivers nothing: the baseline
// is stored, so a runner that starts up does not flood the channels with
// everything the source currently serves; from the second run on, every
// entry whose fingerprint differs is an event. A run that answers zero
// entries is also a run (JD-A-001): it stores the empty reference, so the
// next run that sees an entry compares against it and delivers instead of
// taking the first sighting for a baseline. meta.last_entry_id in the run
// answer carries what the baseline left.
func (r *Runner) Run(ctx context.Context, spec Spec) (RunResult, error) {
	res := RunResult{WatchID: spec.ID, Kind: spec.Kind, Delivered: map[string]int{}}
	if !IsKnown(spec.Kind) {
		return res, &Error{
			Code:    ErrValidation,
			Message: fmt.Sprintf("El tipo %q no es un tipo de vigilancia: los válidos son %s.", spec.Kind, quoteKinds(KnownKinds())),
		}
	}
	task, pending := PendingTask(spec.Kind)
	if pending {
		return res, pendingSource(spec.Kind, task)
	}
	// A kind whose task is done but whose source publishes nothing to watch
	// (water, DIA-04) stays registered without a probe: the run answers with
	// its note, the honest «nothing is consulted», never a composition error.
	if note, ok := PendingNote(spec.Kind); ok {
		return res, noteSource(spec.Kind, note)
	}
	probe, ok := r.Probes[spec.Kind]
	if !ok {
		// A served kind without a wired probe is a composition bug, not a
		// usage problem: the honest answer is internal, and the detail
		// names the missing wiring.
		return res, &Error{Code: ErrDelivery, Message: fmt.Sprintf("El tipo «%s» está servido pero no tiene sonda conectada: error de composición interna.", spec.Kind)}
	}
	entries, err := probe(ctx, spec)
	if err != nil {
		return res, err
	}
	if len(entries) == 0 {
		// A run that answers zero entries is still a run (JD-A-001): the
		// state is saved with an empty anchor and the run's stamp, the
		// same fields the state always stores, so the next run that sees
		// an entry compares against this reference and delivers the event
		// through the sinks instead of taking it for the baseline.
		if err := r.State.Save(spec.ID, "", "", r.Now().Format(time.RFC3339)); err != nil {
			return res, &Error{Code: ErrDelivery, Message: fmt.Sprintf("No se pudo guardar el estado de la vigilancia: %v.", err)}
		}
		res.Notice = "La fuente no sirvió ninguna entrada para este asunto: se guarda la referencia y se avisará cuando la publique."
		return res, nil
	}

	lastID, lastHash, found, err := r.State.Load(spec.ID)
	if err != nil {
		return res, &Error{Code: ErrDelivery, Message: fmt.Sprintf("No se pudo leer el estado de la vigilancia: %v.", err)}
	}
	if found && lastID != "" {
		// The kind fixes which entry defines the watch's position: the
		// fingerprint of that entry is what changed means.
		res.Baseline = lastID
	}
	anchor, anchorIdx, anchorHash := pickAnchor(entries, spec.Kind)
	if anchorHash == "" {
		anchorHash = Fingerprint(anchor)
	}
	res.LastEntryID = anchor.ID
	if !found || lastID != anchor.ID || lastHash != anchorHash {
		// First run (baseline), a different anchor entry, or a changed
		// fingerprint of the same entry: the anchor is the event (P-07 pair
		// only). The very first run delivers nothing — it stores the
		// baseline, so a runner that starts does not flood the channels —
		// and every later difference delivers once per sink.
		if !found {
			res.LastEntryID = anchor.ID
			res.Changed = false
			res.Notice = "Primera ejecución: se guarda la referencia y no se avisa de nada."
		} else {
			event := Notice(spec.ID, spec.Kind, anchor.Title, anchor.URL, r.Now())
			var firstErr error
			for _, name := range orderedSinks(spec.Sinks) {
				d, ok := r.Sinks[name]
				if !ok {
					return res, &Error{Code: ErrDelivery, Message: fmt.Sprintf("El sink «%s» no está conectado: error de composición interna.", name)}
				}
				if err := d.Deliver(ctx, event); err != nil {
					// D3 and its neighbours: a closed failure stops the run.
					// Nothing is delivered through another channel in its
					// place; the state is not moved, so the next run retries.
					if firstErr == nil {
						firstErr = err
					}
					break
				}
				res.Delivered[name]++
			}
			if firstErr != nil {
				return res, firstErr
			}
			res.Changed = true
			res.Notice = "La entrada vigilada cambió: aviso entregado."
		}
	} else {
		res.Notice = "Sin cambios desde la última ejecución."
	}
	// The state carries the anchor id + hash only (D2). It is written after
	// a successful delivery so a failed sink leaves the old state in place.
	if err := r.State.Save(spec.ID, anchor.ID, anchorHash, r.Now().Format(time.RFC3339)); err != nil {
		return res, &Error{Code: ErrDelivery, Message: fmt.Sprintf("No se pudo guardar el estado de la vigilancia: %v.", err)}
	}
	res.EntriesSeen = len(entries)
	res.AnchorIndex = anchorIdx
	return res, nil
}

// RunAll executes every saved vigilance in id order and reports one result
// per watch, plus the failures. A failed vigilance does not stop the others
// (one broken sink must not silence the rest), but its error is returned so
// the caller can fail the command closed (D3: never silence).
func (r *Runner) RunAll(ctx context.Context, specs []Spec) ([]RunResult, error) {
	results := make([]RunResult, 0, len(specs))
	var failures []error
	for _, spec := range specs {
		res, err := r.Run(ctx, spec)
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", spec.ID, err))
			continue
		}
		results = append(results, res)
	}
	return results, joinErrors(failures)
}

// RunResult is the answer of one executed vigilance.
type RunResult struct {
	// WatchID and Kind identify the vigilance.
	WatchID string
	Kind    Kind
	// Changed reports whether the anchor fingerprint moved since the last
	// run (false also on the first baseline run).
	Changed bool
	// Baseline is the entry id the previous run stored, when there was one.
	Baseline string
	// LastEntryID is the anchor entry of this run.
	LastEntryID string
	// AnchorIndex is the position of the anchor in the served order (for
	// the readable output).
	AnchorIndex int
	// EntriesSeen is how many entries the probe returned.
	EntriesSeen int
	// Delivered counts the events per sink that got one.
	Delivered map[string]int
	// Notice is the human sentence of what happened.
	Notice string
}

// pickAnchor chooses the entry whose fingerprint defines the vigilance: the
// one the kind watches (the newest by day for the listing kinds, the first
// served otherwise) and the hash of the stored entry when the id matches.
// The engine cannot know per-kind ordering beyond what the probe hands in:
// probes return their entries in the source's own order, newest first, so
// the anchor is the first entry, and the stored hash of that same id wins
// over a recomputed one only when the id matches (it always does: the
// anchor id is what the state stores).
func pickAnchor(entries []Entry, _ Kind) (Entry, int, string) {
	if len(entries) == 0 {
		return Entry{}, -1, ""
	}
	return entries[0], 0, ""
}

// orderedSinks returns the sink names of the spec, de-duplicated in the
// order the person listed them: the first sink named gets the event first,
// and a sink repeated twice runs once.
func orderedSinks(names []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(names))
	for _, n := range names {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// joinErrors folds the failures into one error, newline separated, so a
// multi-watch run reports every closed failure at once.
func joinErrors(errs []error) error {
	switch len(errs) {
	case 0:
		return nil
	case 1:
		return errs[0]
	default:
		parts := make([]string, 0, len(errs))
		for _, e := range errs {
			parts = append(parts, e.Error())
		}
		return &Error{Code: ErrDelivery, Message: strings.Join(parts, "\n")}
	}
}
