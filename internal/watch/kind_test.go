package watch

import (
	"reflect"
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
func TestPendingTasks(t *testing.T) {
	pending := map[Kind]string{
		"ecopoint":        "DIA-01",
		"water":           "DIA-04",
		"housing-promo":   "ola 5B (VIV-03)",
		"housing-call":    "ola 5B (VIV-04)",
		"sports-window":   "ola 5C (DEP-01)",
		"sports-course":   "ola 5C (DEP-02)",
		"sports-grant":    "ola 5C (DEP-06)",
		"track":           "ola 5C (DEP-09)",
		"sports-school":   "ola 5C (DEP-05)",
		"housing-renewal": "ola 5B (VIV-02)",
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
	// The served kinds are not pending (service-online probes today: the
	// DIA-06 mark fell with its T8).
	for _, kind := range []Kind{"appointment", "job", "jobs-new", "notice", "regs", "bulletin", "council", "contracts", "taxes", "service-online"} {
		if task, ok := PendingTask(kind); ok {
			t.Errorf("PendingTask(%s) = %s, want not pending (the source is served)", kind, task)
		}
	}
	// An unknown kind is not pending either.
	if _, ok := PendingTask("vegetales"); ok {
		t.Error("PendingTask(vegetales) = pending, want not known")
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
