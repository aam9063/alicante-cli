package app

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/cita"
	"github.com/aam9063/alicante-cli/internal/source/grua"
	"github.com/aam9063/alicante-cli/internal/source/perdidos"
	"github.com/aam9063/alicante-cli/internal/source/pmva"
	"github.com/aam9063/alicante-cli/internal/source/promociones"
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
// source is pending answers a usage error naming the task, and a kind whose
// task is done but whose source publishes nothing to watch (water, DIA-04)
// answers its note. No probe of any kind runs for either.
func TestWatchRunPendingKindNamesTask(t *testing.T) {
	a, _, _ := newWatchApp(t)
	for _, c := range []struct {
		kind, want string
		every      time.Duration
	}{
		{"sports-school", "DEP-05", 6 * time.Hour},
		{"water", "DIA-04", 6 * time.Hour},
	} {
		if _, err := a.WatchAdd(context.Background(), WatchAddQuery{
			Kind: watch.Kind(c.kind), Subject: "x", Every: c.every, Sinks: []string{"stdout"},
			ID: "w-" + c.kind,
		}); err != nil {
			t.Fatalf("add %s: %v", c.kind, err)
		}
		_, err := a.WatchRun(context.Background(), WatchRunQuery{ID: "w-" + c.kind})
		if err == nil {
			t.Fatalf("run %s = nil, want the closed «nothing is consulted» failure", c.kind)
		}
		e, ok := err.(*errs.Error)
		if !ok || e.Type != errs.TypeUsage {
			t.Fatalf("run %s: error = %v, want the usage type", c.kind, err)
		}
		if !strings.Contains(e.Message, c.want) {
			t.Errorf("run %s: message = %q, want it to name %s", c.kind, e.Message, c.want)
		}
	}
	// water's message says its note, not a task that would bring a probe.
	_, err := a.WatchRun(context.Background(), WatchRunQuery{ID: "w-water"})
	if err == nil || !strings.Contains(err.Error(), "no tiene sonda") {
		t.Errorf("run water: error = %v, want it to say the kind has no probe", err)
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

// ---- service-online (DIA-06 T8) ----

// dia06Capture reads one committed capture of the wave.
func dia06Capture(t *testing.T, rel string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", rel))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", rel, err)
	}
	return body
}

// dia06Server serves the two captures of the wave over loopback, the way
// the portal serves them (text/html): the trámite sheet under /es/tramites/
// and the lost-property page under /es/contenidos/. The caller rewrites the
// bodies to make a service look real; the host is 127.0.0.1, the only one a
// test may touch (ARRANQUE §10).
func dia06Server(t *testing.T, sheet, page []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := page
		if strings.HasPrefix(r.URL.Path, "/es/tramites/") {
			body = sheet
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// dia06App wires an App whose service-online probe reads the two pages from
// the loopback server through the real source clients: the parsers stay in
// internal/source/grua and internal/source/perdidos, the probe never parses
// HTML again (AGENTS.md §5.1).
func dia06App(t *testing.T, srv *httptest.Server) *App {
	t.Helper()
	return New("test",
		WithTowingSource(grua.NewWithClient(srv.URL+"/es/tramites/retirada-deposito-mal-estacionado.html", httpx.New(httpx.Options{TestMode: true}))),
		WithLostFoundSource(perdidos.NewWithClient(srv.URL+"/es/contenidos/objetos-perdidos.html", httpx.New(httpx.Options{TestMode: true}))),
		WithClock(func() time.Time { return watchGoldenTime }),
	)
}

// serviceOnlineSpec is the spec the probe tests run: the folded subject
// names the page the vigilance watches (JD-A-006), one page per vigilance.
func serviceOnlineSpec(subject string) watch.Spec {
	return watch.Spec{
		ID: "vigilancia-service-online", Kind: "service-online",
		Subject: subject, Every: 7 * 24 * time.Hour, Sinks: []string{"stdout"},
	}
}

// serviceOnlineProbe returns the armed probe of the kind.
func serviceOnlineProbe(t *testing.T, a *App) watch.Probe {
	t.Helper()
	probe, ok := a.watchProbes()["service-online"]
	if !ok || probe == nil {
		t.Fatal("the kind service-online has no probe wired in watchProbes")
	}
	return probe
}

// TestWatchServiceOnlineProbeAnswersNothingWhileOnlyPromised pins the T8
// rule over the loopback captures: each page still only promises its
// online service («en breve», the sheet without the lookup), so a probe
// pointed at either wording answers
// zero entries and no error — data, which lets the engine record the
// transition 0 → 1 when a query appears.
func TestWatchServiceOnlineProbeAnswersNothingWhileOnlyPromised(t *testing.T) {
	sheet := dia06Capture(t, filepath.Join("testdata", "grua", "retirada-deposito-mal-estacionado.html"))
	page := dia06Capture(t, filepath.Join("testdata", "perdidos", "objetos-perdidos.html"))
	a := dia06App(t, dia06Server(t, sheet, page))
	probe := serviceOnlineProbe(t, a)
	for _, subject := range []string{"portal on line", "matricula"} {
		entries, err := probe(context.Background(), serviceOnlineSpec(subject))
		if err != nil {
			t.Fatalf("probe with subject %q: %v", subject, err)
		}
		if len(entries) != 0 {
			t.Errorf("probe with subject %q = %d entries, want 0: the pages only promise the service", subject, len(entries))
		}
	}
}

// TestWatchServiceOnlineProbeReportsTheLostPropertyQueryWhenItIsReal pins
// the T8 rule on SRC-PERDIDOS: a page whose portal wording stops being a
// promise publishes the query, and the probe answers one entry with the
// P-07 pair (the title the page writes, the URL of the page) and the day
// the page publishes.
func TestWatchServiceOnlineProbeReportsTheLostPropertyQueryWhenItIsReal(t *testing.T) {
	sheet := dia06Capture(t, filepath.Join("testdata", "grua", "retirada-deposito-mal-estacionado.html"))
	page := dia06Capture(t, filepath.Join("testdata", "perdidos", "objetos-perdidos.html"))
	// The announcement becomes a service: the same portal wording, without
	// the promise.
	const promise = "<p>En breve dispondremos de un portal on line para realizar consultas.</p>"
	const served = "<p>Ya puede realizar la consulta en línea: el portal on line de objetos perdidos está disponible.</p>"
	rewritten := bytes.Replace(page, []byte(promise), []byte(served), 1)
	if bytes.Equal(rewritten, page) {
		t.Fatal("the rewrite did not touch the capture")
	}
	a := dia06App(t, dia06Server(t, sheet, rewritten))
	entries, err := serviceOnlineProbe(t, a)(context.Background(), serviceOnlineSpec("portal on line"))
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want the one served query", len(entries))
	}
	got := entries[0]
	if got.ID != "service-online-perdidos" {
		t.Errorf("entry id = %q, want service-online-perdidos", got.ID)
	}
	if got.State != "disponible" {
		t.Errorf("state = %q, want the served query", got.State)
	}
	if got.Title != "Objetos perdidos" {
		t.Errorf("title = %q, want the title the page writes (P-07)", got.Title)
	}
	if got.URL != perdidos.PageURL {
		t.Errorf("url = %q, want the URL of the page (P-07)", got.URL)
	}
	if got.Day.Format("2006-01-02") != "2023-04-05" {
		t.Errorf("day = %s, want the «Última actualización» the page publishes", got.Day)
	}
}

// TestWatchServiceOnlineProbeReportsThePlateLookupWhenTheSheetPublishesIt
// pins the T8 rule on SRC-GRUA: a link of the anexos field whose label
// names the plate (the key of the lookup) is the sheet publishing the
// online lookup, and the probe answers one entry with the P-07 pair of the
// sheet. The page of SRC-PERDIDOS stays promised, so exactly one entry.
func TestWatchServiceOnlineProbeReportsThePlateLookupWhenTheSheetPublishesIt(t *testing.T) {
	sheet := dia06Capture(t, filepath.Join("testdata", "grua", "retirada-deposito-mal-estacionado.html"))
	page := dia06Capture(t, filepath.Join("testdata", "perdidos", "objetos-perdidos.html"))
	const annex = "target=\"_blank\">Autorización Retirada Vehículo Depósito Municipal</a></span></div>"
	const lookup = "target=\"_blank\">Autorización Retirada Vehículo Depósito Municipal</a> <a href=\"https://www.alicante.es/es/consulta-deposito\">Consulta por matrícula los vehículos retirados del depósito</a></span></div>"
	rewritten := bytes.Replace(sheet, []byte(annex), []byte(lookup), 1)
	if bytes.Equal(rewritten, sheet) {
		t.Fatal("the rewrite did not touch the capture")
	}
	a := dia06App(t, dia06Server(t, rewritten, page))
	entries, err := serviceOnlineProbe(t, a)(context.Background(), serviceOnlineSpec("matricula"))
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want the one published lookup", len(entries))
	}
	got := entries[0]
	if got.ID != "service-online-grua" {
		t.Errorf("entry id = %q, want service-online-grua", got.ID)
	}
	if got.Title != "Retirada del depósito municipal de un vehículo que ha sido retirado por encontrarse mal estacionado" {
		t.Errorf("title = %q, want the title the sheet writes (P-07)", got.Title)
	}
	if got.URL != grua.PageURL {
		t.Errorf("url = %q, want the URL of the sheet (P-07)", got.URL)
	}
	if got.Day.Format("2006-01-02") != "2024-04-05" {
		t.Errorf("day = %s, want the «Última actualización» the sheet publishes", got.Day)
	}
}

