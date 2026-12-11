package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/deadline"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
)

// The tests of PLZ-01 reuse the capture server of holidays_test.go: the
// committed capture of /inhabiles.php served over 127.0.0.1, no network
// beyond the loopback (ARRANQUE §10).

// sampleDeadlineResult builds the deterministic answer of the row through
// the real engine over the capture calendar, so the goldens never depend on
// the clock or the network: three hábiles from Thursday 2026-01-01 land on
// Wednesday 2026-01-07, excluding the weekend and REYES.
func sampleDeadlineResult() app.DeadlineResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 10, 12, 49, 3, 0, madrid)
	cal := deadline.Calendar{
		Years: []int{2026},
		Holidays: map[string]bool{
			"2026-01-01": true,
			"2026-01-06": true,
		},
	}
	res, err := cal.Compute(deadline.Query{
		From: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
		Days: 3,
	})
	if err != nil {
		panic(err)
	}
	notice := "años publicados: 2026"
	meta := output.Meta{
		Source:      "SRC-SEDE",
		SourceURL:   "https://sedeelectronica.alicante.es/inhabiles.php",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 10, 12, 50, 3, 0, madrid))
	from, _ := model.ParseDate("2026-01-01")
	start, _ := model.ParseDate("2026-01-02")
	end, _ := model.ParseDate("2026-01-07")
	return app.DeadlineResult{
		From:     from,
		Start:    start,
		Deadline: end,
		Mode:     "business",
		Days:     3,
		Steps:    res.Steps,
		Meta:     meta,
	}
}

// TestDeadlineFlagsRegistered: the flags of §5.1 exist so the body reads
// them, and the row answers through its Spanish alias too.
func TestDeadlineFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "plazo")
	if cmd == nil {
		t.Fatal("the deadline command is not registered under its alias plazo")
	}
	for _, flag := range []string{"from", "days", "months", "years", "business", "natural"} {
		if cmd.LocalFlags().Lookup(flag) == nil {
			t.Errorf("the deadline command misses its --%s flag", flag)
		}
	}
}

// TestGoldenDeadlineText pins the readable render of the computation: the
// notification day, the steps with their articles and the deadline.
func TestGoldenDeadlineText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderDeadlineText(&buf, sampleDeadlineResult()); err != nil {
		t.Fatalf("renderDeadlineText: %v", err)
	}
	checkGolden(t, "deadline.txt", buf.String())
}

// TestGoldenDeadlineJSON pins the §6.1 envelope of the same answer.
func TestGoldenDeadlineJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderDeadlineEnvelope(&buf, sampleDeadlineResult()); err != nil {
		t.Fatalf("renderDeadlineEnvelope: %v", err)
	}
	checkGolden(t, "deadline.json", buf.String())
}

// TestGoldenDeadlineJSONL pins the one-envelope-per-line variant (CORE-01).
func TestGoldenDeadlineJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderDeadlineJSONL(&buf, sampleDeadlineResult()); err != nil {
		t.Fatalf("renderDeadlineJSONL: %v", err)
	}
	checkGolden(t, "deadline.jsonl", buf.String())
}

// TestDeadlineEndToEnd: `alicante plazo --json` and the English row
// `alicante deadline --json` against the capture served on loopback compute
// the deadline through the real use case.
func TestDeadlineEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	for _, args := range [][]string{
		{"plazo", "--from", "2026-01-01", "--days", "3", "--json"},
		{"deadline", "--from", "2026-01-01", "--days", "3", "--json"},
	} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			SchemaVersion string `json:"schema_version"`
			Data          []struct {
				From     string `json:"from"`
				Mode     string `json:"mode"`
				Deadline string `json:"deadline"`
				Steps    []struct {
					Rule    string `json:"rule"`
					Article string `json:"article"`
					Text    string `json:"text"`
				} `json:"steps"`
			} `json:"data"`
			Meta struct {
				Source string `json:"source"`
				Notice string `json:"notice"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", args, err, stdout)
		}
		if envelope.SchemaVersion != "1" {
			t.Errorf("alicante %v: schema_version %q, want 1", args, envelope.SchemaVersion)
		}
		if len(envelope.Data) != 1 {
			t.Fatalf("alicante %v: %d items, want 1", args, len(envelope.Data))
		}
		item := envelope.Data[0]
		if item.Deadline != "2026-01-07" {
			t.Errorf("alicante %v: deadline %q, want 2026-01-07", args, item.Deadline)
		}
		if item.Mode != "business" {
			t.Errorf("alicante %v: mode %q, want business", args, item.Mode)
		}
		if len(item.Steps) == 0 {
			t.Errorf("alicante %v: the answer carries no steps", args)
		}
		if envelope.Meta.Source != "SRC-SEDE" {
			t.Errorf("alicante %v: meta source %q, want SRC-SEDE", args, envelope.Meta.Source)
		}
	}
}

// TestDeadlineJSONLLineCarriesOneAnswer: --jsonl writes one envelope per
// line, each self-explanatory (P-08).
func TestDeadlineJSONLLineCarriesOneAnswer(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	stdout, stderr, code := runMain("plazo", "--from", "2026-01-01", "--days", "3", "--jsonl")
	if code != 0 {
		t.Fatalf("alicante plazo --jsonl: exit code %d, stderr %q", code, stderr)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) != 1 {
		t.Fatalf("the --jsonl output has %d lines, want 1", len(lines))
	}
	var envelope struct {
		Data []struct {
			Deadline string `json:"deadline"`
		} `json:"data"`
		Meta struct {
			Source string `json:"source"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &envelope); err != nil {
		t.Fatalf("the line is not an envelope: %v\n%s", err, lines[0])
	}
	if len(envelope.Data) != 1 || envelope.Data[0].Deadline != "2026-01-07" {
		t.Errorf("the line carries %+v, want the 2026-01-07 answer", envelope.Data)
	}
	if envelope.Meta.Source != "SRC-SEDE" {
		t.Errorf("the line meta source %q, want SRC-SEDE", envelope.Meta.Source)
	}
}

