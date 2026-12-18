package watch

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// The engine tests: the anchor fingerprint, the first-run baseline, the
// closed delivery failure and the multi-watch aggregation.

// memState is an in-memory StateStore for the engine tests.
type memState struct {
	state map[string][2]string // watchID -> [entryID, hash]
}

func newMemState() *memState { return &memState{state: map[string][2]string{}} }
func (m *memState) Load(id string) (string, string, bool, error) {
	s, ok := m.state[id]
	if !ok {
		return "", "", false, nil
	}
	return s[0], s[1], true, nil
}
func (m *memState) Save(id, entryID, hash, _ string) error {
	m.state[id] = [2]string{entryID, hash}
	return nil
}

// runnerFor builds a Runner over one probe and one recording sink.
func runnerFor(probe Probe, sink func(Event) error) (*Runner, *[]Event) {
	events := &[]Event{}
	r := &Runner{
		Probes: map[Kind]Probe{"notice": probe, "contracts": probe, "job": probe},
		Sinks: map[string]Deliverer{
			"stdout": DelivererFunc(func(_ context.Context, e Event) error { return sink(e) }),
		},
		State: newMemState(),
		Now:   func() time.Time { return noticeGoldenTime },
	}
	return r, events
}

// noticeSpec is the spec the engine tests run.
func noticeSpec() Spec {
	return Spec{ID: "w1", Kind: "notice", Subject: "ordenanza", Every: time.Hour, Sinks: []string{"stdout"}}
}

// TestRunFirstRunIsBaseline pins the first-run rule: the engine stores the
// anchor and delivers nothing, so a runner that starts does not flood the
// channels; the answer says so.
func TestRunFirstRunIsBaseline(t *testing.T) {
	entries := []Entry{
		{ID: "e-1", State: "publicado", Title: "Edicto uno", URL: "https://example.invalid/1"},
		{ID: "e-2", Title: "Edicto dos", URL: "https://example.invalid/2"},
	}
	r, events := runnerFor(func(context.Context, Spec) ([]Entry, error) { return entries, nil },
		func(Event) error { return nil })
	res, err := r.Run(context.Background(), noticeSpec())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Changed {
		t.Error("the first run must be a baseline, not a change")
	}
	if len(*events) != 0 {
		t.Errorf("the first run delivered %d events, want 0", len(*events))
	}
	if res.LastEntryID != "e-1" {
		t.Errorf("the anchor is %q, want e-1 (the first served)", res.LastEntryID)
	}
	if !strings.Contains(res.Notice, "Primera ejecución") {
		t.Errorf("notice = %q, want the baseline sentence", res.Notice)
	}
	// The second run without changes stays silent.
	res, err = r.Run(context.Background(), noticeSpec())
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}
	if res.Changed || len(*events) != 0 {
		t.Errorf("the second unchanged run delivered: changed=%v events=%d", res.Changed, len(*events))
	}
	if !strings.Contains(res.Notice, "Sin cambios") {
		t.Errorf("notice = %q, want the no-change sentence", res.Notice)
	}
}

// TestRunDeliversOnChange pins the change rule: when the anchor fingerprint
// moves, the event carries the P-07 pair and every sink gets exactly one.
func TestRunDeliversOnChange(t *testing.T) {
	entries := []Entry{{ID: "e-1", State: "publicado", Title: "Edicto uno", URL: "https://example.invalid/1"}}
	var events []Event
	r, _ := runnerFor(func(context.Context, Spec) ([]Entry, error) { return entries, nil },
		func(e Event) error { events = append(events, e); return nil })
	if _, err := r.Run(context.Background(), noticeSpec()); err != nil {
		t.Fatalf("baseline Run: %v", err)
	}
	// The entry changes state.
	entries[0].State = "modificado"
	res, err := r.Run(context.Background(), noticeSpec())
	if err != nil {
		t.Fatalf("changed Run: %v", err)
	}
	if !res.Changed {
		t.Error("the changed anchor must report Changed")
	}
	if len(events) != 1 {
		t.Fatalf("delivered %d events, want 1", len(events))
	}
	e := events[0]
	if e.Title != "Edicto uno" || e.URL != "https://example.invalid/1" {
		t.Errorf("event = %+v, want the P-07 pair of the entry", e)
	}
	if e.WatchID != "w1" || e.Kind != "notice" {
		t.Errorf("event identity = %s/%s, want w1/notice", e.WatchID, e.Kind)
	}
	if res.Delivered["stdout"] != 1 {
		t.Errorf("delivered per sink = %v, want stdout:1", res.Delivered)
	}
}