// TestWatchServiceOnlineProbeSelectsThePageWithTheSubject pins the
// subject of the kind (JD-A-006): one vigilance watches one page and the
// folded subject selects which — «portal» the lost-property page,
// «matrícula» the depot sheet — accent- and case-insensitive (the house
// filter.Fold). The unselected page is never read, so a subject that
// names the sheet answers zero entries even when the other page serves
// its query.
func TestWatchServiceOnlineProbeSelectsThePageWithTheSubject(t *testing.T) {
	sheet := dia06Capture(t, filepath.Join("testdata", "grua", "retirada-deposito-mal-estacionado.html"))
	page := dia06Capture(t, filepath.Join("testdata", "perdidos", "objetos-perdidos.html"))
	const promise = "<p>En breve dispondremos de un portal on line para realizar consultas.</p>"
	const served = "<p>Ya puede realizar la consulta en línea: el portal on line de objetos perdidos está disponible.</p>"
	rewritten := bytes.Replace(page, []byte(promise), []byte(served), 1)
	a := dia06App(t, dia06Server(t, sheet, rewritten))
	probe := serviceOnlineProbe(t, a)
	// The subject names the portal, written with capitals and accents: the
	// served page answers its one entry.
	entries, err := probe(context.Background(), serviceOnlineSpec("PORTAL EN LÍNEA"))
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if len(entries) != 1 || entries[0].ID != "service-online-perdidos" {
		t.Fatalf("entries = %+v, want the one served query of the portal page", entries)
	}
	// The subject names the plate: the vigilance watches the sheet, which
	// publishes no lookup, and the served portal is not its answer.
	entries, err = probe(context.Background(), serviceOnlineSpec("matricula"))
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("entries = %d, want 0: the subject watches the sheet, not the served portal", len(entries))
	}
}

// TestWatchServiceOnlineProbeRequiresASubjectThatNamesOnePage pins the
// subject rule of JD-A-006: a subject that names neither consultation (or
// both) is a validation error that names the two wordings, and the probe
// never reads any page for it — an App without sources fails with the
// validation, not with a missing-source error.
func TestWatchServiceOnlineProbeRequiresASubjectThatNamesOnePage(t *testing.T) {
	a := New("test", WithClock(func() time.Time { return watchGoldenTime }))
	probe := serviceOnlineProbe(t, a)
	for _, subject := range []string{"", "consulta en línea", "portal y matrícula"} {
		_, err := probe(context.Background(), serviceOnlineSpec(subject))
		var e *watch.Error
		if !errors.As(err, &e) || e.Code != watch.ErrValidation {
			t.Fatalf("subject %q: error = %v, want a watch.ErrValidation", subject, err)
		}
		if !strings.Contains(e.Message, "matrícula") || !strings.Contains(e.Message, "portal") {
			t.Errorf("subject %q: message %q does not name the two wordings", subject, e.Message)
		}
	}
}

// TestWatchServiceOnlineProbeTakesAPromiseForNoService pins the promise
// rule of JD-A-007 on the sheet: an annex that announces the lookup as a
// promise («en breve») is only the announcement, so the probe answers
// zero entries and never reports it as available.
func TestWatchServiceOnlineProbeTakesAPromiseForNoService(t *testing.T) {
	sheet := dia06Capture(t, filepath.Join("testdata", "grua", "retirada-deposito-mal-estacionado.html"))
	page := dia06Capture(t, filepath.Join("testdata", "perdidos", "objetos-perdidos.html"))
	const annex = "target=\"_blank\">Autorización Retirada Vehículo Depósito Municipal</a></span></div>"
	const promiseAnnex = "target=\"_blank\">Autorización Retirada Vehículo Depósito Municipal</a> <a href=\"https://www.alicante.es/es/consulta-deposito\">En breve, la consulta por matrícula de los vehículos retirados del depósito</a></span></div>"
	rewritten := bytes.Replace(sheet, []byte(annex), []byte(promiseAnnex), 1)
	if bytes.Equal(rewritten, sheet) {
		t.Fatal("the rewrite did not touch the capture")
	}
	a := dia06App(t, dia06Server(t, rewritten, page))
	entries, err := serviceOnlineProbe(t, a)(context.Background(), serviceOnlineSpec("matricula"))
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("entries = %d, want 0: the annex still only promises the lookup", len(entries))
	}
}

