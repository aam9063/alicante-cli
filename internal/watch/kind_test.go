package watch

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// The table of §5.3 is the contract of WATCH-02: every kind is registered
// with its exact minimum and the pending kinds name their task. These tests
// pin the whole table verbatim, so an interval cannot drift without the
// test noticing.

// TestMinIntervalTable pins the interval floor of every kind of §5.3.
func TestMinIntervalTable(t *testing.T) {
	cases := []struct {
		kind Kind
		min  time.Duration
	}{
		{"appointment", 15 * time.Minute},
		{"job", time.Hour},
		{"jobs-new", 6 * time.Hour},
		{"notice", 30 * time.Minute},
		{"regs", 24 * time.Hour},
		{"bulletin", 6 * time.Hour},
		{"council", 6 * time.Hour},
		{"contracts", 6 * time.Hour},
		{"ecopoint", 24 * time.Hour},
		{"water", 6 * time.Hour},
		{"taxes", 24 * time.Hour},
		{"service-online", 7 * 24 * time.Hour},
		{"housing-promo", 24 * time.Hour},
		{"housing-call", 24 * time.Hour},
		{"sports-window", 24 * time.Hour},
		{"sports-course", 24 * time.Hour},
		{"sports-grant", 24 * time.Hour},
		{"track", 6 * time.Hour},
		{"sports-school", 6 * time.Hour},
		{"housing-renewal", 24 * time.Hour},
	}
	for _, c := range cases {
		min, ok := MinInterval(c.kind)
		if !ok {
			t.Errorf("MinInterval(%s) = not known, want the table of §5.3", c.kind)
			continue
		}
		if min != c.min {
			t.Errorf("MinInterval(%s) = %s, want %s", c.kind, min, c.min)
		}
	}
}

// TestKnownKindsComplete pins that the table carries exactly the 20 kinds of
// §5.3, no invented kind and no dropped kind.
func TestKnownKindsComplete(t *testing.T) {
	want := []Kind{
		"appointment", "job", "jobs-new", "notice", "regs", "bulletin",
		"council", "contracts", "ecopoint", "water", "taxes",
		"service-online", "housing-promo", "housing-call", "sports-window",
		"sports-course", "sports-grant", "track", "sports-school",
		"housing-renewal",
	}
	got := KnownKinds()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("KnownKinds() = %v, want %v", got, want)
	}
}

// TestPendingTasks pins the pending kinds of L3: they register with their
// interval (TestMinIntervalTable) and name the task that brings the source.
// ecopoint joined them with DIA-01 (activated by DEUDA-01 T3) and water left
// the pending column the same day: its task DIA-04 is done and the source
// publishes nothing to watch, so its truth is the note of TestPendingNotes.
func TestPendingTasks(t *testing.T) {
	pending := map[Kind]string{
		"sports-school": "ola 5C (DEP-05)",
	}
	for kind, task := range pending {
		got, ok := PendingTask(kind)
		if !ok {
			t.Errorf("PendingTask(%s) = not pending, want %s", kind, task)
			continue
		}
		if got != task {
			t.Errorf("PendingTask(%s) = %s, want %s", kind, got, task)
		}
	}
	// The served kinds are not pending (service-online probes today; the
	// three housing kinds joined with VIV-05, track with DEP-09, the three
	// sports kinds with DEP-07 and ecopoint with DIA-01/DEUDA-01; water is
	// not pending either: its task is done and its truth is the note).
	for _, kind := range []Kind{"appointment", "job", "jobs-new", "notice", "regs", "bulletin", "council", "contracts", "ecopoint", "water", "taxes", "service-online", "housing-promo", "housing-call", "housing-renewal", "sports-window", "sports-course", "sports-grant"} {
		if task, ok := PendingTask(kind); ok {
			t.Errorf("PendingTask(%s) = %s, want not pending (the source is served or the task is done)", kind, task)
		}
	}
	// An unknown kind is not pending either.
	if _, ok := PendingTask("vegetales"); ok {
		t.Error("PendingTask(vegetales) = pending, want not known")
	}
}

// TestPendingNotes pins the kinds with a probe-less honest note (DEUDA-01
// T3): water stays registered with its interval and its subject, and its
// note says that the concesionaria publishes no outage list (handoff only,
// DIA-04) instead of naming a task that would never bring a probe.
func TestPendingNotes(t *testing.T) {
	note, ok := PendingNote("water")
	if !ok {
		t.Fatal("PendingNote(water) = none, want the honest note")
	}
	for _, want := range []string{"cortes", "handoff", "DIA-04"} {
		if !strings.Contains(note, want) {
			t.Errorf("PendingNote(water) = %q, does not name %q", note, want)
		}
	}
	// The probed kinds carry no note, and an unknown kind neither.
	for _, kind := range []Kind{"appointment", "notice", "ecopoint", "housing-call", "sports-school"} {
		if note, ok := PendingNote(kind); ok {
			t.Errorf("PendingNote(%s) = %q, want no note (the kind probes or waits for a task)", kind, note)
		}
	}
	if _, ok := PendingNote("vegetales"); ok {
		t.Error("PendingNote(vegetales) = ok, want not known")
	}
}

// TestSubjectShapes pins the subject vocabulary the pending kinds register
// (L3: they accept a subject even before their source exists).
func TestSubjectShapes(t *testing.T) {
	cases := map[Kind]SubjectKind{
		"appointment":     SubjectServiceCola,
		"job":             SubjectJobYearNconv,
		"jobs-new":        SubjectGrep,
		"notice":          SubjectGrep,
		"regs":            SubjectGrep,
		"bulletin":        SubjectGrep,
		"council":         SubjectGrep,
		"contracts":       SubjectGrep,
		"ecopoint":        SubjectGrep,
		"water":           SubjectGrep,
		"taxes":           SubjectNone,
		"service-online":  SubjectGrep,
		"housing-promo":   SubjectGrep,
		"housing-call":    SubjectGrep,
		"sports-window":   SubjectGrep,
		"sports-course":   SubjectGrep,
		"sports-grant":    SubjectGrep,
		"track":           SubjectGrep,
		"sports-school":   SubjectSportCategory,
		"housing-renewal": SubjectEnrolmentDate,
	}
	for kind, want := range cases {
		got, ok := SubjectShape(kind)
		if !ok {
			t.Errorf("SubjectShape(%s) = not known, want %s", kind, want)
			continue
		}
		if got != want {
			t.Errorf("SubjectShape(%s) = %s, want %s", kind, got, want)
		}
	}
}

// TestMinIntervalUnknownKind pins the unknown-kind answer.
func TestMinIntervalUnknownKind(t *testing.T) {
	if _, ok := MinInterval("vegetales"); ok {
		t.Error("MinInterval(vegetales) = known, want unknown")
	}
}