// TestRunClosedFailureLeavesState pins the closed failure (D3): when a sink
// fails, the run stops, the state does not move, and no other sink receives
// the event in its place.
func TestRunClosedFailureLeavesState(t *testing.T) {
	entries := []Entry{{ID: "e-1", Title: "Edicto uno", URL: "https://example.invalid/1"}}
	delivered := 0
	fail := false
	r, _ := runnerFor(func(context.Context, Spec) ([]Entry, error) { return entries, nil },
		func(Event) error {
			delivered++
			if fail {
				return errors.New("sink caído")
			}
			return nil
		})
	if _, err := r.Run(context.Background(), noticeSpec()); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	entries[0].State = "modificado"
	fail = true
	delivered = 0
	_, err := r.Run(context.Background(), noticeSpec())
	if err == nil {
		t.Fatal("failed sink = nil, want the closed failure")
	}
	if delivered != 1 {
		t.Errorf("the sink got %d events, want exactly the failing one", delivered)
	}
	state := r.State.(*memState).state["w1"]
	if Fingerprint(entries[0]) == state[1] {
		// After the failing run the stored hash is the OLD one (the state
		// did not move); recompute the old hash to compare.
		old := entries[0]
		old.State = "publicado"
		if Fingerprint(old) != state[1] {
			t.Errorf("the stored hash = %s, want the previous anchor's hash", state[1])
		}
	}
	fail = false
	// The next run retries: the sink recovers, the event goes through.
	_, err = r.Run(context.Background(), noticeSpec())
	if err != nil {
		t.Fatalf("retry Run: %v", err)
	}
}

// TestRunPendingSourceNamesTask pins L3: a registered kind whose source is
// pending fails closed naming the task, a kind whose task is done but whose
// source publishes nothing to watch (water, DIA-04) fails closed naming its
// note, and no probe of any kind runs for either.
func TestRunPendingSourceNamesTask(t *testing.T) {
	probed := false
	r, _ := runnerFor(func(context.Context, Spec) ([]Entry, error) {
		probed = true
		return nil, nil
	}, func(Event) error { return nil })
	for _, c := range []struct{ kind, want string }{
		{"water", "DIA-04"},
		{"sports-school", "ola 5C (DEP-05)"},
	} {
		spec := Spec{ID: "w-" + c.kind, Kind: Kind(c.kind), Subject: "x", Every: 24 * time.Hour, Sinks: []string{"stdout"}}
		_, err := r.Run(context.Background(), spec)
		if err == nil {
			t.Fatalf("%s: Run = nil, want the closed «nothing is consulted» failure", c.kind)
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error = %v, want it to name %s", c.kind, err, c.want)
		}
	}
	// water names its note, not a task that would bring a probe.
	_, err := r.Run(context.Background(), Spec{ID: "w-water", Kind: "water", Subject: "x", Every: 24 * time.Hour, Sinks: []string{"stdout"}})
	if err == nil || !strings.Contains(err.Error(), "no tiene sonda") {
		t.Errorf("water: error = %v, want it to say the kind has no probe", err)
	}
	// ecopoint probes today (DEUDA-01 T3): a run without its probe wired is
	// a composition bug, the internal answer the engine pins.
	_, err = r.Run(context.Background(), Spec{ID: "w-ecopoint", Kind: "ecopoint", Subject: "x", Every: 24 * time.Hour, Sinks: []string{"stdout"}})
	if err == nil || !strings.Contains(err.Error(), "no tiene sonda conectada") {
		t.Errorf("ecopoint without a wired probe: error = %v, want the composition failure", err)
	}
	if probed {
		t.Error("a probe ran for a pending kind, want none")
	}
}