// TestWatchServiceOnlineProbePropagatesTheSourceFailure pins that the
// probe never swallows a source failure: a page that no longer answers
// with the captured shape (a 404, the classified none of them) travels as
// the source's own typed error.
func TestWatchServiceOnlineProbePropagatesTheSourceFailure(t *testing.T) {
	page := dia06Capture(t, filepath.Join("testdata", "perdidos", "objetos-perdidos.html"))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/es/tramites/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	}))
	t.Cleanup(srv.Close)
	a := dia06App(t, srv)
	_, err := serviceOnlineProbe(t, a)(context.Background(), serviceOnlineSpec("matricula"))
	if err == nil {
		t.Fatal("probe = nil error, want the source failure to travel")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v, want the source's own typed error", err)
	}
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type = %s, want source_changed", e.Type)
	}
	if !strings.Contains(e.Message, "La web del Ayuntamiento ha cambiado") {
		t.Errorf("message = %q, want the changed-web sentence", e.Message)
	}
}

// ---- housing-call and housing-renewal (VIV-05, pass one) ----

// housingCallProbe returns the armed probe of the housing-call kind.
func housingCallProbe(t *testing.T, a *App) watch.Probe {
	t.Helper()
	probe, ok := a.watchProbes()["housing-call"]
	if !ok || probe == nil {
		t.Fatal("the kind housing-call has no probe wired in watchProbes")
	}
	return probe
}

// housingRenewalProbe returns the armed probe of the housing-renewal kind.
func housingRenewalProbe(t *testing.T, a *App) watch.Probe {
	t.Helper()
	probe, ok := a.watchProbes()["housing-renewal"]
	if !ok || probe == nil {
		t.Fatal("the kind housing-renewal has no probe wired in watchProbes")
	}
	return probe
}

// housingCallSpec is the spec the housing-call probe tests run.
func housingCallSpec(subject string) watch.Spec {
	return watch.Spec{
		ID: "vigilancia-housing-call", Kind: "housing-call",
		Subject: subject, Every: 24 * time.Hour, Sinks: []string{"stdout"},
	}
}

// housingRenewalSpec is the spec the housing-renewal probe tests run.
func housingRenewalSpec(subject string) watch.Spec {
	return watch.Spec{
		ID: "vigilancia-housing-renewal", Kind: "housing-renewal",
		Subject: subject, Every: 24 * time.Hour, Sinks: []string{"stdout"},
	}
}