// TestDeadlineTextCitesTheArticles: the readable output names the articles
// of the rules it applied (T5): the start cites art. 30.3 and the
// exclusions cite art. 30.1.
func TestDeadlineTextCitesTheArticles(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	stdout, stderr, code := runMain("plazo", "--from", "2026-01-01", "--days", "3")
	if code != 0 {
		t.Fatalf("alicante plazo: exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "art. 30.3") {
		t.Errorf("the text output %q does not cite art. 30.3 for the start", stdout)
	}
	if !strings.Contains(stdout, "art. 30.1") {
		t.Errorf("the text output %q does not cite art. 30.1 for the exclusions", stdout)
	}
	if !strings.Contains(stdout, "2026-01-07") {
		t.Errorf("the text output %q does not name the deadline", stdout)
	}
}

// TestDeadlineNaturalMonthAndYearsEndToEnd: --natural counts every day,
// --months applies the art. 30.3 month rule and --years works too, through
// the binary against the capture.
func TestDeadlineNaturalMonthAndYearsEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	for _, tc := range []struct {
		args     []string
		deadline string
	}{
		{[]string{"plazo", "--from", "2026-01-01", "--days", "5", "--natural", "--json"}, "2026-01-07"},
		{[]string{"plazo", "--from", "2026-01-15", "--months", "1", "--json"}, "2026-02-16"},
		{[]string{"plazo", "--from", "2026-01-31", "--months", "1", "--json"}, "2026-03-02"},
		{[]string{"plazo", "--from", "2026-03-31", "--months", "1", "--json"}, "2026-04-30"},
	} {
		stdout, stderr, code := runMain(tc.args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", tc.args, code, stderr)
		}
		var envelope struct {
			Data []struct {
				Deadline string `json:"deadline"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", tc.args, err, stdout)
		}
		if len(envelope.Data) != 1 || envelope.Data[0].Deadline != tc.deadline {
			t.Errorf("alicante %v: deadline %+v, want %s", tc.args, envelope.Data, tc.deadline)
		}
	}
}

// TestDeadlineUnpublishedYearExits4: a --from outside the published years
// and a deadline that walks into an unpublished year both exit 4 naming the
// coverage (S6), never a computed date.
func TestDeadlineUnpublishedYearExits4(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	for _, args := range [][]string{
		{"plazo", "--from", "2027-01-01", "--days", "3", "--json"},
		{"plazo", "--from", "2026-12-28", "--days", "5", "--json"},
	} {
		stdout, _, code := runMain(args...)
		if code != 4 {
			t.Fatalf("alicante %v: exit code %d, want 4 (not_found)", args, code)
		}
		if !strings.Contains(stdout, "2026") {
			t.Errorf("alicante %v: the error envelope %q does not name the published year", args, stdout)
		}
	}
}

// TestDeadlineUsageErrors: the flags that cannot make a period together are
// usage errors that say what is wrong (S8, §5.2), never a silent pick.
func TestDeadlineUsageErrors(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	for _, args := range [][]string{
		{"plazo"},                                        // no --from, no amount
		{"plazo", "--from", "2026-01-01"},                // no amount
		{"plazo", "--days", "3"},                         // no --from
		{"plazo", "--from", "01/01/2026", "--days", "3"}, // bad date
		{"plazo", "--from", "2026-01-01", "--days", "3", "--months", "1"},           // two amounts
		{"plazo", "--from", "2026-01-01", "--days", "-3"},                           // negative
		{"plazo", "--from", "2026-01-01", "--days", "3", "--business", "--natural"}, // two modes
		{"plazo", "--from", "2026-01-01", "--months", "1", "--natural"},             // mode without days
		{"plazo", "--from", "2026-01-01", "--offline"},                              // no persistent cache
		{"plazo", "--from", "2026-01-01", "--days", "3", "--json", "--jsonl"},       // two contracts
		{"plazo", "--from", "2026-01-01", "--days", "3", "extra"},                   // positional arg
	} {
		_, _, code := runMain(args...)
		if code != 2 {
			t.Errorf("alicante %v: exit code %d, want 2 (usage)", args, code)
		}
	}
}
