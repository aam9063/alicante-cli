package main

// This file pins the end-to-end behaviour of `alicante` outside a terminal
// (AGENTS.md §5.1, the "test punta a punta" of the banner rule): a pipe, CI
// or an agent — or a --json invocation — prints the grouped index, byte for
// byte the golden of UX-02, and no banner ever appears. The banner itself is
// pinned in internal/tui/banner_test.go, which cannot import internal/cli
// for the same layering rule.

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/cli"
)

// runMain executes the CLI the way main() does, with captured streams: no
// terminal on either end, so the TUI can never open.
func runMain(args ...string) (string, string, int) {
	var stdout, stderr bytes.Buffer
	code := cli.Main("0.1.0", args, &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

// goldenIndex is the golden of the grouped index.
func goldenIndex(t *testing.T) string {
	t.Helper()
	want, err := os.ReadFile("../../internal/cli/testdata/golden/index.txt")
	if err != nil {
		t.Fatalf("reading the index golden: %v", err)
	}
	return string(want)
}

// assertIndexWithoutBanner checks that the output is exactly the grouped
// index and carries no trace of the banner: no block art, no escape.
func assertIndexWithoutBanner(t *testing.T, out string) {
	t.Helper()
	if out != goldenIndex(t) {
		t.Error("the piped invocation does not print the grouped index byte for byte")
	}
	for _, art := range []string{"▀", "▄", "█", "░", "▒", "▓", "\x1b["} {
		if strings.Contains(out, art) {
			t.Errorf("the piped invocation carries a trace of the banner: %q", art)
		}
	}
}

// TestNoTTYInvocationPrintsTheIndexWithoutBanner: `alicante` in a pipe
// prints the grouped index and no banner.
func TestNoTTYInvocationPrintsTheIndexWithoutBanner(t *testing.T) {
	stdout, stderr, code := runMain()
	if code != 0 {
		t.Fatalf("alicante with no arguments: exit code %d, want 0", code)
	}
	if stderr != "" {
		t.Errorf("stderr is not empty: %q", stderr)
	}
	assertIndexWithoutBanner(t, stdout)
}

// TestJSONFlagPrintsTheIndexWithoutBanner: --json never opens the TUI (S8);
// the index keeps its text form, which the JSON contract of a command
// replaces, and no banner appears.
func TestJSONFlagPrintsTheIndexWithoutBanner(t *testing.T) {
	stdout, stderr, code := runMain("--json")
	if code != 0 {
		t.Fatalf("alicante --json: exit code %d, want 0", code)
	}
	if stderr != "" {
		t.Errorf("stderr is not empty: %q", stderr)
	}
	assertIndexWithoutBanner(t, stdout)
}

// TestJSONLFlagPrintsTheIndexWithoutBanner: --jsonl behaves like --json.
func TestJSONLFlagPrintsTheIndexWithoutBanner(t *testing.T) {
	stdout, _, code := runMain("--jsonl")
	if code != 0 {
		t.Fatalf("alicante --jsonl: exit code %d, want 0", code)
	}
	assertIndexWithoutBanner(t, stdout)
}

// TestHomeSectionsKeepEveryRowOfTheIndex: the TUI receives the index across
// the composition root, so a row the conversion drops or mangles would
// disappear from the screen without any test noticing. The bridge is checked
// against the real command tree, and the rendered home must carry every row's
// Spanish alias.
func TestHomeSectionsKeepEveryRowOfTheIndex(t *testing.T) {
	groups := cli.IndexGroupsForHome("0.1.0")
	sections := homeSections(groups)
	if len(sections) != len(groups) {
		t.Fatalf("sections %d, want the %d groups of the index", len(sections), len(groups))
	}
	for i, g := range groups {
		s := sections[i]
		if s.Title != g.Title || len(s.Rows) != len(g.Rows) {
			t.Fatalf("group %d: %q with %d rows, want %q with %d", i, s.Title, len(s.Rows), g.Title, len(g.Rows))
		}
		for j, r := range g.Rows {
			got := s.Rows[j]
			if got.Number != r.Number || len(got.Keys) != len(r.Keys) || got.Desc != r.Desc {
				t.Fatalf("row %d/%d of %q: %+v, want %+v", i, j, g.Title, got, r)
			}
			for k, key := range r.Keys {
				if got.Keys[k] != key {
					t.Fatalf("row %d/%d key %d: %q, want %q", i, j, k, got.Keys[k], key)
				}
			}
		}
	}
}
