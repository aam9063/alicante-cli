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
		stdout, _, code := runMain(args...)
		if code != 0 {
			t.Errorf("alicante %v: exit code %d, want 0", args, code)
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

// TestEveryVisibleCommandHasGroupAndIndexRow is the P-14 rule of ARRANQUE §3
// (S10): every visible command belongs to one of the groups of the index and
// appears in it. If a command is in the tree but not in the index, it is not
// finished, and this test fails. The root itself and the help command are the
// only exceptions: the root is the index, and the help command is the index
// presenter named in the footer hint.
func TestEveryVisibleCommandHasGroupAndIndexRow(t *testing.T) {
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
// index rows (`deportes calendario`, `procedures do`, `jobs pools`) reach the
// body of their row, not the family root. The detail line names the command
// that ran, so it is the proof: the route path of the row, never the path of
// the family root alone.
func TestFamilyRoutesRunTheRow(t *testing.T) {
	for _, tc := range []struct {
		args   []string
		detail string
	}{
		{[]string{"deportes", "calendario"}, "sports calendar"},
		{[]string{"deportes", "cursos"}, "sports courses"},
		{[]string{"deportes", "pista"}, "sports track"},
		{[]string{"deportes", "reservar"}, "sports book"},
		{[]string{"deportes", "escolar"}, "sports school"},
		{[]string{"deportes", "entidades"}, "sports entities"},
		{[]string{"procedures", "do"}, "procedures do"},
		{[]string{"jobs", "pools"}, "jobs pools"},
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

// TestNotImplementedCommandExits2: every registered command of UX-02 answers
// through the error envelope of internal/errs with the usage code, so the
// index is real and the hole is visible.
func TestNotImplementedCommandExits2(t *testing.T) {
	for _, args := range [][]string{{"cita"}, {"tramitar"}, {"normativa"}, {"farmacias"}} {
		_, stderr, code := runMain(args...)
		if code != errs.ExitCode(errs.TypeUsage) {
			t.Errorf("alicante %v: exit code %d, want %d", args, code, errs.ExitCode(errs.TypeUsage))
		}
		if !strings.Contains(stderr, "todavía no está implementado") {
			t.Errorf("alicante %v: stderr %q does not say the command is not implemented", args, stderr)
		}
	}
}

// TestNotImplementedCommandJSONEnvelope: with --json the same hole is the
// §6.3 error envelope on stdout, with the usage type and its exit code.
func TestNotImplementedCommandJSONEnvelope(t *testing.T) {
	stdout, _, code := runMain("cita", "--json")
	if code != errs.ExitCode(errs.TypeUsage) {
		t.Fatalf("alicante cita --json: exit code %d, want %d", code, errs.ExitCode(errs.TypeUsage))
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
