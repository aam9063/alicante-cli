package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/cita"
	"github.com/aam9063/alicante-cli/internal/watch"
)

// The use-case tests of `watch` (WATCH-01/02 T3): spec validation, the
// closed credential failure, the pending kinds and the engine composition
// against a fixed clock and an in-memory state.

// watchGoldenTime is the fixed moment the tests run at.
var watchGoldenTime = time.Date(2026, 12, 12, 9, 0, 0, 0, time.FixedZone("CET", 3600))

// newWatchApp builds an App with the watch use case wired for tests: the
// notice probe serves one fixed entry, the state is in memory and the HTTP
// sinks post to the given base URL (the httptest doubles live in the cli
// tests; here the sender is a recorder).
func newWatchApp(t *testing.T) (*App, *memWatchState, *[]watch.Event) {
	t.Helper()
	a := &App{now: func() time.Time { return watchGoldenTime }}
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	a.watchConfigPathOverride = func() (string, error) { return path, nil }
	state := newMemWatchState()
	events := &[]watch.Event{}
	probes := map[watch.Kind]watch.Probe{
		"notice": func(context.Context, watch.Spec) ([]watch.Entry, error) {
			return []watch.Entry{{ID: "edicto-1", Title: "Edicto de prueba", URL: "https://example.invalid/1"}}, nil
		},
		"contracts": func(context.Context, watch.Spec) ([]watch.Entry, error) {
			return []watch.Entry{{ID: "t-1", Title: "Licitación de prueba", URL: "https://example.invalid/t"}}, nil
		},
	}
	a.watchRunner = &watch.Runner{
		Probes: probes,
		Sinks: map[string]watch.Deliverer{
			"stdout": watch.DelivererFunc(func(_ context.Context, e watch.Event) error {
				*events = append(*events, e)
				return nil
			}),
			// The real smtp sink over the injected environment: its closed
			// failure is what the D3 test pins.
			"smtp": watch.NewSMTPSink(),
		},
		State: state,
		Now:   func() time.Time { return watchGoldenTime },
	}
	return a, state, events
}

// memWatchState is the in-memory StateStore of the tests.
type memWatchState struct{ state map[string][2]string }

func newMemWatchState() *memWatchState { return &memWatchState{state: map[string][2]string{}} }

func (m *memWatchState) Load(id string) (string, string, bool, error) {
	s, ok := m.state[id]
	if !ok {
		return "", "", false, nil
	}
	return s[0], s[1], true, nil
}

func (m *memWatchState) Save(id, entryID, hash, _ string) error {
	m.state[id] = [2]string{entryID, hash}
	return nil
}

// TestWatchAddRejectsUnknownKind pins the closed vocabulary of --type: an
// unknown kind is a usage error naming the valid kinds.
func TestWatchAddRejectsUnknownKind(t *testing.T) {
	a, _, _ := newWatchApp(t)
	_, err := a.WatchAdd(context.Background(), WatchAddQuery{
		Kind: "vegetales", Subject: "x", Every: time.Hour, Sinks: []string{"stdout"},
	})
	if err == nil {
		t.Fatal("unknown kind = nil, want a usage error")
	}
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUsage {
		t.Fatalf("error = %v, want the usage type", err)
	}
	if !strings.Contains(e.Message, "vegetales") {
		t.Errorf("message = %q, want it to name the kind", e.Message)
	}
}

