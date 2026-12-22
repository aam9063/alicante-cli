package cli

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestSchemaServesTheVersionedFile: `alicante schema NAME` prints the schema
// file byte by byte, so an agent that saves the answer gets exactly the
// contract the repository versions and the tests validate against (OPS-02 S4).
func TestSchemaServesTheVersionedFile(t *testing.T) {
	path := filepath.Join("..", "..", "schemas", "beach.json")
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	stdout, stderr, code := runMain("schema", "beach")
	if code != 0 {
		t.Fatalf("exit = %d, stderr %q", code, stderr)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty: the schema is the result", stderr)
	}
	if stdout != string(want) {
		t.Errorf("the served schema is not %s byte by byte", path)
	}
}

// TestSchemaAcceptsTheContractFlags: the document is JSON already, so --json
// and --jsonl return the same bytes instead of a surprising refusal (S3).
func TestSchemaAcceptsTheContractFlags(t *testing.T) {
	plain, _, code := runMain("schema", "notice")
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	for _, flag := range []string{"--json", "--jsonl"} {
		got, stderr, code := runMain("schema", "notice", flag)
		if code != 0 {
			t.Errorf("%s: exit = %d", flag, code)
		}
		if got != plain {
			t.Errorf("%s changed the document", flag)
		}
		if stderr != "" {
			t.Errorf("%s: stderr = %q, want empty", flag, stderr)
		}
	}
}

// TestSchemaRequiresAName: NAME is part of the documented form (§5.1), so
// calling it without one is a usage error, not a silent list (S2, S5).
func TestSchemaRequiresAName(t *testing.T) {
	stdout, stderr, code := runMain("schema")
	if code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "beach") || !strings.Contains(stderr, "zbe") {
		t.Errorf("stderr = %q, want the names the binary carries", stderr)
	}
	if !strings.Contains(stderr, "NOMBRE") {
		t.Errorf("stderr = %q, want the usage line", stderr)
	}
}

// TestSchemaRefusesAnUnknownName: an unknown name lists the ones the binary
// carries, so an agent recovers without guessing (S5).
func TestSchemaRefusesAnUnknownName(t *testing.T) {
	stdout, stderr, code := runMain("schema", "no-existe")
	if code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
	// stdout is the result and nothing else (§5.1): the diagnostic and the
	// list of names travel on stderr.
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "no-existe") || !strings.Contains(stderr, "beach") {
		t.Errorf("stderr = %q does not name the unknown schema and the available ones", stderr)
	}
}

// TestSchemaNamesMatchTheDirectory: the list the binary serves is the list of
// files in schemas/, so a new schema is available the moment it is versioned.
func TestSchemaNamesMatchTheDirectory(t *testing.T) {
	entries, err := filepath.Glob(filepath.Join("..", "..", "schemas", "*.json"))
	if err != nil || len(entries) == 0 {
		t.Fatalf("globbing schemas: %v (%d files)", err, len(entries))
	}
	want := make([]string, 0, len(entries))
	for _, e := range entries {
		want = append(want, strings.TrimSuffix(filepath.Base(e), ".json"))
	}
	sort.Strings(want)

	app := newApp("0.1.0")
	got, err := app.SchemaNames()
	if err != nil {
		t.Fatalf("SchemaNames: %v", err)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("names = %v, want the files of schemas/ %v", got, want)
	}
}

// TestSchemaRowIsRegistered: the row is a real command, not a stub.
func TestSchemaRowIsRegistered(t *testing.T) {
	b := newBuilder("0.1.0")
	cmd, ok := b.byDisplay["schema"]
	if !ok {
		t.Fatal("schema is not in the display index")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("schema is still marked as not implemented")
	}
}