// TestWatchHousingCallProbeAnswersOneEntryPerCall pins the probe (VIV-05
// T1): it reads through the HousingCalls use case — the same wiring the
// `housing calls` command uses — and answers one entry per convocatoria
// the Ayuntamiento publishes as housing, each with the call's own id, its
// computed open/closed state (or the unknown word when the source
// publishes no deadline), the day the source publishes and the P-07 pair
// (the published title and the URL of the call).
func TestWatchHousingCallProbeAnswersOneEntryPerCall(t *testing.T) {
	a, _, _, _ := stubCallsApp(t)
	entries, err := housingCallProbe(t, a)(context.Background(), housingCallSpec("vivienda"))
	if err != nil {
		t.Fatalf("housing-call probe: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("entries = %d, want one per convocatoria (3)", len(entries))
	}
	// The order is the crossing's own: the municipal Bono call, then BDNS,
	// then the DOGV day.
	// The probe answers newest first, the order the engine's anchor contract
	// reads (JD-A-001/JD-A-002): find each entry by its id and pin the order
	// apart.
	byID := map[string]watch.Entry{}
	for _, e := range entries {
		byID[e.ID] = e
	}
	bono, bdnsCall, dogvCall := byID["bases-ayudas-destinadas-al-alquiler-de-la-vivienda"], byID["904546"], byID["2026/11234"]
	for i := 1; i < len(entries); i++ {
		if entries[i].Day.After(entries[i-1].Day) {
			t.Errorf("entries are not newest first: %s after %s", entries[i].Day.Format("2006-01-02"), entries[i-1].Day.Format("2006-01-02"))
		}
	}
	if got, want := entries[0].ID, "2026/11234"; got != want {
		t.Errorf("first entry = %q, want the newest (%q): the engine anchors on it", got, want)
	}
	if got, want := bdnsCall.ID, "904546"; got != want {
		t.Errorf("bdns entry id = %q, want the published code %q", got, want)
	}
	if got, want := bdnsCall.State, "abierta"; got != want {
		t.Errorf("bdns entry state = %q, want the computed open state %q", got, want)
	}
	if got, want := bdnsCall.Day.Format("2006-01-02"), "2026-05-11"; got != want {
		t.Errorf("bdns entry day = %s, want the status date the source publishes", got)
	}
	if bdnsCall.Title != "AYUDAS DESTINADAS AL ALQUILER DE VIVIENDA HABITUAL PARA JÓVENES DEL MUNICIPIO DE ALICANTE EN 2026" {
		t.Errorf("bdns entry title = %q, want the published one (P-07)", bdnsCall.Title)
	}
	if bdnsCall.URL == "" {
		t.Error("the bdns entry carries no URL (P-07)")
	}
	if got, want := bono.State, "cerrada"; got != want {
		t.Errorf("bono entry state = %q, want the computed closed state %q", got, want)
	}
	if got, want := bono.Day.Format("2006-01-02"), "2026-05-08"; got != want {
		t.Errorf("bono entry day = %s, want the date the news stamps", got)
	}
	if bono.Title != "Bases Ayudas destinadas al Alquiler de la Vivienda." {
		t.Errorf("bono entry title = %q, want the published one (P-07)", bono.Title)
	}
	if bono.URL == "" {
		t.Error("the bono entry carries no URL (P-07)")
	}
	if got, want := dogvCall.ID, "2026/11234"; got != want {
		t.Errorf("dogv entry id = %q, want the published signatura %q", got, want)
	}
	if got, want := dogvCall.State, "desconocido"; got != want {
		t.Errorf("dogv entry state = %q, want the unknown word: the DOGV publishes no deadline", got)
	}
	if got, want := dogvCall.Day.Format("2006-01-02"), "2026-12-14"; got != want {
		t.Errorf("dogv entry day = %s, want the fechaSumario of the day", got)
	}
	if dogvCall.URL == "" {
		t.Error("the dogv entry carries no URL (P-07)")
	}
}

// TestWatchHousingCallProbeNarrowsByTheFoldedTitle pins the subject rule:
// SubjectGrep narrows over the published title folded (the house
// filter.Fold), accent- and case-insensitive, like the other listing
// kinds; a subject no title carries answers zero entries, which is data
// and never an error.
func TestWatchHousingCallProbeNarrowsByTheFoldedTitle(t *testing.T) {
	a, _, _, _ := stubCallsApp(t)
	probe := housingCallProbe(t, a)
	entries, err := probe(context.Background(), housingCallSpec("Habitual"))
	if err != nil {
		t.Fatalf("probe with the narrowed subject: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want only the convocatoria whose published title carries the word", len(entries))
	}
	if entries[0].ID != "904546" {
		t.Errorf("entry id = %q, want the bdns one", entries[0].ID)
	}
	entries, err = probe(context.Background(), housingCallSpec("lloguer"))
	if err != nil {
		t.Fatalf("probe with a subject no title carries: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("entries = %d, want 0: nothing matches, and that is data", len(entries))
	}
}

// TestWatchHousingCallProbePropagatesTheSourceFailure pins that the probe
// never swallows a source failure: a crossing that cannot read its
// sources travels as the source's own typed error, never as zero entries.
func TestWatchHousingCallProbePropagatesTheSourceFailure(t *testing.T) {
	changed := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado.")
	a := New("test", WithClock(func() time.Time { return watchGoldenTime }),
		WithHousingSource(&stubHousingSource{bonoNews: housingCallsBonoNewsStub(), bonoBases: housingCallsBonoBasesStub()}),
		WithGrantsSource(&stubCallsGrants{err: changed}))
	_, err := housingCallProbe(t, a)(context.Background(), housingCallSpec("vivienda"))
	if err == nil {
		t.Fatal("probe = nil error, want the source failure to travel")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v, want the source's own typed error", err)
	}
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type = %s, want source_changed", e.Type)
	}
}

// TestWatchHousingRenewalProbeComputesTheRealAnniversary pins the probe
// (VIV-05 T2): the subject is the enrolment date (SubjectEnrolmentDate),
// the entry is the renewal date computed with the same real-anniversary
// arithmetic of VIV-02 — an alta on 29 February ends the two years on 28
// February, never on 1 March — the state names the renewal day itself
// (never a decision and never a claim of eligibility), and the entry
// carries the P-07 pair of the census renovation page. The enrolment date
// travels only inside the derived id: the title carries no date of the
// person.
func TestWatchHousingRenewalProbeComputesTheRealAnniversary(t *testing.T) {
	// A bare app: the reminder is local arithmetic, without network.
	a := New("test", WithClock(func() time.Time { return watchGoldenTime }))
	for _, c := range []struct{ subject, want string }{
		{"2024-02-29", "2026-02-28"},
		{"2025-01-15", "2027-01-15"},
	} {
		entries, err := housingRenewalProbe(t, a)(context.Background(), housingRenewalSpec(c.subject))
		if err != nil {
			t.Fatalf("housing-renewal probe with %s: %v", c.subject, err)
		}
		if len(entries) != 1 {
			t.Fatalf("entries = %d, want the one renewal entry", len(entries))
		}
		got := entries[0]
		if got.State != c.want {
			t.Errorf("state = %q, want the renewal day %q", got.State, c.want)
		}
		if got.Day.Format("2006-01-02") != c.want {
			t.Errorf("day = %s, want the computed renewal day %q", got.Day, c.want)
		}
		if !strings.Contains(got.ID, c.subject) || !strings.Contains(got.ID, c.want) {
			t.Errorf("id = %q, want it derived from the enrolment date and the renewal day", got.ID)
		}
		if strings.Contains(got.Title, c.subject) {
			t.Errorf("title = %q, want no enrolment date in it: the date lives in the local config alone (P-07)", got.Title)
		}
		if want := pmva.CensusProcedureURL(pmva.CensusRenovacion); got.URL != want {
			t.Errorf("url = %q, want the census renovation page %q", got.URL, want)
		}
	}
}

// TestWatchHousingRenewalProbeRejectsAnInvalidDate pins the subject rule:
// a subject that is not a valid AAAA-MM-DD date is the typed validation
// error, never a computed day and never a zero-entries answer.
func TestWatchHousingRenewalProbeRejectsAnInvalidDate(t *testing.T) {
	a := New("test", WithClock(func() time.Time { return watchGoldenTime }))
	for _, subject := range []string{"2024-13-45", "15/01/2024", "no-soy-fecha"} {
		_, err := housingRenewalProbe(t, a)(context.Background(), housingRenewalSpec(subject))
		var e *watch.Error
		if !errors.As(err, &e) || e.Code != watch.ErrValidation {
			t.Fatalf("subject %q: error = %v, want a watch.ErrValidation", subject, err)
		}
		if !strings.Contains(e.Message, "AAAA-MM-DD") {
			t.Errorf("subject %q: message %q does not name the date shape", subject, e.Message)
		}
	}
}

// ---- housing-promo (VIV-05, pass two) ----

// promoNewsBaseEnv is the environment variable the probe reads the news
// base URL from; the tests point it at the loopback server.
const promoNewsBaseEnv = "ALICANTE_BASE_URL_SRC_PROMO"

// promocionesServer serves the committed captures of testdata/promociones/
// over loopback, each at the path the portal serves it
// (promociones.NewsPaths). The slugs named in missing answer 404: the
// source publishes nothing there. The host is 127.0.0.1, the only one a
// test may touch (ARRANQUE §10).
func promocionesServer(t *testing.T, missing ...string) *httptest.Server {
	t.Helper()
	gone := map[string]bool{}
	for _, slug := range missing {
		gone[slug] = true
	}
	mux := http.NewServeMux()
	for slug, path := range promociones.NewsPaths {
		slug, path := slug, path
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if gone[slug] {
				http.NotFound(w, r)
				return
			}
			body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "promociones", slug+".html"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(body)
		})
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// housingPromoProbe returns the armed probe of the housing-promo kind.
func housingPromoProbe(t *testing.T, a *App) watch.Probe {
	t.Helper()
	probe, ok := a.watchProbes()["housing-promo"]
	if !ok || probe == nil {
		t.Fatal("the kind housing-promo has no probe wired in watchProbes")
	}
	return probe
}

// housingPromoSpec is the spec the housing-promo probe tests run.
func housingPromoSpec(subject string) watch.Spec {
	return watch.Spec{
		ID: "vigilancia-housing-promo", Kind: "housing-promo",
		Subject: subject, Every: 24 * time.Hour, Sinks: []string{"stdout"},
	}
}

// TestWatchHousingPromoProbeAnswersOneEntryPerPromotion pins the probe
// (VIV-05 T4): it reads the news of every promotion of the curated list
// through the promotions package's own client and parser — never HTML
// again, and only the loopback server of the test — and answers one entry
// per promotion the source still publishes, each with the state the list
// serves, the day the evidence publishes, and the P-07 pair: the title the
// piece writes and the URL of that piece.
func TestWatchHousingPromoProbeAnswersOneEntryPerPromotion(t *testing.T) {
	t.Setenv(promoNewsBaseEnv, promocionesServer(t).URL)
	a := New("test", WithClock(func() time.Time { return watchGoldenTime }))
	entries, err := housingPromoProbe(t, a)(context.Background(), housingPromoSpec("vivienda"))
	if err != nil {
		t.Fatalf("housing-promo probe: %v", err)
	}
	if len(entries) != 4 {
		t.Fatalf("entries = %d, want one per promotion of the curated list (4)", len(entries))
	}
	// Newest first, the order the engine's anchor reads: a state change on a
	// promotion that is not the first of the curated list becomes the anchor
	// and delivers its event (JD-A-001).
	for i := 1; i < len(entries); i++ {
		if entries[i].Day.After(entries[i-1].Day) {
			t.Errorf("promo entries are not newest first: %s after %s", entries[i].Day.Format("2006-01-02"), entries[i-1].Day.Format("2006-01-02"))
		}
	}
	cases := []struct {
		slug  string
		id    string
		state string
		day   string
		title string
	}{
		{"porton-entrega", "promocion-porton-entrega", "entregada", "2026-04-01",
			"El Patronato de la Vivienda da las 10 primeras llaves de viviendas jóvenes de El Portón"},
		{"san-gabriel", "promocion-san-gabriel", "en_obras", "2026-01-12",
			"Alicante acelera las obras de 14 viviendas de jóvenes en San Gabriel para darlas en verano"},
		{"ceuta", "promocion-ceuta", "licitacion", "2025-03-13",
			"Alicante construirá 32 viviendas sociales en la calle Ceuta por 3,5 millones"},
		{"rabasa", "promocion-rabasa", "en_obras", "2025-04-04",
			"Alicante acoge en Rabasa la promoción de viviendas de alquiler asequible del Plan Vive"},
	}
	byID := map[string]watch.Entry{}
	for _, e := range entries {
		byID[e.ID] = e
	}
	for _, c := range cases {
		got, ok := byID[c.id]
		if !ok {
			t.Errorf("no entry with id %q: the promotion of the list is missing", c.id)
			continue
		}
		if got.State != c.state {
			t.Errorf("%s: state = %q, want the state the list serves %q", c.id, got.State, c.state)
		}
		if got.Day.Format("2006-01-02") != c.day {
			t.Errorf("%s: day = %s, want the day the evidence publishes (%s)", c.id, got.Day, c.day)
		}
		if got.Title != c.title {
			t.Errorf("%s: title = %q, want the title the piece writes (P-07)", c.id, got.Title)
		}
		if want := promociones.NewsURLOf(c.slug); got.URL != want {
			t.Errorf("%s: url = %q, want the URL of the evidence piece %q (P-07)", c.id, got.URL, want)
		}
	}
}

// TestWatchHousingPromoProbeNarrowsByTheFoldedSubject pins the subject
// rule: SubjectGrep narrows over the published title and the promotion
// name folded (the house filter.Fold), accent- and case-insensitive, like
// the other listing kinds; a subject no title nor name carries answers
// zero entries, which is data and never an error.
func TestWatchHousingPromoProbeNarrowsByTheFoldedSubject(t *testing.T) {
	t.Setenv(promoNewsBaseEnv, promocionesServer(t).URL)
	a := New("test", WithClock(func() time.Time { return watchGoldenTime }))
	probe := housingPromoProbe(t, a)
	entries, err := probe(context.Background(), housingPromoSpec("PORTÓN"))
	if err != nil {
		t.Fatalf("probe with the narrowed subject: %v", err)
	}
	if len(entries) != 1 || entries[0].ID != "promocion-porton-entrega" {
		t.Fatalf("entries = %+v, want only the Portón promotion", entries)
	}
	entries, err = probe(context.Background(), housingPromoSpec("zarzal"))
	if err != nil {
		t.Fatalf("probe with a subject nothing carries: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("entries = %d, want 0: nothing matches, and that is data", len(entries))
	}
}

// TestWatchHousingPromoProbeSkipsAPromotionTheSourceNoLongerPublishes pins
// the honest answer when the portal stopped serving a piece: that
// promotion contributes no entry (data, never an error) and the others
// still come, so the engine records the 0 → 1 transition when the piece
// reappears or a new state lands.
func TestWatchHousingPromoProbeSkipsAPromotionTheSourceNoLongerPublishes(t *testing.T) {
	t.Setenv(promoNewsBaseEnv, promocionesServer(t, "ceuta").URL)
	a := New("test", WithClock(func() time.Time { return watchGoldenTime }))
	entries, err := housingPromoProbe(t, a)(context.Background(), housingPromoSpec("vivienda"))
	if err != nil {
		t.Fatalf("housing-promo probe: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("entries = %d, want one per still-published promotion (3)", len(entries))
	}
	for _, e := range entries {
		if e.ID == "promocion-ceuta" {
			t.Errorf("entry %q came back: the source publishes nothing there", e.ID)
		}
	}
}

// TestWatchHousingPromoProbePropagatesTheSourceFailure pins that the probe
// never swallows a source failure: a piece that lost a part its capture
// documents travels as the source's own typed error (source_changed),
// never as zero entries that look like data.
func TestWatchHousingPromoProbePropagatesTheSourceFailure(t *testing.T) {
	srv := promocionesServer(t)
	t.Setenv(promoNewsBaseEnv, srv.URL)
	// One piece loses the shape its capture documents: the body field.
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "promociones", "ceuta.html"))
	if err != nil {
		t.Fatalf("reading the capture: %v", err)
	}
	broken := strings.Replace(string(body), "field-name-field-noticia-contenido", "field-name-body", 1)
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(broken))
	})
	a := New("test", WithClock(func() time.Time { return watchGoldenTime }))
	_, err = housingPromoProbe(t, a)(context.Background(), housingPromoSpec("vivienda"))
	if err == nil {
		t.Fatal("probe = nil error, want the source failure to travel")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v, want the source's own typed error", err)
	}
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type = %s, want source_changed", e.Type)
	}
}