// TestWatchAddRejectsIntervalUnderMinimum pins D5: an --every under the
// kind's floor is a usage error that says the minimum; the exact floor is
// accepted; a bigger interval is accepted.
func TestWatchAddRejectsIntervalUnderMinimum(t *testing.T) {
	a, _, _ := newWatchApp(t)
	cases := []struct {
		kind  watch.Kind
		every time.Duration
		min   time.Duration
	}{
		{"notice", 10 * time.Minute, 30 * time.Minute},
		{"appointment", 5 * time.Minute, 15 * time.Minute},
		{"regs", 12 * time.Hour, 24 * time.Hour},
		{"service-online", time.Hour, 7 * 24 * time.Hour},
	}
	for _, c := range cases {
		_, err := a.WatchAdd(context.Background(), WatchAddQuery{
			Kind: c.kind, Subject: "x", Every: c.every, Sinks: []string{"stdout"},
		})
		if err == nil {
			t.Fatalf("%s with %s = nil, want the usage error", c.kind, c.every)
		}
		e, ok := err.(*errs.Error)
		if !ok || e.Type != errs.TypeUsage {
			t.Fatalf("%s: error = %v, want the usage type", c.kind, err)
		}
		if !strings.Contains(e.Message, c.min.String()) {
			t.Errorf("%s: message = %q, want it to say the minimum %s", c.kind, e.Message, c.min)
		}
	}
	// The exact floor and a bigger interval are accepted.
	for _, every := range []time.Duration{30 * time.Minute, time.Hour, 24 * time.Hour} {
		spec, err := a.WatchAdd(context.Background(), WatchAddQuery{
			Kind: "notice", Subject: "ordenanza", Every: every, Sinks: []string{"stdout"},
		})
		if err != nil {
			t.Fatalf("notice with %s: %v", every, err)
		}
		if spec.Every != every {
			t.Errorf("spec.Every = %s, want %s", spec.Every, every)
		}
	}
}

// TestWatchAddAcceptsPendingKinds pins L3: the pending kinds register with
// their interval and their subject, and add answers the saved spec.
func TestWatchAddAcceptsPendingKinds(t *testing.T) {
	a, _, _ := newWatchApp(t)
	spec, err := a.WatchAdd(context.Background(), WatchAddQuery{
		Kind: "water", Subject: "calle propia", Every: 6 * time.Hour, Sinks: []string{"stdout"},
	})
	if err != nil {
		t.Fatalf("add water: %v", err)
	}
	if spec.Kind != "water" || spec.Subject != "calle propia" {
		t.Errorf("spec = %+v, want the saved water vigilance", spec)
	}
}

// TestWatchAddRequiresSubjectAndSink pins the subject and sink requirements.
func TestWatchAddRequiresSubjectAndSink(t *testing.T) {
	a, _, _ := newWatchApp(t)
	_, err := a.WatchAdd(context.Background(), WatchAddQuery{
		Kind: "notice", Every: time.Hour, Sinks: []string{"stdout"},
	})
	if err == nil || !strings.Contains(err.Error(), "asunto") {
		t.Errorf("no subject error = %v, want it to demand the asunto", err)
	}
	_, err = a.WatchAdd(context.Background(), WatchAddQuery{
		Kind: "notice", Subject: "x", Every: time.Hour,
	})
	if err == nil || !strings.Contains(err.Error(), "sink") {
		t.Errorf("no sinks error = %v, want it to demand a sink", err)
	}
	_, err = a.WatchAdd(context.Background(), WatchAddQuery{
		Kind: "notice", Subject: "x", Every: time.Hour, Sinks: []string{"paloma"},
	})
	if err == nil || !strings.Contains(err.Error(), "paloma") {
		t.Errorf("unknown sink error = %v, want it to name the sink", err)
	}
}

// TestWatchAddUnknownSinkType pins the sink vocabulary of --sink.
func TestWatchAddUnknownSinkType(t *testing.T) {
	if got := watch.KnownSinks(); len(got) != 7 {
		t.Errorf("KnownSinks = %v, want 7 sinks", got)
	}
}

