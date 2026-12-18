package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
)

// holidaysFixtureBytes loads the committed capture of /inhabiles.php for the
// loopback server: no network beyond 127.0.0.1 (ARRANQUE §10).
func holidaysFixtureBytes(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "sede", "inhabiles.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// holidaysE2EServer serves the capture over 127.0.0.1 for the end-to-end
// checks.
func holidaysE2EServer(t *testing.T) *httptest.Server {
	t.Helper()
	body := holidaysFixtureBytes(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sampleHolidaysResult builds a deterministic HolidaysResult with three days
// of the capture (one unmarked, one autonomico, one local), so the goldens
// never depend on the clock or the network.
func sampleHolidaysResult() app.HolidaysResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 10, 12, 49, 3, 0, madrid)
	base := func(day string) model.Base {
		return model.Base{
			ID:          "inhabil-" + day,
			Source:      "SRC-SEDE",
			SourceURL:   "https://sedeelectronica.alicante.es/inhabiles.php",
			RetrievedAt: ret,
		}
	}
	d := model.NewDate(2026, time.January, 1)
	sco := model.ScopeAutonomico
	scl := model.ScopeLocal
	holidays := []model.Holiday{
		{Base: base("2026-01-01"), Date: d, Name: "AÑO NUEVO"},
		{Base: base("2026-03-19"), Date: model.NewDate(2026, time.March, 19), Scope: &sco, Name: "SAN JOSÉ (Fiesta Comunidad)"},
		{Base: base("2026-06-24"), Date: model.NewDate(2026, time.June, 24), Scope: &scl, Name: "SAN JUAN F. AUTONÓMICA (Fiesta Local)"},
	}
	notice := "años publicados: 2026"
	meta := output.Meta{
		Source:      "SRC-SEDE",
		SourceURL:   "https://sedeelectronica.alicante.es/inhabiles.php",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 10, 12, 50, 3, 0, madrid))
	return app.HolidaysResult{Holidays: holidays, Years: []int{2026}, Meta: meta}
}

// sampleHolidayCheckResult builds the deterministic check of the listed day
// 2026-01-01, the AÑO NUEVO of the capture.
func sampleHolidayCheckResult(t *testing.T) app.HolidayCheckResult {
	t.Helper()
	holidays := sampleHolidaysResult().Holidays
	listed := holidays[0]
	d, _ := model.ParseDate("2026-01-01")
	return app.HolidayCheckResult{
		Date:    d,
		Verdict: app.VerdictInhabil,
		Holiday: &listed,
		Meta:    sampleHolidaysResult().Meta,
	}
}

// TestHolidaysFlagsRegistered: the row-level flag of §5.1 exists so the body
// reads it, and `holidays check FECHA` is reachable as the nested path of
// §5.1.
func TestHolidaysFlagsRegistered(t *testing.T) {
	holidays := findByInvocation(New("0.1.0"), "inhabiles")
	if holidays == nil {
		t.Fatal("the holidays command is not registered under its alias inhabiles")
	}
	if holidays.LocalFlags().Lookup("year") == nil {
		t.Error("the holidays command misses its --year flag")
	}
	check, _, err := holidays.Find([]string{"check"})
	if err != nil || check.Name() != "check" {
		t.Fatalf("the holidays command has no check subcommand: %v", err)
	}
}

// TestGoldenHolidaysListText pins the readable render of §5.4/UX-04: header
// with the count, one line per day, footer with source and freshness.
func TestGoldenHolidaysListText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHolidaysText(&buf, sampleHolidaysResult()); err != nil {
		t.Fatalf("renderHolidaysText: %v", err)
	}
	checkGolden(t, "holidays-list.txt", buf.String())
}

// TestGoldenHolidaysListJSON pins the §6.1 envelope of the same result.
func TestGoldenHolidaysListJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHolidaysEnvelope(&buf, sampleHolidaysResult()); err != nil {
		t.Fatalf("renderHolidaysEnvelope: %v", err)
	}
	checkGolden(t, "holidays-list.json", buf.String())
}