// ---- track (DEP-09) ----

// trackProbe returns the armed probe of the track kind.
func trackProbe(t *testing.T, a *App) watch.Probe {
	t.Helper()
	probe, ok := a.watchProbes()["track"]
	if !ok || probe == nil {
		t.Fatal("the kind track has no probe wired in watchProbes")
	}
	return probe
}

// TestWatchTrackProbeAnswersTheTwoPages pins the probe (DEP-09): it reads
// the facility sheet and the contents page that the portal serves (the
// pages whose URL is stable; the protocol PDF and the hours news live
// under URLs that change between seasons) and answers one entry per page,
// newest first, with the day each page publishes.
func TestWatchTrackProbeAnswersTheTwoPages(t *testing.T) {
	a := trackTestApp(t)
	spec := watch.Spec{ID: "vigilancia-track", Kind: "track", Subject: "atletismo", Every: 6 * time.Hour, Sinks: []string{"stdout"}}
	entries, err := trackProbe(t, a)(context.Background(), spec)
	if err != nil {
		t.Fatalf("track probe: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %d, want the two pages of the track", len(entries))
	}
	for _, e := range entries {
		if e.ID == "" || e.Title == "" || e.URL == "" {
			t.Errorf("entry without identity: %+v", e)
		}
		if e.Day.IsZero() {
			t.Errorf("entry %s has no published day: the page stamps one", e.ID)
		}
	}
	if entries[0].Day.Before(entries[1].Day) {
		t.Errorf("entries not newest first: %v then %v", entries[0].Day, entries[1].Day)
	}
	urls := map[string]bool{}
	for _, e := range entries {
		urls[e.URL] = true
	}
	if !urls["https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar"] || !urls["https://www.alicante.es/es/contenidos/pista-atletismo"] {
		t.Errorf("the probe misses one of the two pages: %v", urls)
	}
}