// TestWatchRunPendingKindNamesTask pins L3 on run: a registered kind whose
// source is pending answers a usage error naming the task, and no probe of
// any kind runs.
func TestWatchRunPendingKindNamesTask(t *testing.T) {
	a, _, _ := newWatchApp(t)
	for _, c := range []struct {
		kind, task string
		every      time.Duration
	}{
		{"ecopoint", "DIA-01", 24 * time.Hour},
		{"water", "DIA-04", 6 * time.Hour},
		{"service-online", "DIA-06", 7 * 24 * time.Hour},
	} {
		if _, err := a.WatchAdd(context.Background(), WatchAddQuery{
			Kind: watch.Kind(c.kind), Subject: "x", Every: c.every, Sinks: []string{"stdout"},
			ID: "w-" + c.kind,
		}); err != nil {
			t.Fatalf("add %s: %v", c.kind, err)
		}
		_, err := a.WatchRun(context.Background(), WatchRunQuery{ID: "w-" + c.kind})
		if err == nil {
			t.Fatalf("run %s = nil, want the pending-source failure", c.kind)
		}
		e, ok := err.(*errs.Error)
		if !ok || e.Type != errs.TypeUsage {
			t.Fatalf("run %s: error = %v, want the usage type", c.kind, err)
		}
		if !strings.Contains(e.Message, c.task) {
			t.Errorf("run %s: message = %q, want it to name %s", c.kind, e.Message, c.task)
		}
	}
}

// TestWatchRunUnknownWatch pins §6.3 code 4: a run of an id that names
// nothing is not_found.
func TestWatchRunUnknownWatch(t *testing.T) {
	a, _, _ := newWatchApp(t)
	_, err := a.WatchRun(context.Background(), WatchRunQuery{ID: "desconocida"})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeNotFound {
		t.Fatalf("error = %v, want not_found", err)
	}
	if errs.ExitCode(e.Type) != 4 {
		t.Errorf("exit code = %d, want 4", errs.ExitCode(e.Type))
	}
}

// TestWatchRunBaselineAndChange pins the engine through the use case: the
// first run stores the baseline silently; a changed source delivers one
// event per sink with the P-07 pair.
func TestWatchRunBaselineAndChange(t *testing.T) {
	a, state, events := newWatchApp(t)
	entry := watch.Entry{ID: "edicto-1", State: "publicado", Title: "Edicto de prueba", URL: "https://example.invalid/1"}
	a.watchRunner.Probes["notice"] = func(context.Context, watch.Spec) ([]watch.Entry, error) {
		return []watch.Entry{entry}, nil
	}
	if _, err := a.WatchAdd(context.Background(), WatchAddQuery{
		Kind: "notice", Subject: "ordenanza", Every: 30 * time.Minute, Sinks: []string{"stdout"},
	}); err != nil {
		t.Fatalf("add: %v", err)
	}
	results, err := a.WatchRun(context.Background(), WatchRunQuery{ID: idNoticiaOrdenanza()})
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	if len(results) != 1 || results[0].Changed || len(*events) != 0 {
		t.Errorf("first run delivered: changed=%v events=%d", results[0].Changed, len(*events))
	}
	// The change.
	entry.State = "modificado"
	results, err = a.WatchRun(context.Background(), WatchRunQuery{ID: idNoticiaOrdenanza()})
	if err != nil {
		t.Fatalf("changed run: %v", err)
	}
	if len(results) != 1 || !results[0].Changed {
		t.Error("the changed run must report Changed")
	}
	if len(*events) != 1 {
		t.Fatalf("delivered %d events, want 1", len(*events))
	}
	e := (*events)[0]
	if e.Title != "Edicto de prueba" || e.URL != "https://example.invalid/1" {
		t.Errorf("event = %+v, want the P-07 pair", e)
	}
	// The state carries only id + hash.
	id, hash, found, err := state.Load(idNoticiaOrdenanza())
	if err != nil || !found {
		t.Fatalf("state not saved: %v", err)
	}
	if id != "edicto-1" || len(hash) != 64 {
		t.Errorf("state = %s/%s, want the entry id and the 64-char hash", id, hash)
	}
}