// TestGoldenHolidaysCheckText pins the readable render of the check: the
// date, its weekday, the verdict and the reason.
func TestGoldenHolidaysCheckText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHolidayCheckText(&buf, sampleHolidayCheckResult(t)); err != nil {
		t.Fatalf("renderHolidayCheckText: %v", err)
	}
	checkGolden(t, "holidays-check.txt", buf.String())
}

// TestGoldenHolidaysCheckJSON pins the §6.1 envelope of the check.
func TestGoldenHolidaysCheckJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderHolidayCheckEnvelope(&buf, sampleHolidayCheckResult(t)); err != nil {
		t.Fatalf("renderHolidayCheckEnvelope: %v", err)
	}
	checkGolden(t, "holidays-check.json", buf.String())
}

// TestHolidaysListEndToEnd: `alicante inhabiles --json` and the English row
// `alicante holidays --json` against the capture served on loopback return
// the §6.1 envelope with the 14 listed days of the capture.
func TestHolidaysListEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	for _, args := range [][]string{{"inhabiles", "--json"}, {"holidays", "--json"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			SchemaVersion string `json:"schema_version"`
			Data          []struct {
				ID    string  `json:"id"`
				Date  string  `json:"date"`
				Scope *string `json:"scope"`
				Name  string  `json:"name"`
			} `json:"data"`
			Meta struct {
				Source string `json:"source"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", args, err, stdout)
		}
		if envelope.SchemaVersion != "1" {
			t.Errorf("alicante %v: schema_version %q, want 1", args, envelope.SchemaVersion)
		}
		if len(envelope.Data) != 14 {
			t.Errorf("alicante %v: data holds %d days, want the 14 of the capture", args, len(envelope.Data))
		}
		if envelope.Meta.Source != "SRC-SEDE" {
			t.Errorf("alicante %v: meta source %q, want SRC-SEDE", args, envelope.Meta.Source)
		}
		// T2 through the binary: a scope only the page may state. The capture
		// marks «Fiesta Comunidad» (autonomico) and «Fiesta Local» (local) and
		// marks no national day, so no item may carry a national scope the
		// code inferred from the date.
		for _, item := range envelope.Data {
			if item.Scope != nil && *item.Scope == "nacional" {
				t.Errorf("alicante %v: %s carries scope %q, which the page never states", args, item.Date, *item.Scope)
			}
		}
	}
}

// TestHolidaysTextModeShowsAccents: the readable mode prints the accents of
// the source, no mojibake anywhere.
func TestHolidaysTextModeShowsAccents(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	stdout, stderr, code := runMain("inhabiles")
	if code != 0 {
		t.Fatalf("alicante inhabiles: exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "SAN JOSÉ (Fiesta Comunidad)") {
		t.Errorf("the text output does not decode the accents of the source:\n%s", stdout)
	}
	if strings.Contains(stdout, "Ã©") {
		t.Error("the text output is mojibake")
	}
}

// TestHolidaysCheckEndToEnd: `holidays check` answers the listed day as
// inhábil with its name, and an ordinary Friday of the published year as
// hábil, through the binary against the capture.
func TestHolidaysCheckEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	for _, tc := range []struct {
		date    string
		verdict string
	}{{"2026-01-01", "inhabil"}, {"2026-01-02", "habil"}, {"2026-01-03", "inhabil"}} {
		stdout, stderr, code := runMain("inhabiles", "check", tc.date, "--json")
		if code != 0 {
			t.Fatalf("check %s: exit code %d, stderr %q", tc.date, code, stderr)
		}
		var envelope struct {
			Data []struct {
				Date    string `json:"date"`
				Verdict string `json:"verdict"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("check %s: stdout is not an envelope: %v\n%s", tc.date, err, stdout)
		}
		if len(envelope.Data) != 1 {
			t.Fatalf("check %s: %d items, want 1", tc.date, len(envelope.Data))
		}
		if envelope.Data[0].Verdict != tc.verdict {
			t.Errorf("check %s: verdict %q, want %q", tc.date, envelope.Data[0].Verdict, tc.verdict)
		}
	}
}