// TestWatchTrackProbeFiltersBySubject: an unrelated subject answers no
// entry, never every entry.
func TestWatchTrackProbeFiltersBySubject(t *testing.T) {
	a := trackTestApp(t)
	spec := watch.Spec{ID: "vigilancia-track", Kind: "track", Subject: "escalada", Every: 6 * time.Hour, Sinks: []string{"stdout"}}
	entries, err := trackProbe(t, a)(context.Background(), spec)
	if err != nil {
		t.Fatalf("track probe: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("entries = %d, want none for an unrelated subject", len(entries))
	}
}

// ---- sports-window, sports-course, sports-grant (DEP-07) ----

// sportsWatchApp serves the captures the three sports probes read: the
// calendar pages (dep-web), the catalogue PDFs (dep-catalogo) and the
// entities hub (dep-ent).
func sportsWatchApp(t *testing.T) *App {
	t.Helper()
	return sportsWatchAppWithPage(t, "dep-web", "actividades-deportivas.html")
}

func sportsWatchAppWithPage(t *testing.T, dir, page string) *App {
	t.Helper()
	mux := http.NewServeMux()
	file := func(dir, name, ct string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			body, err := os.ReadFile(filepath.Join("..", "..", "testdata", dir, name))
			if err != nil {
				t.Fatalf("reading %s/%s: %v", dir, name, err)
			}
			w.Header().Set("Content-Type", ct)
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas", file(dir, page, "text/html; charset=utf-8"))
	mux.HandleFunc("/es/tramites/deportes", file("dep-web", "tramites-deportes.html", "text/html; charset=utf-8"))
	mux.HandleFunc("/es/contenidos/subvenciones-ambito-del-deporte", file("dep-ent", "subvenciones-hub.html", "text/html; charset=utf-8"))
	mux.HandleFunc("/sites/default/files/documentos/202503/descripcion_actv._acuaticas.pdf", file("dep-catalogo", "descripcion_actv._acuaticas.pdf", "application/pdf"))
	mux.HandleFunc("/sites/default/files/documentos/202503/descripcion_actividades_fisicas.pdf", file("dep-catalogo", "descripcion_actividades_fisicas.pdf", "application/pdf"))
	mux.HandleFunc("/sites/default/files/documentos/202405/calendario_precios_gradas_1.cuatrimestre_2026-2027.pdf", file("dep-catalogo", "calendario_precios_gradas_1.cuatrimestre_2026-2027.pdf", "application/pdf"))
	mux.HandleFunc("/sites/default/files/documentos/202406/2o_cuatrimestre.calendario_precios_gradas_2026-2027.pdf", file("dep-catalogo", "2o_cuatrimestre.calendario_precios_gradas_2026-2027.pdf", "application/pdf"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", srv.URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return New("test")
}

// TestWatchSportsCourseProbeRefusesAnIncompleteCatalogue: the old page links
// a calendar the server no longer has. Its footer names an activity, so the
// probe fails and keeps its state instead of reporting that it was removed.
func TestWatchSportsCourseProbeRefusesAnIncompleteCatalogue(t *testing.T) {
	a := sportsWatchApp(t)
	_, err := sportsProbe(t, a, "sports-course")(context.Background(), watch.Spec{Kind: "sports-course"})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("error = %v, want upstream_unavailable", err)
	}
}

func sportsProbe(t *testing.T, a *App, kind watch.Kind) watch.Probe {
	t.Helper()
	probe, ok := a.watchProbes()[kind]
	if !ok || probe == nil {
		t.Fatalf("the kind %s has no probe wired in watchProbes", kind)
	}
	return probe
}

// TestWatchSportsWindowProbeAnswersTheSeasonWindows: the windows of the
// activities page with their opening day, newest first, and the trámite
// deadlines are not windows.
func TestWatchSportsWindowProbeAnswersTheSeasonWindows(t *testing.T) {
	a := sportsWatchApp(t)
	spec := watch.Spec{ID: "v-sports-window", Kind: "sports-window", Subject: "preinscrip", Every: 24 * time.Hour, Sinks: []string{"stdout"}}
	entries, err := sportsProbe(t, a, "sports-window")(context.Background(), spec)
	if err != nil {
		t.Fatalf("sports-window probe: %v", err)
	}
	if len(entries) < 2 {
		t.Fatalf("the probe answered %d entries for «preinscrip», want the digest and the window", len(entries))
	}
	if entries[0].ID != "resumen" {
		t.Errorf("entries[0] = %+v, want the digest anchor the engine compares", entries[0])
	}
	for _, e := range entries[1:] {
		if e.ID == "" || e.Title == "" || e.URL == "" || e.Day.IsZero() {
			t.Errorf("window entry without identity or day: %+v", e)
		}
		if e.State == "tramite" || strings.HasPrefix(e.State, "tramite ") {
			t.Errorf("the probe served a trámite deadline as a window: %+v", e)
		}
	}
	all, err := sportsProbe(t, a, "sports-window")(context.Background(), watch.Spec{ID: "v-sports-window", Kind: "sports-window", Subject: "", Every: 24 * time.Hour, Sinks: []string{"stdout"}})
	if err != nil {
		t.Fatalf("sports-window probe (all): %v", err)
	}
	if len(all) < 5 {
		t.Errorf("windows = %d, want the season windows of the page plus the digest", len(all))
	}
	for i := 2; i < len(all); i++ {
		if all[i].Day.After(all[i-1].Day) {
			t.Errorf("windows not newest first: %v before %v", all[i-1].Day, all[i].Day)
		}
	}
	// A moved closing date changes the state the engine hashes: the spans
	// the page publishes travel in the state of the window.
	withSpan := 0
	for _, e := range all[1:] {
		if strings.Contains(e.State, "→") {
			withSpan++
		}
	}
	if withSpan == 0 {
		t.Error("no window state carries its span: a moved closing date would not deliver")
	}
}

// TestWatchSportsCourseProbeAnswersTheCatalogue: one entry per activity of
// the catalogue that the engine could read.
func TestWatchSportsCourseProbeAnswersTheCatalogue(t *testing.T) {
	a := sportsWatchAppWithPage(t, "dep-catalogo", "actividades-deportivas-2026-12-23.html")
	spec := watch.Spec{ID: "v-sports-course", Kind: "sports-course", Subject: "yoga", Every: 24 * time.Hour, Sinks: []string{"stdout"}}
	entries, err := sportsProbe(t, a, "sports-course")(context.Background(), spec)
	if err != nil {
		t.Fatalf("sports-course probe: %v", err)
	}
	if len(entries) != 2 || entries[0].ID != "resumen" || !strings.Contains(strings.ToLower(entries[1].Title), "yoga") {
		t.Errorf("entries for «yoga» = %+v, want the digest and the Yoga activity", entries)
	}
	all, err := sportsProbe(t, a, "sports-course")(context.Background(), watch.Spec{ID: "v-sports-course", Kind: "sports-course", Subject: "", Every: 24 * time.Hour, Sinks: []string{"stdout"}})
	if err != nil {
		t.Fatalf("sports-course probe (all): %v", err)
	}
	if len(all) < 6 {
		t.Errorf("activities = %d, want the catalogue plus the digest", len(all))
	}
	for _, e := range all {
		if e.ID == "" || e.Title == "" || e.URL == "" {
			t.Errorf("activity entry without identity: %+v", e)
		}
	}
}

// TestWatchSportsGrantProbeAnswersTheHubAndTheRows: the nine subsidy lines
// of the hub and the subsidy trámites, newest first by their deadline.
func TestWatchSportsGrantProbeAnswersTheHubAndTheRows(t *testing.T) {
	a := sportsWatchApp(t)
	all, err := sportsProbe(t, a, "sports-grant")(context.Background(), watch.Spec{ID: "v-sports-grant", Kind: "sports-grant", Subject: "", Every: 24 * time.Hour, Sinks: []string{"stdout"}})
	if err != nil {
		t.Fatalf("sports-grant probe: %v", err)
	}
	hub, rows := 0, 0
	for _, e := range all {
		switch e.State {
		case "hub":
			hub++
		case "tramite":
			rows++
		}
		if e.ID == "" || e.Title == "" || e.URL == "" {
			t.Errorf("grant entry without identity: %+v", e)
		}
	}
	if hub != 9 {
		t.Errorf("hub lines = %d, want the nine of the hub", hub)
	}
	if rows == 0 {
		t.Error("no subsidy trámite row in the probe")
	}
	for i := 2; i < len(all); i++ {
		if all[i].Day.After(all[i-1].Day) {
			t.Errorf("grants not newest first: %v before %v", all[i-1].Day, all[i].Day)
		}
	}
	one, err := sportsProbe(t, a, "sports-grant")(context.Background(), watch.Spec{ID: "v-sports-grant", Kind: "sports-grant", Subject: "alto nivel", Every: 24 * time.Hour, Sinks: []string{"stdout"}})
	if err != nil {
		t.Fatalf("sports-grant probe (subject): %v", err)
	}
	if len(one) < 2 {
		t.Error("the subject «alto nivel» answered neither the digest nor its line")
	}
}

// TestWatchSportsDigestSingularizesOneEntry pins the Spanish pluralization
// of the digest title (JD-A-003): a set with a single entry says «1 entrada»,
// not «1 entradas».
func TestWatchSportsDigestSingularizesOneEntry(t *testing.T) {
	digest := sportsWithDigest("Catálogo de actividades deportivas", "https://example.invalid/catalogo", []watch.Entry{
		{ID: "a", State: "fisicas", Title: "Actividad A", URL: "https://example.invalid/a"},
	})[0]
	if want := "Catálogo de actividades deportivas · 1 entrada"; digest.Title != want {
		t.Errorf("digest title = %q, want %q", digest.Title, want)
	}
	digestMany := sportsWithDigest("Catálogo de actividades deportivas", "https://example.invalid/catalogo", []watch.Entry{
		{ID: "a", State: "fisicas", Title: "Actividad A", URL: "https://example.invalid/a"},
		{ID: "b", State: "fisicas", Title: "Actividad B", URL: "https://example.invalid/b"},
	})[0]
	if want := "Catálogo de actividades deportivas · 2 entradas"; digestMany.Title != want {
		t.Errorf("digest title = %q, want %q", digestMany.Title, want)
	}
}

// TestWatchRunSportsDigestDeliversAMidListChange pins the digest anchor with
// the engine: a new activity added in the middle of the catalogue (the
// normal case, appended by the page) changes entries[0] and delivers, while
// the head-only contract of the engine would have missed it.
func TestWatchRunSportsDigestDeliversAMidListChange(t *testing.T) {
	a, _, events := newWatchApp(t)
	list := []watch.Entry{
		{ID: "a", State: "fisicas", Title: "Actividad A", URL: "https://example.invalid/a"},
		{ID: "c", State: "fisicas", Title: "Actividad C", URL: "https://example.invalid/c"},
	}
	a.watchRunner.Probes["sports-course"] = func(context.Context, watch.Spec) ([]watch.Entry, error) {
		return sportsWithDigest("Catálogo de actividades deportivas", "https://example.invalid/catalogo", list), nil
	}
	spec, err := a.WatchAdd(context.Background(), WatchAddQuery{
		Kind: "sports-course", Subject: "actividad", Every: 24 * time.Hour, Sinks: []string{"stdout"},
	})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := a.WatchRun(context.Background(), WatchRunQuery{ID: spec.ID}); err != nil {
		t.Fatalf("first run: %v", err)
	}
	if len(*events) != 0 {
		t.Fatalf("first run delivered %d events, want none (baseline)", len(*events))
	}
	// A new activity in the middle of the table: the anchor is still the
	// digest, and its fingerprint changes.
	list = append(list[:1], append([]watch.Entry{{ID: "b", State: "fisicas", Title: "Actividad B", URL: "https://example.invalid/b"}}, list[1:]...)...)
	results, err := a.WatchRun(context.Background(), WatchRunQuery{ID: spec.ID})
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if len(results) != 1 || !results[0].Changed || len(*events) != 1 {
		t.Fatalf("the mid-list activity delivered changed=%v events=%d, want the digest event", results[0].Changed, len(*events))
	}
	if e := (*events)[0]; !strings.Contains(e.Title, "entradas") {
		t.Errorf("event title = %q, want the digest title with the count", e.Title)
	}
}

// ---- ecopoint (DIA-01, activated by DEUDA-01 T3) ----

// ecopointWatchApp builds an App whose eco source is the stub and whose
// watch row runs the real ecopoint probe against the stub, with the config
// and the state inside the test sandbox.
func ecopointWatchApp(t *testing.T, s *ecoStub) (*App, *[]watch.Event) {
	t.Helper()
	a := New("test", WithClock(func() time.Time { return watchGoldenTime }), WithEcoSource(s))
	path := filepath.Join(t.TempDir(), "config.toml")
	a.watchConfigPathOverride = func() (string, error) { return path, nil }
	events := &[]watch.Event{}
	a.watchRunner = &watch.Runner{
		Probes: a.watchProbes(),
		Sinks: map[string]watch.Deliverer{
			"stdout": watch.DelivererFunc(func(_ context.Context, e watch.Event) error {
				*events = append(*events, e)
				return nil
			}),
		},
		State: newMemWatchState(),
		Now:   func() time.Time { return watchGoldenTime },
	}
	return a, events
}

// TestWatchEcopointProbeAnswersTheLocationsAndTheDigest pins the probe: the
// digest the engine anchors on first (S4), one entry per published location
// with the schedule sentence as its state and the P-07 pair, narrowed by the
// subject over the location name folded.
func TestWatchEcopointProbeAnswersTheLocationsAndTheDigest(t *testing.T) {
	s := &ecoStub{page: sampleEcoPage()}
	a, _ := ecopointWatchApp(t, s)
	probe, ok := a.watchProbes()["ecopoint"]
	if !ok || probe == nil {
		t.Fatal("the kind ecopoint has no probe wired in watchProbes")
	}
	all, err := probe(context.Background(), watch.Spec{ID: "v-ecopoint", Kind: "ecopoint", Every: 24 * time.Hour, Sinks: []string{"stdout"}})
	if err != nil {
		t.Fatalf("ecopoint probe: %v", err)
	}
	if len(all) != 3 || all[0].ID != "resumen" {
		t.Fatalf("entries = %+v, want the digest and the two published locations", all)
	}
	if !strings.Contains(all[0].State, "2|") {
		t.Errorf("digest state %q, want the size of the set", all[0].State)
	}
	if all[1].Title != "Avenida de Elche Nº161" || all[1].ID != "ecoparque-avenida-de-elche-n-161" || all[2].ID == all[1].ID {
		t.Errorf("first location = %+v, want the published location with its derived id", all[1])
	}
	for _, e := range all[1:] {
		if e.State == "" || !strings.Contains(e.State, "de lunes a viernes") {
			t.Errorf("location entry %+v lost the schedule sentence", e)
		}
		if e.URL != "https://www.alicante.es/es/contenidos/ecoparque-y-ecopuntos" {
			t.Errorf("location entry %+v does not point at the municipal page (P-07)", e)
		}
	}
	// The subject narrows over the folded location name, digest included.
	one, err := probe(context.Background(), watch.Spec{ID: "v-ecopoint", Kind: "ecopoint", Subject: "ELCHE", Every: 24 * time.Hour, Sinks: []string{"stdout"}})
	if err != nil {
		t.Fatalf("ecopoint probe (subject): %v", err)
	}
	if len(one) != 2 || one[0].ID != "resumen" || !strings.Contains(one[1].Title, "Elche") {
		t.Errorf("entries for «ELCHE» = %+v, want the digest and the Elche location", one)
	}
	none, err := probe(context.Background(), watch.Spec{ID: "v-ecopoint", Kind: "ecopoint", Subject: "playa", Every: 24 * time.Hour, Sinks: []string{"stdout"}})
	if err != nil {
		t.Fatalf("ecopoint probe (unrelated subject): %v", err)
	}
	if len(none) != 1 || none[0].ID != "resumen" || !strings.Contains(none[0].State, "0|") {
		t.Errorf("entries for an unrelated subject = %+v, want the digest alone", none)
	}
}

// TestWatchEcopointRunDeliversWhenTheScheduleMoves pins the digest anchor of
// the ecopoint probe with the engine: the first run stores the baseline and
// delivers nothing, and a moved schedule — the very fact this vigilance
// exists for — changes the fingerprint of the digest and delivers once.
func TestWatchEcopointRunDeliversWhenTheScheduleMoves(t *testing.T) {
	s := &ecoStub{page: sampleEcoPage()}
	a, events := ecopointWatchApp(t, s)
	spec, err := a.WatchAdd(context.Background(), WatchAddQuery{
		Kind: "ecopoint", Subject: "elche", Every: 24 * time.Hour, Sinks: []string{"stdout"},
	})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := a.WatchRun(context.Background(), WatchRunQuery{ID: spec.ID}); err != nil {
		t.Fatalf("first run: %v", err)
	}
	if len(*events) != 0 {
		t.Fatalf("first run delivered %d events, want none (baseline)", len(*events))
	}
	// The page moves its schedule: both entries carry the sentence, so the
	// digest of the set changes.
	moved := "de lunes a viernes, de 10:00 a 19:00 horas, y sábados de 09:00 a 14:00 horas"
	for i := range s.page.Parks {
		s.page.Parks[i].Hours = moved
	}
	results, err := a.WatchRun(context.Background(), WatchRunQuery{ID: spec.ID})
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if len(results) != 1 || !results[0].Changed || len(*events) != 1 {
		t.Fatalf("the moved schedule delivered changed=%v events=%d, want the digest event", results[0].Changed, len(*events))
	}
	if e := (*events)[0]; !strings.Contains(e.Title, "1 entrada") || strings.Contains(e.Title, "entradas") {
		t.Errorf("event title = %q, want the digest title with the singular count (the subject «elche» narrows the set to one location)", e.Title)
	}
}