// TestWatchRunDeliversSMTPClosedFailure pins D3 through the use case: a
// vigilance with the smtp sink and no environment answers the exact D3
// sentence with the usage type, and no other sink receives the event.
func TestWatchRunDeliversSMTPClosedFailure(t *testing.T) {
	a, _, _ := newWatchApp(t)
	var events []watch.Event
	a.watchRunner.Sinks["stdout"] = watch.DelivererFunc(func(_ context.Context, e watch.Event) error {
		events = append(events, e)
		return nil
	})
	entry := watch.Entry{ID: "edicto-1", State: "publicado", Title: "Edicto de prueba", URL: "https://example.invalid/1"}
	a.watchRunner.Probes["notice"] = func(context.Context, watch.Spec) ([]watch.Entry, error) {
		return []watch.Entry{entry}, nil
	}
	if _, err := a.WatchAdd(context.Background(), WatchAddQuery{
		Kind: "notice", Subject: "ordenanza", Every: 30 * time.Minute, Sinks: []string{"smtp", "stdout"},
	}); err != nil {
		t.Fatalf("add: %v", err)
	}
	// Baseline first (the sink list runs but the baseline delivers nothing).
	if _, err := a.WatchRun(context.Background(), WatchRunQuery{ID: idNoticiaOrdenanza()}); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	// The change with the smtp credential missing: the variables are unset
	// (t.Setenv with "" marks them set-but-empty, and the sink reads
	// them through the same os.Getenv the production sink uses).
	entry.State = "modificado"
	for _, envKey := range []string{
		"ALICANTE_WATCH_SMTP_HOST", "ALICANTE_WATCH_SMTP_PORT", "ALICANTE_WATCH_SMTP_FROM",
		"ALICANTE_WATCH_SMTP_TO", "ALICANTE_WATCH_SMTP_USER", "ALICANTE_WATCH_SMTP_PASS",
	} {
		t.Setenv(envKey, "")
		os.Unsetenv(envKey)
	}
	_, err := a.WatchRun(context.Background(), WatchRunQuery{ID: idNoticiaOrdenanza()})
	if err == nil {
		t.Fatal("missing smtp credential = nil, want the closed failure")
	}
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUsage {
		t.Fatalf("error = %v, want the usage type", err)
	}
	want := "La vigilancia necesita la variable de entorno ALICANTE_WATCH_SMTP_HOST para el sink «smtp», y no está definida. No se envía nada."
	if e.Message != want {
		t.Errorf("message = %q, want exactly %q", e.Message, want)
	}
	if len(events) != 0 {
		t.Errorf("the stdout sink received %d events, want 0 (the closed failure stops the run)", len(events))
	}
}

// TestWatchListAndRemove pins the config round trip: add, list (in order),
// remove, and the remove of an unknown id is not_found.
func TestWatchListAndRemove(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	a, _, _ := newWatchApp(t)
	a.watchConfigPathOverride = func() (string, error) { return path, nil }

	for _, c := range []struct{ kind, subject string }{
		{"notice", "ordenanza"},
		{"contracts", "servicios"},
	} {
		if _, err := a.WatchAdd(context.Background(), WatchAddQuery{
			Kind: watch.Kind(c.kind), Subject: c.subject, Every: 6 * time.Hour, Sinks: []string{"stdout"},
		}); err != nil {
			t.Fatalf("add %s: %v", c.kind, err)
		}
	}
	specs, err := a.WatchList()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(specs) != 2 {
		t.Fatalf("list = %d specs, want 2", len(specs))
	}
	if specs[0].Kind != "notice" || specs[1].Kind != "contracts" {
		t.Errorf("list order = %s,%s, want the config order", specs[0].Kind, specs[1].Kind)
	}
	// The file is 0600 (POSIX; Windows governs access by ACLs).
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat config: %v", err)
		}
		if perm := info.Mode().Perm(); perm&0o077 != 0 {
			t.Errorf("config permissions = %04o, want 0600", perm)
		}
	}
	// Remove one; the other stays.
	removed, err := a.WatchRemove(idNoticiaOrdenanza())
	if err != nil || !removed {
		t.Fatalf("remove: %v (removed %v)", err, removed)
	}
	specs, err = a.WatchList()
	if err != nil {
		t.Fatalf("list after remove: %v", err)
	}
	if len(specs) != 1 || specs[0].Kind != "contracts" {
		t.Errorf("list after remove = %+v, want only contracts", specs)
	}
	// Removing an unknown id is not_found.
	_, err = a.WatchRemove("desconocida")
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeNotFound {
		t.Errorf("remove unknown = %v, want not_found", err)
	}
}