// TestRunHousingKindsProbe pins VIV-05: the three housing kinds are served
// kinds now, so a run probes them instead of answering the pending-source
// error.
func TestRunHousingKindsProbe(t *testing.T) {
	probed := map[Kind]int{}
	r := &Runner{
		Probes: map[Kind]Probe{
			"housing-promo": func(_ context.Context, _ Spec) ([]Entry, error) {
				probed["housing-promo"]++
				return nil, nil
			},
			"housing-call": func(_ context.Context, _ Spec) ([]Entry, error) {
				probed["housing-call"]++
				return nil, nil
			},
			"housing-renewal": func(_ context.Context, _ Spec) ([]Entry, error) {
				probed["housing-renewal"]++
				return nil, nil
			},
		},
		Sinks: map[string]Deliverer{
			"stdout": DelivererFunc(func(context.Context, Event) error { return nil }),
		},
		State: newMemState(),
		Now:   func() time.Time { return noticeGoldenTime },
	}
	for _, kind := range []Kind{"housing-promo", "housing-call", "housing-renewal"} {
		spec := Spec{ID: "w-" + string(kind), Kind: kind, Subject: "x", Every: 24 * time.Hour, Sinks: []string{"stdout"}}
		if _, err := r.Run(context.Background(), spec); err != nil {
			t.Fatalf("%s: Run = %v, want the probe to run (the kind is served)", kind, err)
		}
		if probed[kind] != 1 {
			t.Errorf("%s: probe ran %d times, want 1", kind, probed[kind])
		}
	}
}

// TestRunUnknownKind pins the unknown-kind usage failure.
func TestRunUnknownKind(t *testing.T) {
	r, _ := runnerFor(func(context.Context, Spec) ([]Entry, error) { return nil, nil }, func(Event) error { return nil })
	spec := Spec{ID: "w", Kind: "vegetales", Subject: "x", Every: time.Hour, Sinks: []string{"stdout"}}
	_, err := r.Run(context.Background(), spec)
	if err == nil || !strings.Contains(err.Error(), "vegetales") {
		t.Errorf("error = %v, want it to name the unknown kind", err)
	}
}

// TestRunEmptySource pins the empty answer: it is a notice, never an
// error and never a delivery, and it still stores the reference (the
// empty anchor of JD-A-001), so the next sighting is an event.
func TestRunEmptySource(t *testing.T) {
	r, events := runnerFor(func(context.Context, Spec) ([]Entry, error) { return nil, nil }, func(Event) error { return nil })
	res, err := r.Run(context.Background(), noticeSpec())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(*events) != 0 || res.Changed {
		t.Errorf("empty source delivered: changed=%v events=%d", res.Changed, len(*events))
	}
	if res.Notice == "" {
		t.Error("the empty answer carries no notice")
	}
	id, hash, found, err := r.State.Load("w1")
	if err != nil || !found {
		t.Fatalf("the empty run stored no readable state: %v", err)
	}
	if id != "" || hash != "" {
		t.Errorf("the empty run stored %q/%q, want the empty reference", id, hash)
	}
}

