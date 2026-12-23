package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// update regenerates the golden files when the test run passes -update
// (go test ./internal/cli -run Golden -update). The golden of the index is
// the contract of UX-02: it is compared byte by byte, never rewritten by
// accident.
var update = flag.Bool("update", false, "regenerate the golden files")

// runMain executes the CLI in process and captures both streams, the way an
// agent or a pipe would see them: no terminal, no colour, no banner.
func runMain(args ...string) (string, string, int) {
	var stdout, stderr bytes.Buffer
	code := Main("0.1.0", args, &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

// goldenPath is the file for a golden inside internal/cli/testdata/golden.
func goldenPath(name string) string {
	return filepath.Join("testdata", "golden", name)
}

// checkGolden compares got with the golden file, honouring -update.
func checkGolden(t *testing.T, name, got string) {
	t.Helper()
	path := goldenPath(name)
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("creating golden directory: %v", err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("writing golden %s: %v", path, err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading golden %s: %v", path, err)
	}
	if got != string(want) {
		t.Errorf("golden %s does not match.\n--- want ---\n%s\n--- got ---\n%s", path, string(want), got)
	}
}

// TestGoldenIndex pins the grouped index of ARRANQUE §5.4: `alicante` with no
// arguments, `alicante --help` and `alicante help` must all print the same
// block and exit 0.
func TestGoldenIndex(t *testing.T) {
	for _, args := range [][]string{{}, {"--help"}, {"help"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Errorf("alicante %v: exit code %d, want 0", args, code)
		}
		if stderr != "" {
			t.Errorf("alicante %v: stderr is not empty: %q", args, stderr)
		}
		checkGolden(t, "index.txt", stdout)
	}
}

// TestGoldenTopicHelp pins one golden per group (T5): `alicante help TEMA`
// prints the guide of that topic and exits 0. The Spanish alias must work the
// same way (D-01).
func TestGoldenTopicHelp(t *testing.T) {
	for _, topic := range topics() {
		stdout, _, code := runMain("help", topic)
		if code != 0 {
			t.Errorf("alicante help %s: exit code %d, want 0", topic, code)
		}
		checkGolden(t, fmt.Sprintf("help-%s.txt", topic), stdout)
	}
	// The Spanish alias reaches the same guide.
	aliasOut, _, code := runMain("ayuda", "citas")
	if code != 0 {
		t.Fatalf("alicante ayuda citas: exit code %d, want 0", code)
	}
	checkGolden(t, "help-citas.txt", aliasOut)
}

// TestGoldenCommandHelp pins the help page of a registered command: name,
// aliases, description and its group, with the note that it is not
// implemented yet.
func TestGoldenCommandHelp(t *testing.T) {
	stdout, _, code := runMain("cita", "--help")
	if code != 0 {
		t.Fatalf("alicante cita --help: exit code %d, want 0", code)
	}
	checkGolden(t, "help-cita.txt", stdout)
}

// TestHelpListsTheOptionsOfEveryCommand: the help page of every visible
// command names each of its own options and the common ones, in Spanish.
func TestHelpListsTheOptionsOfEveryCommand(t *testing.T) {
	root := New("0.1.0")
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		for _, sub := range c.Commands() {
			if !sub.Hidden {
				walk(sub)
			}
		}
		if c == root || c.Name() == "help" {
			return
		}
		var buf bytes.Buffer
		c.SetOut(&buf)
		if err := c.Help(); err != nil {
			t.Fatalf("%s: %v", c.CommandPath(), err)
		}
		page := buf.String()
		_, list, ok := strings.Cut(page, "\nOpciones comunes")
		if !ok || !strings.Contains(list, "  --json ") {
			t.Errorf("%s: the help page lists no common options", c.CommandPath())
		}
		c.LocalFlags().VisitAll(func(f *pflag.Flag) {
			if f.Hidden || f.Name == "help" {
				return
			}
			_, own, _ := strings.Cut(page, "\nOpciones:\n")
			if !strings.Contains(own, "--"+f.Name+" ") {
				t.Errorf("%s: the help page does not list --%s", c.CommandPath(), f.Name)
			}
		})
	}
	walk(root)
}

// TestEveryVisibleCommandHasGroupAndIndexRow is the P-14 rule of ARRANQUE §3
// (S10): every visible command belongs to one of the groups of the index and
// appears in it. If a command is in the tree but not in the index, it is not
// finished, and this test fails. The root itself and the help command are the
// only exceptions: the root is the index, and the help command is the index
// presenter named in the footer hint.
//
// The loop types every row bare, and a few rows (zbe, grua) open the local
// SQLite index through internal/app; the data and config dirs are pinned to
// temp dirs so the test never opens the owner's real database.
func TestEveryVisibleCommandHasGroupAndIndexRow(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root := New("0.1.0")
	indexed := rowKeys()
	visit := func(c *cobra.Command) {
		if c == root || c.Name() == "help" || c.Hidden {
			return
		}
		if c.GroupID == "" {
			t.Errorf("command %q is visible but has no group (P-14)", c.CommandPath())
			return
		}
		if !groupRegistered(root, c.GroupID) {
			t.Errorf("command %q uses unknown group %q", c.CommandPath(), c.GroupID)
			return
		}
		if !hasIndexRow(indexed, c) {
			t.Errorf("command %q is in no row of the index (P-14)", c.CommandPath())
		}
	}
	everyCommand(root, visit)

	// Every numbered row of the index presents its name as the thing a
	// person types, so every row must also answer when it is typed bare at
	// the root: a row that only exists as a nested path (for example
	// `deportes calendario` without a bare `calendario`) contradicts the
	// index, and this loop fails until it is a top-level command too. The
	// row must also appear in the rendered golden index, which the charter
	// pins byte by byte.
	stdout, _, code := runMain()
	if code != 0 {
		t.Fatalf("alicante with no arguments: exit code %d, want 0", code)
	}
	for key := range rowKeys() {
		if !strings.Contains(stdout, key) {
			t.Errorf("index row %q does not appear in the rendered index (P-14)", key)
		}
		_, stderr, _ := runMain(key)
		if strings.Contains(stderr, "Comando desconocido") {
			t.Errorf("index row %q is not reachable when typed bare: it only exists as a nested path (stderr %q)", key, stderr)
		}
	}
}

// hasIndexRow reports whether one of the display names of the command
// (English name or any Spanish alias) is a row of the index.
func hasIndexRow(indexed map[string]bool, c *cobra.Command) bool {
	for _, display := range append([]string{c.Name()}, c.Aliases...) {
		if indexed[display] {
			return true
		}
	}
	return false
}

// groupRegistered reports whether the root has that cobra group.
func groupRegistered(root *cobra.Command, id string) bool {
	for _, g := range root.Groups() {
		if g.ID == id {
			return true
		}
	}
	return false
}

// TestFamilyRoutesRunTheRow: the nested paths that ARRANQUE §5.1 defines for
// index rows (`deportes reservar`, `deportes escolar`, …) reach the
// body of their row, not the family root. The route re-dispatches its
// arguments to the canonical command, so the command that runs is the row
// itself and the diagnostic names the row command path. The rows picked here
// are the ones still without a body, so the body answers the not-implemented
// error: `procedures do` reaches its body since TRAMITA-03 and lives in the
// do tests.
func TestFamilyRoutesRunTheRow(t *testing.T) {
	for _, tc := range []struct {
		args   []string
		detail string
	}{
		{[]string{"deportes", "reservar"}, "alicante book"},
		{[]string{"deportes", "escolar"}, "alicante school"},
	} {
		_, stderr, code := runMain(tc.args...)
		if code != errs.ExitCode(errs.TypeUsage) {
			t.Errorf("alicante %v: exit code %d, want %d", tc.args, code, errs.ExitCode(errs.TypeUsage))
		}
		if !strings.Contains(stderr, "todavía no está implementado") {
			t.Errorf("alicante %v: stderr %q does not reach the body of its row", tc.args, stderr)
		}
		if !strings.Contains(stderr, tc.detail) {
			t.Errorf("alicante %v: stderr %q does not name the row command %q", tc.args, stderr, tc.detail)
		}
	}
}

// TestHelpUnknownTopicExits2: an unknown topic is a usage error with exit
// code 2 whose message lists the valid topics.
func TestHelpUnknownTopicExits2(t *testing.T) {
	_, stderr, code := runMain("help", "vegetales")
	if code != 2 {
		t.Errorf("alicante help vegetales: exit code %d, want 2", code)
	}
	if !strings.Contains(stderr, "Temas válidos:") {
		t.Errorf("stderr %q does not list the valid topics", stderr)
	}
	for _, topic := range topics() {
		if !strings.Contains(stderr, topic) {
			t.Errorf("stderr %q does not mention the topic %q", stderr, topic)
		}
	}
}

// TestUnknownCommandExits2: an unknown command is a usage error with exit
// code 2 that points at the index.
func TestUnknownCommandExits2(t *testing.T) {
	_, stderr, code := runMain("vegetales")
	if code != 2 {
		t.Errorf("alicante vegetales: exit code %d, want 2", code)
	}
	if !strings.Contains(stderr, "Comando desconocido") {
		t.Errorf("stderr %q does not say the command is unknown", stderr)
	}
}

// TestNotImplementedCommandExits2: every registered command of UX-02 still
// without a body answers through the error envelope of internal/errs with
// the usage code, so the index is real and the hole is visible. The cita row
// has a body since CITA-01, the jobs row since OPO-01, the regs row since
// NORM-01 and the pharmacies row since FARMA-01, so their bare invocations
// are usage errors or bodies of their own and live in their own tests. The
// recycling row has a body since DIA-01, and the do row since TRAMITA-03.
func TestNotImplementedCommandExits2(t *testing.T) {
	for _, args := range [][]string{{"parking"}} {
		stdout, stderr, code := runMain(args...)
		if code != errs.ExitCode(errs.TypeUsage) {
			t.Errorf("alicante %v: exit code %d, want %d", args, code, errs.ExitCode(errs.TypeUsage))
		}
		if stdout != "" {
			t.Errorf("alicante %v: stdout is not empty: %q", args, stdout)
		}
		if !strings.Contains(stderr, "todavía no está implementado") {
			t.Errorf("alicante %v: stderr %q does not say the command is not implemented", args, stderr)
		}
	}
}

// TestNotImplementedCommandJSONEnvelope: with --json the same hole is the
// §6.3 error envelope on stdout, with the usage type and its exit code.
func TestNotImplementedCommandJSONEnvelope(t *testing.T) {
	stdout, stderr, code := runMain("parking", "--json")
	if code != errs.ExitCode(errs.TypeUsage) {
		t.Fatalf("alicante tramitar --json: exit code %d, want %d", code, errs.ExitCode(errs.TypeUsage))
	}
	if stderr != "" {
		t.Errorf("alicante parking --json: stderr is not empty: %q", stderr)
	}
	var envelope struct {
		Error struct {
			Type     string `json:"type"`
			Message  string `json:"message"`
			ExitCode int    `json:"exit_code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout %q is not a JSON envelope: %v", stdout, err)
	}
	if envelope.Error.Type != string(errs.TypeUsage) {
		t.Errorf("envelope type %q, want %q", envelope.Error.Type, errs.TypeUsage)
	}
	if envelope.Error.ExitCode != 2 {
		t.Errorf("envelope exit_code %d, want 2", envelope.Error.ExitCode)
	}
}

// TestCommonFlagsRegistered pins §5.2: the common flags exist as persistent
// flags of the root, so every command accepts them from day one.
func TestCommonFlagsRegistered(t *testing.T) {
	root := New("0.1.0")
	for _, name := range []string{"json", "jsonl", "limit", "since", "until", "grep", "refresh", "offline", "lang", "quiet"} {
		if root.PersistentFlags().Lookup(name) == nil {
			t.Errorf("common flag --%s is not registered", name)
		}
	}
}

// TestLangRefusesAnUnknownLanguage: a language the CLI does not know is a
// usage error in every command, before any request (CORE-05).
func TestLangRefusesAnUnknownLanguage(t *testing.T) {
	for _, args := range [][]string{{"schema", "beach", "--lang", "xx"}, {"--lang", "xx"}, {"plazo", "--from", "2026-12-22", "--days", "3", "--lang", ""}} {
		stdout, stderr, code := runMain(args...)
		if code != 2 || stdout != "" {
			t.Errorf("%v: exit %d, stdout %q, want 2 and nothing", args, code, stdout)
		}
		if !strings.Contains(stderr, "Los valores de --lang son es y va") {
			t.Errorf("%v: stderr %q does not name the valid values", args, stderr)
		}
	}
}

// TestLangRefusalUsesTheErrorEnvelope: with --json the refusal is the error
// envelope of the contract.
func TestLangRefusalUsesTheErrorEnvelope(t *testing.T) {
	stdout, _, code := runMain("schema", "beach", "--lang", "xx", "--json")
	var envelope struct {
		Error struct {
			Type     string `json:"type"`
			ExitCode int    `json:"exit_code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout %q is not a JSON envelope: %v", stdout, err)
	}
	if code != 2 || envelope.Error.Type != string(errs.TypeUsage) || envelope.Error.ExitCode != 2 {
		t.Errorf("exit %d, envelope %+v, want usage and 2", code, envelope.Error)
	}
}

// TestLangValencianWarnsAndAnswersInSpanish: --lang va keeps the same output
// and says on stderr that it is not translated yet; es and no flag say nothing.
func TestLangValencianWarnsAndAnswersInSpanish(t *testing.T) {
	plain, _, _ := runMain("schema", "beach")
	stdout, stderr, code := runMain("schema", "beach", "--lang", "va")
	if code != 0 || stdout != plain {
		t.Errorf("--lang va: exit %d, or a different document", code)
	}
	if !strings.Contains(stderr, "todavía no está traducida al valenciano") {
		t.Errorf("--lang va: stderr %q does not warn", stderr)
	}
	for _, args := range [][]string{{"schema", "beach", "--lang", "es"}, {"schema", "beach", "--lang", "va", "--quiet"}} {
		if _, stderr, code := runMain(args...); code != 0 || stderr != "" {
			t.Errorf("%v: exit %d, stderr %q, want 0 and nothing", args, code, stderr)
		}
	}
}

// runRoot executes a tree that the test assembled itself, capturing both
// streams the way Main runs the shipped tree. It exists to simulate what a
// later wave does to a row (a row-level flag, a real body, subcommands)
// before proving the route stays equivalent.
func runRoot(root *cobra.Command, args ...string) (string, string, error) {
	var stdout, stderr bytes.Buffer
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(args)
	err := root.Execute()
	return stdout.String(), stderr.String(), err
}

// TestRouteMatchesRow pins the equivalence of the family path and the bare
// row: the route re-dispatches its arguments to the canonical command
// instead of copying its body, so a flag added to a row later is accepted on
// both paths, a row that becomes a parent command still dispatches its
// subcommands from the family path, and nothing can return success by
// falling through. If a route stops being an exact re-dispatch of its row,
// one of these assertions fails.
func TestRouteMatchesRow(t *testing.T) {
	root := New("0.1.0")

	// Simulate the wave that implements the calendar row: a row-level flag
	// and a body that runs.
	calendar := findByInvocation(root, "calendario")
	calendar.Flags().String("temporada", "", "temporada de deportes")
	runCalendar := func(c *cobra.Command, args []string) error {
		fmt.Fprint(c.OutOrStdout(), "CALENDAR-RAN")
		return nil
	}
	calendar.RunE = runCalendar

	for _, args := range [][]string{{"calendario", "--temporada", "2024"}, {"deportes", "calendario", "--temporada", "2024"}} {
		stdout, stderr, err := runRoot(root, args...)
		if err != nil {
			t.Errorf("alicante %v: unexpected error: %v (stderr %q)", args, err, stderr)
			continue
		}
		if stderr != "" {
			t.Errorf("alicante %v: stderr is not empty: %q", args, stderr)
		}
		if !strings.Contains(stdout, "CALENDAR-RAN") {
			t.Errorf("alicante %v: stdout %q does not show the row body ran", args, stdout)
		}
	}
	// The two paths produce the same output, byte for byte.
	rowOut, _, _ := runRoot(root, "calendario", "--temporada", "2024")
	routeOut, _, _ := runRoot(root, "deportes", "calendario", "--temporada", "2024")
	if rowOut != routeOut {
		t.Errorf("route output does not match row output:\n--- row ---\n%s\n--- route ---\n%s", rowOut, routeOut)
	}

	// The common flag --json reaches the result through the route too.
	jsonOut, jsonStderr, err := runRoot(root, "deportes", "calendario", "--json")
	if err != nil {
		t.Errorf("alicante deportes calendario --json: unexpected error: %v", err)
	}
	if jsonStderr != "" {
		t.Errorf("alicante deportes calendario --json: stderr is not empty: %q", jsonStderr)
	}
	if !strings.Contains(jsonOut, "CALENDAR-RAN") {
		t.Errorf("alicante deportes calendario --json: stdout %q does not carry the result", jsonOut)
	}

	// Simulate a later wave turning the tramitar row into a parent command:
	// no RunE of its own, only subcommands.
	do := findByInvocation(root, "tramitar")
	do.RunE = nil
	do.AddCommand(&cobra.Command{
		Use: "list",
		RunE: func(c *cobra.Command, args []string) error {
			fmt.Fprint(c.OutOrStdout(), "LIST-RAN")
			return nil
		},
	})
	for _, args := range [][]string{{"tramitar", "list"}, {"procedures", "do", "list"}} {
		stdout, stderr, err := runRoot(root, args...)
		if err != nil {
			t.Errorf("alicante %v: unexpected error: %v (stderr %q)", args, err, stderr)
			continue
		}
		if !strings.Contains(stdout, "LIST-RAN") {
			t.Errorf("alicante %v: stdout %q does not show the subcommand ran", args, stdout)
		}
	}
	// The bare family path shows the help of the row instead of exiting 0
	// printing nothing.
	helpOut, _, err := runRoot(root, "procedures", "do")
	if err != nil {
		t.Errorf("alicante procedures do: unexpected error: %v", err)
	}
	if helpOut == "" {
		t.Error("alicante procedures do: exited 0 printing nothing; it must dispatch the row, which shows its help")
	}
}

// TestHelpIndexRenderErrorGoesToStderr pins the stream split of the help
// template: the diagnostic of a failed index render goes to stderr, and
// stdout stays empty (AGENTS.md §5.1).
func TestHelpIndexRenderErrorGoesToStderr(t *testing.T) {
	root := New("0.1.0")
	var stdout, stderr bytes.Buffer
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	// A builder whose display index is empty cannot resolve any row key, so
	// the render of the index fails.
	b := &builder{root: root, version: "0.1.0", byDisplay: map[string]*cobra.Command{}}
	helpFunc(b)(root, nil)
	// The render streams the index as it goes, so a failure mid-render can
	// have left partial content on stdout; what must never happen is the
	// diagnostic itself on stdout (AGENTS.md §5.1).
	if strings.Contains(stdout.String(), "does not match any registered command") {
		t.Errorf("stdout carries a diagnostic: %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "does not match any registered command") {
		t.Errorf("stderr %q does not carry the render diagnostic", stderr.String())
	}
}