// TestWatchListEmpty pins the empty list answer: no config is not an error.
func TestWatchListEmpty(t *testing.T) {
	dir := t.TempDir()
	a, _, _ := newWatchApp(t)
	a.watchConfigPathOverride = func() (string, error) { return filepath.Join(dir, "config.toml"), nil }
	specs, err := a.WatchList()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(specs) != 0 {
		t.Errorf("list = %v, want empty", specs)
	}
}

// TestWatchRunAllFailsClosed pins the run-all aggregation: one broken
// vigilance surfaces its error, the others still report.
func TestWatchRunAllFailsClosed(t *testing.T) {
	a, _, _ := newWatchApp(t)
	// One served vigilance and one pending.
	if _, err := a.WatchAdd(context.Background(), WatchAddQuery{
		Kind: "notice", Subject: "x", Every: 30 * time.Minute, Sinks: []string{"stdout"},
	}); err != nil {
		t.Fatalf("add notice: %v", err)
	}
	if _, err := a.WatchAdd(context.Background(), WatchAddQuery{
		Kind: "water", Subject: "y", Every: 6 * time.Hour, Sinks: []string{"stdout"},
	}); err != nil {
		t.Fatalf("add water: %v", err)
	}
	results, err := a.WatchRunAll(context.Background())
	if err == nil {
		t.Fatal("run-all with a pending kind = nil, want the closed failure")
	}
	if !strings.Contains(err.Error(), "DIA-04") {
		t.Errorf("error = %v, want it to name the water task", err)
	}
	if len(results) != 1 {
		t.Errorf("results = %d, want the served vigilance only", len(results))
	}
}

// TestWatchErrorMapping pins the §6.3 mapping of the engine errors.
func TestWatchErrorMapping(t *testing.T) {
	cases := []struct {
		err  error
		want errs.Type
	}{
		{&watch.Error{Code: watch.ErrMissingCredential, Message: "x"}, errs.TypeUsage},
		{&watch.Error{Code: watch.ErrPendingSource, Message: "x"}, errs.TypeUsage},
		{&watch.Error{Code: watch.ErrUnknownWatch, Message: "x"}, errs.TypeNotFound},
		{&watch.Error{Code: watch.ErrValidation, Message: "x"}, errs.TypeUsage},
		{&watch.Error{Code: watch.ErrDelivery, Message: "x"}, errs.TypeSourceUnavailable},
	}
	for _, c := range cases {
		got := watchErrorType(c.err.(*watch.Error).Code)
		if got != c.want {
			t.Errorf("watchErrorType(%s) = %s, want %s", c.err.(*watch.Error).Code, got, c.want)
		}
	}
	// A non-watch error travels untouched.
	other := errors.New("otro")
	if got := watchErrorFrom(other); got != nil && got != other {
		t.Errorf("watchErrorFrom(otro) = %v, want the error untouched", got)
	}
}

// idNoticiaOrdenanza is the derived id of the notice vigilance of the
// tests (the fold of the kind and subject).
func idNoticiaOrdenanza() string { return "vigilancia-notice-ordenanza" }