// TestHolidaysCheckRejectsListFlags: --year, --grep and --limit are of the
// list, not of the check; the check honours none of them, so passing one is
// a usage error, never a silent ignore (§5.2).
func TestHolidaysCheckRejectsListFlags(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	for _, args := range [][]string{
		{"inhabiles", "check", "2026-01-02", "--year", "2025"},
		{"inhabiles", "check", "2026-01-02", "--grep", "REYES"},
		{"inhabiles", "check", "2026-01-02", "--limit", "1"},
	} {
		_, stderr, code := runMain(args...)
		if code != 2 {
			t.Errorf("alicante %v: exit code %d, want 2 (usage)", args, code)
		}
		if !strings.Contains(stderr, "son del listado") {
			t.Errorf("alicante %v: stderr %q does not reject the list-only flag", args, stderr)
		}
	}
}

// TestHolidaysCheckUnpublishedYearExits4 is the trap of T4 through the
// binary: a date outside the published years never answers hábil; it exits 4
// saying the calendar of that year is missing and the published coverage
// (2027 after 2026, and an earlier year too).
func TestHolidaysCheckUnpublishedYearExits4(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	for _, args := range [][]string{{"inhabiles", "check", "2027-01-01", "--json"}, {"inhabiles", "check", "2025-12-25", "--json"}} {
		stdout, _, code := runMain(args...)
		if code != 4 {
			t.Fatalf("alicante %v: exit code %d, want 4 (not_found)", args, code)
		}
		if !strings.Contains(stdout, "no incluye el año") || !strings.Contains(stdout, "2026") {
			t.Errorf("alicante %v: the error envelope %q does not say the calendar is missing and up to which year it reaches", args, stdout)
		}
	}
}

// TestHolidaysYearOutsideCoverageExits4: `--year 2027` is the same honest
// range answer, never an empty list (L3).
func TestHolidaysYearOutsideCoverageExits4(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	_, stderr, code := runMain("inhabiles", "--year", "2027")
	if code != 4 {
		t.Fatalf("--year 2027: exit code %d, want 4", code)
	}
	if !strings.Contains(stderr, "2026") {
		t.Errorf("stderr does not say up to which year the calendar reaches: %q", stderr)
	}
}

// TestHolidaysCheckBadDateExits2: a date that is not AAAA-MM-DD is a usage
// error, exit code 2.
func TestHolidaysCheckBadDateExits2(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	_, stderr, code := runMain("inhabiles", "check", "01/01/2026")
	if code != 2 {
		t.Fatalf("check with a bad date: exit code %d, want 2", code)
	}
	if !strings.Contains(stderr, "AAAA-MM-DD") {
		t.Errorf("stderr %q does not ask for the AAAA-MM-DD format", stderr)
	}
}

// TestHolidaysCheckWithoutDateExits2: `holidays check` without a date is a
// usage error, not an empty answer.
func TestHolidaysCheckWithoutDateExits2(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	_, stderr, code := runMain("inhabiles", "check")
	if code != 2 {
		t.Fatalf("check without a date: exit code %d, want 2", code)
	}
	if !strings.Contains(stderr, "AAAA-MM-DD") {
		t.Errorf("stderr %q does not show the usage of the check", stderr)
	}
}

// TestHolidaysOfflineIsAUsageError: the sede source has no persistent cache,
// so --offline in a fresh CLI process can never serve anything.
func TestHolidaysOfflineIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	_, stderr, code := runMain("inhabiles", "--offline")
	if code != 2 {
		t.Fatalf("--offline: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("stderr %q does not say the source has no persistent cache", stderr)
	}
}

// TestHolidaysJSONAndJSONLTogetherIsAUsageError: --json and --jsonl together
// is a usage error, not a silent preference.
func TestHolidaysJSONAndJSONLTogetherIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", holidaysE2EServer(t).URL)
	stdout, _, code := runMain("inhabiles", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("--json --jsonl: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stdout, "excluyentes") {
		t.Errorf("the error envelope %q does not explain the exclusion", stdout)
	}
}
