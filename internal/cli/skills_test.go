package cli

import (
	"strings"
	"testing"
)

// TestSkillsGoldenServesTheDocument: `alicante skills` writes the embedded
// SKILL.md byte by byte to stdout and nothing to stderr, so
// `alicante skills > SKILL.md` leaves the file an agent loads (AGENT-01 S4).
func TestSkillsGoldenServesTheDocument(t *testing.T) {
	stdout, stderr, code := runMain("skills")
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (stderr: %s)", code, stderr)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty: the document is the result", stderr)
	}
	checkGolden(t, "skills.txt", stdout)
	// The contract is byte identity with the file on disk, not a render: the
	// document must keep its frontmatter and both sections of ARRANQUE §6.5.
	for _, want := range []string{"---\nname: alicante\n", "## Reglas", "## Recetas"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the served document does not contain %q", want)
		}
	}
	if !strings.HasSuffix(stdout, "\n") {
		t.Error("the served document does not end with a newline")
	}
}

// TestSkillsRefusesTheJSONContract: a skill is a Markdown document, not the
// `data` of §6.1, and this command has no source to name in `meta`, so the
// contract flags are a usage error that says how to save it. With --json the
// typed error travels on stdout, as §6.3 prescribes for the contract mode.
func TestSkillsRefusesTheJSONContract(t *testing.T) {
	for _, flag := range []string{"--json", "--jsonl"} {
		t.Run(flag, func(t *testing.T) {
			stdout, stderr, code := runMain("skills", flag)
			if code != 2 {
				t.Errorf("exit = %d, want 2", code)
			}
			combined := stdout + stderr
			if !strings.Contains(combined, "SKILL.md") {
				t.Errorf("output = %q, want the way out (alicante skills > SKILL.md)", combined)
			}
			if strings.Contains(combined, "## Reglas") {
				t.Error("the refusal still printed the document")
			}
		})
	}
}

// TestSkillsRefusesArguments: the row takes none; an argument is a usage
// error naming what arrived, never a silent partial answer.
func TestSkillsRefusesArguments(t *testing.T) {
	stdout, stderr, code := runMain("skills", "reglas")
	if code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "reglas") {
		t.Errorf("stderr = %q, want the argument it refused", stderr)
	}
}

// TestSkillsBodyIsRegistered: the row is a real command, not a stub, so
// `search` and the index see an implemented body.
func TestSkillsBodyIsRegistered(t *testing.T) {
	b := newBuilder("0.1.0")
	cmd, ok := b.byDisplay["skills"]
	if !ok {
		t.Fatal("skills is not in the display index")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("skills is still marked as not implemented")
	}
}