// TestRunZeroEntriesThenOneDeliversTheTransition pins the 0 → 1
// transition (JD-A-001): a probe that answers zero entries on the first
// run and one entry on the second makes the second run deliver exactly
// one event, because the first run stored the empty reference instead of
// leaving the watch without a state to compare against.
func TestRunZeroEntriesThenOneDeliversTheTransition(t *testing.T) {
	var entries []Entry
	var recorded []Event
	r, _ := runnerFor(func(context.Context, Spec) ([]Entry, error) { return entries, nil },
		func(e Event) error { recorded = append(recorded, e); return nil })
	res, err := r.Run(context.Background(), noticeSpec())
	if err != nil {
		t.Fatalf("zero-entry Run: %v", err)
	}
	if res.Changed || len(recorded) != 0 {
		t.Errorf("the zero-entry run delivered: changed=%v events=%d", res.Changed, len(recorded))
	}
	if !strings.Contains(res.Notice, "se guarda la referencia") {
		t.Errorf("notice = %q, want the stored-reference sentence", res.Notice)
	}
	id, hash, found, err := r.State.Load("w1")
	if err != nil {
		t.Fatalf("Load after the zero-entry run: %v", err)
	}
	if !found {
		t.Fatal("the zero-entry run stored no state, want the empty reference")
	}
	if id != "" || hash != "" {
		t.Errorf("the zero-entry run stored %q/%q, want an empty reference no entry could look like", id, hash)
	}
	// The source publishes the entry: the engine delivers, it does not
	// take the first sighting for a baseline.
	entries = []Entry{{ID: "e-1", State: "disponible", Title: "Consulta por matrícula", URL: "https://example.invalid/consulta"}}
	res, err = r.Run(context.Background(), noticeSpec())
	if err != nil {
		t.Fatalf("entry Run: %v", err)
	}
	if !res.Changed {
		t.Error("the run after the stored empty reference must report Changed")
	}
	if len(recorded) != 1 {
		t.Fatalf("delivered %d events, want exactly the one event of the transition", len(recorded))
	}
	if res.Delivered["stdout"] != 1 {
		t.Errorf("delivered per sink = %v, want stdout:1", res.Delivered)
	}
	if e := recorded[0]; e.Title != "Consulta por matrícula" || e.URL != "https://example.invalid/consulta" {
		t.Errorf("event = %+v, want the P-07 pair of the entry", e)
	}
	// And a third run with the same entry sees no change again.
	if _, err := r.Run(context.Background(), noticeSpec()); err != nil {
		t.Fatalf("third Run: %v", err)
	}
	if len(recorded) != 1 {
		t.Errorf("the third run delivered again: events=%d, want the single event of the transition", len(recorded))
	}
}

// TestRunAllAggregates pins the multi-watch run: every vigilance reports,
// and one failing vigilance does not silence the others — but the error
// surfaces (never silence).
func TestRunAllAggregates(t *testing.T) {
	failing := false
	entries := []Entry{{ID: "e-1", Title: "T", URL: "https://example.invalid/1"}}
	r, events := runnerFor(func(context.Context, Spec) ([]Entry, error) {
		return entries, nil
	}, func(Event) error {
		if failing {
			return errors.New("sink caído")
		}
		return nil
	})
	specs := []Spec{
		{ID: "a", Kind: "notice", Subject: "x", Every: time.Hour, Sinks: []string{"stdout"}},
		{ID: "b", Kind: "notice", Subject: "y", Every: time.Hour, Sinks: []string{"stdout"}},
	}
	// Baselines first, then a change with a failing sink, then a recovery.
	for _, spec := range specs {
		if _, err := r.Run(context.Background(), spec); err != nil {
			t.Fatalf("baseline %s: %v", spec.ID, err)
		}
	}
	if len(*events) != 0 {
		t.Errorf("baselines delivered %d events, want 0", len(*events))
	}
	// Both watches see a changed source; the failing sink closes both.
	entries[0].State = "modificado"
	failing = true
	_, aggErr := r.RunAll(context.Background(), specs)
	if aggErr == nil {
		t.Fatal("all-failures sink = nil, want the closed failure")
	}
	failing = false
	results, err := r.RunAll(context.Background(), specs)
	if err != nil {
		t.Fatalf("recovery: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %d, want one per vigilance", len(results))
	}
	for _, res := range results {
		if !res.Changed {
			t.Errorf("recovery of %s did not deliver (changed=%v): the failed run left the old state in place, so the retry delivers", res.WatchID, res.Changed)
		}
		if res.WatchID != "a" && res.WatchID != "b" {
			t.Errorf("result id = %q, want a or b", res.WatchID)
		}
	}
}

// TestRunProbeErrorSurfaces pins that a probe error is not swallowed: the
// source's own failure (code 5/6/7 upstream) travels to the caller.
func TestRunProbeErrorSurfaces(t *testing.T) {
	boom := fmt.Errorf("upstream 500")
	r, _ := runnerFor(func(context.Context, Spec) ([]Entry, error) { return nil, boom }, func(Event) error { return nil })
	_, err := r.Run(context.Background(), noticeSpec())
	if !errors.Is(err, boom) {
		t.Errorf("error = %v, want the probe's own error", err)
	}
}