// TestWatchAppointmentProbeReadsTheFirstSlot pins the appointment probe
// (JD-A-002): the kind is served, so it must read the cita use case and
// report the first free slot as the entry the engine compares, instead of
// answering a composition error.
func TestWatchAppointmentProbeReadsTheFirstSlot(t *testing.T) {
	horizon := 15
	src := &fakeCitaSource{
		areas:     []cita.Area{{ID: "R", Name: "Sanciones"}},
		gestiones: map[string][]cita.Gestion{"R": {{AreaID: "R", QueueID: "A", Name: "SANCIONES", DaysAhead: &horizon}}},
		slots: []model.AppointmentSlot{{
			Base:    model.Base{ID: "hueco-R-A"},
			AreaID:  "R",
			QueueID: "A",
			Date:    mustAppDate(t, "2026-12-13"),
			Time:    "09:00",
		}},
	}
	a := New("test", WithClock(func() time.Time { return watchGoldenTime }), WithCitaSource(src))

	entries, err := a.watchProbes()["appointment"](context.Background(), watch.Spec{
		ID: "vigilancia-appointment-r-a", Kind: "appointment", Subject: "R-A", Every: 15 * time.Minute,
	})
	if err != nil {
		t.Fatalf("appointment probe: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want the one free slot", len(entries))
	}
	got := entries[0]
	if !strings.Contains(got.ID, "2026-12-13") || !strings.Contains(got.ID, "09:00") {
		t.Errorf("entry id %q does not identify the slot", got.ID)
	}
	if !strings.Contains(got.Title, "09:00") || !strings.Contains(got.Title, "R-A") {
		t.Errorf("entry title %q does not name the slot and the gestión", got.Title)
	}
	if got.URL == "" {
		t.Error("the entry carries no URL")
	}
}

// TestWatchAppointmentProbeRejectsASubjectWithoutThePair: the source
// identifies a gestión with (área, cola), so a subject without the pair is a
// usage error naming the shape, not a fetch of something invented.
func TestWatchAppointmentProbeRejectsASubjectWithoutThePair(t *testing.T) {
	a := New("test", WithClock(func() time.Time { return watchGoldenTime }), WithCitaSource(&fakeCitaSource{}))
	_, err := a.watchProbes()["appointment"](context.Background(), watch.Spec{
		ID: "vigilancia-appointment-x", Kind: "appointment", Subject: "padron", Every: 15 * time.Minute,
	})
	var e *watch.Error
	if !errors.As(err, &e) || e.Code != watch.ErrValidation {
		t.Fatalf("error = %v, want a watch.ErrValidation", err)
	}
	if !strings.Contains(e.Message, "ÁREA-COLA") {
		t.Errorf("message %q does not name the subject shape", e.Message)
	}
}

// TestWatchRunStdoutSinkUsesTheInstalledWriter pins the §6.1 contract of the
// stdout sink (JD-A-001): the notice goes to the writer the CLI installed —
// stderr under --json/--jsonl — and never to the process stdout, which
// carries only the envelope.
func TestWatchRunStdoutSinkUsesTheInstalledWriter(t *testing.T) {
	var buf strings.Builder
	a, _, _ := newWatchApp(t)
	a.watchStdout = &buf
	a.watchRunner.Sinks["stdout"] = watch.StdoutSink{Out: a.watchStdoutOrStdout()}
	entry := watch.Entry{ID: "edicto-1", State: "publicado", Title: "Edicto de prueba", URL: "https://example.invalid/1"}
	a.watchRunner.Probes["notice"] = func(context.Context, watch.Spec) ([]watch.Entry, error) {
		return []watch.Entry{entry}, nil
	}
	if _, err := a.WatchAdd(context.Background(), WatchAddQuery{
		Kind: "notice", Subject: "ordenanza", Every: 30 * time.Minute, Sinks: []string{"stdout"},
	}); err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := a.WatchRun(context.Background(), WatchRunQuery{ID: idNoticiaOrdenanza()}); err != nil {
		t.Fatalf("baseline run: %v", err)
	}
	if buf.Len() != 0 {
		t.Fatalf("the baseline run wrote to the sink: %q", buf.String())
	}
	entry.State = "modificado"
	if _, err := a.WatchRun(context.Background(), WatchRunQuery{ID: idNoticiaOrdenanza()}); err != nil {
		t.Fatalf("changed run: %v", err)
	}
	if !strings.Contains(buf.String(), "Edicto de prueba") {
		t.Errorf("the installed writer got %q, want the notice", buf.String())
	}
}
